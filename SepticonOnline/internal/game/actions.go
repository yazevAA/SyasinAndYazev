package game

import (
	"errors"
	"fmt"

	"septikon-online/internal/board"
	"septikon-online/internal/resources"
	"septikon-online/internal/robot"
	"septikon-online/internal/rocket"
)

// Бросок кубика.
func (g *Game) RollDice(playerID string) (int, error) {
	if err := g.CheckTurn(playerID); err != nil {
		return 0, err
	}

	return g.TurnManager.RollDice(playerID)
}

// Добавление робота игроку.
func (g *Game) AddRobot(
	playerID string,
	robotID string,
	level int,
	position int,
) error {
	p, err := g.FindPlayer(playerID)
	if err != nil {
		return err
	}

	if robotID == "" {
		return errors.New("ID робота не может быть пустым")
	}

	if level < 1 || level > board.LevelCount {
		return errors.New("недопустимый уровень")
	}

	if position < 1 || position > board.CompartmentsPerLevel {
		return errors.New("недопустимая позиция робота")
	}

	if level == board.LevelCount && !p.Station.Surface.Present {
		return errors.New("поверхность станции недоступна")
	}

	for _, existing := range p.Robots {
		if existing.ID == robotID {
			return errors.New("робот с таким ID уже существует")
		}
	}

	p.Robots = append(
		p.Robots,
		robot.NewRobot(robotID, playerID, level, position),
	)

	return nil
}

// FindGunner находит активного робота игрока на поверхности станции.
func (g *Game) FindGunner(
	playerID string,
	robotID string,
) (*robot.Robot, error) {
	player, err := g.FindPlayer(playerID)
	if err != nil {
		return nil, err
	}

	for i := range player.Robots {
		r := &player.Robots[i]

		if r.ID != robotID {
			continue
		}

		if !r.Active {
			return nil, errors.New("робот неактивен")
		}

		if r.Position.Level != board.LevelCount {
			return nil, errors.New("робот не находится на поверхности")
		}

		return r, nil
	}

	return nil, errors.New("робот не найден")
}

// MoveRobot перемещает робота по допустимому маршруту.
func (g *Game) MoveRobot(
	playerID string,
	robotID string,
	path []robot.Position,
	selectedGunnerIDs ...string,
) error {
	if err := g.CheckTurn(playerID); err != nil {
		return err
	}

	if !g.TurnManager.Turn.DiceRolled {
		return errors.New("сначала необходимо бросить кубик")
	}

	if g.TurnManager.Turn.ActionUsed {
		return errors.New("действие уже использовано")
	}

	p, err := g.FindPlayer(playerID)
	if err != nil {
		return err
	}

	if len(path) == 0 {
		return errors.New("маршрут не задан")
	}

	for i := range p.Robots {
		r := &p.Robots[i]

		if r.ID != robotID {
			continue
		}

		if !r.Active {
			return errors.New("робот неактивен")
		}

		if path[0] != r.Position {
			return errors.New("маршрут начинается не с текущей позиции робота")
		}

		if len(path) != g.TurnManager.Turn.DiceResult+1 {
			return errors.New("длина маршрута не соответствует результату кубика")
		}

		for pathIndex, position := range path {
			if err := robot.ValidatePosition(position); err != nil {
				return err
			}

			if pathIndex == len(path)-1 {
				for _, other := range p.Robots {
					if other.ID == r.ID || !other.Active {
						continue
					}

					if other.Position == position {
						return errors.New("конечная позиция занята другим роботом")
					}
				}
			}

			if position.Level == board.LevelCount {
				if !p.Station.Surface.Present {
					return errors.New("поверхность станции недоступна")
				}

				continue
			}

			compartment, err := p.Station.FindCompartmentAt(
				position.Level,
				position.Position,
			)
			if err != nil {
				return err
			}

			if pathIndex > 0 && board.IsStorageCompartment(compartment.Type) {
				return errors.New("нельзя перемещаться через склад")
			}

			if pathIndex > 0 && compartment.Damaged {
				return errors.New("маршрут проходит через разрушенный отсек")
			}

			if pathIndex > 0 && compartment.EnemyBiodrone {
				return errors.New("маршрут проходит через отсек, занятый вражеским биодроном")
			}
		}

		if err := validateRobotPath(path, &p.Station); err != nil {
			return err
		}

		destination := path[len(path)-1]
		var rocketsToLaunch []rocket.Rocket
		var mineAttack *thermiteMineAttack
		var satelliteToLaunch *Satellite

		if destination.Level != board.LevelCount {
			destinationCompartment, err := p.Station.FindCompartmentAt(
				destination.Level,
				destination.Position,
			)
			if err != nil {
				return err
			}

			if destinationCompartment.Kind == board.KindSatellite &&
				len(selectedGunnerIDs) != 1 {
				return errors.New("для запуска сателлита необходимо выбрать одного наводчика")
			}
		}

		// Выбранный наводчик используется для запуска ракеты
		// или активации термитной мины.
		if len(selectedGunnerIDs) > 0 {
			if destination.Level == board.LevelCount {
				return errors.New("нельзя активировать боевой модуль с поверхности")
			}

			destinationCompartment, err := p.Station.FindCompartmentAt(
				destination.Level,
				destination.Position,
			)
			if err != nil {
				return err
			}

			switch {
			case destinationCompartment.Type == board.CompartmentRocket:
				rocketsToLaunch, err = g.prepareRocketLaunches(
					playerID,
					selectedGunnerIDs,
				)
				if err != nil {
					return err
				}

			case destinationCompartment.Kind == board.KindThermiteMine:
				if len(selectedGunnerIDs) != 1 {
					return errors.New("для термитной мины необходимо выбрать одного наводчика")
				}

				mineAttack, err = g.prepareThermiteMine(
					playerID,
					selectedGunnerIDs[0],
				)
				if err != nil {
					return err
				}

			case destinationCompartment.Kind == board.KindSatellite:
				if len(selectedGunnerIDs) != 1 {
					return errors.New("для запуска сателлита необходимо выбрать одного наводчика")
				}

				satellite, err := g.prepareSatelliteLaunch(
					playerID,
					selectedGunnerIDs[0],
				)
				if err != nil {
					return err
				}

				satelliteToLaunch = &satellite

			default:
				return errors.New("выбранный наводчик не подходит для этого отсека")
			}

		}

		movedRobot := *r

		if err := movedRobot.Move(
			path,
			g.TurnManager.Turn.DiceResult,
		); err != nil {
			return err
		}

		// Проверяем и списываем ракеты до завершения действия.
		if len(rocketsToLaunch) > 0 {
			if err := p.Inventory.Spend(
				resources.Rocket,
				len(rocketsToLaunch),
			); err != nil {
				return err
			}
		}

		// Активируем мину, если игрок выбрал наводчика.
		if mineAttack != nil {
			if err := g.applyThermiteMine(playerID, mineAttack); err != nil {
				return err
			}
		}

		if err := g.TurnManager.UseAction(playerID); err != nil {
			return err
		}

		if len(rocketsToLaunch) > 0 {
			g.Rockets = append(g.Rockets, rocketsToLaunch...)
		}

		if satelliteToLaunch != nil {
			g.Satellites = append(g.Satellites, *satelliteToLaunch)
		}

		*r = movedRobot

		*r = movedRobot

		return nil
	}

	return errors.New("робот не найден")
}

