package game

import (
	"septikon-online/internal/board"
	"septikon-online/internal/rocket"
)

// advanceRockets перемещает все летящие ракеты
// на результат текущего броска кубика.
func (g *Game) advanceRockets(diceResult int) {
	if diceResult < 1 || diceResult > 6 {
		return
	}

	for i := range g.Rockets {
		r := &g.Rockets[i]

		if r.Status != rocket.RocketFlying {
			continue
		}

		for step := 0; step < diceResult; step++ {
			if r.Status != rocket.RocketFlying {
				break
			}

			next, err := board.AdvanceSpacePosition(
				r.SpacePosition,
				1,
			)
			if err != nil {
				r.Status = rocket.RocketArrived
				break
			}

			r.SpacePosition = next

			// Энергощит останавливает и уничтожает ракету.
			if g.rocketHitsShield(*r) {
				r.Status = rocket.RocketArrived
				break
			}

			// Ракета достигла станции противника.
			if r.SpacePosition.IsAtTargetStation() {
				g.resolveRocketImpact(r)
				r.Status = rocket.RocketArrived
				break
			}
			// Проверяем столкновения в секторе остановки.
			if step == diceResult-1 {
				g.resolveRocketCollision(r)
			}
		}
	}

	g.removeFinishedRockets()
}

// rocketHitsShield проверяет столкновение с энергощитом.
func (g *Game) rocketHitsShield(r rocket.Rocket) bool {
	for i := range g.Shields {
		shield := &g.Shields[i]

		if !shield.Active || shield.OwnerID == r.OwnerID {
			continue
		}

		if shield.SpacePosition == nil {
			continue
		}

		if *shield.SpacePosition != r.SpacePosition {
			continue
		}

		// Щит уничтожен столкновением.
		shield.Active = false

		// Владелец может восстановить щит за одну энергию.
		if player, err := g.FindPlayer(shield.OwnerID); err == nil {
			if player.Inventory.Energy > 0 {
				player.Inventory.Energy--
				shield.Active = true
			}
		}

		return true
	}

	return false
}

// resolveRocketCollision обрабатывает столкновения
// ракеты с объектами противника в секторе остановки.
func (g *Game) resolveRocketCollision(r *rocket.Rocket) {
	if r == nil {
		return
	}

	// Столкновение с сателлитом.
	for i := range g.Satellites {
		satellite := &g.Satellites[i]

		if !satellite.Active ||
			satellite.OwnerID == r.OwnerID ||
			satellite.SpacePosition == nil {
			continue
		}

		if *satellite.SpacePosition == r.SpacePosition {
			satellite.Active = false
			r.Status = rocket.RocketArrived
			return
		}
	}

	// Столкновение с клоном противника в открытом космосе.
	for i := range g.Players {
		player := &g.Players[i]

		if player.ID == r.OwnerID {
			continue
		}

		for j := range player.Robots {
			clone := &player.Robots[j]

			if !clone.Active || clone.SpacePosition == nil {
				continue
			}

			if *clone.SpacePosition == r.SpacePosition {
				clone.Active = false
				r.Status = rocket.RocketArrived
				return
			}
		}
	}

	// Столкновение с летящим биодроном.
	for i := range g.Biodrones {
		biodrone := &g.Biodrones[i]

		if biodrone.OwnerID == r.OwnerID ||
			biodrone.Status != BiodroneFlying ||
			biodrone.SpacePosition == nil {
			continue
		}

		if *biodrone.SpacePosition == r.SpacePosition {
			biodrone.Status = BiodroneDestroyed
			r.Status = rocket.RocketArrived
			return
		}
	}

	// Столкновение с другой ракетой.
	for i := range g.Rockets {
		other := &g.Rockets[i]

		if other.ID == r.ID ||
			other.OwnerID == r.OwnerID ||
			other.Status != rocket.RocketFlying {
			continue
		}

		if other.SpacePosition == r.SpacePosition {
			other.Status = rocket.RocketArrived
			r.Status = rocket.RocketArrived
			return
		}
	}
}

// resolveRocketImpact обрабатывает попадание ракеты
// по станции противника.
func (g *Game) resolveRocketImpact(r *rocket.Rocket) {
	if r == nil {
		return
	}

	// Находим станцию, в которую прилетела ракета.
	targetPlayer, err := g.FindPlayer(r.TargetStation)
	if err != nil {
		return
	}

	// Определяем позицию попадания.
	targetPosition := r.TargetLane()

	// Проверяем уровни сверху вниз.
	for level := board.UndergroundLevels; level >= 1; level-- {
		compartment, err := targetPlayer.Station.FindCompartmentAt(
			level,
			targetPosition,
		)
		if err != nil {
			return
		}

		// Уже повреждённый и не отремонтированный отсек
		// пропускается. Ракета продолжает путь ниже.
		if compartment.Damaged {
			continue
		}

		// Повреждаем первый целый отсек.
		if err := targetPlayer.Station.DamageCompartment(compartment.ID); err != nil {
			return
		}

		// Уничтожаем клонов, находящихся в повреждённом отсеке.
		for i := range targetPlayer.Robots {
			clone := &targetPlayer.Robots[i]

			if !clone.Active {
				continue
			}

			if clone.Position.Level == level &&
				clone.Position.Position == targetPosition {
				clone.Active = false
			}
		}

		return
	}
}

// removeFinishedRockets удаляет все ракеты,
// которые больше не находятся в полёте.
func (g *Game) removeFinishedRockets() {
	active := make([]rocket.Rocket, 0, len(g.Rockets))

	for _, r := range g.Rockets {
		if r.Status == rocket.RocketFlying {
			active = append(active, r)
		}
	}

	g.Rockets = active
}
