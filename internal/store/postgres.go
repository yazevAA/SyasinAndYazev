package store

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"rubezh/internal/engine"
	"rubezh/internal/proto"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Postgres — хранилище на PostgreSQL.
type Postgres struct{ pool *pgxpool.Pool }

// OpenPostgres подключается к базе и применяет миграции.
func OpenPostgres(ctx context.Context, dsn string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	p := &Postgres{pool: pool}
	if err := p.migrate(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return p, nil
}

func (p *Postgres) migrate(ctx context.Context) error {
	entries, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	for _, n := range names {
		sql, err := migrations.ReadFile("migrations/" + n)
		if err != nil {
			return err
		}
		if _, err := p.pool.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("миграция %s: %w", n, err)
		}
	}
	return nil
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func (p *Postgres) CreatePlayer(ctx context.Context, name string) (Player, error) {
	pl := Player{Player: proto.Player{Name: name, Rating: 1000}, Token: newToken()}
	err := p.pool.QueryRow(ctx, `INSERT INTO players (name, token) VALUES ($1, $2) RETURNING id`, name, pl.Token).Scan(&pl.ID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Player{}, ErrNameTaken
	}
	return pl, err
}

const playerCols = `id, name, token, rating, wins, losses, draws`

func scanPlayer(row pgx.Row) (Player, error) {
	var pl Player
	err := row.Scan(&pl.ID, &pl.Name, &pl.Token, &pl.Rating, &pl.Wins, &pl.Losses, &pl.Draws)
	return pl, notFound(err)
}

func (p *Postgres) PlayerByToken(ctx context.Context, token string) (Player, error) {
	return scanPlayer(p.pool.QueryRow(ctx, `SELECT `+playerCols+` FROM players WHERE token = $1`, token))
}

func (p *Postgres) PlayerByName(ctx context.Context, name string) (Player, error) {
	return scanPlayer(p.pool.QueryRow(ctx, `SELECT `+playerCols+` FROM players WHERE name = $1`, name))
}

func (p *Postgres) Leaderboard(ctx context.Context, limit int) ([]proto.Player, error) {
	rows, err := p.pool.Query(ctx, `SELECT `+playerCols+` FROM players ORDER BY rating DESC, name LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []proto.Player
	for rows.Next() {
		pl, err := scanPlayer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, pl.Player)
	}
	return out, rows.Err()
}

func (p *Postgres) CreateGame(ctx context.Context, g GameRecord) error {
	opts, _ := json.Marshal(g.Options)
	_, err := p.pool.Exec(ctx, `INSERT INTO games (id, status, player_a, player_b, options, seed, winner, turns, created_at, finished_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		g.ID, g.Status, g.PlayerA, g.PlayerB, opts, int64(g.Seed), g.Winner, g.Turns, g.CreatedAt, g.FinishedAt)
	return err
}

func (p *Postgres) UpdateGame(ctx context.Context, g proto.Game) error {
	tag, err := p.pool.Exec(ctx, `UPDATE games SET status=$2, player_b=$3, winner=$4, turns=$5, finished_at=$6 WHERE id=$1`,
		g.ID, g.Status, g.PlayerB, g.Winner, g.Turns, g.FinishedAt)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

const gameCols = `id, status, player_a, player_b, options, seed, winner, turns, rated, created_at, finished_at`

func scanGame(row pgx.Row) (GameRecord, error) {
	var g GameRecord
	var opts []byte
	var seed int64
	err := row.Scan(&g.ID, &g.Status, &g.PlayerA, &g.PlayerB, &opts, &seed, &g.Winner, &g.Turns, &g.Rated, &g.CreatedAt, &g.FinishedAt)
	if err != nil {
		return g, notFound(err)
	}
	g.Seed = uint64(seed)
	var o engine.Options
	if err := json.Unmarshal(opts, &o); err == nil {
		g.Options = o
	}
	return g, nil
}

func (p *Postgres) GetGame(ctx context.Context, id string) (GameRecord, error) {
	return scanGame(p.pool.QueryRow(ctx, `SELECT `+gameCols+` FROM games WHERE id = $1`, id))
}

func (p *Postgres) ListGames(ctx context.Context, statuses ...string) ([]proto.Game, error) {
	q := `SELECT ` + gameCols + ` FROM games`
	args := []any{}
	if len(statuses) > 0 {
		q += ` WHERE status = ANY($1)`
		args = append(args, statuses)
	}
	q += ` ORDER BY created_at DESC LIMIT 100`
	rows, err := p.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []proto.Game
	for rows.Next() {
		g, err := scanGame(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g.Game)
	}
	return out, rows.Err()
}

func (p *Postgres) AddMove(ctx context.Context, gameID string, m proto.Move) error {
	a, _ := json.Marshal(m.Action)
	_, err := p.pool.Exec(ctx, `INSERT INTO moves (game_id, seq, side, action, created_at) VALUES ($1,$2,$3,$4,$5)`, gameID, m.Seq, m.Side, a, m.At)
	return err
}

func (p *Postgres) Moves(ctx context.Context, gameID string) ([]proto.Move, error) {
	rows, err := p.pool.Query(ctx, `SELECT seq, side, action, created_at FROM moves WHERE game_id = $1 ORDER BY seq`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []proto.Move
	for rows.Next() {
		var m proto.Move
		var a []byte
		if err := rows.Scan(&m.Seq, &m.Side, &a, &m.At); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(a, &m.Action); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ApplyResult пересчитывает рейтинг в одной транзакции с блокировкой строки партии.
func (p *Postgres) ApplyResult(ctx context.Context, gameID string, rate RateFunc) (bool, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	var rated bool
	var winner *int
	var a, b string
	err = tx.QueryRow(ctx, `SELECT rated, winner, player_a, player_b FROM games WHERE id = $1 FOR UPDATE`, gameID).Scan(&rated, &winner, &a, &b)
	if err != nil {
		return false, notFound(err)
	}
	if rated || winner == nil || b == "" {
		return false, nil
	}
	var ra, rb int
	if err := tx.QueryRow(ctx, `SELECT rating FROM players WHERE name = $1 FOR UPDATE`, a).Scan(&ra); err != nil {
		return false, notFound(err)
	}
	if err := tx.QueryRow(ctx, `SELECT rating FROM players WHERE name = $1 FOR UPDATE`, b).Scan(&rb); err != nil {
		return false, notFound(err)
	}
	na, nb := rate(ra, rb, *winner)
	wa, la, da := 0, 0, 0
	switch *winner {
	case 0:
		wa = 1
	case 1:
		la = 1
	default:
		da = 1
	}
	if _, err := tx.Exec(ctx, `UPDATE players SET rating=$2, wins=wins+$3, losses=losses+$4, draws=draws+$5 WHERE name=$1`, a, na, wa, la, da); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `UPDATE players SET rating=$2, wins=wins+$3, losses=losses+$4, draws=draws+$5 WHERE name=$1`, b, nb, la, wa, da); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `UPDATE games SET rated = true WHERE id = $1`, gameID); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

func (p *Postgres) AbortStale(ctx context.Context) (int, error) {
	tag, err := p.pool.Exec(ctx, `UPDATE games SET status = 'aborted', finished_at = now() WHERE status IN ('waiting', 'playing')`)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

func (p *Postgres) Ping(ctx context.Context) error { return p.pool.Ping(ctx) }
func (p *Postgres) Close()                         { p.pool.Close() }
