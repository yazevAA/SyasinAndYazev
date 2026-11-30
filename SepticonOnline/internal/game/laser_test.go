package game

import (
	"septikon-online/internal/board"
	"septikon-online/internal/robot"
	"testing"
)

func prepareLaserGame(t *testing.T) *Game {
	t.Helper()

	g, err := NewGame("game", "p1", "Player 1", "p2", "Player 2")
	if err != nil {
		t.Fatal(err)
	}

	if err := g.Players[0].Station.SetCompartmentType(
		"L7-C1",
		board.CompartmentCombat,
	); err != nil {
		t.Fatal(err)
	}

	if err := g.Players[0].Station.SetCompartmentKind(
		"L7-C1",
		board.KindLaser,
	); err != nil {
		t.Fatal(err)
	}

	if err := g.AddRobot("p1", "laser-clone", 7, 1); err != nil {
		t.Fatal(err)
	}

	if err := g.AddRobot(
		"p1",
		"gunner",
		board.LevelCount,
		3,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := g.RollDice("p1"); err != nil {
		t.Fatal(err)
	}

	return g
}

func TestActivateLaserDamagesFirstIntactCompartmentOnMirroredLine(
	t *testing.T,
) {
	g := prepareLaserGame(t)

	// Наводчик на C3 целится в C19.
	// Повреждённый L8-C19 пропускается, L7-C19 повреждается.
	if err := g.Players[1].Station.DamageCompartment("L8-C19"); err != nil {
		t.Fatal(err)
	}

	result, err := g.ActivateLaser(
		"p1",
		"laser-clone",
		"gunner",
	)
	if err != nil {
		t.Fatal(err)
	}

	if result.TargetPosition != 19 {
		t.Fatalf(
			"ожидалась зеркальная позиция 19, получено %d",
			result.TargetPosition,
		)
	}

	if result.DamagedCompartmentID != "L7-C19" {
		t.Fatalf(
			"ожидалось повреждение L7-C19, получено %q",
			result.DamagedCompartmentID,
		)
	}

	compartment, err := g.Players[1].Station.FindCompartment("L7-C19")
	if err != nil {
		t.Fatal(err)
	}
	if !compartment.Damaged {
		t.Fatal("отсек L7-C19 должен быть повреждён")
	}

	if g.Players[0].Inventory.Energy != 9 {
		t.Fatalf(
			"ожидалось 9 единиц энергии, получено %d",
			g.Players[0].Inventory.Energy,
		)
	}

	if !g.TurnManager.Turn.ActionUsed {
		t.Fatal("после выстрела действие должно быть использовано")
	}
}

func TestActivateLaserRejectsWithoutEnergy(t *testing.T) {
	g := prepareLaserGame(t)
	g.Players[0].Inventory.Energy = 0

	if _, err := g.ActivateLaser(
		"p1",
		"laser-clone",
		"gunner",
	); err == nil {
		t.Fatal("ожидалась ошибка при недостатке энергии")
	}

	compartment, err := g.Players[1].Station.FindCompartment("L8-C19")
	if err != nil {
		t.Fatal(err)
	}

	if compartment.Damaged {
		t.Fatal("станция не должна изменяться при недостатке энергии")
	}

	if g.TurnManager.Turn.ActionUsed {
		t.Fatal("действие не должно расходоваться при недостатке энергии")
	}
}

func TestActivateLaserRequiresLaserCompartment(t *testing.T) {
	g := prepareLaserGame(t)

	if err := g.Players[0].Station.SetCompartmentKind(
		"L7-C1",
		"",
	); err != nil {
		t.Fatal(err)
	}

	if _, err := g.ActivateLaser(
		"p1",
		"laser-clone",
		"gunner",
	); err == nil {
		t.Fatal("ожидалась ошибка, если клон находится не в лазерном отсеке")
	}
}
func TestActivateLaserDestroysCloneInDamagedCompartment(t *testing.T) {
	g := prepareLaserGame(t)

	if err := g.Players[1].Station.DamageCompartment("L8-C19"); err != nil {
		t.Fatal(err)
	}

	// L8-C19 будет пропущен, поэтому попадание придётся на L7-C19.
	g.Players[1].Robots = append(
		g.Players[1].Robots,
		robot.Robot{
			ID:      "enemy-clone",
			OwnerID: "p2",
			Active:  true,
			Position: robot.Position{
				Level:    7,
				Position: 19,
			},
		},
	)

	_, err := g.ActivateLaser(
		"p1",
		"laser-clone",
		"gunner",
	)
	if err != nil {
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
		t.Fatal("клон в повреждённом отсеке должен быть уничтожен")
	}
}
