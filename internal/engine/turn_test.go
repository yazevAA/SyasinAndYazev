package engine

import (
	"math/rand/v2"
	"reflect"
	"testing"
)

func TestFAQ5MustMoveExactly(t *testing.T) {
	s := blank()
	addClone(s, SideA, 1, 5)
	setDie(s, 3)
	if _, err := s.Apply(Action{Kind: ActSkip}); err == nil {
		t.Fatal("пропускать ход нельзя, если есть куда идти")
	}
	for _, a := range s.LegalActions() {
		if a.Kind != ActMove {
			t.Fatalf("в фазе хода только ходы: %v", a)
		}
	}
}

func TestFAQ6NoMovesFlightStillMoves(t *testing.T) {
	s := blank()
	s.Turn = 3
	id := addClone(s, SideA, 1, 5)
	dmg(s, SideA, 1, 4)
	dmg(s, SideA, 1, 6)
	r := addObj(s, ObjRocket, SideA, Pos{12, 4})
	addClone(s, SideB, 1, 5) // у B есть клон, партия продолжается
	s.Phase = PhSteal
	s.P = pending{Mover: -1}
	evs, err := s.Apply(Action{Kind: ActSkip})
	if err != nil {
		t.Fatal(err)
	}
	_ = id
	if s.Phase != PhBio || len(s.LegalActions()) != 1 {
		t.Fatalf("осталось только закончить ход: %v %v", s.Phase, evs)
	}
	if _, err := s.Apply(Action{Kind: ActEndBio}); err != nil {
		t.Fatal(err)
	}
	o, ok := objByID(s, r)
	if s.Active != SideB {
		t.Fatalf("ход перешёл: phase %v events %v", s.Phase, evs)
	}
	if ok && o.Pos.X == 12 {
		t.Fatal("ракета должна была продвинуться")
	}
}

func TestExplosiveLeavesDamage(t *testing.T) {
	s := blank()
	addClone(s, SideA, 3, 10) // взрывчатка у A
	id := addClone(s, SideA, 1, 5)
	setDie(s, 1)
	found := false
	for _, a := range s.LegalActions() {
		found = found || (a.Piece == id && a.Explode)
	}
	if !found {
		t.Fatal("вариант со взрывчаткой")
	}
	if _, err := s.Apply(Action{Kind: ActMove, Piece: id, To: Global(SideA, 1, 4), Explode: true}); err != nil {
		t.Fatal(err)
	}
	if !isDmg(s, SideA, 1, 5) {
		t.Fatal("повреждение на стартовой клетке")
	}
	s2 := blank()
	id2 := addClone(s2, SideA, 1, 5)
	setDie(s2, 1)
	if _, err := s2.Apply(Action{Kind: ActMove, Piece: id2, To: Global(SideA, 1, 4), Explode: true}); err == nil {
		t.Fatal("без взрывчатки нельзя")
	}
}

func stealSetup() (*State, int) {
	s := blank()
	s.Phase = PhSteal
	s.P = pending{Mover: -1}
	spy := addSpy(s, SideB, 6, 10) // шпион A в шахте B на L6: рядом склады биомассы и кислорода B
	fillN(s, SideB, Oxygen, 3)
	fillN(s, SideB, Biomass, 3)
	for i := 0; i < 8; i++ {
		addClone(s, SideA, 1, i)
	}
	return s, spy
}

func TestStealOncePerTurn(t *testing.T) {
	s, spy := stealSetup()
	la := s.LegalActions()
	if len(la) != 3 {
		t.Fatalf("кража из двух складов или пропуск: %v", la)
	}
	if _, err := s.Apply(Action{Kind: ActSteal, Piece: spy, FromWh: 1}); err != nil {
		t.Fatal(err)
	}
	if s.Count(SideB, Oxygen, true) != 2 || s.Count(SideA, Oxygen, true) != 1 {
		t.Fatal("кислород перенесён")
	}
	if s.Phase == PhSteal {
		t.Fatal("одна кража за ход")
	}
}

func TestFAQ36NoStealFromBlocked(t *testing.T) {
	s, _ := stealSetup()
	l, c := WhCell(whOxygen, 0)
	s.addPiece(Piece{Kind: Bio, Color: SideA, Ctrl: SideA, Pos: Global(SideB, l, c), InWh: true})
	for _, a := range s.LegalActions() {
		if a.Kind == ActSteal && a.FromWh == 1 {
			t.Fatal("из закрытого склада красть нельзя")
		}
	}
}

