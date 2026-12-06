package engine

import "testing"

func TestInitialFill(t *testing.T) {
	s := blank()
	s.InitialFill(SideA)
	if s.Count(SideA, Energy, true) != 10 || s.Count(SideA, Oxygen, true) != 5 || s.Count(SideA, Biodrone, true) != 5 {
		t.Fatalf("counts %d %d", s.Count(SideA, Energy, true), s.Count(SideA, Oxygen, true))
	}
	for i := 0; i < 10; i++ {
		if s.Wh[SideA][whOxygen].Cells[i].Full != (i >= 5) {
			t.Fatalf("ячейка %d", i)
		}
	}
}

func TestTakeNearestToEntrance(t *testing.T) {
	s := blank()
	fill(s, SideA, whOxygen, 5, 6, 7, 8, 9)
	if _, ok := s.Take(SideA, Oxygen); !ok {
		t.Fatal("take")
	}
	if s.Wh[SideA][whOxygen].Cells[5].Full || !s.Wh[SideA][whOxygen].Cells[6].Full {
		t.Fatal("брать надо ближайшую ко входу")
	}
}

func TestPutFarthestEmpty(t *testing.T) {
	s := blank()
	fill(s, SideA, whOxygen, 5, 6, 7, 8, 9)
	if !s.Put(SideA, Oxygen) || !s.Wh[SideA][whOxygen].Cells[4].Full {
		t.Fatal("класть в самую дальнюю пустую")
	}
}

func TestDamageSplitsWarehouse(t *testing.T) {
	s := blank()
	fill(s, SideA, whOxygen, 0, 1, 3, 4)
	l, c := WhCell(whOxygen, 2)
	dmg(s, SideA, l, c)
	lim, ok := s.WhWorking(SideA, whOxygen)
	if lim != 2 || !ok {
		t.Fatalf("lim %d ok %v", lim, ok)
	}
	if s.Count(SideA, Oxygen, true) != 2 || s.Count(SideA, Oxygen, false) != 4 {
		t.Fatal("доступно только до повреждения")
	}
	s.Take(SideA, Oxygen)
	if s.Wh[SideA][whOxygen].Cells[0].Full {
		t.Fatal("взять ячейку 0")
	}
	s.Put(SideA, Oxygen)
	if !s.Wh[SideA][whOxygen].Cells[0].Full {
		t.Fatal("положить в 0: это самая дальняя пустая в рабочей части")
	}
}

func TestDepressurized(t *testing.T) {
	s := blank()
	fill(s, SideA, whOxygen, 5, 6, 7, 8, 9)
	l, c := WhCell(whOxygen, 3)
	dmg(s, SideA, l, c)
	if _, ok := s.WhWorking(SideA, whOxygen); ok {
		t.Fatal("склад должен быть закрыт")
	}
	if _, ok := s.Take(SideA, Oxygen); ok {
		t.Fatal("take из закрытого")
	}
	if s.Put(SideA, Oxygen) || s.HasRoom(SideA, Oxygen) {
		t.Fatal("put в закрытый")
	}
}

func TestEnemyBiodroneBlocksLikeDamage(t *testing.T) {
	s := blank()
	fill(s, SideA, whOxygen, 5, 6, 7, 8, 9)
	l, c := WhCell(whOxygen, 3)
	addBio(s, SideB, l, c)
	if _, ok := s.WhWorking(SideA, whOxygen); ok {
		t.Fatal("биодрон противника закрывает склад")
	}
}

func TestFAQ18RepairedCellRefilled(t *testing.T) {
	s := blank()
	fill(s, SideA, whOxygen, 5, 6, 7, 8)
	l, c := WhCell(whOxygen, 9)
	dmg(s, SideA, l, c)
	p := Global(SideA, l, c)
	s.Damaged[p.X][p.Y] = false
	s.Put(SideA, Oxygen)
	if !s.Wh[SideA][whOxygen].Cells[9].Full {
		t.Fatal("ресурс кладётся в отремонтированную ячейку")
	}
}

func TestEnergyTwoWarehouses(t *testing.T) {
	s := blank()
	fill(s, SideA, whEnergy1, 5, 6, 7, 8, 9)
	fill(s, SideA, whEnergy2, 3, 4, 5, 6, 7, 8, 9)
	if !s.Put(SideA, Energy) || !s.Wh[SideA][whEnergy1].Cells[4].Full {
		t.Fatal("энергия идёт туда, где больше места")
	}
	l, c := WhCell(whEnergy1, 0)
	s.Wh[SideA][whEnergy1] = Warehouse{}
	fill(s, SideA, whEnergy1, 5, 6)
	dmg(s, SideA, l, c)
	if _, ok := s.Take(SideA, Energy); !ok || s.Wh[SideA][whEnergy2].Cells[3].Full {
		t.Fatal("энергия берётся из работающего склада")
	}
	if !s.CanTake(SideA, map[Resource]int{Energy: 6}) || s.CanTake(SideA, map[Resource]int{Energy: 7}) {
		t.Fatal("CanTake по двум складам")
	}
}
