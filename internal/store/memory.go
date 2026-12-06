package store

import (
	"context"
	"sort"
	"sync"
	"time"

	"rubezh/internal/proto"
)

// Memory — хранилище в памяти для тестов и запуска без базы.
type Memory struct {
	mu      sync.Mutex
	nextID  int64
	players map[string]*Player // по имени
	games   map[string]*GameRecord
	moves   map[string][]proto.Move
}

// NewMemory создаёт пустое хранилище в памяти.
func NewMemory() *Memory {
	return &Memory{players: map[string]*Player{}, games: map[string]*GameRecord{}, moves: map[string][]proto.Move{}}
}

func (m *Memory) CreatePlayer(_ context.Context, name string) (Player, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.players[name]; ok {
		return Player{}, ErrNameTaken
	}
	m.nextID++
	p := &Player{Player: proto.Player{ID: m.nextID, Name: name, Rating: 1000}, Token: newToken()}
	m.players[name] = p
	return *p, nil
}

func (m *Memory) PlayerByToken(_ context.Context, token string) (Player, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.players {
		if p.Token == token {
			return *p, nil
		}
	}
	return Player{}, ErrNotFound
}

func (m *Memory) PlayerByName(_ context.Context, name string) (Player, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.players[name]; ok {
		return *p, nil
	}
	return Player{}, ErrNotFound
}

func (m *Memory) Leaderboard(_ context.Context, limit int) ([]proto.Player, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]proto.Player, 0, len(m.players))
	for _, p := range m.players {
		out = append(out, p.Player)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Rating != out[j].Rating {
			return out[i].Rating > out[j].Rating
		}
		return out[i].Name < out[j].Name
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (m *Memory) CreateGame(_ context.Context, g GameRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.games[g.ID]; ok {
		return ErrConflict
	}
	c := g
	m.games[g.ID] = &c
	return nil
}

func (m *Memory) UpdateGame(_ context.Context, g proto.Game) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.games[g.ID]
	if !ok {
		return ErrNotFound
	}
	rec.Game = g
	return nil
}

func (m *Memory) GetGame(_ context.Context, id string) (GameRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if g, ok := m.games[id]; ok {
		return *g, nil
	}
	return GameRecord{}, ErrNotFound
}

func (m *Memory) ListGames(_ context.Context, statuses ...string) ([]proto.Game, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	want := map[string]bool{}
	for _, s := range statuses {
		want[s] = true
	}
	var out []proto.Game
	for _, g := range m.games {
		if len(want) == 0 || want[g.Status] {
			out = append(out, g.Game)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (m *Memory) AddMove(_ context.Context, gameID string, mv proto.Move) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.moves[gameID] = append(m.moves[gameID], mv)
	return nil
}

func (m *Memory) Moves(_ context.Context, gameID string) ([]proto.Move, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]proto.Move(nil), m.moves[gameID]...), nil
}

func (m *Memory) ApplyResult(_ context.Context, gameID string, rate RateFunc) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.games[gameID]
	if !ok {
		return false, ErrNotFound
	}
	if g.Rated || g.Winner == nil || g.PlayerB == "" {
		return false, nil
	}
	a, b := m.players[g.PlayerA], m.players[g.PlayerB]
	if a == nil || b == nil {
		return false, ErrNotFound
	}
	a.Rating, b.Rating = rate(a.Rating, b.Rating, *g.Winner)
	switch *g.Winner {
	case 0:
		a.Wins++
		b.Losses++
	case 1:
		b.Wins++
		a.Losses++
	default:
		a.Draws++
		b.Draws++
	}
	g.Rated = true
	return true, nil
}

func (m *Memory) AbortStale(context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	now := time.Now().UTC()
	for _, g := range m.games {
		if g.Status == proto.StatusWaiting || g.Status == proto.StatusPlaying {
			g.Status = proto.StatusAborted
			g.FinishedAt = &now
			n++
		}
	}
	return n, nil
}

func (m *Memory) Ping(context.Context) error { return nil }
func (m *Memory) Close()                     {}
