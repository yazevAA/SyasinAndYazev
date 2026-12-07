// Package store хранит игроков, партии и ходы.
// Реализации: PostgreSQL (Postgres) для работы и Memory для тестов (паттерн «репозиторий»).
package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"

	"rubezh/internal/proto"
)

// Ошибки хранилища.
var (
	ErrNotFound  = errors.New("не найдено")
	ErrNameTaken = errors.New("имя уже занято")
	ErrConflict  = errors.New("конфликт состояния")
)

// Player — игрок вместе с секретным токеном.
type Player struct {
	proto.Player
	Token string
}

// GameRecord — партия вместе с seed (seed клиентам не показывается).
type GameRecord struct {
	proto.Game
	Seed  uint64
	Rated bool
}

// RateFunc считает новые рейтинги по старым и исходу (0 победили синие, 1 красные, 2 ничья).
type RateFunc func(ra, rb, winner int) (na, nb int)

// Store — хранилище данных сервера.
type Store interface {
	CreatePlayer(ctx context.Context, name string) (Player, error)
	PlayerByToken(ctx context.Context, token string) (Player, error)
	PlayerByName(ctx context.Context, name string) (Player, error)
	Leaderboard(ctx context.Context, limit int) ([]proto.Player, error)

	CreateGame(ctx context.Context, g GameRecord) error
	UpdateGame(ctx context.Context, g proto.Game) error
	GetGame(ctx context.Context, id string) (GameRecord, error)
	ListGames(ctx context.Context, statuses ...string) ([]proto.Game, error)

	AddMove(ctx context.Context, gameID string, m proto.Move) error
	Moves(ctx context.Context, gameID string) ([]proto.Move, error)

	// ApplyResult один раз пересчитывает рейтинг и счётчики по завершённой партии.
	// Повторный вызов для той же партии ничего не меняет и возвращает applied=false.
	ApplyResult(ctx context.Context, gameID string, rate RateFunc) (applied bool, err error)

	// AbortStale помечает отменёнными партии, оставшиеся ожидающими или идущими
	// (после перезапуска сервера партии в памяти теряются).
	AbortStale(ctx context.Context) (int, error)

	Ping(ctx context.Context) error
	Close()
}

func newToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
