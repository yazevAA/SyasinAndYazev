package room

import (
	"fmt"
	"septikon-online/internal/board"
	"septikon-online/internal/game"
	"septikon-online/internal/resources"
	"septikon-online/internal/robot"
	"septikon-online/internal/rocket"
	"sync"
	"testing"
)

func TestRoomCreation(t *testing.T) {
	manager := NewManager()

	createdRoom, err := manager.CreateRoom("player1", "Игрок 1")
	if err != nil {
		t.Fatal(err)
	}

	if createdRoom.Status != RoomWaiting {
		t.Error("комната должна ожидать второго игрока")
	}

	if len(createdRoom.Players) != 1 {
		t.Error("в комнате должен находиться один игрок")
	}

	if createdRoom.Game != nil {
		t.Error("игра не должна быть создана до подключения второго игрока")
	}
}

func TestJoinRoom(t *testing.T) {
	manager := NewManager()

	createdRoom, err := manager.CreateRoom("player1", "Игрок 1")
	if err != nil {
		t.Fatal(err)
	}

	joinedRoom, err := manager.JoinRoom(
		createdRoom.ID,
		"player2",
		"Игрок 2",
	)
	if err != nil {
		t.Fatal(err)
	}

	if joinedRoom.Status != RoomPlaying {
		t.Error("комната должна перейти в состояние игры")
	}

	if len(joinedRoom.Players) != 2 {
		t.Error("в комнате должно быть два игрока")
	}

	if joinedRoom.Game == nil {
		t.Fatal("игровая партия должна быть создана")
	}

	if len(joinedRoom.Game.Players) != 2 {
		t.Error("в игровой партии должно быть два игрока")
	}
}

