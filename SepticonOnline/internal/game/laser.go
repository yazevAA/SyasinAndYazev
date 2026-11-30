package game

import (
	"errors"
	"fmt"

	"septikon-online/internal/board"
	"septikon-online/internal/resources"
	"septikon-online/internal/robot"
)

// LaserEnergyCost — стоимость одного выстрела лазера.
const LaserEnergyCost = 1

// LaserResult описывает результат одного выстрела лазера.
type LaserResult struct {
	GunnerID             string `json:"gunnerId"`
	TargetPlayerID       string `json:"targetPlayerId"`
	TargetPosition       int    `json:"targetPosition"`
	DamagedCompartmentID string `json:"damagedCompartmentId,omitempty"`
}

// ActivateLaser выполняет один выстрел лазера по линии наводчика.
// Клон-активатор должен находиться в исправном лазерном модуле.
func (g *Game) ActivateLaser(
	playerID string,
	robotID string,
	gunnerID string,
) (LaserResult, error) {
	var result LaserResult

	if err := g.CheckTurn(playerID); err != nil {
		return result, err
	}
	if !g.TurnManager.Turn.DiceRolled {
		return result, errors.New("сначала необходимо бросить кубик")
	}
	if g.TurnManager.Turn.ActionUsed {
		return result, errors.New("действие уже использовано")
	}
	if robotID == "" || gunnerID == "" {
		return result, errors.New("ID клона и наводчика не могут быть пустыми")
	}

	attacker, err := g.FindPlayer(playerID)
	if err != nil {
		return result, err
	}

	// Находим клона, который активирует лазерный модуль.
	var laserRobot *robot.Robot
	for i := range attacker.Robots {
		if attacker.Robots[i].ID == robotID {
			laserRobot = &attacker.Robots[i]
			break
		}
	}
	if laserRobot == nil {
		return result, errors.New("клон-активатор не найден")
	}
	if !laserRobot.Active {
		return result, errors.New("клон-активатор неактивен")
	}
	if laserRobot.ControlledBy() != playerID {
		return result, errors.New("клон-активатором управляет другой игрок")
	}
	if laserRobot.Position.Level < 1 ||
		laserRobot.Position.Level > board.UndergroundLevels {
		return result, errors.New("клон-активатор должен находиться в подземной части станции")
	}

	laserCompartment, err := attacker.Station.FindCompartmentAt(
		laserRobot.Position.Level,
		laserRobot.Position.Position,
	)
	if err != nil {
		return result, err
	}
	if !laserCompartment.IsOperational() ||
		laserCompartment.Type != board.CompartmentCombat ||
		laserCompartment.Kind != board.KindLaser {
		return result, errors.New("клон должен находиться в исправном лазерном отсеке")
	}

	// Наводчик должен быть активным и находиться на поверхности.
	gunner, err := g.FindGunner(playerID, gunnerID)
	if err != nil {
		return result, err
	}
	if gunner.ControlledBy() != playerID {
		return result, errors.New("наводчиком управляет другой игрок")
	}
	if !attacker.Station.Surface.Present {
		return result, errors.New("поверхность станции наводчика недоступна")
	}

	// Находим станцию противника.
	var targetPlayerID string
	var targetStation *board.Board
	for i := range g.Players {
		if g.Players[i].ID != playerID {
			targetPlayerID = g.Players[i].ID
			targetStation = &g.Players[i].Station
			break
		}
	}
	if targetStation == nil {
		return result, errors.New("станция противника не найдена")
	}

	// Позиции на противоположной станции зеркальны.
	targetPosition := board.CompartmentsPerLevel + 1 -
		gunner.Position.Position

	// Луч идёт от поверхности к станции: проверяем уровни с 8-го по 1-й.
	// Повреждённые отсеки пропускаются, первый целый получает повреждение.
	var hitCompartment *board.Compartment
	for level := board.UndergroundLevels; level >= 1; level-- {
		compartment, findErr := targetStation.FindCompartmentAt(
			level,
			targetPosition,
		)
		if findErr != nil {
			return result, fmt.Errorf(
				"не удалось проверить траекторию лазера: %w",
				findErr,
			)
		}
		if compartment.Damaged {
			continue
		}
		hitCompartment = compartment
		break
	}

	if hitCompartment == nil {
		return result, errors.New("на линии выстрела нет неповреждённых отсеков")
	}

	// Все проверки выполнены. Теперь применяем выстрел и списываем энергию.
	if err := attacker.Inventory.Spend(
		resources.Energy,
		LaserEnergyCost,
	); err != nil {
		return result, err
	}

	if err := targetStation.DamageCompartment(hitCompartment.ID); err != nil {
		_ = attacker.Inventory.Add(resources.Energy, LaserEnergyCost)
		return result, err
	}

	// Уничтожаем объекты противника, находящиеся
	// в отсеке, получившем повреждение.
	targetPlayer, err := g.FindPlayer(targetPlayerID)
	if err != nil {
		_ = targetStation.RepairCompartment(hitCompartment.ID)
		_ = attacker.Inventory.Add(resources.Energy, LaserEnergyCost)
		return result, err
	}

	// Уничтожаем клонов в повреждённом отсеке.
	for i := range targetPlayer.Robots {
		clone := &targetPlayer.Robots[i]

		if !clone.Active {
			continue
		}

		if clone.Position.Level == hitCompartment.Level &&
			clone.Position.Position == hitCompartment.Position {
			clone.Active = false
		}
	}

	// Уничтожаем приземлившихся биодронов в повреждённом отсеке.
	for i := range g.Biodrones {
		biodrone := &g.Biodrones[i]

		if biodrone.OwnerID != targetPlayerID ||
			biodrone.Status != BiodroneLanded {
			continue
		}

		if biodrone.Position.Level == hitCompartment.Level &&
			biodrone.Position.Position == hitCompartment.Position {
			biodrone.Status = BiodroneDestroyed
		}
	}

	if err := g.TurnManager.UseAction(playerID); err != nil {
		_ = targetStation.RepairCompartment(hitCompartment.ID)
		_ = attacker.Inventory.Add(resources.Energy, LaserEnergyCost)
		return result, err
	}

	return LaserResult{
		GunnerID:             gunnerID,
		TargetPlayerID:       targetPlayerID,
		TargetPosition:       targetPosition,
		DamagedCompartmentID: hitCompartment.ID,
	}, nil
}
