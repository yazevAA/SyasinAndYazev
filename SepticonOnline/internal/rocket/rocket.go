package rocket

import (
	"errors"

	"septikon-online/internal/board"
)

// Состояние ракеты.
type RocketStatus string

const (
	RocketReady   RocketStatus = "ready"
	RocketFlying  RocketStatus = "flying"
	RocketArrived RocketStatus = "arrived"
)

// Игровая ракета.
type Rocket struct {
	ID            string              `json:"id"`
	OwnerID       string              `json:"ownerId"`
	SourceStation string              `json:"sourceStation"`
	TargetStation string              `json:"targetStation"`
	SpacePosition board.SpacePosition `json:"spacePosition"`
	Status        RocketStatus        `json:"status"`
}

// Создание ракеты на поверхности станции.
func NewRocket(
	id string,
	ownerID string,
	source string,
	target string,
	lane int,
) (Rocket, error) {
	if id == "" || ownerID == "" || source == "" || target == "" {
		return Rocket{}, errors.New("ID ракеты, владельца и станций не могут быть пустыми")
	}

	if source == target {
		return Rocket{}, errors.New("станции должны различаться")
	}

	position := board.SpacePosition{
		Lane: lane,
		Step: board.SpaceLaunchPosition,
	}

	if err := board.ValidateSpacePosition(position); err != nil {
		return Rocket{}, err
	}

	return Rocket{
		ID:            id,
		OwnerID:       ownerID,
		SourceStation: source,
		TargetStation: target,
		SpacePosition: position,
		Status:        RocketReady,
	}, nil
}

// Запуск ракеты.
func (r *Rocket) Launch() error {
	if r.Status != RocketReady {
		return errors.New("ракета не готова к запуску")
	}

	r.Status = RocketFlying

	return nil
}

// Перемещение ракеты на результат броска кубика.
func (r *Rocket) AdvanceTurn(diceResult int) error {
	if r.Status != RocketFlying {
		return errors.New("ракета не находится в полёте")
	}

	nextPosition, err := board.AdvanceSpacePosition(
		r.SpacePosition,
		diceResult,
	)
	if err != nil {
		return err
	}

	r.SpacePosition = nextPosition

	if r.SpacePosition.IsAtTargetStation() {
		r.Status = RocketArrived
	}

	return nil
}

// TargetLane возвращает позицию отсека,
// в который ракета прибывает на противоположной станции.
func (r Rocket) TargetLane() int {
	return board.CompartmentsPerLevel + 1 - r.SpacePosition.Lane
}
