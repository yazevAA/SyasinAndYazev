package board

import (
	"errors"
	"fmt"
)

// ErrInvalidPosition означает, что координаты не соответствуют
// структуре подземной части станции.
var ErrInvalidPosition = errors.New("недопустимые координаты отсека")

// ValidateUndergroundPosition проверяет координаты подземного отсека.
// Поверхность (уровень 9) намеренно не рассматривается как обычный уровень.
func ValidateUndergroundPosition(level int, position int) error {
	if level < 1 || level > UndergroundLevels {
		return fmt.Errorf(
			"%w: уровень должен быть от 1 до %d",
			ErrInvalidPosition,
			UndergroundLevels,
		)
	}

	if position < 1 || position > CompartmentsPerLevel {
		return fmt.Errorf(
			"%w: позиция должна быть от 1 до %d",
			ErrInvalidPosition,
			CompartmentsPerLevel,
		)
	}

	return nil
}

// FindCompartmentAt возвращает отсек по номеру уровня и позиции.
func (b *Board) FindCompartmentAt(
	levelNumber int,
	position int,
) (*Compartment, error) {
	if err := ValidateUndergroundPosition(levelNumber, position); err != nil {
		return nil, err
	}

	if len(b.Levels) != UndergroundLevels {
		return nil, ErrInvalidBoard
	}

	level := &b.Levels[levelNumber-1]

	if level.Number != levelNumber ||
		len(level.Compartments) != CompartmentsPerLevel {
		return nil, ErrInvalidBoard
	}

	compartment := &level.Compartments[position-1]

	expectedID := fmt.Sprintf("L%d-C%d", levelNumber, position)

	if compartment.ID != expectedID ||
		compartment.Level != levelNumber ||
		compartment.Position != position {
		return nil, ErrInvalidBoard
	}

	return compartment, nil
}
