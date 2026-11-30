package room

import (
	"septikon-online/internal/board"
	"septikon-online/internal/game"
	"septikon-online/internal/player"
	"septikon-online/internal/resources"
	"septikon-online/internal/robot"
	"septikon-online/internal/rocket"
)

// cloneRoom создаёт независимую копию комнаты.
func cloneRoom(source Room) Room {
	result := Room{
		ID:     source.ID,
		Status: source.Status,
	}

	result.Players = make([]RoomPlayer, len(source.Players))
	copy(result.Players, source.Players)

	if source.Game == nil {
		return result
	}

	result.Game = cloneGame(source.Game)

	return result
}

// cloneGame создаёт независимую копию игрового состояния.
func cloneGame(source *game.Game) *game.Game {
	if source == nil {
		return nil
	}

	result := &game.Game{
		ID:       source.ID,
		Status:   source.Status,
		WinnerID: source.WinnerID,
	}

	result.Players = make([]player.Player, len(source.Players))
	for i := range source.Players {
		result.Players[i] = clonePlayer(source.Players[i])
	}

	result.Rockets = make([]rocket.Rocket, len(source.Rockets))
	copy(result.Rockets, source.Rockets)

	result.Satellites = make([]game.Satellite, len(source.Satellites))
	for i := range source.Satellites {
		result.Satellites[i] = source.Satellites[i]

		if source.Satellites[i].SpacePosition != nil {
			position := *source.Satellites[i].SpacePosition
			result.Satellites[i].SpacePosition = &position
		}
	}

	result.Shields = make([]game.EnergyShield, len(source.Shields))
	for i := range source.Shields {
		result.Shields[i] = source.Shields[i]

		if source.Shields[i].SpacePosition != nil {
			position := *source.Shields[i].SpacePosition
			result.Shields[i].SpacePosition = &position
		}
	}

	result.Biodrones = make([]game.Biodrone, len(source.Biodrones))
	for i := range source.Biodrones {
		result.Biodrones[i] = source.Biodrones[i]

		result.Biodrones[i].Weapons = append(
			[]robot.WeaponType(nil),
			source.Biodrones[i].Weapons...,
		)

		if source.Biodrones[i].SpacePosition != nil {
			position := *source.Biodrones[i].SpacePosition
			result.Biodrones[i].SpacePosition = &position
		}
	}

	if source.TurnManager != nil {
		result.TurnManager = source.TurnManager.Snapshot()
	}

	result.Repairs = make([]game.RepairTask, len(source.Repairs))
	copy(result.Repairs, source.Repairs)

	return result
}

// clonePlayer создаёт независимую копию игрока и его станции.
func clonePlayer(source player.Player) player.Player {
	result := source

	// Копируем уровни и отсеки станции.
	result.Station.Levels = make([]board.Level, len(source.Station.Levels))

	for i, level := range source.Station.Levels {
		result.Station.Levels[i] = level

		result.Station.Levels[i].Compartments = make(
			[]board.Compartment,
			len(level.Compartments),
		)

		copy(
			result.Station.Levels[i].Compartments,
			level.Compartments,
		)
	}

	// Копируем склады вместе с их ячейками.
	result.Station.Storages = make([]board.Storage, len(source.Station.Storages))

	for i, storage := range source.Station.Storages {
		result.Station.Storages[i] = storage

		result.Station.Storages[i].Cells = make(
			[]board.StorageCell,
			len(storage.Cells),
		)

		copy(
			result.Station.Storages[i].Cells,
			storage.Cells,
		)
	}

	// Копируем граф проходов.
	result.Station.PassageGraph = clonePassageGraph(
		source.Station.PassageGraph,
	)

	// Копируем переходы между станцией и поверхностью.
	result.Station.SurfacePassages = append(
		[]board.SurfacePassage(nil),
		source.Station.SurfacePassages...,
	)

	// Копируем роботов, их вооружение и космические координаты.
	result.Robots = make([]robot.Robot, len(source.Robots))

	for i := range source.Robots {
		result.Robots[i] = source.Robots[i]

		result.Robots[i].Weapons = append(
			[]robot.WeaponType(nil),
			source.Robots[i].Weapons...,
		)

		if source.Robots[i].SpacePosition != nil {
			position := *source.Robots[i].SpacePosition
			result.Robots[i].SpacePosition = &position
		}
	}

	// Копируем производственные задания.
	result.ProductionTasks = make(
		[]resources.ProductionTask,
		len(source.ProductionTasks),
	)

	copy(result.ProductionTasks, source.ProductionTasks)

	return result
}

// clonePassageGraph копирует граф через его публичные методы.
func clonePassageGraph(source *board.PassageGraph) *board.PassageGraph {
	if source == nil {
		return nil
	}

	result := board.NewPassageGraph()

	for level := 1; level <= board.UndergroundLevels; level++ {
		for position := 1; position <= board.CompartmentsPerLevel; position++ {
			current := board.StationPosition{
				Level:    level,
				Position: position,
			}

			neighbors, err := source.Neighbors(current)
			if err != nil {
				continue
			}

			for _, neighbor := range neighbors {
				// Каждый двусторонний проход копируем только один раз.
				if neighbor.Level < current.Level ||
					(neighbor.Level == current.Level &&
						neighbor.Position < current.Position) {
					continue
				}

				_ = result.Connect(current, neighbor)
			}
		}
	}

	return result
}
