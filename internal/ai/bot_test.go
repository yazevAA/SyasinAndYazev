package ai

import (
	"testing"

	e "rubezh/internal/engine"
)

func mk(die int) *e.State {
	s := e.New(e.Options{}, 1)
	s.Pieces = nil
	s.Objs = nil
	s.Wh = [2][8]e.Warehouse{}
	s.Phase = e.PhMove
	s.Turn = 1
	s.Active = e.SideA
	s.Die = die
	s.P.Mover = -1
	return s
}

func put(s *e.State, kind e.PieceKind, color e.Side, p e.Pos) int {
	s.NextID++
	s.Pieces = append(s.Pieces, e.Piece{ID: s.NextID, Kind: kind, Color: color, Ctrl: color, Pos: p})
	return s.NextID
}

func give(s *e.State, side e.Side, r e.Resource, n int) {
	for k := 0; k < n; k++ {
		s.Put(side, r)
	}
}

// keepBAlive даёт красным летящую ракету, чтобы партия не закончилась сразу.
func keepBAlive(s *e.State) {
	s.NextID++
	s.Objs = append(s.Objs, e.Obj{ID: s.NextID, Kind: e.ObjRocket, Owner: e.SideB, Pos: e.Pos{X: 20, Y: 0}})
}

func playTurn(t *testing.T, b *Bot, s *e.State) {
	t.Helper()
	me := s.Active
	for k := 0; k < 50 && s.Active == me && s.Phase != e.PhOver; k++ {
		a := b.Choose(s)
		if _, err := s.Apply(a); err != nil {
			t.Fatalf("бот выбрал недопустимое действие %+v: %v", a, err)
		}
	}
}

func TestBotTakesFreeLaserShot(t *testing.T) {
	s := mk(2)
	put(s, e.Clone, e.SideA, e.Global(e.SideA, 8, 3))
	put(s, e.Clone, e.SideA, e.Global(e.SideA, 9, 7))
	give(s, e.SideA, e.Energy, 3)
	keepBAlive(s)
	b := New(e.SideA, Normal, 1)
	playTurn(t, b, s)
	if s.DamageCount(e.SideB) == 0 {
		t.Fatal("бот должен выстрелить из лазера")
	}
}

func TestBotRepairsWhenDamaged(t *testing.T) {
	s := mk(2)
	put(s, e.Clone, e.SideA, e.Global(e.SideA, 7, 3))
	give(s, e.SideA, e.Metal, 2)
	give(s, e.SideA, e.Energy, 2)
	p := e.Global(e.SideA, 1, 3)
	s.Damaged[p.X][p.Y] = true
	keepBAlive(s)
	b := New(e.SideA, Normal, 1)
	playTurn(t, b, s)
	if s.DamageCount(e.SideA) != 0 {
		t.Fatal("бот должен починиться")
	}
}

func TestBotAlwaysLegal(t *testing.T) {
	n := 20
	if testing.Short() {
		n = 4
	}
	for seed := uint64(1); seed <= uint64(n); seed++ {
		s := e.New(e.DefaultOptions(), seed)
		bots := [2]*Bot{New(e.SideA, Normal, seed), New(e.SideB, Easy, seed+100)}
		for k := 0; k < 400 && s.Phase != e.PhOver; k++ {
			a := bots[s.Active].Choose(s)
			if _, err := s.Apply(a); err != nil {
				t.Fatalf("seed %d шаг %d: %+v: %v", seed, k, a, err)
			}
		}
	}
}
