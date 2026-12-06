package engine

import (
	"reflect"
	"testing"
)

func TestCloneIndependent(t *testing.T) {
	s := blank()
	addClone(s, SideA, 1, 3)
	addObj(s, ObjRocket, SideA, Pos{12, 3})
	c := s.Clone()
	c.Pieces[0].Pos = Pos{1, 1}
	c.Objs[0].Pos = Pos{13, 3}
	c.Wh[SideA][0].Cells[0].Full = true
	c.P.BioMoved = append(c.P.BioMoved, 5)
	if s.Pieces[0].Pos == c.Pieces[0].Pos || s.Objs[0].Pos == c.Objs[0].Pos || s.Wh[SideA][0].Cells[0].Full || len(s.P.BioMoved) != 0 {
		t.Fatal("копия связана с оригиналом")
	}
}

func TestSameSeedSameSetup(t *testing.T) {
	a, b := New(DefaultOptions(), 42), New(DefaultOptions(), 42)
	for i := 0; i < 10; i++ {
		la, lb := a.LegalActions(), b.LegalActions()
		if _, err := a.Apply(la[i%len(la)]); err != nil {
			t.Fatal(err)
		}
		if _, err := b.Apply(lb[i%len(lb)]); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatal("одинаковый seed даёт разные партии")
	}
}

func TestSetupPlacement(t *testing.T) {
	s := New(DefaultOptions(), 7)
	first := s.Active
	if _, err := s.Apply(Action{Kind: ActPlace, To: Global(first, 9, 3)}); err == nil {
		t.Fatal("на поверхность нельзя")
	}
	if _, err := s.Apply(Action{Kind: ActPlace, To: Global(first, 4, 3)}); err == nil {
		t.Fatal("на склад нельзя")
	}
	if _, err := s.Apply(Action{Kind: ActPlace, To: Global(first.Other(), 1, 3)}); err == nil {
		t.Fatal("на чужую станцию нельзя")
	}
	if _, err := s.Apply(Action{Kind: ActPlace, To: Global(first, 1, 3)}); err != nil {
		t.Fatal(err)
	}
	if s.Active != first.Other() {
		t.Fatal("расстановка по очереди")
	}
	for i := 0; i < 9; i++ {
		la := s.LegalActions()
		if _, err := s.Apply(la[0]); err != nil {
			t.Fatal(err)
		}
	}
	if s.Phase == PhSetup || s.Turn != 1 || s.Active != first {
		t.Fatalf("после расстановки фаза %v ход %d", s.Phase, s.Turn)
	}
	n := [2]int{}
	for _, p := range s.Pieces {
		n[p.Color]++
	}
	if n != [2]int{5, 5} {
		t.Fatal(n)
	}
}

func TestApplyErrorKeepsState(t *testing.T) {
	s := New(DefaultOptions(), 3)
	before := s.Clone()
	if _, err := s.Apply(Action{Kind: ActMove, Piece: 999, To: Pos{0, 0}}); err == nil {
		t.Fatal("ожидалась ошибка")
	}
	if !reflect.DeepEqual(s, before) {
		t.Fatal("ошибка изменила состояние")
	}
}
