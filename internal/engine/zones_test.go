package engine

import "testing"

func TestSatelliteZone(t *testing.T) {
	s := blank()
	addObj(s, ObjSatellite, SideA, Pos{12, 5})
	near := addObj(s, ObjRocket, SideB, Pos{15, 7})
	far := addObj(s, ObjRocket, SideB, Pos{16, 5})
	own := addObj(s, ObjRocket, SideA, Pos{13, 5})
	s.resolveZones()
	_, a := objByID(s, near)
	_, b := objByID(s, far)
	_, c := objByID(s, own)
	if a || !b || !c {
		t.Fatalf("near %v far %v own %v", a, b, c)
	}
}

func TestSatelliteKillsBioOnSurface(t *testing.T) {
	s := blank()
	addObj(s, ObjSatellite, SideA, Pos{9, 5})
	onSurf := addBio(s, SideB, 9, 6)
	inside := addBio(s, SideB, 8, 4)
	s.resolveZones()
	_, a := pieceByID(s, onSurf)
	_, b := pieceByID(s, inside)
	if a || !b {
		t.Fatal("сателлит бьёт поверхность, но не сквозь стены (FAQ 42)")
	}
}

func TestSatelliteDuelActiveWins(t *testing.T) {
	s := blank()
	s.Active = SideB
	a := addObj(s, ObjSatellite, SideA, Pos{13, 5})
	b := addObj(s, ObjSatellite, SideB, Pos{15, 5})
	s.resolveZones()
	_, okA := objByID(s, a)
	_, okB := objByID(s, b)
	if okA || !okB {
		t.Fatal("в дуэли выживает сателлит активного")
	}
}

func TestSatelliteKillsShieldNoRestore(t *testing.T) {
	s := blank()
	fillN(s, SideB, Energy, 3)
	addObj(s, ObjSatellite, SideA, Pos{13, 5})
	sh := addObj(s, ObjShield, SideB, Pos{15, 5})
	s.resolveZones()
	if _, ok := objByID(s, sh); ok || s.Count(SideB, Energy, true) != 3 {
		t.Fatal("сателлит уничтожает щит окончательно")
	}
}

func TestArmoryWhileStanding(t *testing.T) {
	s := blank()
	addClone(s, SideA, 5, 10)
	if d, _, _ := s.armed(SideA); !d {
		t.Fatal("бур есть, пока клон стоит")
	}
	s2 := blank()
	addClone(s2, SideA, 4, 10)
	if d, v, _ := s2.armed(SideA); d || !v {
		t.Fatal("вибропушка")
	}
	s3 := blank()
	addSpy(s3, SideA, 3, 10)
	if _, _, e := s3.armed(SideA); !e {
		t.Fatal("шпион на оружейной вооружает свою станцию (FAQ 27)")
	}
}

func TestDrillKillsAdjacentDiagonal(t *testing.T) {
	s := blank()
	addClone(s, SideB, 5, 10) // бур у B: биодроны B вооружены
	b := addBio(s, SideB, 7, 4)
	c := addClone(s, SideA, 8, 5)
	far := addClone(s, SideA, 7, 6)
	s.resolveZones()
	_, okb := pieceByID(s, b)
	_, okc := pieceByID(s, c)
	_, okf := pieceByID(s, far)
	if !okb || okc || !okf {
		t.Fatal("бур бьёт по диагонали на 1")
	}
}

func TestVibroRingExactlyTwo(t *testing.T) {
	s := blank()
	addClone(s, SideB, 4, 10)
	addBio(s, SideB, 7, 4)
	near := addClone(s, SideA, 7, 5)
	ring := addClone(s, SideA, 7, 6)
	s.resolveZones()
	_, okn := pieceByID(s, near)
	_, okr := pieceByID(s, ring)
	if !okn || okr {
		t.Fatal("вибропушка бьёт ровно через клетку")
	}
}

func TestDrillThroughWallsIntoWarehouse(t *testing.T) {
	s := blank()
	addClone(s, SideA, 5, 10)
	shooter := addClone(s, SideA, 7, 3)
	l, c := WhCell(whOxygen, 0) // L6 c11
	_ = shooter
	b := addBio(s, SideB, l, c)
	addClone(s, SideA, 7, 12)
	s.resolveZones()
	if _, ok := pieceByID(s, b); ok {
		t.Fatal("бур бьёт сквозь стены склада (FAQ 32)")
	}
}

func TestMutualActiveWins(t *testing.T) {
	s := blank()
	addClone(s, SideA, 5, 10) // бур у A
	addClone(s, SideB, 5, 10) // бур у B
	b := addBio(s, SideB, 7, 4)
	c := addClone(s, SideA, 7, 5)
	s.Active = SideB
	s.resolveZones()
	_, okb := pieceByID(s, b)
	_, okc := pieceByID(s, c)
	if !okb || okc {
		t.Fatal("побеждает активный")
	}
}

func TestFAQ38SpyVsOwnBioSpyDies(t *testing.T) {
	s := blank()
	addClone(s, SideA, 5, 10) // бур станции A: вооружены фигуры цвета A, в том числе шпион B
	addClone(s, SideB, 5, 10) // бур у B: вооружены биодроны B
	spy := addSpy(s, SideA, 7, 5)
	b := addBio(s, SideB, 7, 4)
	s.Active = SideB
	s.resolveZones()
	_, oks := pieceByID(s, spy)
	_, okb := pieceByID(s, b)
	if oks || !okb {
		t.Fatal("оба вооружены: гибнет шпион")
	}
	s.Active = SideA
	s2 := blank()
	addClone(s2, SideA, 5, 10)
	addClone(s2, SideB, 5, 10)
	spy = addSpy(s2, SideA, 7, 5)
	addBio(s2, SideB, 7, 4)
	s2.Active = SideA
	s2.resolveZones()
	if _, ok := pieceByID(s2, spy); ok {
		t.Fatal("и при чужом ходе шпион гибнет")
	}
}

func TestUnarmedNoKills(t *testing.T) {
	s := blank()
	b := addBio(s, SideB, 7, 4)
	c := addClone(s, SideA, 7, 5)
	s.resolveZones()
	_, okb := pieceByID(s, b)
	_, okc := pieceByID(s, c)
	if !okb || !okc {
		t.Fatal("без оружия никто не гибнет")
	}
}
