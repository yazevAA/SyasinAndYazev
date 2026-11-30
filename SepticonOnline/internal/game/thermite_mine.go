package game

import (
	"errors"

	"septikon-online/internal/board"
	"septikon-online/internal/resources"
)

const ThermiteMineBiomassCost = 2

// thermiteMineAttack хранит данные подготовленной атаки.
type thermiteMineAttack struct {
	TargetPlayerID      string
	TargetCompartmentID string
	TargetLevel         int
	TargetPosition      int
}

// prepareThermiteMine проверяет возможность активации термитной мины.
func (g *Game) prepareThermiteMine(
	playerID string,
	gunnerID string,
) (*thermiteMineAttack, error) {
	if g.TurnManager == nil {
		return nil, errors.New("менеджер ходов не инициализирован")
	}

	if !g.TurnManager.Turn.DiceRolled {
		return nil, errors.New("сначала необходимо бросить кубик")
	}

	targetLevel := g.TurnManager.Turn.DiceResult
	if targetLevel < 1 || targetLevel > 6 {
		return nil, errors.New("результат кубика не подходит для термитной мины")
	}

	attacker, err := g.FindPlayer(playerID)
	if err != nil {
		return nil, err
	}

	if !attacker.Inventory.Has(
		resources.Biomass,
		ThermiteMineBiomassCost,
	) {
		return nil, errors.New("недостаточно биомассы для активации термитной мины")
	}

	gunner, err := g.FindGunner(playerID, gunnerID)
	if err != nil {
		return nil, err
	}

	// Наводчик определяет зеркальную позицию на станции противника.
	targetPosition := board.CompartmentsPerLevel + 1 -
		gunner.Position.Position

	var targetPlayerID string

	for i := range g.Players {
		if g.Players[i].ID != playerID {
			targetPlayerID = g.Players[i].ID
			break
		}
	}

	if targetPlayerID == "" {
		return nil, errors.New("станция противника не найдена")
	}

	targetPlayer, err := g.FindPlayer(targetPlayerID)
	if err != nil {
		return nil, err
	}

	targetCompartment, err := targetPlayer.Station.FindCompartmentAt(
		targetLevel,
		targetPosition,
	)
	if err != nil {
		return nil, err
	}

	if targetCompartment.Damaged {
		return nil, errors.New("целевой отсек уже повреждён")
	}

	return &thermiteMineAttack{
		TargetPlayerID:      targetPlayerID,
		TargetCompartmentID: targetCompartment.ID,
		TargetLevel:         targetLevel,
		TargetPosition:      targetPosition,
	}, nil
}

// applyThermiteMine активирует мину и применяет повреждение.
func (g *Game) applyThermiteMine(
	playerID string,
	attack *thermiteMineAttack,
) error {
	if attack == nil {
		return errors.New("не подготовлена активация термитной мины")
	}

	attacker, err := g.FindPlayer(playerID)
	if err != nil {
		return err
	}

	targetPlayer, err := g.FindPlayer(attack.TargetPlayerID)
	if err != nil {
		return err
	}

	if err := attacker.Inventory.Spend(
		resources.Biomass,
		ThermiteMineBiomassCost,
	); err != nil {
		return err
	}

	if err := targetPlayer.Station.DamageCompartment(
		attack.TargetCompartmentID,
	); err != nil {
		_ = attacker.Inventory.Add(
			resources.Biomass,
			ThermiteMineBiomassCost,
		)
		return err
	}

	// Уничтожаем активных клонов противника в целевом отсеке.
	for i := range targetPlayer.Robots {
		clone := &targetPlayer.Robots[i]

		if clone.Active &&
			clone.Position.Level == attack.TargetLevel &&
			clone.Position.Position == attack.TargetPosition {
			clone.Active = false
		}
	}

	// Уничтожаем приземлившихся биодронов противника в целевом отсеке.
	for i := range g.Biodrones {
		biodrone := &g.Biodrones[i]

		if biodrone.OwnerID != attack.TargetPlayerID ||
			biodrone.Status != BiodroneLanded {
			continue
		}

		if biodrone.Position.Level == attack.TargetLevel &&
			biodrone.Position.Position == attack.TargetPosition {
			biodrone.Status = BiodroneDestroyed
		}
	}

	return nil
}