func TestJoinFullRoom(t *testing.T) {
	manager := NewManager()

	createdRoom, err := manager.CreateRoom("player1", "Игрок 1")
	if err != nil {
		t.Fatal(err)
	}

	_, err = manager.JoinRoom(createdRoom.ID, "player2", "Игрок 2")
	if err != nil {
		t.Fatal(err)
	}

	_, err = manager.JoinRoom(createdRoom.ID, "player3", "Игрок 3")
	if err == nil {
		t.Error("нельзя подключить третьего игрока")
	}
}
func TestGetRoomReturnsIndependentCopy(t *testing.T) {
	manager := NewManager()

	createdRoom, err := manager.CreateRoom("player1", "Игрок 1")
	if err != nil {
		t.Fatal(err)
	}

	_, err = manager.JoinRoom(
		createdRoom.ID,
		"player2",
		"Игрок 2",
	)
	if err != nil {
		t.Fatal(err)
	}

	// Получаем копию комнаты.
	snapshot, err := manager.GetRoom(createdRoom.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Изменяем данные полученной копии.
	snapshot.Players[0].Name = "Изменённое имя"
	snapshot.Game.Players[0].Inventory.Metal = 999
	snapshot.Game.Players[0].Station.Levels[0].Compartments[0].Type =
		board.CompartmentCombat
	snapshot.Game.TurnManager.Turn.Number = 999

	// Повторно получаем комнату из менеджера.
	actual, err := manager.GetRoom(createdRoom.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Проверяем, что оригинальные данные не изменились.
	if actual.Players[0].Name != "Игрок 1" {
		t.Error("изменение копии повлияло на имя игрока в оригинальной комнате")
	}

	if actual.Game.Players[0].Inventory.Metal != 5 {
		t.Error("изменение копии повлияло на ресурсы игрока")
	}

	if actual.Game.Players[0].Station.Levels[0].Compartments[0].Type !=
		board.CompartmentProduction {
		t.Error("изменение копии повлияло на игровое поле")
	}

	if actual.Game.TurnManager.Turn.Number != 1 {
		t.Error("изменение копии повлияло на состояние хода")
	}
}

// Проверяет, что параллельное создание комнат не приводит к дублированию ID.
func TestConcurrentCreateRoom(t *testing.T) {
	manager := NewManager()

	const goroutines = 100

	var wg sync.WaitGroup
	ids := make(chan string, goroutines)
	errorsCh := make(chan error, goroutines)

	for i := 0; i < goroutines; i++ {
		wg.Add(1)

		go func(index int) {
			defer wg.Done()

			createdRoom, err := manager.CreateRoom(
				fmt.Sprintf("player-%d", index),
				fmt.Sprintf("Игрок %d", index),
			)
			if err != nil {
				errorsCh <- err
				return
			}

			ids <- createdRoom.ID
		}(i)
	}

	wg.Wait()
	close(ids)
	close(errorsCh)

	for err := range errorsCh {
		t.Errorf("ошибка создания комнаты: %v", err)
	}

	uniqueIDs := make(map[string]bool)

	for id := range ids {
		if uniqueIDs[id] {
			t.Errorf("обнаружен повторяющийся ID комнаты: %s", id)
		}
		uniqueIDs[id] = true
	}

	if len(uniqueIDs) != goroutines {
		t.Errorf(
			"ожидалось %d уникальных комнат, создано %d",
			goroutines,
			len(uniqueIDs),
		)
	}

	rooms := manager.ListRooms()

	if len(rooms) != goroutines {
		t.Errorf(
			"ожидалось %d комнат в списке, получено %d",
			goroutines,
			len(rooms),
		)
	}
}

// Проверяет, что при одновременном подключении к комнате
// успешно подключается только один второй игрок.
func TestConcurrentJoinRoom(t *testing.T) {
	manager := NewManager()

	createdRoom, err := manager.CreateRoom("player1", "Игрок 1")
	if err != nil {
		t.Fatal(err)
	}

	const attempts = 20

	var wg sync.WaitGroup
	var successCount int
	var mutex sync.Mutex

	for i := 0; i < attempts; i++ {
		wg.Add(1)

		go func(index int) {
			defer wg.Done()

			_, err := manager.JoinRoom(
				createdRoom.ID,
				fmt.Sprintf("player-%d", index+2),
				fmt.Sprintf("Игрок %d", index+2),
			)

			if err == nil {
				mutex.Lock()
				successCount++
				mutex.Unlock()
			}
		}(i)
	}

	wg.Wait()

	if successCount != 1 {
		t.Errorf(
			"ожидалось ровно одно успешное подключение, получено %d",
			successCount,
		)
	}

	actualRoom, err := manager.GetRoom(createdRoom.ID)
	if err != nil {
		t.Fatal(err)
	}

	if actualRoom.Status != RoomPlaying {
		t.Error("комната должна находиться в состоянии игры")
	}

	if len(actualRoom.Players) != MaxPlayers {
		t.Errorf(
			"ожидалось %d игрока, получено %d",
			MaxPlayers,
			len(actualRoom.Players),
		)
	}
}

// Проверяет параллельное изменение игры и получение её снимков.
func TestConcurrentGameUpdatesAndSnapshots(t *testing.T) {
	manager := NewManager()

	createdRoom, err := manager.CreateRoom("player1", "Игрок 1")
	if err != nil {
		t.Fatal(err)
	}

	_, err = manager.JoinRoom(
		createdRoom.ID,
		"player2",
		"Игрок 2",
	)
	if err != nil {
		t.Fatal(err)
	}

	const (
		writers             = 4
		updatesPerGoroutine = 100
		readers             = 4
	)

	var wg sync.WaitGroup
	errorsCh := make(chan error, writers*updatesPerGoroutine+readers*100)

	// Несколько горутин одновременно изменяют игровые ресурсы.
	for i := 0; i < writers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < updatesPerGoroutine; j++ {
				err := manager.UpdateGame(createdRoom.ID, func(g *game.Game) error {
					player, err := g.FindPlayer("player1")
					if err != nil {
						return err
					}

					player.Inventory.Metal++
					return nil
				})

				if err != nil {
					errorsCh <- err
					return
				}
			}
		}()
	}

	// Другие горутины одновременно получают снимки комнаты.
	for i := 0; i < readers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < 100; j++ {
				if _, err := manager.GetRoom(createdRoom.ID); err != nil {
					errorsCh <- err
					return
				}

				manager.ListRooms()
			}
		}()
	}

	wg.Wait()
	close(errorsCh)

	for err := range errorsCh {
		t.Errorf("ошибка конкурентной операции: %v", err)
	}

	// Проверяем, что все изменения были учтены.
	actualRoom, err := manager.GetRoom(createdRoom.ID)
	if err != nil {
		t.Fatal(err)
	}

	expectedMetal := 5 + writers*updatesPerGoroutine
	actualMetal := actualRoom.Game.Players[0].Inventory.Metal

	if actualMetal != expectedMetal {
		t.Errorf(
			"ожидалось %d металла, получено %d",
			expectedMetal,
			actualMetal,
		)
	}
}

