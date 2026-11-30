package game

import (
	"testing"

	"septikon-online/internal/board"
	"septikon-online/internal/robot"
	"septikon-online/internal/rocket"
)

// newRocketImpactTestGame создаёт партию и ракету,
// направленную в пятую позицию станции второго игрока.
func newRocketImpactTestGame(t *testing.T) (*Game, rocket.Rocket) {
	t.Helper()

	g, err := NewGame(
		"game1",
		"player1",
		"Игрок 1",
		"player2",
		"Игрок 2",
	)
	if err != nil {
		t.Fatal(err)
	}

	// TargetLane: 21 + 1 - 17 = 5.
	r, err := rocket.NewRocket(
		"rocket1",
		"player1",
		"player1",
		"player2",
		17,
	)
	if err != nil {
		t.Fatal(err)
	}

	return g, r
}

// Создаёт летящую ракету в начале маршрута.
func newFlyingTestRocket(
	t *testing.T,
	id string,
	ownerID string,
	source string,
	target string,
	lane int,
) rocket.Rocket {
	t.Helper()

	r, err := rocket.NewRocket(
		id,
		ownerID,
		source,
		target,
		lane,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := r.Launch(); err != nil {
		t.Fatal(err)
	}

	return r
}

// Первое попадание должно повредить верхний уровень.
func TestRocketImpactDamagesTopLevel(t *testing.T) {
	g, r := newRocketImpactTestGame(t)

	g.resolveRocketImpact(&r)

	compartment, err := g.Players[1].Station.FindCompartment("L8-C5")
	if err != nil {
		t.Fatal(err)
	}

	if !compartment.Damaged {
		t.Error("первое попадание должно повредить отсек L8-C5")
	}
}

// Следующее попадание должно пройти через повреждённый
// верхний отсек и повредить следующий уровень.
func TestRocketImpactContinuesToNextLevel(t *testing.T) {
	g, r := newRocketImpactTestGame(t)

	if err := g.Players[1].Station.DamageCompartment("L8-C5"); err != nil {
		t.Fatal(err)
	}

	g.resolveRocketImpact(&r)

	compartment, err := g.Players[1].Station.FindCompartment("L7-C5")
	if err != nil {
		t.Fatal(err)
	}

	if !compartment.Damaged {
		t.Error("ракета должна повредить отсек L7-C5")
	}
}

// После ремонта верхнего отсека ракета снова
// должна повредить именно его.
func TestRocketImpactAfterRepair(t *testing.T) {
	g, r := newRocketImpactTestGame(t)

	if err := g.Players[1].Station.DamageCompartment("L8-C5"); err != nil {
		t.Fatal(err)
	}

	if err := g.Players[1].Station.RepairCompartment("L8-C5"); err != nil {
		t.Fatal(err)
	}

	g.resolveRocketImpact(&r)

	compartment, err := g.Players[1].Station.FindCompartment("L8-C5")
	if err != nil {
		t.Fatal(err)
	}

	if !compartment.Damaged {
		t.Error("после ремонта ракета должна снова повредить L8-C5")
	}

	nextCompartment, err := g.Players[1].Station.FindCompartment("L7-C5")
	if err != nil {
		t.Fatal(err)
	}

	if nextCompartment.Damaged {
		t.Error("ракета не должна проходить на следующий уровень")
	}
}

// Клон в повреждённом отсеке должен быть уничтожен.
func TestRocketImpactDestroysCloneInCompartment(t *testing.T) {
	g, r := newRocketImpactTestGame(t)

	g.Players[1].Robots = append(
		g.Players[1].Robots,
		robot.Robot{
			ID:      "clone1",
			OwnerID: "player2",
			Active:  true,
			Position: robot.Position{
				Level:    8,
				Position: 5,
			},
		},
	)

	g.resolveRocketImpact(&r)

	clone := &g.Players[1].Robots[0]

	if clone.Active {
		t.Error("клон в повреждённом отсеке должен стать неактивным")
	}
}

// Энергощит противника должен остановить ракету.
func TestRocketHitsEnemyEnergyShield(t *testing.T) {
	g, r := newRocketImpactTestGame(t)

	// Проверяем поведение щита без доступной энергии.
	g.Players[1].Inventory.Energy = 0

	r.Status = rocket.RocketFlying
	r.SpacePosition = board.SpacePosition{
		Lane: 17,
		Step: 0,
	}

	// Остальной код функции оставь без изменений.

	g.Shields = append(
		g.Shields,
		EnergyShield{
			ID:      "shield1",
			OwnerID: "player2",
			SpacePosition: &board.SpacePosition{
				Lane: 17,
				Step: 1,
			},
			Active: true,
		},
	)

	g.Rockets = append(g.Rockets, r)

	g.advanceRockets(1)

	if len(g.Rockets) != 0 {
		t.Fatal("ракета должна быть удалена после столкновения со щитом")
	}

	if g.Shields[0].Active {
		t.Fatal("щит без энергии должен остаться неактивным")
	}
}

// Энергощит может восстановиться за одну энергию,
// но всё равно останавливает ракету.
func TestRocketHitsShieldAndShieldUsesEnergy(t *testing.T) {
	g, r := newRocketImpactTestGame(t)

	r.Status = rocket.RocketFlying
	r.SpacePosition = board.SpacePosition{
		Lane: 17,
		Step: 0,
	}

	g.Players[1].Inventory.Energy = 1

	g.Shields = append(
		g.Shields,
		EnergyShield{
			ID:      "shield1",
			OwnerID: "player2",
			SpacePosition: &board.SpacePosition{
				Lane: 17,
				Step: 1,
			},
			Active: true,
		},
	)

	g.Rockets = append(g.Rockets, r)

	g.advanceRockets(1)

	if len(g.Rockets) != 0 {
		t.Fatal("ракета должна быть остановлена щитом")
	}

	if !g.Shields[0].Active {
		t.Fatal("щит должен восстановиться за одну энергию")
	}

	if g.Players[1].Inventory.Energy != 0 {
		t.Fatalf(
			"ожидалось 0 энергии после восстановления щита, получено %d",
			g.Players[1].Inventory.Energy,
		)
	}
}

// Собственный энергощит не должен останавливать ракету.
func TestRocketDoesNotHitOwnShield(t *testing.T) {
	g, r := newRocketImpactTestGame(t)

	r.Status = rocket.RocketFlying
	r.SpacePosition = board.SpacePosition{
		Lane: 17,
		Step: 0,
	}

	g.Shields = append(
		g.Shields,
		EnergyShield{
			ID:      "own-shield",
			OwnerID: "player1",
			SpacePosition: &board.SpacePosition{
				Lane: 17,
				Step: 1,
			},
			Active: true,
		},
	)

	g.Rockets = append(g.Rockets, r)

	g.advanceRockets(1)

	if len(g.Rockets) != 1 {
		t.Fatal("ракета не должна сталкиваться с собственным щитом")
	}

	if g.Rockets[0].SpacePosition.Step != 1 {
		t.Fatal("ракета должна продолжить движение")
	}

	if !g.Shields[0].Active {
		t.Fatal("собственный щит не должен измениться")
	}
}

// Сателлит противника должен уничтожаться при столкновении.
func TestRocketDestroysEnemySatellite(t *testing.T) {
	g, r := newRocketImpactTestGame(t)

	r.Status = rocket.RocketFlying
	r.SpacePosition = board.SpacePosition{
		Lane: 17,
		Step: 0,
	}

	g.Satellites = append(
		g.Satellites,
		Satellite{
			ID:      "satellite1",
			OwnerID: "player2",
			SpacePosition: &board.SpacePosition{
				Lane: 17,
				Step: 1,
			},
			Active: true,
		},
	)

	g.Rockets = append(g.Rockets, r)

	g.advanceRockets(1)

	if g.Satellites[0].Active {
		t.Fatal("сателлит противника должен быть уничтожен")
	}

	if len(g.Rockets) != 0 {
		t.Fatal("ракета должна быть уничтожена при столкновении")
	}
}

// Собственный сателлит не должен уничтожаться своей ракетой.
func TestRocketDoesNotHitOwnSatellite(t *testing.T) {
	g, r := newRocketImpactTestGame(t)

	r.Status = rocket.RocketFlying
	r.SpacePosition = board.SpacePosition{
		Lane: 17,
		Step: 0,
	}

	g.Satellites = append(
		g.Satellites,
		Satellite{
			ID:      "own-satellite",
			OwnerID: "player1",
			SpacePosition: &board.SpacePosition{
				Lane: 17,
				Step: 1,
			},
			Active: true,
		},
	)

	g.Rockets = append(g.Rockets, r)

	g.advanceRockets(1)

	if !g.Satellites[0].Active {
		t.Fatal("собственный сателлит не должен уничтожаться")
	}

	if len(g.Rockets) != 1 {
		t.Fatal("ракета должна продолжить полёт")
	}
}

// Клон противника в космосе должен уничтожаться ракетой.
func TestRocketDestroysEnemyCloneInSpace(t *testing.T) {
	g, r := newRocketImpactTestGame(t)

	r.Status = rocket.RocketFlying
	r.SpacePosition = board.SpacePosition{
		Lane: 17,
		Step: 0,
	}

	spacePosition := board.SpacePosition{
		Lane: 17,
		Step: 1,
	}

	g.Players[1].Robots = append(
		g.Players[1].Robots,
		robot.Robot{
			ID:            "space-clone",
			OwnerID:       "player2",
			Active:        true,
			SpacePosition: &spacePosition,
		},
	)

	g.Rockets = append(g.Rockets, r)

	g.advanceRockets(1)

	if g.Players[1].Robots[0].Active {
		t.Fatal("клон противника в космосе должен быть уничтожен")
	}

	if len(g.Rockets) != 0 {
		t.Fatal("ракета должна быть уничтожена при столкновении")
	}
}

// Летящий биодрон противника должен уничтожаться ракетой.
func TestRocketDestroysFlyingEnemyBiodrone(t *testing.T) {
	g, r := newRocketImpactTestGame(t)

	r.Status = rocket.RocketFlying
	r.SpacePosition = board.SpacePosition{
		Lane: 17,
		Step: 0,
	}

	g.Biodrones = append(
		g.Biodrones,
		Biodrone{
			ID:      "biodrone1",
			OwnerID: "player2",
			Status:  BiodroneFlying,
			SpacePosition: &board.SpacePosition{
				Lane: 17,
				Step: 1,
			},
		},
	)

	g.Rockets = append(g.Rockets, r)

	g.advanceRockets(1)

	if g.Biodrones[0].Status != BiodroneDestroyed {
		t.Fatal("летящий биодрон противника должен быть уничтожен")
	}

	if len(g.Rockets) != 0 {
		t.Fatal("ракета должна быть уничтожена при столкновении")
	}
}

// Биодрон в капсуле не должен сталкиваться с ракетой.
func TestRocketDoesNotHitBiodroneInCapsule(t *testing.T) {
	g, r := newRocketImpactTestGame(t)

	r.Status = rocket.RocketFlying
	r.SpacePosition = board.SpacePosition{
		Lane: 17,
		Step: 0,
	}

	g.Biodrones = append(
		g.Biodrones,
		Biodrone{
			ID:      "biodrone1",
			OwnerID: "player2",
			Status:  BiodroneInCapsule,
			SpacePosition: &board.SpacePosition{
				Lane: 17,
				Step: 1,
			},
		},
	)

	g.Rockets = append(g.Rockets, r)

	g.advanceRockets(1)

	if g.Biodrones[0].Status != BiodroneInCapsule {
		t.Fatal("биодрон в капсуле не должен изменять состояние")
	}

	if len(g.Rockets) != 1 {
		t.Fatal("ракета должна продолжить полёт")
	}
}

// Две ракеты противников, оказавшиеся в одной клетке,
// должны уничтожить друг друга.
func TestTwoEnemyRocketsDestroyEachOther(t *testing.T) {
	g, firstRocket := newRocketImpactTestGame(t)

	secondRocket := newFlyingTestRocket(
		t,
		"rocket2",
		"player2",
		"player2",
		"player1",
		17,
	)

	firstRocket.Status = rocket.RocketFlying

	g.Rockets = append(
		g.Rockets,
		firstRocket,
		secondRocket,
	)

	g.advanceRockets(1)

	if len(g.Rockets) != 0 {
		t.Fatal("обе столкнувшиеся ракеты должны быть удалены")
	}
}

// Неактивный сателлит не должен останавливать ракету.
func TestRocketDoesNotHitInactiveSatellite(t *testing.T) {
	g, r := newRocketImpactTestGame(t)

	r.Status = rocket.RocketFlying
	r.SpacePosition = board.SpacePosition{
		Lane: 17,
		Step: 0,
	}

	g.Satellites = append(
		g.Satellites,
		Satellite{
			ID:      "inactive-satellite",
			OwnerID: "player2",
			SpacePosition: &board.SpacePosition{
				Lane: 17,
				Step: 1,
			},
			Active: false,
		},
	)

	g.Rockets = append(g.Rockets, r)

	g.advanceRockets(1)

	if len(g.Rockets) != 1 {
		t.Fatal("неактивный сателлит не должен останавливать ракету")
	}

	if g.Satellites[0].Active {
		t.Fatal("неактивный сателлит не должен менять состояние")
	}
}