// prepareRocketLaunches подготавливает ракеты для выбранных наводчиков.
// Списание ресурсов и добавление ракет выполняются отдельно после проверки перемещения.
func (g *Game) prepareRocketLaunches(
	playerID string,
	gunnerIDs []string,
) ([]rocket.Rocket, error) {
	if len(gunnerIDs) == 0 {
		return nil, nil
	}

	p, err := g.FindPlayer(playerID)
	if err != nil {
		return nil, err
	}

	if !p.Inventory.Has(resources.Rocket, len(gunnerIDs)) {
		return nil, errors.New("недостаточно ракет на складе")
	}

	var targetStation string

	for _, opponent := range g.Players {
		if opponent.ID != playerID {
			targetStation = opponent.ID
			break
		}
	}

	if targetStation == "" {
		return nil, errors.New("целевая станция не найдена")
	}

	usedIDs := make(map[string]struct{}, len(g.Rockets)+len(gunnerIDs))

	for _, existing := range g.Rockets {
		usedIDs[existing.ID] = struct{}{}
	}

	selected := make(map[string]struct{}, len(gunnerIDs))
	rockets := make([]rocket.Rocket, 0, len(gunnerIDs))

	for _, gunnerID := range gunnerIDs {
		if gunnerID == "" {
			return nil, errors.New("ID наводчика не может быть пустым")
		}

		if _, exists := selected[gunnerID]; exists {
			return nil, errors.New("один наводчик не может быть выбран несколько раз")
		}

		selected[gunnerID] = struct{}{}

		gunner, err := g.FindGunner(playerID, gunnerID)
		if err != nil {
			return nil, err
		}

		rocketID := nextRocketID(usedIDs)
		usedIDs[rocketID] = struct{}{}

		newRocket, err := rocket.NewRocket(
			rocketID,
			playerID,
			playerID,
			targetStation,
			gunner.Position.Position,
		)
		if err != nil {
			return nil, err
		}

		if err := newRocket.Launch(); err != nil {
			return nil, err
		}

		rockets = append(rockets, newRocket)
	}

	return rockets, nil
}

// nextRocketID генерирует свободный идентификатор ракеты.
func nextRocketID(usedIDs map[string]struct{}) string {
	for number := 1; ; number++ {
		id := fmt.Sprintf("rocket-%d", number)

		if _, exists := usedIDs[id]; !exists {
			return id
		}
	}
}

