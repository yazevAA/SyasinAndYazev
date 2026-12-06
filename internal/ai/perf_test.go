package ai

import (
	"testing"
	"time"

	e "rubezh/internal/engine"
)

func TestBotBioPhaseFast(t *testing.T) {
	s := mk(6)
	put(s, e.Clone, e.SideA, e.Global(e.SideA, 3, 10)) // взрывчатка: у биодронов есть подрыв
	put(s, e.Clone, e.SideA, e.Global(e.SideA, 9, 7))
	give(s, e.SideA, e.Energy, 4)
	for _, lc := range [][2]int{{1, 3}, {1, 15}, {2, 6}, {7, 4}, {8, 12}} {
		put(s, e.Bio, e.SideA, e.Global(e.SideB, lc[0], lc[1]))
	}
	put(s, e.Clone, e.SideB, e.Global(e.SideB, 7, 10))
	s.Phase = e.PhBio
	b := New(e.SideA, Normal, 1)
	start := time.Now()
	for k := 0; k < 6 && s.Phase == e.PhBio && s.Active == e.SideA; k++ {
		if _, err := s.Apply(b.Choose(s)); err != nil {
			t.Fatal(err)
		}
	}
	if d := time.Since(start); d > 1500*time.Millisecond {
		t.Fatalf("фаза биодронов заняла %v", d)
	}
}
