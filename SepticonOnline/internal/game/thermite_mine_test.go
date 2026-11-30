package game

import (
	"testing"

	"septikon-online/internal/board"
	"septikon-online/internal/robot"
)

func prepareThermiteMineGame(t *testing.T) *Game {
	t.Helper()

	g, err := NewGame(
		"thermite-game",
		"p1",
		"Player 1",
		"p2",
		"Player 2",
	)
	if err != nil {
		t.Fatal(err)
	}

	// Клон, который активирует термитную мину.
	if err := g.AddRobot("p1", "mine-clone", 8, 1); err != nil {
		t.Fatal(err)
	}

	// Наводчик на поверхности.
	if err := g.AddRobot(
		"p1",
		"gunner",
		board.LevelCount,
		3,
	); err != nil {
		t.Fatal(err)
	}

	// Для тестов используем фиксированный результат кубика.
	if _, err := g.RollDice("p1"); err != nil {
		t.Fatal(err)
	}
	g.TurnManager.Turn.DiceResult = 1

	g.Players[0].Inventory.Biomass = ThermiteMineBiomassCost

	return g
}

func TestPrepareThermiteMineCalculatesMirroredTarget(t *testing.T) {
	g := prepareThermiteMineGame(t)

	attack, err := g.prepareThermiteMine("p1", "gunner")
	if err != nil {
		t.Fatal(err)
	}

	// Наводчик находится на C3.
	// Зеркальная позиция противника — C19.
	if attack.TargetPosition != 19 {
		t.Fatalf(
			"ожидалась позиция 19, получена %d",
			attack.TargetPosition,
		)
	}

	if attack.TargetLevel != 1 {
		t.Fatalf(
			"ожидался уровень 1, получен %d",
			attack.TargetLevel,
		)
	}

	if attack.TargetCompartmentID != "L1-C19" {
		t.Fatalf(
			"ожидался отсек L1-C19, получен %q",
			attack.TargetCompartmentID,
		)
	}

	if attack.TargetPlayerID != "p2" {
		t.Fatalf(
			"ожидался противник p2, получен %q",
			attack.TargetPlayerID,
		)
	}
}

func TestPrepareThermiteMineRejectsWithoutBiomass(t *testing.T) {
	g := prepareThermiteMineGame(t)
	g.Players[0].Inventory.Biomass = 0

	_, err := g.prepareThermiteMine("p1", "gunner")
	if err == nil {
		t.Fatal("ожидалась ошибка при недостатке биомассы")
	}
}

func TestPrepareThermiteMineRejectsWithoutGunner(t *testing.T) {
	g := prepareThermiteMineGame(t)

	_, err := g.prepareThermiteMine("p1", "missing-gunner")
	if err == nil {
		t.Fatal("ожидалась ошибка при отсутствии наводчика")
	}
}

func TestPrepareThermiteMineRejectsInvalidDiceResult(t *testing.T) {
	g := prepareThermiteMineGame(t)

	g.TurnManager.Turn.DiceResult = 7

	_, err := g.prepareThermiteMine("p1", "gunner")
	if err == nil {
		t.Fatal("ожидалась ошибка при недопустимом результате кубика")
	}
}

func TestPrepareThermiteMineRejectsAlreadyDamagedTarget(t *testing.T) {
	g := prepareThermiteMineGame(t)

	if err := g.Players[1].Station.DamageCompartment("L1-C19"); err != nil {
		t.Fatal(err)
	}

	_, err := g.prepareThermiteMine("p1", "gunner")
	if err == nil {
		t.Fatal("ожидалась ошибка: целевой отсек уже повреждён")
	}
}

func TestApplyThermiteMineDamagesTarget(t *testing.T) {
	g := prepareThermiteMineGame(t)

	attack, err := g.prepareThermiteMine("p1", "gunner")
	if err != nil {
		t.Fatal(err)
	}

	if err := g.applyThermiteMine("p1", attack); err != nil {
		t.Fatal(err)
	}

	compartment, err := g.Players[1].Station.FindCompartment("L1-C19")
	if err != nil {
		t.Fatal(err)
	}

	if !compartment.Damaged {
		t.Fatal("целевой отсек должен быть повреждён")
	}

	if g.Players[0].Inventory.Biomass != 0 {
		t.Fatalf(
			"ожидалось 0 биомассы, получено %d",
			g.Players[0].Inventory.Biomass,
		)
	}
}

