package rocket

import (
	"testing"

	"septikon-online/internal/board"
)

func TestNewRocket(t *testing.T) {
	r, err := NewRocket(
		"rocket-1",
		"player-1",
		"player-1",
		"player-2",
		3,
	)
	if err != nil {
		t.Fatal(err)
	}

	if r.Status != RocketReady {
		t.Errorf("ожидался статус ready, получено: %s", r.Status)
	}

	if r.SpacePosition.Lane != 3 {
		t.Errorf("ожидалась линия 3, получено: %d", r.SpacePosition.Lane)
	}

	if r.SpacePosition.Step != board.SpaceLaunchPosition {
		t.Errorf("неверная начальная позиция: %d", r.SpacePosition.Step)
	}
}

func TestRocketAdvanceTurn(t *testing.T) {
	r, err := NewRocket(
		"rocket-1",
		"player-1",
		"player-1",
		"player-2",
		3,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := r.Launch(); err != nil {
		t.Fatal(err)
	}

	if err := r.AdvanceTurn(4); err != nil {
		t.Fatal(err)
	}

	if r.SpacePosition.Step != 4 {
		t.Errorf("ожидалась позиция 4, получено: %d", r.SpacePosition.Step)
	}

	if r.Status != RocketFlying {
		t.Errorf("ожидался статус flying, получено: %s", r.Status)
	}
}

func TestRocketArrivesAtTarget(t *testing.T) {
	r, err := NewRocket(
		"rocket-1",
		"player-1",
		"player-1",
		"player-2",
		3,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := r.Launch(); err != nil {
		t.Fatal(err)
	}

	if err := r.AdvanceTurn(6); err != nil {
		t.Fatal(err)
	}

	if err := r.AdvanceTurn(6); err != nil {
		t.Fatal(err)
	}

	if err := r.AdvanceTurn(6); err != nil {
		t.Fatal(err)
	}

	if r.SpacePosition.Step != board.SpaceTargetPosition {
		t.Errorf(
			"ожидалась конечная позиция %d, получено: %d",
			board.SpaceTargetPosition,
			r.SpacePosition.Step,
		)
	}

	if r.Status != RocketArrived {
		t.Errorf("ожидался статус arrived, получено: %s", r.Status)
	}
}

func TestRocketTargetLane(t *testing.T) {
	r, err := NewRocket(
		"rocket-1",
		"player-1",
		"player-1",
		"player-2",
		3,
	)
	if err != nil {
		t.Fatal(err)
	}

	if got := r.TargetLane(); got != 19 {
		t.Errorf("ожидалась целевая линия 19, получено: %d", got)
	}
}

func TestRocketCannotAdvanceWithInvalidDiceResult(t *testing.T) {
	r, err := NewRocket(
		"rocket-1",
		"player-1",
		"player-1",
		"player-2",
		3,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := r.Launch(); err != nil {
		t.Fatal(err)
	}

	if err := r.AdvanceTurn(0); err == nil {
		t.Fatal("ожидалась ошибка при результате кубика 0")
	}

	if r.SpacePosition.Step != board.SpaceLaunchPosition {
		t.Fatal("позиция ракеты изменилась после некорректного результата кубика")
	}
}
