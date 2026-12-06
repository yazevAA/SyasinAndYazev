package engine

import "testing"

// prepCombat ставит клона A на отсек m и наводчиков A в колонках ys.
func prepCombat(t *testing.T, s *State, m Module, ys ...int) (mover int, gunners []int) {
	t.Helper()
	mover = atModule(t, s, SideA, m)
	for _, y := range ys {
		gunners = append(gunners, addClone(s, SideA, 9, y))
	}
	s.Phase = PhActivate
	holdTurn(s)
	return
}

// holdTurn добавляет активному игроку биодрона, чтобы ход остановился в фазе биодронов
// и не перешёл к полёту и зонам огня.
func holdTurn(s *State) {
	s.addPiece(Piece{Kind: Bio, Color: s.Active, Ctrl: s.Active, Pos: Global(s.Active.Other(), 1, 20)})
}

// lineCell возвращает клетку станции B на уровне level в линии Y.
func lineCell(side Side, level, y int) Pos { return Pos{Global(side, level, 0).X, y} }

func TestFAQ20LaserPerGunner(t *testing.T) {
	s := blank()
	fillN(s, SideA, Energy, 5)
	_, g := prepCombat(t, s, Laser, 2, 5, 12)
	if _, err := s.Apply(Action{Kind: ActActivate, Gunners: g}); err != nil {
		t.Fatal(err)
	}
	if s.Count(SideA, Energy, true) != 2 {
		t.Fatal("энергия по числу выстрелов")
	}
	for _, y := range []int{2, 5, 12} {
		if !s.isDamaged(lineCell(SideB, 8, y)) {
			t.Fatalf("линия %d не повреждена", y)
		}
	}
}

func TestFAQ21PartialGunners(t *testing.T) {
	s := blank()
	fillN(s, SideA, Energy, 1)
	_, g := prepCombat(t, s, Laser, 2, 5)
	if _, err := s.Apply(Action{Kind: ActActivate, Gunners: g}); err == nil {
		t.Fatal("энергии на два выстрела нет")
	}
	if _, err := s.Apply(Action{Kind: ActActivate, Gunners: g[:1]}); err != nil {
		t.Fatal(err)
	}
}

func TestFAQ22OneShotPerGunner(t *testing.T) {
	s := blank()
	fillN(s, SideA, Energy, 5)
	_, g := prepCombat(t, s, Laser, 2)
	if _, err := s.Apply(Action{Kind: ActActivate, Gunners: []int{g[0], g[0]}}); err == nil {
		t.Fatal("один наводчик, один выстрел")
	}
}

func TestLaserHitsObjectFirst(t *testing.T) {
	s := blank()
	fillN(s, SideA, Energy, 5)
	fillN(s, SideB, Energy, 1)
	sh := addObj(s, ObjShield, SideB, Pos{15, 4})
	_, g := prepCombat(t, s, Laser, 4)
	if _, err := s.Apply(Action{Kind: ActActivate, Gunners: g}); err != nil {
		t.Fatal(err)
	}
	if _, ok := objByID(s, sh); !ok || s.Count(SideB, Energy, true) != 0 || s.isDamaged(lineCell(SideB, 8, 4)) {
		t.Fatal("щит восстановлен за энергию, станция цела")
	}
	s.Phase = PhActivate
	if _, err := s.Apply(Action{Kind: ActActivate, Gunners: g}); err != nil {
		t.Fatal(err)
	}
	if _, ok := objByID(s, sh); ok {
		t.Fatal("без энергии щит сгорает")
	}
}

func TestFAQ44ShieldBurnsWhenEnergyClosed(t *testing.T) {
	s := blank()
	fillN(s, SideA, Energy, 5)
	fill(s, SideB, whEnergy1, 9)
	fill(s, SideB, whEnergy2, 9)
	l, c := WhCell(whEnergy1, 3)
	dmg(s, SideB, l, c)
	l, c = WhCell(whEnergy2, 3)
	dmg(s, SideB, l, c)
	sh := addObj(s, ObjShield, SideB, Pos{15, 4})
	_, g := prepCombat(t, s, Laser, 4)
	s.Apply(Action{Kind: ActActivate, Gunners: g})
	if _, ok := objByID(s, sh); ok || s.Count(SideB, Energy, false) != 2 {
		t.Fatal("склад закрыт: щит сгорает, энергия не тратится")
	}
}