// Проверяет независимость всех основных вложенных данных игровой партии.
func TestGetRoomDeepCopyAllGameData(t *testing.T) {
	manager := NewManager()

	createdRoom, err := manager.CreateRoom("player1", "Игрок 1")
	if err != nil {
		t.Fatal(err)
	}

	_, err = manager.JoinRoom(
		createdRoom.ID,
		"player2",
		"Игрок 2",
	)
	if err != nil {
		t.Fatal(err)
	}

	// Подготавливаем игровые данные в оригинальной партии.
	err = manager.UpdateGame(createdRoom.ID, func(g *game.Game) error {
		player, err := g.FindPlayer("player1")
		if err != nil {
			return err
		}

		// Робот.
		player.Robots = append(player.Robots, robot.Robot{
			ID:      "robot1",
			OwnerID: "player1",
			Active:  true,
		})

		// Задача производства.
		player.ProductionTasks = append(
			player.ProductionTasks,
			resources.ProductionTask{
				ID:             "production1",
				CompartmentID:  "L1-C1",
				Amount:         10,
				RequiredTurns:  3,
				RemainingTurns: 2,
			},
		)

		// Ракета.
		g.Rockets = append(g.Rockets, rocket.Rocket{
			ID:            "rocket1",
			OwnerID:       "player1",
			SourceStation: "player1",
			TargetStation: "player2",
			SpacePosition: board.SpacePosition{
				Lane: 5,
				Step: 3,
			},
			Status: rocket.RocketFlying,
		})

		// Задача ремонта.
		g.Repairs = append(g.Repairs, game.RepairTask{
			ID:             "repair1",
			OwnerID:        "player1",
			CompartmentID:  "L1-C1",
			RemainingTurns: 2,
		})

		// Изменяем состояние отсека.
		player.Station.Levels[0].Compartments[0].Damaged = true

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// Получаем независимую копию комнаты.
	snapshot, err := manager.GetRoom(createdRoom.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Изменяем данные копии.
	snapshot.Game.Players[0].Robots[0].Active = false

	snapshot.Game.Players[0].ProductionTasks[0].Amount = 999

	snapshot.Game.Players[0].Station.Levels[0].Compartments[0].Damaged = false

	snapshot.Game.Rockets[0].SpacePosition.Step = 999

	snapshot.Game.Repairs[0].RemainingTurns = 999

	snapshot.Game.TurnManager.PlayerIDs[0] = "changed-player"
	snapshot.Game.TurnManager.Turn.Number = 999

	// Повторно получаем оригинальную игровую партию.
	actual, err := manager.GetRoom(createdRoom.ID)
	if err != nil {
		t.Fatal(err)
	}

	player := actual.Game.Players[0]

	// Проверяем независимость роботов.
	if !player.Robots[0].Active {
		t.Error("изменение копии повлияло на состояние робота")
	}

	// Проверяем независимость задач производства.
	if player.ProductionTasks[0].Amount != 10 {
		t.Error("изменение копии повлияло на задачу производства")
	}

	// Проверяем независимость отсеков станции.
	if !player.Station.Levels[0].Compartments[0].Damaged {
		t.Error("изменение копии повлияло на состояние отсека")
	}

	// Проверяем независимость ракет.
	if actual.Game.Rockets[0].SpacePosition.Step != 3 {
		t.Error("изменение копии повлияло на ракету")
	}

	// Проверяем независимость задач ремонта.
	if actual.Game.Repairs[0].RemainingTurns != 2 {
		t.Error("изменение копии повлияло на задачу ремонта")
	}

	// Проверяем независимость списка игроков менеджера ходов.
	if actual.Game.TurnManager.PlayerIDs[0] != "player1" {
		t.Error("изменение копии повлияло на список игроков")
	}

	// Проверяем независимость состояния текущего хода.
	if actual.Game.TurnManager.Turn.Number != 1 {
		t.Error("изменение копии повлияло на номер хода")
	}
}
