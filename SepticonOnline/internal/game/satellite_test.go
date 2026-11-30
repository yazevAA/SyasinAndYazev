package game

import (
	"testing"

	"septikon-online/internal/board"
	"septikon-online/internal/robot"
)

// prepareSatelliteTestGame подготавливает игру для проверки запуска сателлита.
func prepareSatelliteTestGame(t *testing.T) *Game {
	t.Helper()

	g := createRobotMovementTestGame(t)

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	// Перемещаем клона к отсеку боевого сателлита.
	player.Robots[0].Position = robot.Position{
		Level:    8,
		Position: 4,
	}

	// Добавляем наводчика на поверхность.
	if err := g.AddRobot("player1", "gunner-1", 9, 5); err != nil {
		t.Fatal(err)
	}

	// Гарантируем, что целевой отсек является отсеком сателлита.
	if err := player.Station.SetCompartmentKind(
		"L8-C5",
		board.KindSatellite,
	); err != nil {
		t.Fatal(err)
	}

	// Подготавливаем ход с одним шагом.
	prepareRobotMovementTurn(t, g)
	g.TurnManager.Turn.DiceResult = 1

	return g
}

func TestMoveRobotLaunchesSatellite(t *testing.T) {
	g := prepareSatelliteTestGame(t)

	path := []robot.Position{
		{Level: 8, Position: 4},
		{Level: 8, Position: 5},
	}

	err := g.MoveRobot(
		"player1",
		"robot-1",
		path,
		"gunner-1",
	)
	if err != nil {
		t.Fatalf("запуск сателлита должен пройти успешно: %v", err)
	}

	if len(g.Satellites) != 1 {
		t.Fatalf(
			"ожидался один сателлит, получено: %d",
			len(g.Satellites),
		)
	}

	satellite := g.Satellites[0]

	if satellite.OwnerID != "player1" {
		t.Fatalf("неверный владелец сателлита: %s", satellite.OwnerID)
	}

	if !satellite.Active {
		t.Fatal("запущенный сателлит должен быть активен")
	}

	expectedPosition := robot.Position{
		Level:    9,
		Position: 5,
	}

	if satellite.Position != expectedPosition {
		t.Fatalf(
			"неверная позиция наводчика: ожидалась %+v, получена %+v",
			expectedPosition,
			satellite.Position,
		)
	}

	if satellite.SpacePosition == nil {
		t.Fatal("у сателлита должна быть указана позиция в космосе")
	}

	if satellite.SpacePosition.Lane != 5 {
		t.Fatalf(
			"ожидалась полоса 5, получена %d",
			satellite.SpacePosition.Lane,
		)
	}

	if satellite.SpacePosition.Step < 1 ||
		satellite.SpacePosition.Step > 6 {
		t.Fatalf(
			"отдельный бросок должен быть от 1 до 6, получено: %d",
			satellite.SpacePosition.Step,
		)
	}

	if !g.TurnManager.Turn.ActionUsed {
		t.Fatal("после запуска сателлита действие должно быть использовано")
	}
}

func TestMoveRobotCannotLaunchSatelliteWithoutGunner(t *testing.T) {
	g := prepareSatelliteTestGame(t)

	path := []robot.Position{
		{Level: 8, Position: 4},
		{Level: 8, Position: 5},
	}

	err := g.MoveRobot(
		"player1",
		"robot-1",
		path,
	)

	if err == nil {
		t.Fatal("ожидалась ошибка: для запуска необходим наводчик")
	}

	if len(g.Satellites) != 0 {
		t.Fatal("сателлит не должен запускаться без наводчика")
	}

	if g.TurnManager.Turn.ActionUsed {
		t.Fatal("при неудачном запуске действие не должно использоваться")
	}

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	expectedPosition := robot.Position{
		Level:    8,
		Position: 4,
	}

	if player.Robots[0].Position != expectedPosition {
		t.Fatalf(
			"позиция клона не должна измениться: ожидалась %+v, получена %+v",
			expectedPosition,
			player.Robots[0].Position,
		)
	}
}

func TestNextSatelliteID(t *testing.T) {
	usedIDs := map[string]struct{}{
		"satellite-1": {},
		"satellite-3": {},
	}

	got := nextSatelliteID(usedIDs)

	if got != "satellite-2" {
		t.Fatalf(
			"ожидался ID satellite-2, получен %s",
			got,
		)
	}
}