// StartProduction запускает производство ресурсов в указанном отсеке.
func (g *Game) StartProduction(
	playerID string,
	taskID string,
	compartmentID string,
	resource resources.ResourceType,
	amount int,
	requiredTurns int,
) error {
	if err := g.CheckTurn(playerID); err != nil {
		return err
	}

	if !g.TurnManager.Turn.DiceRolled {
		return errors.New("сначала необходимо бросить кубик")
	}

	if g.TurnManager.Turn.ActionUsed {
		return errors.New("действие уже использовано")
	}

	p, err := g.FindPlayer(playerID)
	if err != nil {
		return err
	}

	if taskID == "" {
		return errors.New("ID задачи не может быть пустым")
	}

	if compartmentID == "" {
		return errors.New("ID производственного отсека не может быть пустым")
	}

	compartment, err := p.Station.FindCompartment(compartmentID)
	if err != nil {
		return err
	}

	if compartment.Type != board.CompartmentProduction {
		return errors.New("отсек не предназначен для производства")
	}

	if compartment.Damaged {
		return errors.New("производственный отсек повреждён")
	}

	for _, task := range p.ProductionTasks {
		if task.ID == taskID {
			return errors.New("задача с таким ID уже существует")
		}
	}

	task, err := resources.NewProductionTask(
		taskID,
		resource,
		amount,
		requiredTurns,
	)
	if err != nil {
		return err
	}

	task.CompartmentID = compartmentID

	p.ProductionTasks = append(p.ProductionTasks, task)

	return g.TurnManager.UseAction(playerID)
}

// CollectProduction получает готовые ресурсы.
func (g *Game) CollectProduction(
	playerID string,
	taskID string,
) error {
	if err := g.CheckTurn(playerID); err != nil {
		return err
	}

	if !g.TurnManager.Turn.DiceRolled {
		return errors.New("сначала необходимо бросить кубик")
	}

	if g.TurnManager.Turn.ActionUsed {
		return errors.New("действие уже использовано")
	}

	p, err := g.FindPlayer(playerID)
	if err != nil {
		return err
	}

	for i := range p.ProductionTasks {
		task := &p.ProductionTasks[i]

		if task.ID == taskID {
			if err := task.Collect(&p.Inventory); err != nil {
				return err
			}

			return g.TurnManager.UseAction(playerID)
		}
	}

	return errors.New("задача добычи не найдена")
}

// LaunchRocket запускает ракету.
func (g *Game) LaunchRocket(
	playerID string,
	rocketID string,
	gunnerID string,
	targetStation string,
	distance int,
	speed int,
) error {
	if g.TurnManager == nil {
		return errors.New("менеджер ходов не инициализирован")
	}

	if g.TurnManager.Turn.CurrentPlayerID != playerID {
		return errors.New("сейчас не ход этого игрока")
	}

	if !g.TurnManager.Turn.DiceRolled {
		return errors.New("сначала нужно бросить кубик")
	}

	if g.TurnManager.Turn.ActionUsed {
		return errors.New("действие в этом ходу уже использовано")
	}

	for _, existing := range g.Rockets {
		if existing.ID == rocketID {
			return errors.New("ракета с таким ID уже существует")
		}
	}

	gunner, err := g.FindGunner(playerID, gunnerID)
	if err != nil {
		return err
	}

	var targetPlayerExists bool

	for _, p := range g.Players {
		if p.ID == targetStation {
			targetPlayerExists = true
			break
		}
	}

	if !targetPlayerExists || targetStation == playerID {
		return errors.New("целевая станция не найдена")
	}

	newRocket, err := rocket.NewRocket(
		rocketID,
		playerID,
		playerID,
		targetStation,
		gunner.Position.Position,
	)
	if err != nil {
		return err
	}

	if err := newRocket.Launch(); err != nil {
		return err
	}

	if err := g.TurnManager.UseAction(playerID); err != nil {
		return err
	}

	g.Rockets = append(g.Rockets, newRocket)

	return nil
}

// AdvanceProcesses обрабатывает игровые процессы в конце хода.
func (g *Game) AdvanceProcesses() {
	// Продвижение ракет.
	if g.TurnManager != nil && g.TurnManager.Turn.DiceRolled {
		diceResult := g.TurnManager.Turn.DiceResult
		g.advanceRockets(diceResult)
	}

	// Продвижение добычи ресурсов.
	for i := range g.Players {
		for j := range g.Players[i].ProductionTasks {
			task := &g.Players[i].ProductionTasks[j]

			if !task.Completed {
				_ = task.AdvanceTurn()
			}
		}
	}

	// Продвижение ремонта отсеков.
	g.AdvanceRepairs()
}

// EndTurn завершает ход игрока.
func (g *Game) EndTurn(playerID string) error {
	if err := g.CheckTurn(playerID); err != nil {
		return err
	}

	if !g.TurnManager.Turn.DiceRolled {
		return errors.New("сначала необходимо бросить кубик")
	}

	if !g.TurnManager.Turn.ActionUsed {
		return errors.New("необходимо выполнить основное действие")
	}

	g.AdvanceProcesses()

	return g.TurnManager.EndTurn(playerID)
}
