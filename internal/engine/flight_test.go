package engine

import "testing"

func TestRocketHitsFirstStationCell(t *testing.T) {
	s := blank()
	s.Turn = 5
	r := addObj(s, ObjRocket, SideA, Pos{20, 4})
	setDie(s, 6)
	s.flyAll(SideA)
	if _, ok := objByID(s, r); ok || !s.isDamaged(lineCell(SideB, 8, 4)) || s.isDamaged(lineCell(SideB, 7, 4)) {
		t.Fatal("ракета бьёт в L8")
	}
	r2 := addObj(s, ObjRocket, SideA, Pos{20, 4})
	s.P.Hits = 0
	s.flyAll(SideA)
	if _, ok := objByID(s, r2); ok || s.P.Hits != 0 {
		t.Fatal("по разрушенному L8 нового жетона нет")
	}
}

func TestRocketSideBFliesLeft(t *testing.T) {
	s := blank()
	s.Turn = 5
	addObj(s, ObjRocket, SideB, Pos{10, 4})
	setDie(s, 3)
	s.flyAll(SideB)
	if !s.isDamaged(lineCell(SideA, 8, 4)) {
		t.Fatal("ракета B летит к A")
	}
}

func TestRocketStopsOnShield(t *testing.T) {
	s := blank()
	s.Turn = 5
	fillN(s, SideB, Energy, 1)
	sh := addObj(s, ObjShield, SideB, Pos{15, 4})
	r := addObj(s, ObjRocket, SideA, Pos{12, 4})
	setDie(s, 5)
	s.flyAll(SideA)
	if _, ok := objByID(s, r); ok {
		t.Fatal("ракета сгорела в щите")
	}
	if _, ok := objByID(s, sh); !ok || s.Count(SideB, Energy, true) != 0 {
		t.Fatal("щит восстановлен за энергию")
	}
}

func TestRocketStopOnEnemyObject(t *testing.T) {
	s := blank()
	s.Turn = 5
	sat := addObj(s, ObjSatellite, SideB, Pos{15, 4})
	r := addObj(s, ObjRocket, SideA, Pos{12, 4})
	setDie(s, 3)
	s.flyAll(SideA)
	_, ok1 := objByID(s, sat)
	_, ok2 := objByID(s, r)
	if ok1 || ok2 {
		t.Fatal("остановка на сателлите: гибнут оба")
	}
	s2 := blank()
	s2.Turn = 5
	sat = addObj(s2, ObjSatellite, SideB, Pos{15, 4})
	r = addObj(s2, ObjRocket, SideA, Pos{12, 4})
	setDie(s2, 5)
	s2.flyAll(SideA)
	_, ok1 = objByID(s2, sat)
	_, ok2 = objByID(s2, r)
	if !ok1 || !ok2 {
		t.Fatal("пролёт сквозь безопасен")
	}
}

func TestFAQ49OwnObjectsShareCell(t *testing.T) {
	s := blank()
	s.Turn = 5
	addObj(s, ObjSatellite, SideA, Pos{15, 4})
	r := addObj(s, ObjRocket, SideA, Pos{12, 4})
	setDie(s, 3)
	s.flyAll(SideA)
	if o, ok := objByID(s, r); !ok || o.Pos != (Pos{15, 4}) {
		t.Fatal("свои объекты не сталкиваются")
	}
}

func TestFAQ46NukeKillsGunnerBehind(t *testing.T) {
	s := blank()
	s.Turn = 5
	g := s.addPiece(Piece{Kind: Clone, Color: SideB, Ctrl: SideB, Pos: Pos{SurfaceX(SideB), 6}})
	i := addObj(s, ObjRocket, SideA, Pos{21, 6})
	k, _ := s.ObjIdx(i)
	s.Objs[k].Nuke = true
	setDie(s, 3)
	s.flyAll(SideA)
	if _, ok := pieceByID(s, g); ok {
		t.Fatal("наводчик позади погиб")
	}
	if s.DamageCount(SideB) != 4 {
		t.Fatalf("жетонов %d", s.DamageCount(SideB))
	}
	if !s.isDamaged(lineCell(SideB, 8, 5)) || !s.isDamaged(lineCell(SideB, 8, 7)) || !s.isDamaged(lineCell(SideB, 7, 6)) {
		t.Fatal("крест")
	}
}

func TestFAQ47ShotNukeNoDetonation(t *testing.T) {
	s := blank()
	fillN(s, SideA, Energy, 5)
	i := addObj(s, ObjRocket, SideB, Pos{14, 4})
	k, _ := s.ObjIdx(i)
	s.Objs[k].Nuke = true
	_, g := prepCombat(t, s, Laser, 4)
	s.Apply(Action{Kind: ActActivate, Gunners: g})
	if _, ok := objByID(s, i); ok || s.DamageCount(SideA)+s.DamageCount(SideB) != 0 {
		t.Fatal("сбитая боеголовка не взрывается")
	}
}

func TestPodLandsDeep(t *testing.T) {
	s := blank()
	s.Turn = 5
	addObj(s, ObjPod, SideA, Pos{21, 9})
	setDie(s, 5)
	s.flyAll(SideA)
	want := lineCell(SideB, 5, 9) // 22 поверхность, 23 L8, 24 L7, 25 L6, 26 L5
	i, ok := s.PieceAt(want)
	if !ok || s.Pieces[i].Kind != Bio || !s.Pieces[i].InWh || len(s.Objs) != 0 {
		t.Fatalf("биодрон в L5 (склад): %+v %+v", s.Pieces, s.Objs)
	}
}

func TestPodStopsAtL1(t *testing.T) {
	s := blank()
	s.Turn = 5
	addObj(s, ObjPod, SideA, Pos{27, 2})
	setDie(s, 6)
	s.flyAll(SideA)
	if _, ok := s.PieceAt(lineCell(SideB, 1, 2)); !ok {
		t.Fatal("не глубже L1")
	}
}

func TestFAQ34PodOnOccupied(t *testing.T) {
	s := blank()
	s.Turn = 5
	c := s.addPiece(Piece{Kind: Clone, Color: SideB, Ctrl: SideB, Pos: lineCell(SideB, 8, 9)})
	addObj(s, ObjPod, SideA, Pos{21, 9})
	setDie(s, 2)
	s.flyAll(SideA)
	if _, ok := pieceByID(s, c); ok || len(s.Pieces) != 0 {
		t.Fatal("клон и биодрон гибнут")
	}
}

func TestPodOwnBioShiftsBack(t *testing.T) {
	s := blank()
	s.Turn = 5
	s.addPiece(Piece{Kind: Bio, Color: SideA, Ctrl: SideA, Pos: lineCell(SideB, 8, 9)})
	addObj(s, ObjPod, SideA, Pos{21, 9})
	setDie(s, 2)
	s.flyAll(SideA)
	if _, ok := s.PieceAt(lineCell(SideB, 9, 9)); !ok || len(s.Pieces) != 2 {
		t.Fatal("садится на клетку раньше")
	}
}

func TestJustLaunchedDoesNotFlyAgain(t *testing.T) {
	s := blank()
	s.Turn = 5
	r := addObj(s, ObjRocket, SideA, Pos{12, 4})
	k, _ := s.ObjIdx(r)
	s.Objs[k].Launched = 5
	setDie(s, 3)
	s.flyAll(SideA)
	if o, _ := objByID(s, r); o.Pos != (Pos{12, 4}) {
		t.Fatal("запущенная в этот ход не летит")
	}
}
