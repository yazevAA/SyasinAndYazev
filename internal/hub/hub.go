// Package hub ведёт партии на сервере. Каждая партия живёт в своей горутине
// (паттерн «актор»): команды приходят через канал, состояние партии трогает только она.
package hub

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"sync"
	"time"

	"rubezh/internal/broker"
	"rubezh/internal/engine"
	"rubezh/internal/proto"
	"rubezh/internal/store"
)

// Ошибки хаба.
var (
	ErrNoGame     = errors.New("партия не найдена")
	ErrNotWaiting = errors.New("в партию уже нельзя войти")
	ErrOwnGame    = errors.New("нельзя играть с самим собой")
	ErrNotInGame  = errors.New("вы не участник этой партии")
	ErrGameIsOver = errors.New("партия окончена")
	ErrHasWaiting = errors.New("у вас уже есть партия, ожидающая соперника")
	ErrServerFull = errors.New("сервер переполнен, попробуйте позже")
)

// Пределы, защищающие сервер.
var (
	MaxRooms   = 200   // партий в памяти одновременно
	MaxActions = 20000 // действий в одной партии
)

// Таймауты партии.
var (
	AbandonAfter = 5 * time.Minute  // игрок не подключён во время партии
	WaitingTTL   = 30 * time.Minute // никто не вошёл в созданную партию
	tickEvery    = 5 * time.Second
)

// Hub хранит активные партии.
type Hub struct {
	store   store.Store
	pub     broker.Publisher
	mu      sync.Mutex
	rooms   map[string]*room
	waiting map[string]string // игрок → его ожидающая партия
	ctx     context.Context
}

// New создаёт хаб. Партии живут, пока не отменён ctx.
func New(ctx context.Context, st store.Store, pub broker.Publisher) *Hub {
	return &Hub{store: st, pub: pub, rooms: map[string]*room{}, waiting: map[string]string{}, ctx: ctx}
}

func newID() string {
	b := make([]byte, 6)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func newSeed() uint64 {
	b := make([]byte, 8)
	rand.Read(b)
	return binary.LittleEndian.Uint64(b)
}

// Create создаёт партию; создатель играет синими.
func (h *Hub) Create(ctx context.Context, p store.Player, opt engine.Options) (proto.Game, error) {
	h.mu.Lock()
	if _, ok := h.waiting[p.Name]; ok {
		h.mu.Unlock()
		return proto.Game{}, ErrHasWaiting
	}
	if len(h.rooms) >= MaxRooms {
		h.mu.Unlock()
		return proto.Game{}, ErrServerFull
	}
	h.waiting[p.Name] = "" // бронь до записи в базу
	h.mu.Unlock()
	rec := store.GameRecord{Game: proto.Game{ID: newID(), Status: proto.StatusWaiting, PlayerA: p.Name, Options: opt, CreatedAt: time.Now().UTC()}, Seed: newSeed()}
	if err := h.store.CreateGame(ctx, rec); err != nil {
		h.clearWaiting(p.Name)
		return proto.Game{}, err
	}
	r := newRoom(h, rec)
	h.mu.Lock()
	h.rooms[rec.ID] = r
	h.waiting[p.Name] = rec.ID
	h.mu.Unlock()
	go r.run()
	h.publish(proto.Event{Type: proto.EvGameCreated, GameID: rec.ID, PlayerA: p.Name, Text: p.Name + " создал партию"})
	return rec.Game, nil
}

func (h *Hub) room(id string) (*room, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r, ok := h.rooms[id]
	if !ok {
		return nil, ErrNoGame
	}
	return r, nil
}

func (h *Hub) drop(id string) {
	h.mu.Lock()
	delete(h.rooms, id)
	for name, gid := range h.waiting {
		if gid == id {
			delete(h.waiting, name)
		}
	}
	h.mu.Unlock()
}

func (h *Hub) clearWaiting(name string) {
	h.mu.Lock()
	delete(h.waiting, name)
	h.mu.Unlock()
}

// Join добавляет второго игрока (красные), партия начинается.
func (h *Hub) Join(ctx context.Context, id string, p store.Player) (proto.Game, error) {
	r, err := h.room(id)
	if err != nil {
		return proto.Game{}, err
	}
	reply := make(chan joinReply, 1)
	if !r.send(cmdJoin{player: p, reply: reply}) {
		return proto.Game{}, ErrGameIsOver
	}
	select {
	case res := <-reply:
		return res.game, res.err
	case <-r.done:
		return proto.Game{}, ErrGameIsOver
	case <-ctx.Done():
		return proto.Game{}, ctx.Err()
	}
}

// Session — подключение игрока к партии.
type Session struct {
	Side engine.Side
	Out  <-chan proto.ServerMsg
	r    *room
	out  chan proto.ServerMsg
}

// Send отправляет действие игрока в партию.
func (s *Session) Send(a engine.Action) { s.r.send(cmdAction{side: s.Side, action: a, out: s.out}) }

// Close отключает игрока.
func (s *Session) Close() { s.r.send(cmdDetach{side: s.Side, out: s.out}) }

// Attach подключает игрока к его партии. Первым сообщением придёт текущее состояние.
func (h *Hub) Attach(ctx context.Context, id string, p store.Player) (*Session, error) {
	r, err := h.room(id)
	if err != nil {
		return nil, err
	}
	reply := make(chan attachReply, 1)
	out := make(chan proto.ServerMsg, 32)
	if !r.send(cmdAttach{player: p, out: out, reply: reply}) {
		return nil, ErrGameIsOver
	}
	var res attachReply
	select {
	case res = <-reply:
	case <-r.done:
		return nil, ErrGameIsOver
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if res.err != nil {
		return nil, res.err
	}
	return &Session{Side: res.side, Out: out, r: r, out: out}, nil
}

// Active возвращает число партий в памяти.
func (h *Hub) Active() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.rooms)
}

func (h *Hub) publish(ev proto.Event) {
	if ev.At.IsZero() {
		ev.At = time.Now().UTC()
	}
	if err := h.pub.Publish(h.ctx, ev); err != nil {
		log.Printf("hub: событие %s не отправлено: %v", ev.Type, err)
	}
}

func marshalState(s *engine.State) json.RawMessage {
	raw, err := json.Marshal(s)
	if err != nil {
		log.Printf("hub: состояние не сериализуется: %v", err)
	}
	return raw
}
