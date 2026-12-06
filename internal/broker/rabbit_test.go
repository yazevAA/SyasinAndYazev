package broker

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"rubezh/internal/proto"
)

func TestMemoryPublisher(t *testing.T) {
	m := &Memory{}
	m.Publish(context.Background(), proto.Event{Type: proto.EvGameCreated, GameID: "x"})
	if s := m.Snapshot(); len(s) != 1 || s[0].GameID != "x" {
		t.Fatal(s)
	}
}

func TestShardStable(t *testing.T) {
	seen := map[int]bool{}
	for _, id := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		s := shardOf(id, 4)
		if s != shardOf(id, 4) || s < 0 || s >= 4 {
			t.Fatal("номер воркера должен быть постоянным")
		}
		seen[s] = true
	}
	if len(seen) < 2 {
		t.Fatal("партии должны распределяться по разным воркерам")
	}
}

func TestRabbitBufferNeverBlocks(t *testing.T) {
	r := NewRabbit("amqp://guest:guest@127.0.0.1:1/", 2) // недоступный брокер
	r.logf = func(string, ...any) {}
	start := time.Now()
	for i := 0; i < 100; i++ {
		r.Publish(context.Background(), proto.Event{Type: proto.EvGameMove})
	}
	if time.Since(start) > 100*time.Millisecond {
		t.Fatal("Publish не должен ждать брокер")
	}
	if _, dropped := r.Stats(); dropped < 90 {
		t.Fatalf("лишние события отброшены: %d", dropped)
	}
	r.Close()
}

// Тест на настоящем RabbitMQ: RUBEZH_TEST_AMQP=amqp://guest:guest@127.0.0.1:5672/
func TestRabbitRoundTrip(t *testing.T) {
	url := os.Getenv("RUBEZH_TEST_AMQP")
	if url == "" {
		t.Skip("RUBEZH_TEST_AMQP не задан")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var mu sync.Mutex
	got := map[string]bool{}
	done := make(chan struct{})
	queue := "test-" + time.Now().Format("150405.000")
	go Consume(ctx, url, queue, []string{"game.*"}, 3, func(_ context.Context, ev proto.Event) error {
		mu.Lock()
		defer mu.Unlock()
		got[ev.GameID] = true
		if len(got) == 5 {
			close(done)
		}
		return nil
	})
	time.Sleep(time.Second) // очередь должна успеть объявиться
	p := NewRabbit(url, 100)
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		p.Publish(ctx, proto.Event{Type: proto.EvGameFinished, GameID: id, At: time.Now()})
	}
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatalf("получено %v", got)
	}
	p.Close()
	if sent, _ := p.Stats(); sent != 5 {
		t.Fatalf("отправлено %d", sent)
	}
}
