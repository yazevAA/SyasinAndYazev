package engine

import "testing"

// atModule ставит клона стороны side на клетку с отсеком m и делает его ходившей фигурой.
func atModule(t *testing.T, s *State, side Side, m Module) int {
	t.Helper()
	for _, l := range []int{1, 2, 7, 8} {
		for c := 0; c < StationW; c++ {
			if ModuleAt(side, l, c) == m {
				if _, occ := s.PieceAt(Global(side, l, c)); occ {
					continue
				}
				id := addClone(s, side, l, c)
				s.P.Mover = id
				return id
			}
		}
	}
	t.Fatalf("нет отсека %v", m)
	return 0
}

func TestLichenNoCost(t *testing.T) {
	s := blank()
	s.produce(SideA, Lichen)
	if s.Count(SideA, Biomass, true) != 1 {
		t.Fatal("лишайник даёт биомассу")
	}
}

func TestReactorUraniumToThreeEnergy(t *testing.T) {
	s := blank()
	fillN(s, SideA, Uranium, 2)
	s.produce(SideA, Reactor)
	if s.Count(SideA, Uranium, true) != 1 || s.Count(SideA, Energy, true) != 3 {
		t.Fatal("реактор")
	}
}

func TestFAQ19DoubleChemOverflow(t *testing.T) {
	s := blank()
	fillN(s, SideA, Oxygen, 9)
	fillN(s, SideA, Biomass, 9)
	for i := 0; i < 12; i++ { // клонов больше кислорода, чтобы не будить новых
		addClone(s, SideA, 1, i)
	}
	s.produce(SideA, DoubleChem)
	if s.Count(SideA, Oxygen, true) != 10 || s.Count(SideA, Biomass, true) != 7 {
		t.Fatalf("O %d B %d", s.Count(SideA, Oxygen, true), s.Count(SideA, Biomass, true))
	}
}

func TestFAQ11FullOutputNoActivation(t *testing.T) {
	s := blank()
	fillN(s, SideA, Oxygen, 10)
	evs := s.produce(SideA, AirFilter)
	if s.Count(SideA, Oxygen, true) != 10 || len(evs) != 1 || evs[0].Kind != EvNoEffect {
		t.Fatalf("%v", evs)
	}
}

func TestNoInputNoEffect(t *testing.T) {
	s := blank()
	evs := s.produce(SideA, Reactor)
	if s.Count(SideA, Energy, true) != 0 || len(evs) != 1 || evs[0].Kind != EvNoEffect || evs[0].Text == "" {
		t.Fatalf("%v", evs)
	}
}

func TestFAQ10FilterThawsUpToThree(t *testing.T) {
	s := blank()
	addClone(s, SideA, 1, 3)
	addClone(s, SideA, 1, 5)
	fillN(s, SideA, Oxygen, 2)
	s.produce(SideA, AirFilter)
	if s.P.Thaw[SideA] != 1 {
		t.Fatalf("thaw %d", s.P.Thaw[SideA])
	}
	s2 := blank()
	fillN(s2, SideA, Oxygen, 2)
	s2.produce(SideA, AirFilter)
	if s2.P.Thaw[SideA] != 3 {
		t.Fatalf("thaw %d", s2.P.Thaw[SideA])
	}
}

func TestFAQ8BlockedOxygenCounts(t *testing.T) {
	s := blank()
	fill(s, SideA, whOxygen, 0, 1, 6, 7, 8, 9)
	l, c := WhCell(whOxygen, 3)
	dmg(s, SideA, l, c)
	fillN(s, SideA, Biomass, 1)
	for i := 0; i < 4; i++ {
		addClone(s, SideA, 1, i)
	}
	s.produce(SideA, ChemReactor)
	if s.P.Thaw[SideA] != 1 {
		t.Fatal("весь кислород на складе сравнивается с клонами")
	}
}

func TestFAQ14SpiesCountAsClones(t *testing.T) {
	s := blank()
	for i := 0; i < 5; i++ {
		addClone(s, SideA, 1, i)
	}
	addSpy(s, SideA, 1, 10)
	addSpy(s, SideA, 1, 12)
	fillN(s, SideA, Oxygen, 5)
	fillN(s, SideA, Biomass, 1)
	s.produce(SideA, ChemReactor)
	if s.P.Thaw[SideA] != 0 {
		t.Fatal("шпионы считаются клонами")
	}
}

