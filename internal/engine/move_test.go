package engine

import "testing"

func dests(s *State, id, d int) map[Pos]bool {
	m := map[Pos]bool{}
	for _, p := range s.Destinations(id, d) {
		m[p] = true
	}
	return m
}

func TestExactSteps(t *testing.T) {
	s := blank()
	id := addClone(s, SideA, 1, 5)
	got := dests(s, id, 3)
	if len(got) != 2 || !got[Global(SideA, 1, 2)] || !got[Global(SideA, 1, 8)] {
		t.Fatalf("%v", got)
	}
}

func TestExactStepsSideB(t *testing.T) {
	s := blank()
	id := addClone(s, SideB, 1, 5)
	got := dests(s, id, 3)
	if len(got) != 2 || !got[Global(SideB, 1, 2)] || !got[Global(SideB, 1, 8)] {
		t.Fatalf("%v", got)
	}
}

func TestNoReverseFAQ4(t *testing.T) {
	s := blank()
	id := addClone(s, SideA, 1, 5)
	for d := 1; d <= 6; d++ {
		if dests(s, id, d)[Global(SideA, 1, 5)] {
			t.Fatalf("d=%d вернулся на старт", d)
		}
	}
}

func TestForkTurns(t *testing.T) {
	s := blank()
	id := addClone(s, SideA, 1, 2)
	if !dests(s, id, 4)[Global(SideA, 2, 1)] {
		t.Fatal("на развилке можно свернуть на L2")
	}
}

func TestPassOwnCannotStop(t *testing.T) {
	s := blank()
	id := addClone(s, SideA, 1, 5)
	addClone(s, SideA, 1, 6)
	if !dests(s, id, 2)[Global(SideA, 1, 7)] {
		t.Fatal("сквозь своего можно")
	}
	if dests(s, id, 1)[Global(SideA, 1, 6)] {
		t.Fatal("остановиться на своём нельзя")
	}
}

func TestDamagedBlocks(t *testing.T) {
	s := blank()
	id := addClone(s, SideA, 1, 5)
	dmg(s, SideA, 1, 6)
	got := dests(s, id, 2)
	if got[Global(SideA, 1, 7)] || !got[Global(SideA, 1, 3)] {
		t.Fatalf("%v", got)
	}
}

func TestEnemyBioBlocksClone(t *testing.T) {
	s := blank()
	id := addClone(s, SideA, 1, 5)
	addBio(s, SideB, 1, 6)
	if dests(s, id, 2)[Global(SideA, 1, 7)] {
		t.Fatal("сквозь вражеского биодрона нельзя")
	}
}

func TestBioCannotPassEnemyClone(t *testing.T) {
	s := blank()
	b := addBio(s, SideB, 1, 5)
	addClone(s, SideA, 1, 6)
	addSpy(s, SideA, 1, 3)
	got := dests(s, b, 2)
	if got[Global(SideA, 1, 7)] || got[Global(SideA, 1, 2)] {
		t.Fatalf("биодрон прошёл сквозь клона или своего шпиона: %v", got)
	}
}

func TestSpyPassesOwnStationClones(t *testing.T) {
	s := blank()
	spy := addSpy(s, SideB, 1, 5)
	addClone(s, SideB, 1, 6)
	if !dests(s, spy, 2)[Global(SideB, 1, 7)] {
		t.Fatal("шпион проходит сквозь клонов станции")
	}
}

func TestLockTeleport(t *testing.T) {
	s := blank()
	id := addClone(s, SideA, 8, 0)
	addClone(s, SideA, 6, 10)
	got := dests(s, id, 1)
	if !got[Global(SideA, 8, 20)] || !got[Global(SideA, 2, 10)] || got[Global(SideA, 6, 10)] {
		t.Fatalf("%v", got)
	}
	got = dests(s, id, 2)
	if !got[Global(SideA, 8, 19)] || !got[Global(SideA, 2, 9)] {
		t.Fatalf("после перехода движение продолжается: %v", got)
	}
	other := addClone(s, SideA, 8, 1)
	if dests(s, other, 2)[Global(SideA, 2, 10)] {
		t.Fatal("не со шлюза переход недоступен")
	}
}

func TestBioNoLocksFAQ39(t *testing.T) {
	s := blank()
	b := addBio(s, SideB, 8, 0)
	if dests(s, b, 1)[Global(SideA, 8, 20)] {
		t.Fatal("биодрон не пользуется шлюзами")
	}
}

func TestBioInWarehouse(t *testing.T) {
	s := blank()
	l, c := WhCell(whOxygen, 4)
	b := addBio(s, SideB, l, c)
	got := dests(s, b, 3)
	if len(got) != 2 || !got[WhPos(SideA, whOxygen, 1)] || !got[WhPos(SideA, whOxygen, 7)] {
		t.Fatalf("%v", got)
	}
	got = dests(s, b, 6)
	if !got[Global(SideA, 5, 10)] || !got[Global(SideA, 7, 10)] {
		t.Fatalf("выход в шахту: %v", got)
	}
	i, _ := s.PieceIdx(b)
	s.Pieces[i].Pos = Global(SideA, 5, 10)
	s.Pieces[i].InWh = false
	s.Pieces[i].LeftWh = true
	for p := range dests(s, b, 2) {
		if _, _, ok := WarehouseAt(Local4(p)); ok {
			t.Fatalf("вернулся в склад: %v", p)
		}
	}
}

func Local4(p Pos) (int, int) {
	_, l, c, _ := Local(p)
	return l, c
}

func TestSurfaceReachableOnlyViaEdges(t *testing.T) {
	s := blank()
	id := addClone(s, SideA, 7, 10)
	for p := range dests(s, id, 6) {
		if IsSurface(p) {
			t.Fatal("из центра L7 за 6 до поверхности не дойти")
		}
	}
	id2 := addClone(s, SideA, 8, 1)
	if !dests(s, id2, 2)[Global(SideA, 9, 0)] {
		t.Fatal("с края L8 на поверхность")
	}
}
