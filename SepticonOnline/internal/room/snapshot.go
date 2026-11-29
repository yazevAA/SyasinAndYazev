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

	// Копируем список игроков комнаты.
	result.Players = make([]RoomPlayer, len(source.Players))
	copy(result.Players, source.Players)

	// Если партия ещё не началась, копировать нечего.
	if source.Game == nil {
		return result
	}

	result.Game = cloneGame(source.Game)

	return result
}

// cloneGame создаёт независимую копию игровой партии.
func cloneGame(source *game.Game) *game.Game {
	if source == nil {
		return nil
	}

	result := &game.Game{
		ID:       source.ID,
		Status:   source.Status,
		WinnerID: source.WinnerID,
	}

	// Копируем игроков и их игровые станции.
	result.Players = make([]player.Player, len(source.Players))

	for i := range source.Players {
		result.Players[i] = clonePlayer(source.Players[i])
	}

	// Копируем ракеты.
	result.Rockets = make([]rocket.Rocket, len(source.Rockets))
	copy(result.Rockets, source.Rockets)

	// Копируем состояние менеджера ходов.
	if source.TurnManager != nil {
		result.TurnManager = source.TurnManager.Snapshot()
	}

	// Копируем задачи ремонта.
	result.Repairs = make([]game.RepairTask, len(source.Repairs))
	copy(result.Repairs, source.Repairs)

	return result
}

// clonePlayer создаёт независимую копию игрока.
func clonePlayer(source player.Player) player.Player {
	result := source

	// Копируем уровни станции.
	result.Station.Levels = make([]board.Level, len(source.Station.Levels))

	for i, level := range source.Station.Levels {
		result.Station.Levels[i] = level

		// Копируем отсеки каждого уровня.
		result.Station.Levels[i].Compartments =
			make([]board.Compartment, len(level.Compartments))

		copy(
			result.Station.Levels[i].Compartments,
			level.Compartments,
		)
	}

	// Копируем роботов.
	result.Robots = make([]robot.Robot, len(source.Robots))
	copy(result.Robots, source.Robots)

	// Копируем задачи производства.
	result.ProductionTasks = make(
		[]resources.ProductionTask,
		len(source.ProductionTasks),
	)
	copy(result.ProductionTasks, source.ProductionTasks)

	return result
}