func TestLaserThroughDamagedToWarehouse(t *testing.T) {
	s := blank()
	fillN(s, SideA, Energy, 5)
	_, g := prepCombat(t, s, Laser, 3)
	s.Damaged[lineCell(SideB, 8, 3).X][3] = true
	s.Damaged[lineCell(SideB, 7, 3).X][3] = true
	target := lineCell(SideB, 6, 3)
	_, l, c, _ := Local(target)
	w, idx, ok := WarehouseAt(l, c)
	if !ok {
		t.Fatal("ожидался склад")
	}
	s.Wh[SideB][w].Cells[idx].Full = true
	s.Apply(Action{Kind: ActActivate, Gunners: g})
	if !s.isDamaged(target) || s.Wh[SideB][w].Cells[idx].Full {
		t.Fatal("луч проходит повреждённые отсеки и бьёт склад")
	}
}

func TestLaserIgnoresOwnObjects(t *testing.T) {
	s := blank()
	fillN(s, SideA, Energy, 5)
	addObj(s, ObjShield, SideA, Pos{11, 4})
	_, g := prepCombat(t, s, Laser, 4)
	s.Apply(Action{Kind: ActActivate, Gunners: g})
	if !s.isDamaged(lineCell(SideB, 8, 4)) {
		t.Fatal("свой щит не мешает")
	}
}

func TestLaserKillsEnemyGunner(t *testing.T) {
	s := blank()
	fillN(s, SideA, Energy, 5)
	eg := s.addPiece(Piece{Kind: Clone, Color: SideB, Ctrl: SideB, Pos: Pos{SurfaceX(SideB), 4}})
	_, g := prepCombat(t, s, Laser, 4)
	s.Apply(Action{Kind: ActActivate, Gunners: g})
	if _, ok := pieceByID(s, eg); ok || s.isDamaged(lineCell(SideB, 8, 4)) {
		t.Fatal("наводчик противника сбит, станция цела")
	}
}

func TestThermiteLiteralLevel(t *testing.T) {
	s := blank()
	fillN(s, SideA, Biomass, 4)
	setDie(s, 4)
	_, g := prepCombat(t, s, Thermite, 6)
	s.Apply(Action{Kind: ActActivate, Gunners: g})
	if !s.isDamaged(lineCell(SideB, 4, 6)) || s.Count(SideA, Biomass, true) != 2 {
		t.Fatal("мина бьёт уровень 4")
	}
	s.Phase = PhActivate
	s.Apply(Action{Kind: ActActivate, Gunners: g})
	if s.Count(SideA, Biomass, true) != 2 {
		t.Fatal("по повреждённому отсеку ресурс не тратится")
	}
}

func TestShieldSatellitePlacement(t *testing.T) {
	s := blank()
	fillN(s, SideA, Energy, 5)
	setDie(s, 3)
	_, g := prepCombat(t, s, ShieldGen, 7)
	s.Apply(Action{Kind: ActActivate, Gunners: g})
	at := Pos{SurfaceX(SideA) + 3, 7}
	found := false
	for _, i := range s.ObjsAt(at) {
		found = found || (s.Objs[i].Kind == ObjShield && s.Objs[i].Owner == SideA)
	}
	if !found {
		t.Fatal("щит в трёх клетках от наводчика")
	}
}

func TestFAQ48OccupiedCell(t *testing.T) {
	s := blank()
	fillN(s, SideA, Metal, 5)
	setDie(s, 2)
	addObj(s, ObjShield, SideB, Pos{SurfaceX(SideA) + 2, 7})
	_, g := prepCombat(t, s, SatelliteBay, 7)
	if _, err := s.Apply(Action{Kind: ActActivate, Gunners: g}); err == nil {
		t.Fatal("на занятую клетку нельзя")
	}
}

func TestEspionageAnyLevel(t *testing.T) {
	s := blank()
	fillN(s, SideA, Biomass, 5)
	victim := s.addPiece(Piece{Kind: Clone, Color: SideB, Ctrl: SideB, Pos: lineCell(SideB, 2, 9)})
	_, g := prepCombat(t, s, Espionage, 9)
	if _, err := s.Apply(Action{Kind: ActActivate, Gunners: g, Targets: []int{victim}}); err != nil {
		t.Fatal(err)
	}
	p, _ := pieceByID(s, victim)
	if p.Ctrl != SideA || s.Count(SideA, Biomass, true) != 2 {
		t.Fatal("клон завербован за 3 биомассы")
	}
}

