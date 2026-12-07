package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"rubezh/internal/engine"
	"rubezh/internal/proto"
)

func elo(ra, rb, w int) (int, int) {
	switch w {
	case 0:
		return ra + 16, rb - 16
	case 1:
		return ra - 16, rb + 16
	}
	return ra, rb
}

// runContract проверяет любую реализацию Store.
func runContract(t *testing.T, mk func(t *testing.T) Store) {
	ctx := context.Background()
	uniq := fmt.Sprintf("%d", time.Now().UnixNano()%1_000_000_000)

	t.Run("players", func(t *testing.T) {
		s := mk(t)
		p, err := s.CreatePlayer(ctx, "Аня"+uniq)
		if err != nil || p.Token == "" || p.Rating != 1000 || p.ID == 0 {
			t.Fatalf("%+v %v", p, err)
		}
		if _, err := s.CreatePlayer(ctx, "Аня"+uniq); !errors.Is(err, ErrNameTaken) {
			t.Fatalf("повтор имени: %v", err)
		}
		byTok, err := s.PlayerByToken(ctx, p.Token)
		if err != nil || byTok.Name != p.Name {
			t.Fatalf("по токену: %+v %v", byTok, err)
		}
		if _, err := s.PlayerByToken(ctx, "nope"); !errors.Is(err, ErrNotFound) {
			t.Fatal("чужой токен")
		}
		byName, err := s.PlayerByName(ctx, p.Name)
		if err != nil || byName.ID != p.ID {
			t.Fatal("по имени")
		}
	})

	t.Run("games and moves", func(t *testing.T) {
		s := mk(t)
		a, _ := s.CreatePlayer(ctx, "A"+uniq)
		g := GameRecord{Game: proto.Game{ID: "g1" + uniq, Status: proto.StatusWaiting, PlayerA: a.Name, Options: engine.DefaultOptions(), CreatedAt: time.Now().UTC().Truncate(time.Second)}, Seed: 42}
		if err := s.CreateGame(ctx, g); err != nil {
			t.Fatal(err)
		}
		got, err := s.GetGame(ctx, g.ID)
		if err != nil || got.Seed != 42 || got.PlayerA != a.Name || got.Status != proto.StatusWaiting || got.Options.LullLimit != 40 {
			t.Fatalf("%+v %v", got, err)
		}
		list, _ := s.ListGames(ctx, proto.StatusWaiting)
		found := false
		for _, x := range list {
			found = found || x.ID == g.ID
		}
		if !found {
			t.Fatal("ожидающая партия в списке")
		}
		g.Status, g.PlayerB = proto.StatusPlaying, "B"
		if err := s.UpdateGame(ctx, g.Game); err != nil {
			t.Fatal(err)
		}
		got, _ = s.GetGame(ctx, g.ID)
		if got.Status != proto.StatusPlaying || got.PlayerB != "B" {
			t.Fatal("обновление")
		}
		for i := 1; i <= 3; i++ {
			m := proto.Move{Seq: i, Side: i % 2, Action: engine.Action{Kind: engine.ActMove, Piece: i, To: engine.Pos{X: i, Y: 2}}, At: time.Now().UTC()}
			if err := s.AddMove(ctx, g.ID, m); err != nil {
				t.Fatal(err)
			}
		}
		ms, err := s.Moves(ctx, g.ID)
		if err != nil || len(ms) != 3 || ms[2].Seq != 3 || ms[2].Action.To.X != 3 {
			t.Fatalf("%+v %v", ms, err)
		}
		if _, err := s.GetGame(ctx, "нет"); !errors.Is(err, ErrNotFound) {
			t.Fatal("нет партии")
		}
	})

	t.Run("apply result once", func(t *testing.T) {
		s := mk(t)
		a, _ := s.CreatePlayer(ctx, "WA"+uniq)
		b, _ := s.CreatePlayer(ctx, "WB"+uniq)
		w := 0
		g := GameRecord{Game: proto.Game{ID: "g2" + uniq, Status: proto.StatusFinished, PlayerA: a.Name, PlayerB: b.Name, Winner: &w, CreatedAt: time.Now().UTC()}}
		s.CreateGame(ctx, g)
		ok, err := s.ApplyResult(ctx, g.ID, elo)
		if err != nil || !ok {
			t.Fatalf("%v %v", ok, err)
		}
		ok, _ = s.ApplyResult(ctx, g.ID, elo)
		if ok {
			t.Fatal("повторный пересчёт")
		}
		pa, _ := s.PlayerByName(ctx, a.Name)
		pb, _ := s.PlayerByName(ctx, b.Name)
		if pa.Rating != 1016 || pa.Wins != 1 || pb.Rating != 984 || pb.Losses != 1 {
			t.Fatalf("%+v %+v", pa, pb)
		}
		top, _ := s.Leaderboard(ctx, 1000)
		ia, ib := -1, -1
		for i, p := range top {
			if p.Name == a.Name {
				ia = i
			}
			if p.Name == b.Name {
				ib = i
			}
		}
		if ia < 0 || ib < 0 || ia > ib {
			t.Fatal("таблица по убыванию рейтинга")
		}
	})
}

func TestMemoryContract(t *testing.T) {
	runContract(t, func(t *testing.T) Store { return NewMemory() })
}

func TestMemoryAbortStale(t *testing.T) { abortStaleContract(t, NewMemory()) }

func abortStaleContract(t *testing.T, s Store) {
	ctx := context.Background()
	id := fmt.Sprintf("st%d", time.Now().UnixNano()%1_000_000_000)
	s.CreateGame(ctx, GameRecord{Game: proto.Game{ID: id, Status: proto.StatusPlaying, PlayerA: "x", CreatedAt: time.Now().UTC()}})
	n, err := s.AbortStale(ctx)
	if err != nil || n < 1 {
		t.Fatalf("%d %v", n, err)
	}
	g, _ := s.GetGame(ctx, id)
	if g.Status != proto.StatusAborted || g.FinishedAt == nil {
		t.Fatalf("%+v", g)
	}
}
