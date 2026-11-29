package game

import (
	"errors"

	"septikon-online/internal/board"
	"septikon-online/internal/robot"
)

// Проверяет, что маршрут состоит из последовательных соединённых позиций.
func validateRobotPath(path []robot.Position, station *board.Board) error {
	if len(path) < 2 {
		return errors.New("маршрут должен содержать хотя бы один шаг")
	}

	if station == nil || station.PassageGraph == nil {
		return errors.New("граф проходов станции не настроен")
	}

	graph := station.PassageGraph

	visited := make(map[robot.Position]struct{}, len(path))

	for i, position := range path {
		if position.Level >= 1 && position.Level <= board.UndergroundLevels {
			if err := board.ValidateUndergroundPosition(
				position.Level,
				position.Position,
			); err != nil {
				return err
			}
		} else if position.Level == board.LevelCount {
			if position.Position < 1 ||
				position.Position > board.CompartmentsPerLevel {
				return errors.New("некорректная позиция на поверхности")
			}
		} else {
			return errors.New("недопустимый уровень маршрута")
		}

		// Нельзя возвращаться на уже посещённую позицию.
		if _, exists := visited[position]; exists {
			return errors.New("маршрут не должен возвращаться на посещённую позицию")
		}
		visited[position] = struct{}{}

		if i == 0 {
			continue
		}

		previous := path[i-1]

		previousUnderground := previous.Level <= board.UndergroundLevels
		currentUnderground := position.Level <= board.UndergroundLevels

		switch {
		case previousUnderground && currentUnderground:
			connected := graph.IsConnected(
				board.StationPosition{
					Level:    previous.Level,
					Position: previous.Position,
				},
				board.StationPosition{
					Level:    position.Level,
					Position: position.Position,
				},
			)

			if !connected {
				return errors.New("между отсеками отсутствует проход")
			}

		case !previousUnderground && !currentUnderground:
			if abs(previous.Position-position.Position) != 1 {
				return errors.New("нельзя перемещаться через несколько позиций поверхности за один шаг")
			}

		default:
			previousStation := board.StationPosition{
				Level:    previous.Level,
				Position: previous.Position,
			}
			currentStation := board.StationPosition{
				Level:    position.Level,
				Position: position.Position,
			}

			previousSurface := board.SurfacePosition{
				Position: previous.Position,
			}
			currentSurface := board.SurfacePosition{
				Position: position.Position,
			}

			connected := false

			for _, passage := range station.SurfacePassages {
				if previousUnderground &&
					passage.Compartment == previousStation &&
					passage.Surface == currentSurface {
					connected = true
					break
				}

				if currentUnderground &&
					passage.Compartment == currentStation &&
					passage.Surface == previousSurface {
					connected = true
					break
				}
			}

			if !connected {
				return errors.New("между поверхностью и отсеком отсутствует переход")
			}
		}
	}

	return nil
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
