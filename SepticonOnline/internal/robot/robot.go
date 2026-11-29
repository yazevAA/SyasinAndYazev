package robot

import "errors"

// Position — положение робота на игровом поле.
type Position struct {
	Level    int `json:"level"`
	Position int `json:"position"`
}

// Robot — игровой клон или шпион.
type Robot struct {
	ID       string   `json:"id"`
	OwnerID  string   `json:"ownerId"`
	Position Position `json:"position"`
	Active   bool     `json:"active"`
}

// NewRobot создаёт нового робота.
func NewRobot(id string, ownerID string, level int, position int) Robot {
	return Robot{
		ID:      id,
		OwnerID: ownerID,
		Position: Position{
			Level:    level,
			Position: position,
		},
		Active: true,
	}
}

// ValidatePosition проверяет координаты позиции станции.
func ValidatePosition(position Position) error {
	if position.Level < 1 || position.Level > 9 {
		return errors.New("недопустимый уровень")
	}

	if position.Position < 1 || position.Position > 21 {
		return errors.New("недопустимая позиция")
	}

	return nil
}

// Move перемещает робота по маршруту.
// Первый элемент — текущая позиция, каждый следующий — один шаг.
func (r *Robot) Move(path []Position, diceResult int) error {
	if !r.Active {
		return errors.New("робот неактивен")
	}

	if diceResult < 1 || diceResult > 6 {
		return errors.New("некорректный результат кубика")
	}

	if len(path) == 0 {
		return errors.New("маршрут не задан")
	}

	if path[0] != r.Position {
		return errors.New("маршрут начинается не с текущей позиции робота")
	}

	if len(path) != diceResult+1 {
		return errors.New("длина маршрута не соответствует результату кубика")
	}

	visited := make(map[Position]struct{}, len(path))

	for _, position := range path {
		if err := ValidatePosition(position); err != nil {
			return err
		}

		if _, exists := visited[position]; exists {
			return errors.New("маршрут не должен возвращаться на посещённую позицию")
		}

		visited[position] = struct{}{}
	}

	r.Position = path[len(path)-1]

	return nil
}
