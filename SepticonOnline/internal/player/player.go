package player

import (
	"errors"
	"septikon-online/internal/board"
	"septikon-online/internal/resources"
	"septikon-online/internal/robot"
)

// Информация об игроке.
type Player struct {
	ID              string                     `json:"id"`
	Name            string                     `json:"name"`
	Ready           bool                       `json:"ready"`
	Station         board.Board                `json:"station"`
	Inventory       resources.Inventory        `json:"inventory"`
	Robots          []robot.Robot              `json:"robots"`
	ProductionTasks []resources.ProductionTask `json:"productionTasks"`
}

// Создание игрока.
func NewPlayer(id string, name string) (Player, error) {
	if id == "" || name == "" {
		return Player{}, errors.New("ID и имя игрока не могут быть пустыми")
	}

	station, err := board.NewConfiguredBoard()
	if err != nil {
		return Player{}, err
	}

	return Player{
		ID:      id,
		Name:    name,
		Ready:   false,
		Station: station,
		Inventory: resources.Inventory{
			Metal:    5,
			Uranium:  5,
			Oxygen:   5,
			Biomass:  5,
			Energy:   10,
			Rocket:   5,
			Biodrone: 5,
		},
		Robots:          make([]robot.Robot, 0),
		ProductionTasks: make([]resources.ProductionTask, 0),
	}, nil
}
