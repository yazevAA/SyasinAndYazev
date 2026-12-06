package ui

import (
	"testing"

	e "rubezh/internal/engine"
)

// testGame создаёт игру вдвоём в состоянии после расстановки, синие ходят, кубик = die.
func testGame(t *testing.T, die int) (*Game, *e.State) {
	t.Helper()
	g := NewGame(Config{Seed: 3})
	g.startMatch(false)
	s := g.st
	s.Pieces = nil
	s.Objs = nil
	s.Phase = e.PhMove
	s.Active = e.SideA
	s.Turn = 1
	s.Die = die
	s.P.Mover = -1
	return g, s
}

func addPc(s *e.State, side e.Side, level, col int) int {
	s.NextID++
	s.Pieces = append(s.Pieces, e.Piece{ID: s.NextID, Kind: e.Clone, Color: side, Ctrl: side, Pos: e.Global(side, level, col)})
	return s.NextID
}

func posOf(s *e.State, id int) e.Pos {
	i, _ := s.PieceIdx(id)
	return s.Pieces[i].Pos
}

func TestClickSelectsAndMoves(t *testing.T) {
	g, s := testGame(t, 3)
	id := addPc(s, e.SideA, 1, 5)
	addPc(s, e.SideB, 1, 5)
	g.handleClick(e.Global(e.SideA, 1, 5))
	if g.sel.piece != id || len(g.sel.dests) == 0 {
		t.Fatalf("выбор фигуры: %+v", g.sel)
	}
	g.handleClick(e.Global(e.SideA, 1, 8))
	if posOf(g.st, id) != e.Global(e.SideA, 1, 8) {
		t.Fatalf("фигура не сходила: %v (%s)", posOf(g.st, id), g.errMsg)
	}
}

func TestClickWrongCellKeepsSelection(t *testing.T) {
	g, s := testGame(t, 3)
	id := addPc(s, e.SideA, 1, 5)
	addPc(s, e.SideB, 1, 5)
	g.handleClick(e.Global(e.SideA, 1, 5))
	g.handleClick(e.Global(e.SideA, 1, 6))
	if g.sel.piece != id || posOf(g.st, id) != e.Global(e.SideA, 1, 5) {
		t.Fatal("клик мимо не должен ходить и снимать выбор")
	}
}

func TestGunnerToggleBuildsAction(t *testing.T) {
	g, s := testGame(t, 1)
	for k := 0; k < 4; k++ {
		s.Put(e.SideA, e.Energy)
	}
	addPc(s, e.SideB, 1, 5)
	// клон на лазере L8 c5, наводчики на поверхности
	mover := addPc(s, e.SideA, 8, 5)
	g1 := addPc(s, e.SideA, 9, 3)
	g2 := addPc(s, e.SideA, 9, 12)
	s.P.Mover = mover
	s.Phase = e.PhActivate
	g.syncSelection()
	g.handleClick(e.Global(e.SideA, 9, 3))
	g.handleClick(e.Global(e.SideA, 9, 12))
	a := g.buildActivation()
	if len(a.Gunners) != 2 || !(a.Gunners[0] == g1 && a.Gunners[1] == g2 || a.Gunners[0] == g2 && a.Gunners[1] == g1) {
		t.Fatalf("%+v", a)
	}
	g.handleClick(e.Global(e.SideA, 9, 3))
	if a := g.buildActivation(); len(a.Gunners) != 1 {
		t.Fatal("повторный клик снимает наводчика")
	}
}

func TestBotTurnProgresses(t *testing.T) {
	g := NewGame(Config{Seed: 5})
	g.startMatch(true)
	for k := 0; k < 4000 && g.st.Turn < 3 && g.st.Phase != e.PhOver; k++ {
		if g.st.Active == g.human {
			g.apply(g.helperBot().Choose(g.st)) // за человека ходит помощник
			continue
		}
		g.step(1.0)
	}
	if g.st.Turn < 3 && g.st.Phase != e.PhOver {
		t.Fatalf("бот не продвигает партию: ход %d фаза %v", g.st.Turn, g.st.Phase)
	}
}
