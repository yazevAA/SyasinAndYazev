package engine

import (
	"errors"
	"fmt"
)

// ActKind это вид действия игрока.
type ActKind int

const (
	ActPlace    ActKind = iota // расстановка клона
	ActSteal                   // кража шпионом до броска
	ActSkip                    // пропустить (кражу или активацию)
	ActMove                    // ход клоном или шпионом
	ActActivate                // активация отсека с параметрами
	ActThaw                    // выбор шлюза для нового клона
	ActBioMove                 // ход биодроном
	ActEndBio                  // закончить ходы биодронов и ход целиком
)

// Action это одно действие игрока.
type Action struct {
	Kind    ActKind
	Piece   int   // ID фигуры
	To      Pos   // клетка назначения, шлюз
	Explode bool  // оставить повреждение на стартовой клетке
	Gunners []int // ID наводчиков
	Targets []int // цели по наводчикам (ID фигуры или объекта), -1 нет
	Cells   []Pos // клетки ремонта
	Res     Resource
	Target  int // одиночная цель (биодрон для рубки, шпион для контршпионажа)
	FromWh  int // кража: 0 левый склад, 1 правый
}

var errPhase = errors.New("сейчас это действие недоступно")

// LegalActions возвращает допустимые действия активного игрока.
// Для активации отдаётся канонический набор вариантов; Apply принимает и другие корректные.
func (s *State) LegalActions() []Action {
	switch s.Phase {
	case PhSetup:
		return s.setupActions()
	case PhSteal:
		return s.stealActions()
	case PhMove:
		return s.moveActions()
	case PhActivate:
		return s.activationActions()
	case PhThaw:
		return s.thawActions()
	case PhBio:
		return s.bioActions()
	}
	return nil
}

// Apply применяет действие. При ошибке состояние не меняется.
func (s *State) Apply(a Action) ([]Event, error) {
	c := s.Clone()
	var evs []Event
	var err error
	switch {
	case s.Phase == PhSetup && a.Kind == ActPlace:
		evs, err = c.applyPlace(a)
	case s.Phase == PhSteal && (a.Kind == ActSteal || a.Kind == ActSkip):
		evs, err = c.applySteal(a)
	case s.Phase == PhMove && (a.Kind == ActMove || a.Kind == ActSkip):
		evs, err = c.applyMove(a)
	case s.Phase == PhActivate && (a.Kind == ActActivate || a.Kind == ActSkip):
		evs, err = c.applyActivate(a)
	case s.Phase == PhThaw && a.Kind == ActThaw:
		evs, err = c.applyThaw(a)
	case s.Phase == PhBio && (a.Kind == ActBioMove || a.Kind == ActEndBio):
		evs, err = c.applyBio(a)
	default:
		err = errPhase
	}
	if err != nil {
		return nil, err
	}
	*s = *c
	return evs, nil
}

func errf(format string, a ...any) error { return fmt.Errorf(format, a...) }
