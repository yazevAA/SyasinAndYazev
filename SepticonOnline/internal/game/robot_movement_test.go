package game

import (
	"septikon-online/internal/board"
	"septikon-online/internal/robot"
	"testing"
)

func createRobotMovementTestGame(t *testing.T) *Game {
	t.Helper()

	g, err := NewGame(
		"movement-game",
		"player1",
		"Player 1",
		"player2",
		"Player 2",
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := g.AddRobot("player1", "robot-1", 1, 1); err != nil {
		t.Fatal(err)
	}

	return g
}

func prepareRobotMovementTurn(t *testing.T, g *Game) int {
	t.Helper()

	result, err := g.RollDice("player1")
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func makeRobotPath(start robot.Position, steps int) []robot.Position {
	path := make([]robot.Position, steps+1)

	for i := range path {
		path[i] = start
	}

	return path
}

func TestMoveRobotRequiresStartingPosition(t *testing.T) {
	g := createRobotMovementTestGame(t)
	dice := prepareRobotMovementTurn(t, g)

	path := makeRobotPath(robot.Position{
		Level:    1,
		Position: 1,
	}, dice)

	path[0] = robot.Position{
		Level:    1,
		Position: 2,
	}

	err := g.MoveRobot("player1", "robot-1", path)

	if err == nil {
		t.Fatal("ожидалась ошибка: маршрут начинается с другой позиции")
	}

	if g.TurnManager.Turn.ActionUsed {
		t.Fatal("действие не должно считаться использованным")
	}
}

func TestMoveRobotRequiresExactPathLength(t *testing.T) {
	g := createRobotMovementTestGame(t)
	dice := prepareRobotMovementTurn(t, g)

	path := makeRobotPath(robot.Position{
		Level:    1,
		Position: 1,
	}, dice+1)

	err := g.MoveRobot("player1", "robot-1", path)

	if err == nil {
		t.Fatal("ожидалась ошибка: длина маршрута не соответствует кубику")
	}
}

func TestMoveRobotRejectsInvalidUndergroundPosition(t *testing.T) {
	g := createRobotMovementTestGame(t)
	dice := prepareRobotMovementTurn(t, g)

	path := makeRobotPath(robot.Position{
		Level:    1,
		Position: 1,
	}, dice)

	path[len(path)-1] = robot.Position{
		Level:    1,
		Position: 22,
	}

	err := g.MoveRobot("player1", "robot-1", path)

	if err == nil {
		t.Fatal("ожидалась ошибка для позиции за пределами уровня")
	}
}

func TestMoveRobotRejectsUnavailableSurface(t *testing.T) {
	g := createRobotMovementTestGame(t)
	dice := prepareRobotMovementTurn(t, g)

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	path := makeRobotPath(robot.Position{
		Level:    1,
		Position: 1,
	}, dice)

	path[len(path)-1] = robot.Position{
		Level:    9,
		Position: 1,
	}

	player.Station.Surface.Present = false

	err = g.MoveRobot("player1", "robot-1", path)

	if err == nil {
		t.Fatal("ожидалась ошибка: поверхность недоступна")
	}
}

func TestMoveRobotRejectsEnemyBiodroneOnPath(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	// Фиксируем два шага для проверки прохода через отсек.
	g.TurnManager.Turn.DiceResult = 2

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	compartment, err := player.Station.FindCompartmentAt(1, 2)
	if err != nil {
		t.Fatal(err)
	}

	compartment.EnemyBiodrone = true

	path := []robot.Position{
		{Level: 1, Position: 1},
		{Level: 1, Position: 2},
		{Level: 1, Position: 3},
	}

	err = g.MoveRobot("player1", "robot-1", path)

	if err == nil {
		t.Fatal("ожидалась ошибка: маршрут проходит через вражеский биодрон")
	}

	if g.TurnManager.Turn.ActionUsed {
		t.Fatal("действие не должно считаться использованным")
	}
}

func TestMoveRobotRejectsDamagedCompartmentOnPath(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	g.TurnManager.Turn.DiceResult = 2

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	compartment, err := player.Station.FindCompartmentAt(1, 2)
	if err != nil {
		t.Fatal(err)
	}

	compartment.Damaged = true

	path := []robot.Position{
		{Level: 1, Position: 1},
		{Level: 1, Position: 2},
		{Level: 1, Position: 3},
	}

	err = g.MoveRobot("player1", "robot-1", path)

	if err == nil {
		t.Fatal("ожидалась ошибка: робот не должен входить в повреждённый отсек")
	}

	if g.TurnManager.Turn.ActionUsed {
		t.Fatal("действие не должно считаться использованным")
	}

	expected := robot.Position{
		Level:    1,
		Position: 1,
	}

	if player.Robots[0].Position != expected {
		t.Fatalf(
			"позиция робота не должна измениться: ожидалась %+v, получена %+v",
			expected,
			player.Robots[0].Position,
		)
	}
}

func TestMoveRobotRejectsEnteringStorage(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	g.TurnManager.Turn.DiceResult = 1

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	if err := player.Station.SetCompartmentType("L1-C2", board.CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	path := []robot.Position{
		{Level: 1, Position: 1},
		{Level: 1, Position: 2},
	}

	err = g.MoveRobot("player1", "robot-1", path)

	if err == nil {
		t.Fatal("ожидалась ошибка: робот не должен входить в склад")
	}

	if g.TurnManager.Turn.ActionUsed {
		t.Fatal("действие не должно считаться использованным")
	}

	expected := robot.Position{Level: 1, Position: 1}
	if player.Robots[0].Position != expected {
		t.Fatalf("позиция робота изменилась: ожидалась %+v, получена %+v",
			expected, player.Robots[0].Position)
	}
}

func TestMoveRobotRejectsPassingThroughStorage(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	g.TurnManager.Turn.DiceResult = 2

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	if err := player.Station.SetCompartmentType("L1-C2", board.CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	path := []robot.Position{
		{Level: 1, Position: 1},
		{Level: 1, Position: 2},
		{Level: 1, Position: 3},
	}

	err = g.MoveRobot("player1", "robot-1", path)

	if err == nil {
		t.Fatal("ожидалась ошибка: робот не должен проходить через склад")
	}

	if g.TurnManager.Turn.ActionUsed {
		t.Fatal("действие не должно считаться использованным")
	}

	expected := robot.Position{Level: 1, Position: 1}
	if player.Robots[0].Position != expected {
		t.Fatalf("позиция робота изменилась: ожидалась %+v, получена %+v",
			expected, player.Robots[0].Position)
	}
}

func TestMoveRobotRejectsNonexistentUndergroundPassage(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)
	g.TurnManager.Turn.DiceResult = 1

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	// Между уровнями 1 и 2 переход предусмотрен
	// только на позициях 1 и 21.
	// Переход L1-C1 -> L2-C2 отсутствует.
	path := []robot.Position{
		{Level: 1, Position: 1},
		{Level: 2, Position: 2},
	}

	err = g.MoveRobot("player1", "robot-1", path)
	if err == nil {
		t.Fatal("ожидалась ошибка: переход между отсеками отсутствует")
	}

	if g.TurnManager.Turn.ActionUsed {
		t.Fatal("действие не должно считаться использованным")
	}

	expected := robot.Position{Level: 1, Position: 1}
	if player.Robots[0].Position != expected {
		t.Fatalf(
			"позиция робота изменилась: ожидалась %+v, получена %+v",
			expected,
			player.Robots[0].Position,
		)
	}
}

func TestMoveRobotCanLeaveEnemyBiodroneCompartment(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	g.TurnManager.Turn.DiceResult = 1

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	compartment, err := player.Station.FindCompartmentAt(1, 2)
	if err != nil {
		t.Fatal(err)
	}

	compartment.EnemyBiodrone = true

	// Размещаем робота в отсеке, занятом вражеским биодроном.
	player.Robots[0].Position = robot.Position{
		Level:    1,
		Position: 2,
	}

	path := []robot.Position{
		{Level: 1, Position: 2},
		{Level: 1, Position: 3},
	}

	err = g.MoveRobot("player1", "robot-1", path)
	if err != nil {
		t.Fatalf("робот должен иметь возможность покинуть отсек: %v", err)
	}

	expected := robot.Position{
		Level:    1,
		Position: 3,
	}

	if player.Robots[0].Position != expected {
		t.Fatalf(
			"неверная конечная позиция: ожидалась %+v, получена %+v",
			expected,
			player.Robots[0].Position,
		)
	}
}

func TestMoveRobotRejectsOccupiedSurfaceDestination(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	g.TurnManager.Turn.DiceResult = 1

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	// Перемещаем первого робота к переходу на поверхность.
	player.Robots[0].Position = robot.Position{
		Level:    8,
		Position: 1,
	}

	// Второй робот уже занимает конечную позицию на поверхности.
	if err := g.AddRobot("player1", "robot-2", 9, 1); err != nil {
		t.Fatal(err)
	}

	path := []robot.Position{
		{Level: 8, Position: 1},
		{Level: 9, Position: 1},
	}

	err = g.MoveRobot("player1", "robot-1", path)

	if err == nil {
		t.Fatal("ожидалась ошибка: конечная позиция на поверхности занята")
	}

	if g.TurnManager.Turn.ActionUsed {
		t.Fatal("действие не должно считаться использованным")
	}
}

func TestMoveRobotSuccessfulMove(t *testing.T) {
	g := createRobotMovementTestGame(t)
	dice := prepareRobotMovementTurn(t, g)

	// Начинаем на уровне 1, позиция 1.
	path := []robot.Position{
		{
			Level:    1,
			Position: 1,
		},
	}

	// Первый шаг: переход между уровнями через крайний проход.
	path = append(path, robot.Position{
		Level:    2,
		Position: 1,
	})

	// Остальные шаги: движение по соседним позициям второго уровня.
	for position := 2; position <= dice; position++ {
		path = append(path, robot.Position{
			Level:    2,
			Position: position,
		})
	}

	destination := path[len(path)-1]

	err := g.MoveRobot("player1", "robot-1", path)
	if err != nil {
		t.Fatalf("перемещение должно пройти: %v", err)
	}

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	if player.Robots[0].Position != destination {
		t.Fatalf(
			"позиция робота не обновилась: ожидалась %+v, получена %+v",
			destination,
			player.Robots[0].Position,
		)
	}

	if !g.TurnManager.Turn.ActionUsed {
		t.Fatal("действие должно быть отмечено использованным")
	}
}
func TestMoveRobotCanEnterSurfaceThroughLeftPassage(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	// Переносим робота на левый шлюз.
	player.Robots[0].Position = robot.Position{
		Level:    8,
		Position: 1,
	}

	g.TurnManager.Turn.DiceResult = 1

	path := []robot.Position{
		{Level: 8, Position: 1},
		{Level: 9, Position: 1},
	}

	if err := g.MoveRobot("player1", "robot-1", path); err != nil {
		t.Fatalf("ожидался успешный выход на поверхность: %v", err)
	}

	expected := robot.Position{Level: 9, Position: 1}
	if player.Robots[0].Position != expected {
		t.Fatalf("ожидалась позиция %+v, получена %+v",
			expected, player.Robots[0].Position)
	}

	if !g.TurnManager.Turn.ActionUsed {
		t.Fatal("после успешного перемещения действие должно быть использовано")
	}
}

func TestMoveRobotCanEnterSurfaceThroughRightPassage(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	player.Robots[0].Position = robot.Position{
		Level:    8,
		Position: 21,
	}

	g.TurnManager.Turn.DiceResult = 1

	path := []robot.Position{
		{Level: 8, Position: 21},
		{Level: 9, Position: 21},
	}

	if err := g.MoveRobot("player1", "robot-1", path); err != nil {
		t.Fatalf("ожидался успешный выход на поверхность: %v", err)
	}

	expected := robot.Position{Level: 9, Position: 21}
	if player.Robots[0].Position != expected {
		t.Fatalf("ожидалась позиция %+v, получена %+v",
			expected, player.Robots[0].Position)
	}

	if !g.TurnManager.Turn.ActionUsed {
		t.Fatal("после успешного перемещения действие должно быть использовано")
	}
}

func TestMoveRobotRejectsNonexistentSurfacePassage(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	player.Robots[0].Position = robot.Position{
		Level:    8,
		Position: 2,
	}

	g.TurnManager.Turn.DiceResult = 1

	path := []robot.Position{
		{Level: 8, Position: 2},
		{Level: 9, Position: 2},
	}

	err = g.MoveRobot("player1", "robot-1", path)
	if err == nil {
		t.Fatal("ожидалась ошибка: переход на поверхность отсутствует")
	}

	expected := robot.Position{Level: 8, Position: 2}
	if player.Robots[0].Position != expected {
		t.Fatalf("позиция робота изменилась: ожидалась %+v, получена %+v",
			expected, player.Robots[0].Position)
	}

	if g.TurnManager.Turn.ActionUsed {
		t.Fatal("действие не должно считаться использованным")
	}
}
func TestMoveRobotCanReturnFromSurfaceThroughLeftPassage(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	player.Robots[0].Position = robot.Position{
		Level:    9,
		Position: 1,
	}

	g.TurnManager.Turn.DiceResult = 1

	path := []robot.Position{
		{Level: 9, Position: 1},
		{Level: 8, Position: 1},
	}

	if err := g.MoveRobot("player1", "robot-1", path); err != nil {
		t.Fatalf("ожидалось успешное возвращение на станцию: %v", err)
	}

	expected := robot.Position{Level: 8, Position: 1}
	if player.Robots[0].Position != expected {
		t.Fatalf("ожидалась позиция %+v, получена %+v",
			expected, player.Robots[0].Position)
	}

	if !g.TurnManager.Turn.ActionUsed {
		t.Fatal("после успешного перемещения действие должно быть использовано")
	}
}

func TestMoveRobotCanReturnFromSurfaceThroughRightPassage(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	player.Robots[0].Position = robot.Position{
		Level:    9,
		Position: 21,
	}

	g.TurnManager.Turn.DiceResult = 1

	path := []robot.Position{
		{Level: 9, Position: 21},
		{Level: 8, Position: 21},
	}

	if err := g.MoveRobot("player1", "robot-1", path); err != nil {
		t.Fatalf("ожидалось успешное возвращение на станцию: %v", err)
	}

	expected := robot.Position{Level: 8, Position: 21}
	if player.Robots[0].Position != expected {
		t.Fatalf("ожидалась позиция %+v, получена %+v",
			expected, player.Robots[0].Position)
	}

	if !g.TurnManager.Turn.ActionUsed {
		t.Fatal("после успешного перемещения действие должно быть использовано")
	}
}

func TestMoveRobotRejectsNonexistentReturnPassage(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	player.Robots[0].Position = robot.Position{
		Level:    9,
		Position: 2,
	}

	g.TurnManager.Turn.DiceResult = 1

	path := []robot.Position{
		{Level: 9, Position: 2},
		{Level: 8, Position: 2},
	}

	err = g.MoveRobot("player1", "robot-1", path)
	if err == nil {
		t.Fatal("ожидалась ошибка: переход с поверхности на станцию отсутствует")
	}

	expected := robot.Position{Level: 9, Position: 2}
	if player.Robots[0].Position != expected {
		t.Fatalf("позиция робота изменилась: ожидалась %+v, получена %+v",
			expected, player.Robots[0].Position)
	}

	if g.TurnManager.Turn.ActionUsed {
		t.Fatal("действие не должно считаться использованным")
	}
}
func TestMoveRobotCanMoveAlongSurface(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	player.Robots[0].Position = robot.Position{
		Level:    9,
		Position: 10,
	}

	g.TurnManager.Turn.DiceResult = 1

	path := []robot.Position{
		{Level: 9, Position: 10},
		{Level: 9, Position: 11},
	}

	if err := g.MoveRobot("player1", "robot-1", path); err != nil {
		t.Fatalf("ожидалось успешное перемещение по поверхности: %v", err)
	}

	expected := robot.Position{Level: 9, Position: 11}
	if player.Robots[0].Position != expected {
		t.Fatalf("ожидалась позиция %+v, получена %+v",
			expected, player.Robots[0].Position)
	}
}

func TestMoveRobotRejectsSkippingSurfacePosition(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	player.Robots[0].Position = robot.Position{
		Level:    9,
		Position: 10,
	}

	g.TurnManager.Turn.DiceResult = 1

	path := []robot.Position{
		{Level: 9, Position: 10},
		{Level: 9, Position: 12},
	}

	err = g.MoveRobot("player1", "robot-1", path)
	if err == nil {
		t.Fatal("ожидалась ошибка: нельзя пропускать позиции поверхности")
	}

	expected := robot.Position{Level: 9, Position: 10}
	if player.Robots[0].Position != expected {
		t.Fatalf("позиция робота изменилась: ожидалась %+v, получена %+v",
			expected, player.Robots[0].Position)
	}

	if g.TurnManager.Turn.ActionUsed {
		t.Fatal("действие не должно считаться использованным")
	}
}
func TestMoveRobotRejectsRepeatedPosition(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	player.Robots[0].Position = robot.Position{
		Level:    1,
		Position: 1,
	}

	g.TurnManager.Turn.DiceResult = 2

	path := []robot.Position{
		{Level: 1, Position: 1},
		{Level: 1, Position: 2},
		{Level: 1, Position: 1},
	}

	err = g.MoveRobot("player1", "robot-1", path)
	if err == nil {
		t.Fatal("ожидалась ошибка: маршрут не должен повторять позиции")
	}

	expected := robot.Position{Level: 1, Position: 1}
	if player.Robots[0].Position != expected {
		t.Fatalf(
			"позиция робота изменилась: ожидалась %+v, получена %+v",
			expected,
			player.Robots[0].Position,
		)
	}

	if g.TurnManager.Turn.ActionUsed {
		t.Fatal("действие не должно считаться использованным")
	}
}
func TestMoveRobotRejectsInactiveRobot(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	player.Robots[0].Active = false

	g.TurnManager.Turn.DiceResult = 1

	path := []robot.Position{
		{Level: 1, Position: 1},
		{Level: 1, Position: 2},
	}

	err = g.MoveRobot("player1", "robot-1", path)
	if err == nil {
		t.Fatal("ожидалась ошибка: неактивный робот не должен перемещаться")
	}

	expected := robot.Position{Level: 1, Position: 1}
	if player.Robots[0].Position != expected {
		t.Fatalf(
			"позиция робота изменилась: ожидалась %+v, получена %+v",
			expected,
			player.Robots[0].Position,
		)
	}

	if g.TurnManager.Turn.ActionUsed {
		t.Fatal("действие не должно считаться использованным")
	}
}
func TestMoveRobotRejectsUsedAction(t *testing.T) {
	g := createRobotMovementTestGame(t)
	prepareRobotMovementTurn(t, g)

	player, err := g.FindPlayer("player1")
	if err != nil {
		t.Fatal(err)
	}

	g.TurnManager.Turn.DiceResult = 1
	g.TurnManager.Turn.ActionUsed = true

	path := []robot.Position{
		{Level: 1, Position: 1},
		{Level: 1, Position: 2},
	}

	err = g.MoveRobot("player1", "robot-1", path)
	if err == nil {
		t.Fatal("ожидалась ошибка: действие уже использовано")
	}

	expected := robot.Position{Level: 1, Position: 1}
	if player.Robots[0].Position != expected {
		t.Fatalf(
			"позиция робота изменилась: ожидалась %+v, получена %+v",
			expected,
			player.Robots[0].Position,
		)
	}
}
