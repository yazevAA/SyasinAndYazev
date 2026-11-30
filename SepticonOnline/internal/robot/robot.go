package robot

import (
	"errors"

	"septikon-online/internal/board"
)

// Position — положение робота на игровом поле станции.
type Position struct {
	Level    int `json:"level"`
	Position int `json:"position"`
}

// WeaponType — тип ручного вооружения.
type WeaponType string

const (
	WeaponDrill       WeaponType = "drill"
	WeaponVibroCannon WeaponType = "vibro_cannon"
	WeaponExplosives  WeaponType = "explosives"
)

// IsValidWeaponType проверяет тип вооружения.
func IsValidWeaponType(weapon WeaponType) bool {
	switch weapon {
	case WeaponDrill, WeaponVibroCannon, WeaponExplosives:
		return true
	default:
		return false
	}
}

// Robot — игровой клон или шпион.
type Robot struct {
	ID              string               `json:"id"`
	OwnerID         string               `json:"ownerId"`
	ControllerID    string               `json:"controllerId,omitempty"`
	Position        Position             `json:"position"`
	SpacePosition   *board.SpacePosition `json:"spacePosition,omitempty"`
	Active          bool                 `json:"active"`
	IsSpy           bool                 `json:"isSpy,omitempty"`
	OriginalOwnerID string               `json:"originalOwnerId,omitempty"`
	Weapons         []WeaponType         `json:"weapons,omitempty"`
}

// NewRobot создаёт нового робота.
func NewRobot(id string, ownerID string, level int, position int) Robot {
	return Robot{
		ID:           id,
		OwnerID:      ownerID,
		ControllerID: ownerID,
		Position: Position{
			Level:    level,
			Position: position,
		},
		Active:  true,
		Weapons: make([]WeaponType, 0),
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

// AddWeapon добавляет роботу ручное вооружение.
// Повторяющиеся типы разрешены правилами игры.
func (r *Robot) AddWeapon(weapon WeaponType) error {
	if !IsValidWeaponType(weapon) {
		return errors.New("неизвестный тип вооружения")
	}

	r.Weapons = append(r.Weapons, weapon)
	return nil
}

// RemoveWeapon снимает у робота указанный тип вооружения.
func (r *Robot) RemoveWeapon(weapon WeaponType) error {
	for i, existing := range r.Weapons {
		if existing == weapon {
			r.Weapons = append(r.Weapons[:i], r.Weapons[i+1:]...)
			return nil
		}
	}

	return errors.New("у робота нет такого вооружения")
}

// ConvertToSpy превращает робота в шпиона.
func (r *Robot) ConvertToSpy(newOwnerID string) error {
	if newOwnerID == "" {
		return errors.New("ID нового владельца не может быть пустым")
	}
	if r.IsSpy {
		return errors.New("робот уже является шпионом")
	}
	if r.OwnerID == newOwnerID {
		return errors.New("шпион не может принадлежать прежнему владельцу")
	}

	r.OriginalOwnerID = r.OwnerID
	r.ControllerID = newOwnerID
	r.IsSpy = true

	return nil
}

// RestoreFromSpy возвращает шпиона первоначальному владельцу.
func (r *Robot) RestoreFromSpy() error {
	if !r.IsSpy || r.OriginalOwnerID == "" {
		return errors.New("робот не является корректно зарегистрированным шпионом")
	}

	r.ControllerID = r.OriginalOwnerID
	r.OriginalOwnerID = ""
	r.IsSpy = false

	return nil
}

// ControlledBy возвращает ID игрока, который сейчас управляет роботом.
func (r Robot) ControlledBy() string {
	if r.ControllerID != "" {
		return r.ControllerID
	}

	return r.OwnerID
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
