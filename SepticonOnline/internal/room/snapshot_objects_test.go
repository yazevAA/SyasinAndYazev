package room

import (
	"testing"

	"septikon-online/internal/board"
	"septikon-online/internal/game"
	"septikon-online/internal/player"
	"septikon-online/internal/robot"
)

func TestCloneGameCopiesCombatObjectsAndWeapons(t *testing.T) {
	p, err := player.NewPlayer("p1", "Player 1")
	if err != nil {
		t.Fatal(err)
	}

	robotPosition := board.SpacePosition{
		Lane: 3,
		Step: 2,
	}

	r := robot.NewRobot("robot-1", "p1", 2, 3)
	r.SpacePosition = &robotPosition

	if err := r.AddWeapon(robot.WeaponDrill); err != nil {
		t.Fatal(err)
	}

	p.Robots = append(p.Robots, r)

	biodrone, err := game.NewBiodrone("bio-1", "p1")
	if err != nil {
		t.Fatal(err)
	}

	biodronePosition := board.SpacePosition{
		Lane: 5,
		Step: 4,
	}
	biodrone.SpacePosition = &biodronePosition

	if err := biodrone.AddWeapon(robot.WeaponExplosives); err != nil {
		t.Fatal(err)
	}

	satellite, err := game.NewSatellite(
		"sat-1",
		"p1",
		robot.Position{Level: 5, Position: 6},
	)
	if err != nil {
		t.Fatal(err)
	}

	satellitePosition := board.SpacePosition{
		Lane: 7,
		Step: 3,
	}
	satellite.SpacePosition = &satellitePosition

	shield, err := game.NewEnergyShield(
		"shield-1",
		"p1",
		robot.Position{Level: 4, Position: 8},
	)
	if err != nil {
		t.Fatal(err)
	}

	shieldPosition := board.SpacePosition{
		Lane: 9,
		Step: 5,
	}
	shield.SpacePosition = &shieldPosition

	source := &game.Game{
		Players:    []player.Player{p},
		Satellites: []game.Satellite{satellite},
		Shields:    []game.EnergyShield{shield},
		Biodrones:  []game.Biodrone{biodrone},
	}

	cloned := cloneGame(source)

	// Изменяем копию.
	cloned.Satellites[0].OwnerID = "p2"
	cloned.Biodrones[0].Weapons[0] = robot.WeaponDrill
	cloned.Players[0].Robots[0].Weapons[0] = robot.WeaponVibroCannon

	cloned.Satellites[0].SpacePosition.Lane = 10
	cloned.Shields[0].SpacePosition.Step = 10
	cloned.Biodrones[0].SpacePosition.Step = 10
	cloned.Players[0].Robots[0].SpacePosition.Step = 10

	// Проверяем независимость обычных полей.
	if source.Satellites[0].OwnerID != "p1" {
		t.Fatal("изменение копии спутника затронуло исходную партию")
	}

	if source.Biodrones[0].Weapons[0] != robot.WeaponExplosives {
		t.Fatal("изменение вооружения копии биодрона затронуло исходную партию")
	}

	if source.Players[0].Robots[0].Weapons[0] != robot.WeaponDrill {
		t.Fatal("изменение вооружения копии робота затронуло исходную партию")
	}

	// Проверяем независимость космических координат.
	if source.Satellites[0].SpacePosition.Lane != 7 {
		t.Fatal("изменение координат копии спутника затронуло оригинал")
	}

	if source.Shields[0].SpacePosition.Step != 5 {
		t.Fatal("изменение координат копии энергокапсулы затронуло оригинал")
	}

	if source.Biodrones[0].SpacePosition.Step != 4 {
		t.Fatal("изменение координат копии биодрона затронуло оригинал")
	}

	if source.Players[0].Robots[0].SpacePosition.Step != 2 {
		t.Fatal("изменение координат копии робота затронуло оригинал")
	}
}

func TestClonePlayerCopiesStationStorageAndGraph(t *testing.T) {
	p, err := player.NewPlayer("p1", "Player 1")
	if err != nil {
		t.Fatal(err)
	}

	// Добавляем тестовый склад с заполненной ячейкой.
	p.Station.Storages = append(p.Station.Storages, board.Storage{
		CompartmentID: "test-storage",
		Cells: []board.StorageCell{
			{
				Position: 1,
				Filled:   true,
			},
		},
	})

	storageIndex := len(p.Station.Storages) - 1

	// Добавляем робота с космическими координатами.
	spacePosition := board.SpacePosition{
		Lane: 4,
		Step: 3,
	}

	r := robot.NewRobot("robot-1", "p1", 2, 3)
	r.SpacePosition = &spacePosition

	p.Robots = append(p.Robots, r)

	// Создаём копию игрока.
	cloned := clonePlayer(p)

	// Изменяем ячейку склада в копии.
	cloned.Station.Storages[storageIndex].Cells[0].Filled = false

	// Добавляем новый проход только в копию графа.
	from := board.StationPosition{
		Level:    1,
		Position: 1,
	}

	to := board.StationPosition{
		Level:    3,
		Position: 3,
	}

	if err := cloned.Station.PassageGraph.Connect(from, to); err != nil {
		t.Fatal(err)
	}

	// Изменяем космические координаты робота в копии.
	cloned.Robots[0].SpacePosition.Lane = 12

	// Проверяем независимость склада.
	if !p.Station.Storages[storageIndex].Cells[0].Filled {
		t.Fatal("изменение ячейки склада в копии затронуло оригинал")
	}

	// Проверяем независимость графа.
	if p.Station.PassageGraph.IsConnected(from, to) {
		t.Fatal("изменение графа в копии затронуло оригинал")
	}

	// Проверяем независимость координат робота.
	if p.Robots[0].SpacePosition.Lane != 4 {
		t.Fatal("изменение координат робота в копии затронуло оригинал")
	}
}
