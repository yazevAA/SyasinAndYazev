package engine

import "testing"

func setupDone(seed uint64) *State {
	s := New(DefaultOptions(), seed)
	for s.Phase == PhSetup {
		la := s.LegalActions()
		s.Apply(la[len(la)/2])
	}
	return s
}

func TestStartPositionBothCanDamage(t *testing.T) {
	s := setupDone(5)
	if !s.CanEverDamage(SideA) || !s.CanEverDamage(SideB) {
		t.Fatal("в начале обе стороны могут наносить урон")
	}
}

func TestNoClonesNoOrdnanceCannot(t *testing.T) {
	s := blank()
	s.InitialFill(SideA)
	if s.CanEverDamage(SideA) {
		t.Fatal("без клонов и снарядов урона нет")
	}
}

func TestFAQ57RocketInFlightCan(t *testing.T) {
	s := blank()
	addObj(s, ObjRocket, SideA, Pos{12, 3})
	if !s.CanEverDamage(SideA) {
		t.Fatal("летящая ракета ещё может ударить")
	}
}

func cutSurface(s *State, side Side) {
	dmg(s, side, 8, 0)
	dmg(s, side, 8, 20)
}

func TestFAQ52BlockedLocksButRepairable(t *testing.T) {
	s := blank()
	addClone(s, SideA, 7, 5)
	cutSurface(s, SideA)
	fillN(s, SideA, Metal, 2)
	fillN(s, SideA, Energy, 3)
	if !s.CanEverDamage(SideA) {
		t.Fatal("можно починить выход и вывести наводчиков")
	}
}

func lostPosition() *State {
	s := blank()
	addClone(s, SideA, 7, 5)
	cutSurface(s, SideA)
	l, c := WhCell(whBiomass, 0)
	dmg(s, SideA, l, c)
	dmg(s, SideA, 1, 10) // сенсорная рубка
	return s
}

func TestFAQ55Lost(t *testing.T) {
	s := lostPosition()
	addBio(s, SideB, 1, 3)
	if s.CanEverDamage(SideA) {
		t.Fatal("ресурсов нет, склад биомассы закрыт, рубка разрушена: урона не будет")
	}
}

func TestFAQ53SensorCabinSaves(t *testing.T) {
	s := lostPosition()
	p := Global(SideA, 1, 10)
	s.Damaged[p.X][p.Y] = false
	addBio(s, SideB, 1, 3)
	if !s.CanEverDamage(SideA) {
		t.Fatal("рубка превращает биодрона в ресурс, дальше ремонт")
	}
}

func TestFAQ56DugInBioWithExplosives(t *testing.T) {
	s := blank()
	for w := 0; w < 8; w++ {
		l, c := WhCell(w, 0)
		dmg(s, SideB, l, c)
	}
	cutSurface(s, SideB)
	l, c := WhCell(whOxygen, 4)
	addBio(s, SideB, l, c)
	if s.CanEverDamage(SideB) {
		t.Fatal("без клона у взрывчатки урона нет")
	}
	addClone(s, SideB, 2, 10)
	if !s.CanEverDamage(SideB) {
		t.Fatal("биодрон можно вооружить взрывчаткой")
	}
}

func TestFAQ59SpyCanBlowUp(t *testing.T) {
	s := blank()
	addSpy(s, SideA, 2, 10) // шпион B в шахте A рядом со взрывчаткой A
	if !s.CanEverDamage(SideB) {
		t.Fatal("шпион со взрывчаткой может повредить станцию противника")
	}
}

func TestWinAndDraw(t *testing.T) {
	s := blank()
	addObj(s, ObjRocket, SideB, Pos{12, 3})
	s.checkEnd()
	if s.Phase != PhOver || s.Winner != 1 {
		t.Fatalf("A не может, B может: %v %d", s.Phase, s.Winner)
	}
	s2 := blank()
	s2.checkEnd()
	if s2.Winner != 2 {
		t.Fatal("ничья")
	}
}

func TestBeginnerWin15(t *testing.T) {
	s := blank()
	s.Opt.BeginnerWin = true
	addObj(s, ObjRocket, SideA, Pos{12, 3})
	addObj(s, ObjRocket, SideB, Pos{14, 3})
	for c := 0; c < 15; c++ {
		dmg(s, SideA, 1, c)
	}
	s.checkEnd()
	if s.Winner != 1 {
		t.Fatal("15 повреждений: проигрыш")
	}
}

func TestLullLimit(t *testing.T) {
	s := blank()
	s.Opt.LullLimit = 5
	s.Lull = 5
	addObj(s, ObjRocket, SideA, Pos{12, 3})
	addObj(s, ObjRocket, SideB, Pos{14, 3})
	dmg(s, SideA, 1, 1)
	dmg(s, SideA, 1, 2)
	dmg(s, SideB, 1, 1)
	s.checkEnd()
	if s.Winner != 1 {
		t.Fatal("затишье: меньше повреждений у B")
	}
}