func TestApplyThermiteMineDestroysEnemyClone(t *testing.T) {
	g := prepareThermiteMineGame(t)

	g.Players[1].Robots = append(
		g.Players[1].Robots,
		robot.Robot{
			ID:      "enemy-clone",
			OwnerID: "p2",
			Active:  true,
			Position: robot.Position{
				Level:    1,
				Position: 19,
			},
		},
	)

	attack, err := g.prepareThermiteMine("p1", "gunner")
	if err != nil {
		t.Fatal(err)
	}

	if err := g.applyThermiteMine("p1", attack); err != nil {
		t.Fatal(err)
	}

	var enemyClone *robot.Robot

	for i := range g.Players[1].Robots {
		if g.Players[1].Robots[i].ID == "enemy-clone" {
			enemyClone = &g.Players[1].Robots[i]
			break
		}
	}

	if enemyClone == nil {
		t.Fatal("тестовый клон не найден")
	}

	if enemyClone.Active {
		t.Fatal("клон в целевом отсеке должен быть уничтожен")
	}
}

func TestApplyThermiteMineDestroysLandedEnemyBiodrone(t *testing.T) {
	g := prepareThermiteMineGame(t)

	g.Biodrones = append(
		g.Biodrones,
		Biodrone{
			ID:      "enemy-biodrone",
			OwnerID: "p2",
			Status:  BiodroneLanded,
			Position: robot.Position{
				Level:    1,
				Position: 19,
			},
		},
	)

	attack, err := g.prepareThermiteMine("p1", "gunner")
	if err != nil {
		t.Fatal(err)
	}

	if err := g.applyThermiteMine("p1", attack); err != nil {
		t.Fatal(err)
	}

	if g.Biodrones[0].Status != BiodroneDestroyed {
		t.Fatalf(
			"ожидался статус %q, получен %q",
			BiodroneDestroyed,
			g.Biodrones[0].Status,
		)
	}
}

func TestMoveRobotActivatesThermiteMineWithGunner(t *testing.T) {
	g := prepareThermiteMineGame(t)

	path := []robot.Position{
		{Level: 8, Position: 1},
		{Level: 8, Position: 2},
	}

	err := g.MoveRobot(
		"p1",
		"mine-clone",
		path,
		"gunner",
	)
	if err != nil {
		t.Fatalf("ожидалась успешная активация мины: %v", err)
	}

	compartment, err := g.Players[1].Station.FindCompartment("L1-C19")
	if err != nil {
		t.Fatal(err)
	}

	if !compartment.Damaged {
		t.Fatal("после активации мины целевой отсек должен быть повреждён")
	}

	if g.Players[0].Inventory.Biomass != 0 {
		t.Fatalf(
			"ожидалось 0 биомассы, получено %d",
			g.Players[0].Inventory.Biomass,
		)
	}

	if !g.TurnManager.Turn.ActionUsed {
		t.Fatal("после перемещения и активации мины действие должно быть использовано")
	}

	if g.Players[0].Robots[0].Position != (robot.Position{
		Level:    8,
		Position: 2,
	}) {
		t.Fatal("клон должен находиться на отсеке с термитной миной")
	}
}

func TestMoveRobotDoesNotActivateThermiteMineWithoutGunner(t *testing.T) {
	g := prepareThermiteMineGame(t)

	path := []robot.Position{
		{Level: 8, Position: 1},
		{Level: 8, Position: 2},
	}

	// Без выбранного наводчика клон просто перемещается.
	err := g.MoveRobot(
		"p1",
		"mine-clone",
		path,
	)
	if err != nil {
		t.Fatalf("ожидалось обычное перемещение на мину: %v", err)
	}

	compartment, err := g.Players[1].Station.FindCompartment("L1-C19")
	if err != nil {
		t.Fatal(err)
	}

	if compartment.Damaged {
		t.Fatal("без наводчика отсек противника не должен повреждаться")
	}

	if g.Players[0].Inventory.Biomass != ThermiteMineBiomassCost {
		t.Fatal("без активации биомасса не должна расходоваться")
	}

	if !g.TurnManager.Turn.ActionUsed {
		t.Fatal("после перемещения действие должно быть использовано")
	}
}
