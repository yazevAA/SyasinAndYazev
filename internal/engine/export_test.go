package engine

import "testing"

func TestActivationInfo(t *testing.T) {
	s := blank()
	fillN(s, SideA, Biomass, 5)
	victim := s.addPiece(Piece{Kind: Clone, Color: SideB, Ctrl: SideB, Pos: lineCell(SideB, 2, 9)})
	mover, g := prepCombat(t, s, Espionage, 9)
	id, m, st, ok := s.Activation()
	if !ok || id != mover || m != Espionage || st != SideA {
		t.Fatalf("%v %v %v %v", id, m, st, ok)
	}
	ts := s.GunnerTargets(m, st, 9)
	if len(ts) != 1 || ts[0] != victim || len(g) != 1 {
		t.Fatalf("цели %v", ts)
	}
	if len(s.EnemyBios(SideA)) != 1 { // holdTurn поставил биодрона A на станцию B
		if len(s.EnemyBios(SideB)) != 1 {
			t.Fatal("EnemyBios")
		}
	}
	if len(s.FreeLocks(SideA)) != 4 {
		t.Fatal("FreeLocks")
	}
}
