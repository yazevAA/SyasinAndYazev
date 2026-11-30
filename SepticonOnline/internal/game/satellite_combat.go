package game

import "septikon-online/internal/board"

const SatelliteAttackRange = 3

// satelliteCoversPosition проверяет, находится ли позиция
// в радиусе действия активного сателлита.
func satelliteCoversPosition(
	satellite Satellite,
	position board.SpacePosition,
) bool {
	if !satellite.Active || satellite.SpacePosition == nil {
		return false
	}

	laneDistance := satelliteAbs(
		satellite.SpacePosition.Lane - position.Lane,
	)
	stepDistance := satelliteAbs(
		satellite.SpacePosition.Step - position.Step,
	)

	// Диагональное перемещение считается за одну клетку.
	return laneDistance <= SatelliteAttackRange &&
		stepDistance <= SatelliteAttackRange
}

func satelliteAbs(value int) int {
	if value < 0 {
		return -value
	}

	return value
}
