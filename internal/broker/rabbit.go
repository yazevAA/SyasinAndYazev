package broker

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"sync"
	"sync/atomic"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"rubezh/internal/proto"
)

// Rabbit публикует события асинхронно: Publish кладёт событие в буфер,
// отдельная горутина отправляет его в RabbitMQ и переподключается при обрыве.
type Rabbit struct {
	url     string
	queue   chan proto.Event
	dropped atomic.Int64
	sent    atomic.Int64
	done    chan struct{}
	wg      sync.WaitGroup
	logf    func(string, ...any)
}

// NewRabbit запускает публикатор с буфером на buf событий.
func NewRabbit(url string, buf int) *Rabbit { return newRabbit(url, buf, log.Printf) }

func newRabbit(url string, buf int, logf func(string, ...any)) *Rabbit {
	r := &Rabbit{url: url, queue: make(chan proto.Event, buf), done: make(chan struct{}), logf: logf}
	r.wg.Add(1)
	go r.loop()
	return r
}

// Publish ставит событие в очередь. Если буфер полон, событие отбрасывается:
// игра не должна ждать брокер.
func (r *Rabbit) Publish(_ context.Context, ev proto.Event) error {
	select {
	case r.queue <- ev:
		return nil
	default:
		r.dropped.Add(1)
		return errors.New("буфер событий переполнен")
	}
}

// Stats возвращает число отправленных и отброшенных событий.
func (r *Rabbit) Stats() (sent, dropped int64) { return r.sent.Load(), r.dropped.Load() }

// Close дожидается отправки буфера (не дольше 3 с) и закрывает соединение.
func (r *Rabbit) Close() error {
	close(r.done)
	r.wg.Wait()
	return nil
}

func (r *Rabbit) loop() {
	defer r.wg.Done()
	backoff := time.Second
	for {
		conn, ch, err := dial(r.url)
		if err != nil {
			r.logf("rabbitmq: нет связи (%v), повтор через %v", err, backoff)
			select {
			case <-time.After(backoff):
				backoff = min(backoff*2, 15*time.Second)
				continue
			case <-r.done:
				return
			}
		}
		backoff = time.Second
		closed := conn.NotifyClose(make(chan *amqp.Error, 1))
		stop := r.pump(ch, closed)
		_ = ch.Close()
		_ = conn.Close()
		if stop {
			return
		}
	}
}

// pump отправляет события, пока соединение живо. Возвращает true, если публикатор закрыт.
func (r *Rabbit) pump(ch *amqp.Channel, closed chan *amqp.Error) bool {
	for {
		select {
		case ev := <-r.queue:
			if err := publish(ch, ev); err != nil {
				r.logf("rabbitmq: ошибка отправки: %v", err)
				select {
				case r.queue <- ev: // вернём в очередь и переподключимся
				default:
					r.dropped.Add(1)
				}
				return false
			}
			r.sent.Add(1)
		case <-closed:
			return false
		case <-r.done:
			deadline := time.After(3 * time.Second)
			for {
				select {
				case ev := <-r.queue:
					if publish(ch, ev) == nil {
						r.sent.Add(1)
					}
				case <-deadline:
					return true
				default:
					return true
				}
			}
		}
	}
}

// shardOf выбирает воркера по ключу (FNV-1a).
func shardOf(key string, n int) int {
	h := uint32(2166136261)
	for i := 0; i < len(key); i++ {
		h ^= uint32(key[i])
		h *= 16777619
	}
	return int(h % uint32(n))
}

func dial(url string) (*amqp.Connection, *amqp.Channel, error) {
	conn, err := amqp.DialConfig(url, amqp.Config{Heartbeat: 10 * time.Second, Dial: amqp.DefaultDial(5 * time.Second)})
	if err != nil {
		return nil, nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, nil, err
	}
	if err := ch.ExchangeDeclare(Exchange, "topic", true, false, false, false, nil); err != nil {
		conn.Close()
		return nil, nil, err
	}
	return conn, ch, nil
}

func publish(ch *amqp.Channel, ev proto.Event) error {
	body, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return ch.PublishWithContext(ctx, Exchange, ev.Type, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Timestamp:    ev.At,
		Body:         body,
	})
}

// Handler обрабатывает событие. Ошибка возвращает сообщение в очередь.
type Handler func(ctx context.Context, ev proto.Event) error

// Consume читает очередь queue, привязанную к ключам keys, и обрабатывает события
// пулом из workers горутин. Работает до отмены ctx, переподключаясь при обрыве.
func Consume(ctx context.Context, url, queue string, keys []string, workers int, h Handler) error {
	backoff := time.Second
	for ctx.Err() == nil {
		err := consumeOnce(ctx, url, queue, keys, workers, h)
		if ctx.Err() != nil {
			return nil
		}
		log.Printf("rabbitmq: потребитель остановлен (%v), повтор через %v", err, backoff)
		select {
		case <-time.After(backoff):
			backoff = min(backoff*2, 15*time.Second)
		case <-ctx.Done():
		}
	}
	return nil
}

func consumeOnce(ctx context.Context, url, queue string, keys []string, workers int, h Handler) error {
	conn, ch, err := dial(url)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := ch.QueueDeclare(queue, true, false, false, false, nil); err != nil {
		return err
	}
	for _, k := range keys {
		if err := ch.QueueBind(queue, k, Exchange, false, nil); err != nil {
			return err
		}
	}
	if err := ch.Qos(workers*2, 0, false); err != nil {
		return err
	}
	deliveries, err := ch.Consume(queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	// Раздача по воркерам по номеру партии: события одной партии обрабатываются
	// строго по порядку одним воркером, разные партии идут параллельно.
	shards := make([]chan amqp.Delivery, workers)
	var wg sync.WaitGroup
	for i := range shards {
		shards[i] = make(chan amqp.Delivery, 16)
		wg.Add(1)
		go func(in <-chan amqp.Delivery) {
			defer wg.Done()
			for d := range in {
				var ev proto.Event
				if err := json.Unmarshal(d.Body, &ev); err != nil {
					log.Printf("rabbitmq: битое сообщение отброшено: %v", err)
					_ = d.Nack(false, false)
					continue
				}
				if err := h(ctx, ev); err != nil {
					log.Printf("rabbitmq: ошибка обработки %s: %v", ev.Type, err)
					_ = d.Nack(false, !d.Redelivered) // одна повторная попытка
					continue
				}
				_ = d.Ack(false)
			}
		}(shards[i])
	}
	go func() {
		defer func() {
			for _, s := range shards {
				close(s)
			}
		}()
		for d := range deliveries {
			var head struct {
				GameID string `json:"game_id"`
			}
			_ = json.Unmarshal(d.Body, &head)
			shards[shardOf(head.GameID, workers)] <- d
		}
	}()
	closed := conn.NotifyClose(make(chan *amqp.Error, 1))
	select {
	case <-ctx.Done():
		ch.Close()
	case e := <-closed:
		err = e
	}
	wg.Wait()
	return err
}
