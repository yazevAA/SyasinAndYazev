package game

import (
	"testing"

	"septikon-online/internal/rocket"
)

func createRocketTestGame(t *testing.T) *Game {
	t.Helper()

	g, err := NewGame(
		"test-game",
		"player-1",
		"Игрок 1",
		"player-2",
		"Игрок 2",
	)
	if err != nil {
		t.Fatalf("не удалось создать игру: %v", err)
	}

	return g
}

func addTestGunner(t *testing.T, g *Game) {
	t.Helper()

	if err := g.AddRobot("player-1", "gunner-1", 9, 1); err != nil {
		t.Fatalf("не удалось создать наводчика: %v", err)
	}
}

func TestLaunchRocket(t *testing.T) {
	g := createRocketTestGame(t)

	if _, err := g.RollDice("player-1"); err != nil {
		t.Fatalf("не удалось бросить кубик: %v", err)
	}

	addTestGunner(t, g)

	err := g.LaunchRocket(
		"player-1",
		"rocket-1",
		"gunner-1",
		"player-2",
		10,
		2,
	)
	if err != nil {
		t.Fatalf("не удалось запустить ракету: %v", err)
	}

	if len(g.Rockets) != 1 {
		t.Fatalf("ожидалась одна ракета, получено: %d", len(g.Rockets))
	}

	r := g.Rockets[0]

	if r.Status != rocket.RocketFlying {
		t.Errorf("ожидался статус flying, получено: %s", r.Status)
	}

	if r.OwnerID != "player-1" {
		t.Errorf("неверный владелец ракеты: %s", r.OwnerID)
	}

	if r.TargetStation != "player-2" {
		t.Errorf("неверная целевая станция: %s", r.TargetStation)
	}

	if r.SpacePosition.Step != 0 {
		t.Errorf("ракета не должна двигаться до завершения хода")
	}

	if r.SpacePosition.Lane != 1 {
		t.Errorf("ожидалась полоса 1, получено: %d", r.SpacePosition.Lane)
	}
}

func TestRocketAdvancesAfterEndTurn(t *testing.T) {
	g := createRocketTestGame(t)

	firstRoll, err := g.RollDice("player-1")
	if err != nil {
		t.Fatal(err)
	}

	addTestGunner(t, g)

	if err := g.LaunchRocket(
		"player-1",
		"rocket-1",
		"gunner-1",
		"player-2",
		10,
		2,
	); err != nil {
		t.Fatal(err)
	}

	if err := g.EndTurn("player-1"); err != nil {
		t.Fatal(err)
	}

	if g.Rockets[0].SpacePosition.Step != firstRoll {
		t.Errorf(
			"ожидалась позиция %d, получено: %d",
			firstRoll,
			g.Rockets[0].SpacePosition.Step,
		)
	}

	secondRoll, err := g.RollDice("player-2")
	if err != nil {
		t.Fatal(err)
	}

	if err := g.TurnManager.UseAction("player-2"); err != nil {
		t.Fatal(err)
	}

	if err := g.EndTurn("player-2"); err != nil {
		t.Fatal(err)
	}

	expectedStep := firstRoll + secondRoll
	if expectedStep > 14 {
		expectedStep = 14
	}

	if g.Rockets[0].SpacePosition.Step != expectedStep {
		t.Errorf(
			"ожидалась позиция %d, получено: %d",
			expectedStep,
			g.Rockets[0].SpacePosition.Step,
		)
	}

	if expectedStep < 14 && g.Rockets[0].Status != rocket.RocketFlying {
		t.Errorf(
			"ожидался статус flying, получено: %s",
			g.Rockets[0].Status,
		)
	}

	if expectedStep == 14 && g.Rockets[0].Status != rocket.RocketArrived {
		t.Errorf(
			"ожидался статус arrived, получено: %s",
			g.Rockets[0].Status,
		)
	}
}

func TestLaunchRocketDuplicateID(t *testing.T) {
	g := createRocketTestGame(t)

	if _, err := g.RollDice("player-1"); err != nil {
		t.Fatal(err)
	}

	addTestGunner(t, g)

	if err := g.LaunchRocket(
		"player-1",
		"rocket-1",
		"gunner-1",
		"player-2",
		10,
		2,
	); err != nil {
		t.Fatal(err)
	}

	if err := g.EndTurn("player-1"); err != nil {
		t.Fatal(err)
	}

	if _, err := g.RollDice("player-2"); err != nil {
		t.Fatal(err)
	}

	if err := g.TurnManager.UseAction("player-2"); err != nil {
		t.Fatal(err)
	}

	if err := g.EndTurn("player-2"); err != nil {
		t.Fatal(err)
	}

	if _, err := g.RollDice("player-1"); err != nil {
		t.Fatal(err)
	}

	err := g.LaunchRocket(
		"player-1",
		"rocket-1",
		"gunner-1",
		"player-2",
		10,
		2,
	)

	if err == nil {
		t.Fatal("ожидалась ошибка при повторном использовании ID ракеты")
	}
}