func TestFAQ25InterceptOneOfTwo(t *testing.T) {
	s := blank()
	fillN(s, SideA, Energy, 5)
	s1 := addObj(s, ObjSatellite, SideB, Pos{14, 5})
	s2 := addObj(s, ObjSatellite, SideB, Pos{17, 5})
	_, g := prepCombat(t, s, Intercept, 5)
	if _, err := s.Apply(Action{Kind: ActActivate, Gunners: g, Targets: []int{s2}}); err != nil {
		t.Fatal(err)
	}
	o1, _ := objByID(s, s1)
	o2, _ := objByID(s, s2)
	if o1.Owner != SideB || o2.Owner != SideA {
		t.Fatal("захвачен выбранный")
	}
}

func TestFAQ26InterceptIgnoresShield(t *testing.T) {
	s := blank()
	fillN(s, SideA, Energy, 5)
	addObj(s, ObjShield, SideB, Pos{13, 5})
	s1 := addObj(s, ObjSatellite, SideB, Pos{14, 5})
	_, g := prepCombat(t, s, Intercept, 5)
	if _, err := s.Apply(Action{Kind: ActActivate, Gunners: g, Targets: []int{s1}}); err != nil {
		t.Fatal(err)
	}
}

func TestCounterEspionage(t *testing.T) {
	s := blank()
	fillN(s, SideA, Biomass, 2)
	fillN(s, SideA, Oxygen, 2)
	for i := 0; i < 5; i++ {
		addClone(s, SideA, 1, i)
	}
	spy := addSpy(s, SideA, 2, 3)
	atModule(t, s, SideA, CounterSpy)
	s.Phase = PhActivate
	if _, err := s.Apply(Action{Kind: ActActivate, Target: spy}); err != nil {
		t.Fatal(err)
	}
	p, _ := pieceByID(s, spy)
	if p.Ctrl != SideA || s.Count(SideA, Biomass, true) != 1 || s.Count(SideA, Oxygen, true) != 1 {
		t.Fatal("контршпионаж")
	}
}

func TestSpyActivatesEnemyModule(t *testing.T) {
	s := blank()
	fillN(s, SideB, Energy, 5)
	fillN(s, SideA, Energy, 5)
	var spy int
	for c := 0; c < StationW; c++ {
		if ModuleAt(SideB, 8, c) == Laser {
			spy = addSpy(s, SideB, 8, c)
			break
		}
	}
	s.P.Mover = spy
	bg := s.addPiece(Piece{Kind: Clone, Color: SideB, Ctrl: SideB, Pos: Pos{SurfaceX(SideB), 6}})
	s.Phase = PhActivate
	if _, err := s.Apply(Action{Kind: ActActivate, Gunners: []int{bg}}); err != nil {
		t.Fatal(err)
	}
	if s.Count(SideB, Energy, true) != 4 || s.Count(SideA, Energy, true) != 5 || !s.isDamaged(lineCell(SideA, 8, 6)) {
		t.Fatal("шпион стреляет из отсека врага по своей станции за счёт врага")
	}
}

func TestDamageKillsOccupants(t *testing.T) {
	s := blank()
	fillN(s, SideA, Energy, 5)
	victim := s.addPiece(Piece{Kind: Clone, Color: SideB, Ctrl: SideB, Pos: lineCell(SideB, 8, 3)})
	_, g := prepCombat(t, s, Laser, 3)
	s.Apply(Action{Kind: ActActivate, Gunners: g})
	if _, ok := pieceByID(s, victim); ok {
		t.Fatal("клон в разрушенном отсеке гибнет")
	}
}

func TestLaunchRocketFlies(t *testing.T) {
	s := blank()
	fillN(s, SideA, Rocket, 2)
	setDie(s, 4)
	_, g := prepCombat(t, s, Launcher, 8)
	s.Apply(Action{Kind: ActActivate, Gunners: g})
	if len(s.Objs) != 1 || s.Objs[0].Pos != (Pos{SurfaceX(SideA) + 4, 8}) || s.Objs[0].Launched != s.Turn {
		t.Fatalf("%+v", s.Objs)
	}
}

func TestCombatOptionsCanonical(t *testing.T) {
	s := blank()
	fillN(s, SideA, Energy, 5)
	prepCombat(t, s, Laser, 2, 5)
	la := s.LegalActions()
	if len(la) != 4 || la[0].Kind != ActSkip {
		t.Fatalf("пропуск, оба, каждый по одному: %v", la)
	}
}
