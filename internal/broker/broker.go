// Package broker публикует и читает события партий через RabbitMQ (паттерн «издатель-подписчик»).
package broker

import (
	"context"
	"sync"

	"rubezh/internal/proto"
)

// Exchange — topic exchange событий.
const Exchange = "rubezh.events"

// Publisher отправляет события. Публикация не должна тормозить игру.
type Publisher interface {
	Publish(ctx context.Context, ev proto.Event) error
	Close() error
}

// Nop ничего не отправляет.
type Nop struct{}

func (Nop) Publish(context.Context, proto.Event) error { return nil }
func (Nop) Close() error                                { return nil }

// Memory запоминает события (для тестов).
type Memory struct {
	mu     sync.Mutex
	Events []proto.Event
}

func (m *Memory) Publish(_ context.Context, ev proto.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Events = append(m.Events, ev)
	return nil
}

func (m *Memory) Close() error { return nil }

// Snapshot возвращает копию событий.
func (m *Memory) Snapshot() []proto.Event {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]proto.Event(nil), m.Events...)
}
