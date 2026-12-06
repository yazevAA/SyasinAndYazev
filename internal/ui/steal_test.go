package ui

import (
	"testing"

	e "rubezh/internal/engine"
)

func TestStealButtonsDistinct(t *testing.T) {
	g, s := testGame(t, 1)
	s.NextID++
	s.Pieces = append(s.Pieces, e.Piece{ID: s.NextID, Kind: e.Clone, Color: e.SideB, Ctrl: e.SideA, Pos: e.ShaftCell(e.SideB, 3)})
	addPc(s, e.SideA, 1, 5)
	s.Phase = e.PhSteal
	s.P.Mover = -1
	g.layoutButtons()
	seen := map[string]bool{}
	for _, b := range g.buttons {
		if seen[b.label] {
			t.Fatalf("две одинаковые кнопки: %q", b.label)
		}
		seen[b.label] = true
	}
	if len(s.LegalActions()) != 3 {
		t.Fatalf("кража из двух складов энергии и пропуск: %v", s.LegalActions())
	}
}