func TestThawNoFreeLock(t *testing.T) {
	s := blank()
	for _, l := range Locks(SideA) {
		s.addPiece(Piece{Kind: Clone, Color: SideA, Ctrl: SideA, Pos: l})
	}
	fillN(s, SideA, Biomass, 1)
	fillN(s, SideA, Oxygen, 5)
	s.produce(SideA, ChemReactor)
	if s.P.Thaw[SideA] != 0 {
		t.Fatal("все шлюзы заняты")
	}
}

func TestFAQ29NukeNoRocket(t *testing.T) {
	s := blank()
	fillN(s, SideA, Oxygen, 3)
	fillN(s, SideA, Energy, 3)
	fillN(s, SideA, Uranium, 3)
	for i := 0; i < 5; i++ {
		addClone(s, SideA, 1, i)
	}
	s.produce(SideA, NukeArmory)
	if s.Count(SideA, Uranium, true) != 3 {
		t.Fatal("без ракет боеголовка не делается")
	}
}

func TestNukeOnNextRocket(t *testing.T) {
	s := blank()
	fillN(s, SideA, Rocket, 5)
	fillN(s, SideA, Oxygen, 3)
	fillN(s, SideA, Energy, 3)
	fillN(s, SideA, Uranium, 3)
	for i := 0; i < 5; i++ {
		addClone(s, SideA, 1, i)
	}
	s.produce(SideA, NukeArmory)
	if !s.Wh[SideA][whRocket].Cells[5].Nuke || s.Count(SideA, Uranium, true) != 2 {
		t.Fatal("боеголовка на ракету у входа")
	}
	s.produce(SideA, NukeArmory)
	if !s.Wh[SideA][whRocket].Cells[6].Nuke {
		t.Fatal("вторая боеголовка на следующую ракету")
	}
}

func TestSensorCabin(t *testing.T) {
	s := blank()
	b := addBio(s, SideB, 7, 4)
	atModule(t, s, SideA, SensorCabin)
	evs := s.activate()
	if s.Phase != PhActivate {
		t.Fatalf("рубка требует выбора: %v %v", s.Phase, evs)
	}
	if _, err := s.Apply(Action{Kind: ActActivate, Target: b, Res: Metal}); err != nil {
		t.Fatal(err)
	}
	if _, alive := pieceByID(s, b); alive || s.Count(SideA, Metal, true) != 1 {
		t.Fatal("биодрон снят, металл получен")
	}
	s2 := blank()
	atModule(t, s2, SideA, SensorCabin)
	s2.activate()
	if s2.Phase == PhActivate {
		t.Fatal("без биодронов рубка ничего не спрашивает")
	}
}

func TestEnergyRepairOptional(t *testing.T) {
	s := blank()
	dmg(s, SideA, 7, 3)
	fillN(s, SideA, Energy, 1)
	atModule(t, s, SideA, EnergyRepair)
	s.activate()
	if s.Phase != PhActivate {
		t.Fatal("ремонт спрашивает")
	}
	if _, err := s.Apply(Action{Kind: ActSkip}); err != nil {
		t.Fatal(err)
	}
	if !isDmg(s, SideA, 7, 3) || s.Count(SideA, Energy, true) != 1 {
		t.Fatal("пропуск ничего не тратит")
	}
}

func TestFAQ30DoubleRepairOneDamage(t *testing.T) {
	s := blank()
	dmg(s, SideA, 7, 3)
	fillN(s, SideA, Metal, 2)
	fillN(s, SideA, Oxygen, 2)
	for i := 0; i < 5; i++ {
		addClone(s, SideA, 1, i)
	}
	atModule(t, s, SideA, DoubleRepair)
	s.activate()
	if _, err := s.Apply(Action{Kind: ActActivate, Cells: []Pos{Global(SideA, 7, 3)}}); err != nil {
		t.Fatal(err)
	}
	if isDmg(s, SideA, 7, 3) || s.Count(SideA, Metal, true) != 1 || s.Count(SideA, Oxygen, true) != 1 {
		t.Fatal("одно повреждение, полная цена")
	}
}

func TestRepairNoDamageNotOffered(t *testing.T) {
	s := blank()
	fillN(s, SideA, Metal, 2)
	atModule(t, s, SideA, Repair)
	s.activate()
	if s.Phase == PhActivate {
		t.Fatal("без повреждений ремонт не предлагается")
	}
}
