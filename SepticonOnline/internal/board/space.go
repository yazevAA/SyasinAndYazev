package board

import (
	"errors"
	"fmt"
)

const (
	// Количество клеток космоса между поверхностями станций.
	SpaceCellsBetweenStations = 13

	// Полный маршрут включает поверхность отправителя,
	// 13 клеток космоса и поверхность получателя.
	SpaceRouteLength = SpaceCellsBetweenStations + 2

	// Позиция поверхности отправляющей станции.
	SpaceLaunchPosition = 0

	// Позиция поверхности станции-цели.
	SpaceTargetPosition = SpaceRouteLength - 1
)

var (
	ErrInvalidSpaceLane     = errors.New("недопустимая линия космического маршрута")
	ErrInvalidSpacePosition = errors.New("недопустимая позиция в космосе")
)

// SpacePosition описывает положение объекта
// на маршруте между двумя станциями.
type SpacePosition struct {
	// Lane — линия, соответствующая позиции на поверхности.
	Lane int `json:"lane"`

	// Step:
	// 0 — поверхность отправителя;
	// 1–13 — клетки космоса;
	// 14 — поверхность станции-цели.
	Step int `json:"step"`
}

// ValidateSpacePosition проверяет координаты
// объекта на межстанционном маршруте.
func ValidateSpacePosition(position SpacePosition) error {
	if position.Lane < 1 || position.Lane > CompartmentsPerLevel {
		return fmt.Errorf(
			"%w: линия должна быть от 1 до %d",
			ErrInvalidSpaceLane,
			CompartmentsPerLevel,
		)
	}

	if position.Step < SpaceLaunchPosition ||
		position.Step > SpaceTargetPosition {
		return fmt.Errorf(
			"%w: позиция должна быть от %d до %d",
			ErrInvalidSpacePosition,
			SpaceLaunchPosition,
			SpaceTargetPosition,
		)
	}

	return nil
}

// IsInOpenSpace возвращает true, если объект находится
// в одной из 13 клеток между станциями.
func (p SpacePosition) IsInOpenSpace() bool {
	return p.Step >= 1 && p.Step <= SpaceCellsBetweenStations
}

// IsAtTargetStation возвращает true, если объект достиг
// поверхности станции противника.
func (p SpacePosition) IsAtTargetStation() bool {
	return p.Step == SpaceTargetPosition
}

// AdvanceSpacePosition перемещает объект по маршруту
// на количество клеток, выпавшее на кубике.
// Если объект достигает станции-цели, позиция ограничивается
// конечной клеткой маршрута.
func AdvanceSpacePosition(
	current SpacePosition,
	diceResult int,
) (SpacePosition, error) {
	if err := ValidateSpacePosition(current); err != nil {
		return SpacePosition{}, err
	}

	if diceResult < 1 || diceResult > 6 {
		return SpacePosition{}, errors.New("результат кубика должен быть от 1 до 6")
	}

	if current.IsAtTargetStation() {
		return SpacePosition{}, errors.New("объект уже достиг станции-цели")
	}

	next := current
	next.Step += diceResult

	if next.Step > SpaceTargetPosition {
		next.Step = SpaceTargetPosition
	}

	return next, nil
}