func TestFAQ15StealOxygenThaws(t *testing.T) {
	s, spy := stealSetup()
	s.Pieces = s.Pieces[:1] // только шпион (цвета B); клонов цвета A нет, кислорода у A 0
	if _, err := s.Apply(Action{Kind: ActSteal, Piece: spy, FromWh: 1}); err != nil {
		t.Fatal(err)
	}
	if s.Phase != PhThaw {
		t.Fatalf("кислорода стало больше клонов: фаза %v", s.Phase)
	}
	la := s.LegalActions()
	if _, err := s.Apply(la[0]); err != nil {
		t.Fatal(err)
	}
	if s.CloneCount(SideA) != 1 || s.Phase != PhMove {
		t.Fatalf("клон появился, дальше бросок и ход: %v", s.Phase)
	}
}

func TestFAQ16SpyOxygenThawsForOwner(t *testing.T) {
	s := blank()
	fillN(s, SideB, Biomass, 2)
	fillN(s, SideB, Oxygen, 1) // шпион считается клоном B: после реактора 2 > 1
	var spy int
	for c := 0; c < StationW; c++ {
		if ModuleAt(SideB, 1, c) == ChemReactor {
			spy = addSpy(s, SideB, 1, c+1)
			break
		}
	}
	i, _ := s.PieceIdx(spy)
	_, _, c, _ := Local(s.Pieces[i].Pos)
	setDie(s, 1)
	before := s.CloneCount(SideB)
	if _, err := s.Apply(Action{Kind: ActMove, Piece: spy, To: Global(SideB, 1, c-1)}); err != nil {
		t.Fatal(err)
	}
	if s.CloneCount(SideB) != before+1 {
		t.Fatal("противнику появился клон на первом свободном шлюзе")
	}
	if _, ok := s.PieceAt(Locks(SideB)[0]); !ok {
		t.Fatal("первый шлюз по порядку")
	}
}

func TestBioMovesOptionalOncePerTurn(t *testing.T) {
	s := blank()
	b := addBio(s, SideA, 7, 4)
	s.Phase = PhBio
	setDie(s, 2)
	la := s.LegalActions()
	if la[len(la)-1].Kind != ActEndBio || len(la) < 2 {
		t.Fatalf("%v", la)
	}
	var mv Action
	for _, a := range la {
		if a.Kind == ActBioMove {
			mv = a
		}
	}
	addBio(s, SideA, 1, 4)
	if _, err := s.Apply(mv); err != nil {
		t.Fatal(err)
	}
	for _, a := range s.LegalActions() {
		if a.Kind == ActBioMove && a.Piece == b {
			t.Fatal("биодрон ходит один раз за ход")
		}
	}
}

func TestIllegalActionError(t *testing.T) {
	s := blank()
	id := addClone(s, SideA, 1, 5)
	setDie(s, 3)
	before := s.Clone()
	if _, err := s.Apply(Action{Kind: ActMove, Piece: id, To: Global(SideA, 1, 6)}); err == nil {
		t.Fatal("недостижимая клетка")
	}
	if !reflect.DeepEqual(s, before) {
		t.Fatal("состояние изменилось")
	}
	s.Phase = PhOver
	if _, err := s.Apply(Action{Kind: ActEndBio}); err == nil {
		t.Fatal("после конца партии действий нет")
	}
}

func randomGame(seed uint64, steps int) (*State, error) {
	s := New(DefaultOptions(), seed)
	r := rand.New(rand.NewPCG(seed, 99))
	for k := 0; k < steps && s.Phase != PhOver; k++ {
		la := s.LegalActions()
		if len(la) == 0 {
			return s, errf("нет действий в фазе %v", s.Phase)
		}
		if _, err := s.Apply(la[r.IntN(len(la))]); err != nil {
			return s, err
		}
	}
	return s, nil
}

func TestRandomPlayNoPanic(t *testing.T) {
	for seed := uint64(1); seed <= 200; seed++ {
		if _, err := randomGame(seed, 300); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
	}
}

func TestSameSeedSameGame(t *testing.T) {
	a, _ := randomGame(42, 300)
	b, _ := randomGame(42, 300)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("одинаковый seed даёт разные партии")
	}
}
