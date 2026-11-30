package game

import (
	"errors"

	"septikon-online/internal/board"
	"septikon-online/internal/robot"
)

// Satellite — установленный на поле сателлит.
type Satellite struct {
	ID            string               `json:"id"`
	OwnerID       string               `json:"ownerId"`
	Position      robot.Position       `json:"position"`
	SpacePosition *board.SpacePosition `json:"spacePosition,omitempty"`
	Active        bool                 `json:"active"`
}

// NewSatellite создаёт сателлит в заданной позиции на станции.
func NewSatellite(id, ownerID string, position robot.Position) (Satellite, error) {
	if id == "" || ownerID == "" {
		return Satellite{}, errors.New("ID сателлита и владельца не могут быть пустыми")
	}

	if err := robot.ValidatePosition(position); err != nil {
		return Satellite{}, err
	}

	return Satellite{
		ID:       id,
		OwnerID:  ownerID,
		Position: position,
		Active:   true,
	}, nil
}

// EnergyShield — установленный на поле энергощит.
type EnergyShield struct {
	ID            string               `json:"id"`
	OwnerID       string               `json:"ownerId"`
	Position      robot.Position       `json:"position"`
	SpacePosition *board.SpacePosition `json:"spacePosition,omitempty"`
	Active        bool                 `json:"active"`
}

// NewEnergyShield создаёт энергощит в заданной позиции на станции.
func NewEnergyShield(id, ownerID string, position robot.Position) (EnergyShield, error) {
	if id == "" || ownerID == "" {
		return EnergyShield{}, errors.New("ID энергощита и владельца не могут быть пустыми")
	}

	if err := robot.ValidatePosition(position); err != nil {
		return EnergyShield{}, err
	}

	return EnergyShield{
		ID:       id,
		OwnerID:  ownerID,
		Position: position,
		Active:   true,
	}, nil
}

// BiodroneStatus — состояние биодрона.
type BiodroneStatus string

const (
	BiodroneInCapsule BiodroneStatus = "in_capsule"
	BiodroneFlying    BiodroneStatus = "flying"
	BiodroneLanded    BiodroneStatus = "landed"
	BiodroneDestroyed BiodroneStatus = "destroyed"
)

// Biodrone — отдельная игровая единица, не являющаяся клоном.
type Biodrone struct {
	ID            string               `json:"id"`
	OwnerID       string               `json:"ownerId"`
	Status        BiodroneStatus       `json:"status"`
	Position      robot.Position       `json:"position"`
	SpacePosition *board.SpacePosition `json:"spacePosition,omitempty"`
	Weapons       []robot.WeaponType   `json:"weapons,omitempty"`
}

// NewBiodrone создаёт биодрона в состоянии ожидания в капсуле.
func NewBiodrone(id, ownerID string) (Biodrone, error) {
	if id == "" || ownerID == "" {
		return Biodrone{}, errors.New("ID биодрона и владельца не могут быть пустыми")
	}

	return Biodrone{
		ID:      id,
		OwnerID: ownerID,
		Status:  BiodroneInCapsule,
		Weapons: make([]robot.WeaponType, 0),
	}, nil
}

// AddWeapon добавляет биодрону ручное вооружение.
// Повторяющиеся типы разрешены правилами игры.
func (b *Biodrone) AddWeapon(weapon robot.WeaponType) error {
	if b.Status == BiodroneDestroyed {
		return errors.New("уничтоженному биодрону нельзя добавить вооружение")
	}

	if !robot.IsValidWeaponType(weapon) {
		return errors.New("неизвестный тип вооружения")
	}

	b.Weapons = append(b.Weapons, weapon)
	return nil
}
