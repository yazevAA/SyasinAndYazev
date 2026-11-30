package board

import (
	"errors"
	"fmt"
	"testing"
)

func TestNewBoard(t *testing.T) {
	b := NewBoard()

	if len(b.Levels) != UndergroundLevels {
		t.Fatalf("ожидалось %d уровней, получено %d",
			UndergroundLevels, len(b.Levels))
	}

	if b.Surface.Level != LevelCount {
		t.Fatalf("ожидался уровень поверхности %d", LevelCount)
	}

	for _, level := range b.Levels {
		if len(level.Compartments) != CompartmentsPerLevel {
			t.Errorf("уровень %d содержит неправильное количество отсеков",
				level.Number)
		}

		for _, compartment := range level.Compartments {
			if compartment.Type != CompartmentUnknown {
				t.Errorf("отсек %s должен иметь тип unknown",
					compartment.ID)
			}

			if compartment.Damaged {
				t.Errorf("новый отсек %s не должен быть повреждён",
					compartment.ID)
			}
		}
	}
}
func TestNewConfiguredBoard(t *testing.T) {
	b, err := NewConfiguredBoard()
	if err != nil {
		t.Fatalf("не удалось создать настроенную доску: %v", err)
	}

	if err := b.Validate(); err != nil {
		t.Fatalf("настроенная доска не прошла проверку: %v", err)
	}

	if len(b.Levels) != UndergroundLevels {
		t.Fatalf("ожидалось %d уровней, получено %d",
			UndergroundLevels, len(b.Levels))
	}

	if b.Surface.Level != LevelCount {
		t.Fatalf("ожидалась поверхность на уровне %d", LevelCount)
	}
}

func TestNewConfiguredBoardStorageCount(t *testing.T) {
	board, err := NewConfiguredBoard()
	if err != nil {
		t.Fatal(err)
	}

	const expectedStorageCount = 80

	if len(board.Storages) != expectedStorageCount {
		t.Fatalf(
			"ожидалось %d складов, получено %d",
			expectedStorageCount,
			len(board.Storages),
		)
	}

	for _, storage := range board.Storages {
		if len(storage.Cells) != StorageCellCount {
			t.Errorf(
				"склад %s должен содержать %d ячеек, получено %d",
				storage.CompartmentID,
				StorageCellCount,
				len(storage.Cells),
			)
		}
	}
}

func TestNewConfiguredBoardStorageResources(t *testing.T) {
	board, err := NewConfiguredBoard()
	if err != nil {
		t.Fatal(err)
	}

	expectedResources := map[int][2]StoredResourceType{
		6: {StoredResourceOxygen, StoredResourceBiomass},
		5: {StoredResourceRocket, StoredResourceBiodrone},
		4: {StoredResourceMetal, StoredResourceUranium},
		3: {StoredResourceEnergy, StoredResourceEnergy},
	}

	for levelNumber, resources := range expectedResources {
		for position := 1; position <= CompartmentsPerLevel; position++ {
			if position == 11 {
				continue
			}

			compartmentID := fmt.Sprintf("L%d-C%d", levelNumber, position)

			compartment, err := board.FindCompartment(compartmentID)
			if err != nil {
				t.Fatal(err)
			}

			expectedResource := resources[0]
			if position > 11 {
				expectedResource = resources[1]
			}

			if compartment.Type != CompartmentStorage {
				t.Errorf(
					"отсек %s должен быть складским",
					compartmentID,
				)
			}

			if compartment.ResourceType != expectedResource {
				t.Errorf(
					"отсек %s: ожидался ресурс %s, получен %s",
					compartmentID,
					expectedResource,
					compartment.ResourceType,
				)
			}
		}
	}
}

func TestNewConfiguredBoardCentralPassages(t *testing.T) {
	board, err := NewConfiguredBoard()
	if err != nil {
		t.Fatal(err)
	}

	for levelNumber := 3; levelNumber <= 6; levelNumber++ {
		compartmentID := fmt.Sprintf("L%d-C11", levelNumber)

		compartment, err := board.FindCompartment(compartmentID)
		if err != nil {
			t.Fatal(err)
		}

		if compartment.Type != CompartmentPassage {
			t.Errorf(
				"отсек %s должен быть центральной шахтой",
				compartmentID,
			)
		}
	}
}

func TestNewConfiguredBoardOtherLevelsRemainUnconfigured(t *testing.T) {
	board, err := NewConfiguredBoard()
	if err != nil {
		t.Fatal(err)
	}

	for _, level := range board.Levels {
		switch {
		case level.Number >= 1 && level.Number <= 2:
			for _, compartment := range level.Compartments {
				if compartment.Type != CompartmentProduction {
					t.Errorf(
						"отсек %s: ожидался тип %s, получен %s",
						compartment.ID,
						CompartmentProduction,
						compartment.Type,
					)
				}
			}

		case level.Number >= 3 && level.Number <= 6:
			// Эти уровни проверяются отдельными тестами.

		case level.Number >= 7 && level.Number <= 8:
			for _, compartment := range level.Compartments {
				expectedType := CompartmentCombat

				if (level.Number == 7 &&
					(compartment.Position == 5 || compartment.Position == 12)) ||
					(level.Number == 8 &&
						(compartment.Position == 11 || compartment.Position == 17)) {
					expectedType = CompartmentRocket
				}

				if compartment.Type != expectedType {
					t.Errorf(
						"отсек %s: ожидался тип %s, получен %s",
						compartment.ID,
						expectedType,
						compartment.Type,
					)
				}
			}

		default:
			t.Errorf("неожиданный номер подземного уровня: %d", level.Number)
		}
	}

	if len(board.Storages) != 80 {
		t.Errorf(
			"ожидалось 80 складов, получено %d",
			len(board.Storages),
		)
	}
}

func TestSetCompartmentType(t *testing.T) {
	b := NewBoard()

	err := b.SetCompartmentType("L1-C1", CompartmentProduction)
	if err != nil {
		t.Fatalf("не удалось настроить отсек: %v", err)
	}

	compartment, err := b.FindCompartment("L1-C1")
	if err != nil {
		t.Fatal(err)
	}

	if compartment.Type != CompartmentProduction {
		t.Errorf("ожидался тип production, получен %s", compartment.Type)
	}
}

func TestSetInvalidCompartmentType(t *testing.T) {
	b := NewBoard()

	err := b.SetCompartmentType("L1-C1", CompartmentType("invalid"))

	if !errors.Is(err, ErrInvalidCompartmentType) {
		t.Errorf("ожидалась ошибка ErrInvalidCompartmentType, получено %v", err)
	}
}

func TestFindCompartmentNotFound(t *testing.T) {
	b := NewBoard()

	_, err := b.FindCompartment("L99-C99")

	if !errors.Is(err, ErrCompartmentNotFound) {
		t.Errorf("ожидалась ошибка ErrCompartmentNotFound, получено %v", err)
	}
}

func TestCompartmentOperational(t *testing.T) {
	b := NewBoard()

	// Не настроенный отсек недоступен.
	operational, err := b.IsCompartmentOperational("L1-C1")
	if err != nil {
		t.Fatal(err)
	}

	if operational {
		t.Error("отсек unknown не должен быть доступен")
	}

	// Настроенный и неповреждённый отсек доступен.
	err = b.SetCompartmentType("L1-C1", CompartmentEnergy)
	if err != nil {
		t.Fatal(err)
	}

	operational, err = b.IsCompartmentOperational("L1-C1")
	if err != nil {
		t.Fatal(err)
	}

	if !operational {
		t.Error("исправный настроенный отсек должен быть доступен")
	}

	// Повреждённый отсек недоступен.
	err = b.DamageCompartment("L1-C1")
	if err != nil {
		t.Fatal(err)
	}

	operational, err = b.IsCompartmentOperational("L1-C1")
	if err != nil {
		t.Fatal(err)
	}

	if operational {
		t.Error("повреждённый отсек не должен быть доступен")
	}
}

func TestRepairCompartment(t *testing.T) {
	b := NewBoard()

	b.SetCompartmentType("L1-C1", CompartmentProduction)
	b.DamageCompartment("L1-C1")

	err := b.RepairCompartment("L1-C1")
	if err != nil {
		t.Fatal(err)
	}

	operational, err := b.IsCompartmentOperational("L1-C1")
	if err != nil {
		t.Fatal(err)
	}

	if !operational {
		t.Error("отсек должен стать доступным после ремонта")
	}
}

func TestValidateBoard(t *testing.T) {
	b := NewBoard()

	if err := b.Validate(); err != nil {
		t.Fatalf("новая станция должна быть корректной: %v", err)
	}

	b.Levels[0].Compartments[0].Type = CompartmentType("invalid")

	if err := b.Validate(); !errors.Is(err, ErrInvalidCompartmentType) {
		t.Errorf("ожидалась ошибка недопустимого типа отсека, получено %v", err)
	}
}
func TestSetCompartmentResource(t *testing.T) {
	b := NewBoard()

	if err := b.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	if err := b.SetCompartmentResource("L1-C1", StoredResourceOxygen); err != nil {
		t.Fatal(err)
	}

	compartment, err := b.FindCompartment("L1-C1")
	if err != nil {
		t.Fatal(err)
	}

	if compartment.ResourceType != StoredResourceOxygen {
		t.Errorf("ожидался oxygen, получен %s", compartment.ResourceType)
	}
}

func TestSetResourceToNonStorage(t *testing.T) {
	b := NewBoard()

	if err := b.SetCompartmentType("L1-C1", CompartmentProduction); err != nil {
		t.Fatal(err)
	}

	if err := b.SetCompartmentResource("L1-C1", StoredResourceOxygen); err == nil {
		t.Error("ожидалась ошибка при назначении ресурса не складскому отсеку")
	}
}

func TestSetInvalidCompartmentResource(t *testing.T) {
	b := NewBoard()

	if err := b.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	if err := b.SetCompartmentResource("L1-C1", StoredResourceType("invalid")); err == nil {
		t.Error("ожидалась ошибка для неизвестного ресурса")
	}
}

func TestValidateInvalidStoredResource(t *testing.T) {
	b := NewBoard()

	b.Levels[0].Compartments[0].ResourceType = StoredResourceOxygen

	if err := b.Validate(); err == nil {
		t.Error("ожидалась ошибка: ресурс назначен не складскому отсеку")
	}
}

func TestNewStorage(t *testing.T) {
	storage, err := NewStorage("L4-C10", StoredResourceMetal)
	if err != nil {
		t.Fatalf("не удалось создать склад: %v", err)
	}

	if storage.CompartmentID != "L4-C10" {
		t.Errorf("неверный ID складского отсека: %s", storage.CompartmentID)
	}

	if storage.ResourceType != StoredResourceMetal {
		t.Errorf("неверный тип ресурса: %s", storage.ResourceType)
	}

	if len(storage.Cells) != StorageCellCount {
		t.Fatalf("ожидалось %d ячеек, получено %d",
			StorageCellCount, len(storage.Cells))
	}

	for i, cell := range storage.Cells {
		if cell.Position != i+1 {
			t.Errorf("ожидалась позиция %d, получена %d",
				i+1, cell.Position)
		}

		if cell.Filled || cell.Damaged {
			t.Errorf("новая ячейка %d должна быть пустой и неповреждённой",
				cell.Position)
		}
	}
}
func TestStorageAddResource(t *testing.T) {
	storage, err := NewStorage("L4-C10", StoredResourceMetal)
	if err != nil {
		t.Fatalf("не удалось создать склад: %v", err)
	}

	if err := storage.AddResource(); err != nil {
		t.Fatalf("не удалось добавить ресурс: %v", err)
	}

	if storage.Cells[StorageCellCount-1].Filled != true {
		t.Error("ресурс должен находиться в самой дальней ячейке")
	}

	if storage.Cells[0].Filled {
		t.Error("ближайшая ячейка должна оставаться пустой")
	}
}

func TestStorageAddResourceToFullStorage(t *testing.T) {
	storage, err := NewStorage("L4-C10", StoredResourceMetal)
	if err != nil {
		t.Fatalf("не удалось создать склад: %v", err)
	}

	for i := 0; i < StorageCellCount; i++ {
		if err := storage.AddResource(); err != nil {
			t.Fatalf("ошибка заполнения склада на шаге %d: %v", i+1, err)
		}
	}

	if err := storage.AddResource(); err == nil {
		t.Error("ожидалась ошибка при добавлении ресурса в полный склад")
	}
}
func TestStorageRemoveResource(t *testing.T) {
	storage, err := NewStorage("L4-C10", StoredResourceMetal)
	if err != nil {
		t.Fatalf("не удалось создать склад: %v", err)
	}

	if err := storage.AddResource(); err != nil {
		t.Fatalf("не удалось добавить ресурс: %v", err)
	}

	if err := storage.RemoveResource(); err != nil {
		t.Fatalf("не удалось извлечь ресурс: %v", err)
	}

	for _, cell := range storage.Cells {
		if cell.Filled {
			t.Errorf("ячейка %d должна быть пустой", cell.Position)
		}
	}
}

func TestStorageRemoveResourceFromEmptyStorage(t *testing.T) {
	storage, err := NewStorage("L4-C10", StoredResourceMetal)
	if err != nil {
		t.Fatalf("не удалось создать склад: %v", err)
	}

	if err := storage.RemoveResource(); err == nil {
		t.Error("ожидалась ошибка при извлечении из пустого склада")
	}
}
func TestStorageIsOperationalWithoutDamage(t *testing.T) {
	storage, err := NewStorage("L4-C10", StoredResourceMetal)
	if err != nil {
		t.Fatal(err)
	}

	if !storage.IsOperational() {
		t.Error("новый склад должен быть доступен")
	}
}

func TestStorageIsBlockedByDamage(t *testing.T) {
	storage, err := NewStorage("L4-C10", StoredResourceMetal)
	if err != nil {
		t.Fatal(err)
	}

	storage.Cells[5].Damaged = true

	if storage.IsOperational() {
		t.Error("склад должен быть заблокирован")
	}
}

func TestStorageRemainsOperationalWithResourceBeforeDamage(t *testing.T) {
	storage, err := NewStorage("L4-C10", StoredResourceMetal)
	if err != nil {
		t.Fatal(err)
	}

	storage.Cells[0].Filled = true

	storage.Cells[5].Damaged = true

	if !storage.IsOperational() {
		t.Error("склад должен оставаться доступным, если перед повреждением есть ресурс")
	}
}
func TestStorageCannotAddResourceWhenBlocked(t *testing.T) {
	storage, err := NewStorage("L4-C10", StoredResourceMetal)
	if err != nil {
		t.Fatal(err)
	}

	storage.Cells[5].Damaged = true

	if err := storage.AddResource(); err == nil {
		t.Error("ожидалась ошибка при добавлении ресурса в заблокированный склад")
	}
}

func TestStorageCannotRemoveResourceWhenBlocked(t *testing.T) {
	storage, err := NewStorage("L4-C10", StoredResourceMetal)
	if err != nil {
		t.Fatal(err)
	}

	storage.Cells[5].Damaged = true

	if err := storage.RemoveResource(); err == nil {
		t.Error("ожидалась ошибка при извлечении ресурса из заблокированного склада")
	}
}
func TestStorageValidate(t *testing.T) {
	storage, err := NewStorage("storage-1", StoredResourceMetal)
	if err != nil {
		t.Fatalf("не удалось создать склад: %v", err)
	}

	if err := storage.Validate(); err != nil {
		t.Fatalf("корректный склад не прошёл проверку: %v", err)
	}
}

func TestStorageValidateInvalidCompartmentID(t *testing.T) {
	storage, _ := NewStorage("storage-1", StoredResourceMetal)
	storage.CompartmentID = ""

	if err := storage.Validate(); err == nil {
		t.Fatal("ожидалась ошибка при пустом ID отсека")
	}
}

func TestStorageValidateInvalidResourceType(t *testing.T) {
	storage, _ := NewStorage("storage-1", StoredResourceMetal)
	storage.ResourceType = "invalid"

	if err := storage.Validate(); err == nil {
		t.Fatal("ожидалась ошибка при недопустимом типе ресурса")
	}
}

func TestStorageValidateInvalidCellCount(t *testing.T) {
	storage, _ := NewStorage("storage-1", StoredResourceMetal)
	storage.Cells = storage.Cells[:5]

	if err := storage.Validate(); err == nil {
		t.Fatal("ожидалась ошибка при неправильном количестве ячеек")
	}
}

func TestStorageValidateInvalidCellPosition(t *testing.T) {
	storage, _ := NewStorage("storage-1", StoredResourceMetal)
	storage.Cells[4].Position = 99

	if err := storage.Validate(); err == nil {
		t.Fatal("ожидалась ошибка при неправильной позиции ячейки")
	}
}
func TestStorageIsBlockedByEnemyBiodrone(t *testing.T) {
	storage, err := NewStorage("storage-1", StoredResourceMetal)
	if err != nil {
		t.Fatal(err)
	}

	storage.Cells[5].EnemyBiodrone = true

	if storage.IsOperational() {
		t.Fatal("склад должен быть заблокирован вражеским биодроном")
	}
}

func TestStorageRemainsOperationalWithResourceBeforeEnemyBiodrone(t *testing.T) {
	storage, err := NewStorage("storage-1", StoredResourceMetal)
	if err != nil {
		t.Fatal(err)
	}

	storage.Cells[0].Filled = true
	storage.Cells[5].EnemyBiodrone = true

	if !storage.IsOperational() {
		t.Fatal("склад должен работать, если до ячейки с биодроном есть заполненная ячейка")
	}
}

func TestStorageCannotAddResourceWhenBlockedByEnemyBiodrone(t *testing.T) {
	storage, err := NewStorage("storage-1", StoredResourceMetal)
	if err != nil {
		t.Fatal(err)
	}

	storage.Cells[5].EnemyBiodrone = true

	if err := storage.AddResource(); err == nil {
		t.Fatal("добавление ресурса в заблокированный склад должно завершиться ошибкой")
	}
}
func TestSetCompartmentResourceCreatesStorage(t *testing.T) {
	board := NewBoard()

	err := board.SetCompartmentType("L1-C1", CompartmentStorage)
	if err != nil {
		t.Fatal(err)
	}

	err = board.SetCompartmentResource("L1-C1", StoredResourceMetal)
	if err != nil {
		t.Fatalf("не удалось назначить ресурс: %v", err)
	}

	if len(board.Storages) != 1 {
		t.Fatalf("ожидался один склад, получено %d", len(board.Storages))
	}

	storage := board.Storages[0]

	if storage.CompartmentID != "L1-C1" {
		t.Fatalf("неверный ID склада: %s", storage.CompartmentID)
	}

	if storage.ResourceType != StoredResourceMetal {
		t.Fatal("неверный тип ресурса склада")
	}

	if len(storage.Cells) != StorageCellCount {
		t.Fatalf("ожидалось %d ячеек, получено %d", StorageCellCount, len(storage.Cells))
	}
}

func TestSetCompartmentResourceDoesNotCreateDuplicateStorage(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ {
		if err := board.SetCompartmentResource("L1-C1", StoredResourceMetal); err != nil {
			t.Fatal(err)
		}
	}

	if len(board.Storages) != 1 {
		t.Fatalf("ожидался один склад, получено %d", len(board.Storages))
	}
}

func TestSetCompartmentResourceRejectsDifferentResource(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	if err := board.SetCompartmentResource("L1-C1", StoredResourceMetal); err != nil {
		t.Fatal(err)
	}

	err := board.SetCompartmentResource("L1-C1", StoredResourceUranium)
	if err == nil {
		t.Fatal("ожидалась ошибка при попытке изменить ресурс склада")
	}

	if len(board.Storages) != 1 {
		t.Fatal("не должно создаваться дополнительных складов")
	}
}
func TestFindStorage(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	if err := board.SetCompartmentResource("L1-C1", StoredResourceMetal); err != nil {
		t.Fatal(err)
	}

	storage, err := board.FindStorage("L1-C1")
	if err != nil {
		t.Fatalf("не удалось найти склад: %v", err)
	}

	if storage.CompartmentID != "L1-C1" {
		t.Fatalf("найден неправильный склад: %s", storage.CompartmentID)
	}
}

func TestFindStorageNotFound(t *testing.T) {
	board := NewBoard()

	_, err := board.FindStorage("L1-C1")
	if err == nil {
		t.Fatal("ожидалась ошибка при поиске несуществующего склада")
	}
}

func TestFindStorageChangesBoardStorage(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	if err := board.SetCompartmentResource("L1-C1", StoredResourceMetal); err != nil {
		t.Fatal(err)
	}

	storage, err := board.FindStorage("L1-C1")
	if err != nil {
		t.Fatal(err)
	}

	if err := storage.AddResource(); err != nil {
		t.Fatalf("не удалось добавить ресурс: %v", err)
	}

	if !board.Storages[0].Cells[9].Filled {
		t.Fatal("изменения склада не сохранились в Board")
	}
}
func TestBoardValidateWithStorage(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	if err := board.SetCompartmentResource("L1-C1", StoredResourceMetal); err != nil {
		t.Fatal(err)
	}

	if err := board.Validate(); err != nil {
		t.Fatalf("корректная станция со складом не прошла проверку: %v", err)
	}
}

func TestBoardValidateRejectsStorageWithInvalidCompartment(t *testing.T) {
	board := NewBoard()

	storage, err := NewStorage("L1-C1", StoredResourceMetal)
	if err != nil {
		t.Fatal(err)
	}

	board.Storages = append(board.Storages, storage)

	if err := board.Validate(); err == nil {
		t.Fatal("ожидалась ошибка для склада без соответствующего отсека")
	}
}

func TestBoardValidateRejectsStorageWithWrongCompartmentType(t *testing.T) {
	board := NewBoard()

	storage, err := NewStorage("L1-C1", StoredResourceMetal)
	if err != nil {
		t.Fatal(err)
	}

	board.Storages = append(board.Storages, storage)

	if err := board.Validate(); err == nil {
		t.Fatal("ожидалась ошибка для склада, привязанного к нескладскому отсеку")
	}
}

func TestBoardValidateRejectsStorageWithMismatchedResource(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	if err := board.SetCompartmentResource("L1-C1", StoredResourceMetal); err != nil {
		t.Fatal(err)
	}

	board.Storages[0].ResourceType = StoredResourceUranium

	if err := board.Validate(); err == nil {
		t.Fatal("ожидалась ошибка при несовпадении типов ресурсов")
	}
}
func TestBoardAddResourceToStorage(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	if err := board.SetCompartmentResource("L1-C1", StoredResourceMetal); err != nil {
		t.Fatal(err)
	}

	if err := board.AddResourceToStorage("L1-C1"); err != nil {
		t.Fatalf("не удалось добавить ресурс: %v", err)
	}

	storage, err := board.FindStorage("L1-C1")
	if err != nil {
		t.Fatal(err)
	}

	if !storage.Cells[9].Filled {
		t.Fatal("ресурс должен находиться в самой дальней ячейке")
	}
}

func TestBoardAddResourceToStorageNotFound(t *testing.T) {
	board := NewBoard()

	if err := board.AddResourceToStorage("L1-C1"); err == nil {
		t.Fatal("ожидалась ошибка при добавлении ресурса в несуществующий склад")
	}
}

func TestBoardAddResourceToBlockedStorage(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	if err := board.SetCompartmentResource("L1-C1", StoredResourceMetal); err != nil {
		t.Fatal(err)
	}

	storage, err := board.FindStorage("L1-C1")
	if err != nil {
		t.Fatal(err)
	}

	storage.Cells[5].Damaged = true

	if err := board.AddResourceToStorage("L1-C1"); err == nil {
		t.Fatal("ожидалась ошибка при добавлении ресурса в заблокированный склад")
	}
}
func TestBoardRemoveResourceFromStorage(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	if err := board.SetCompartmentResource("L1-C1", StoredResourceMetal); err != nil {
		t.Fatal(err)
	}

	if err := board.AddResourceToStorage("L1-C1"); err != nil {
		t.Fatal(err)
	}

	if err := board.RemoveResourceFromStorage("L1-C1"); err != nil {
		t.Fatalf("не удалось извлечь ресурс: %v", err)
	}

	storage, err := board.FindStorage("L1-C1")
	if err != nil {
		t.Fatal(err)
	}

	for _, cell := range storage.Cells {
		if cell.Filled {
			t.Fatal("после извлечения все ячейки должны быть пустыми")
		}
	}
}

func TestBoardRemoveResourceFromStorageNotFound(t *testing.T) {
	board := NewBoard()

	if err := board.RemoveResourceFromStorage("L1-C1"); err == nil {
		t.Fatal("ожидалась ошибка при извлечении из несуществующего склада")
	}
}

func TestBoardRemoveResourceFromEmptyStorage(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	if err := board.SetCompartmentResource("L1-C1", StoredResourceMetal); err != nil {
		t.Fatal(err)
	}

	if err := board.RemoveResourceFromStorage("L1-C1"); err == nil {
		t.Fatal("ожидалась ошибка при извлечении из пустого склада")
	}
}

func TestBoardRemoveResourceFromBlockedStorage(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	if err := board.SetCompartmentResource("L1-C1", StoredResourceMetal); err != nil {
		t.Fatal(err)
	}

	storage, err := board.FindStorage("L1-C1")
	if err != nil {
		t.Fatal(err)
	}

	storage.Cells[5].Damaged = true

	if err := board.RemoveResourceFromStorage("L1-C1"); err == nil {
		t.Fatal("ожидалась ошибка при извлечении из заблокированного склада")
	}
}
func TestStorageAddResourceSkipsEnemyBiodroneCell(t *testing.T) {
	storage, err := NewStorage("storage-1", StoredResourceMetal)
	if err != nil {
		t.Fatal(err)
	}

	storage.Cells[9].EnemyBiodrone = true
	storage.Cells[0].Filled = true

	if err := storage.AddResource(); err != nil {
		t.Fatal(err)
	}

	if storage.Cells[9].Filled {
		t.Fatal("ресурс не должен помещаться в ячейку с биодроном")
	}

	if !storage.Cells[8].Filled {
		t.Fatal("ресурс должен попасть в ближайшую доступную ячейку")
	}
}

func TestStorageRemoveResourceSkipsEnemyBiodroneCell(t *testing.T) {
	storage, err := NewStorage("storage-1", StoredResourceMetal)
	if err != nil {
		t.Fatal(err)
	}

	storage.Cells[0].Filled = true
	storage.Cells[1].Filled = true
	storage.Cells[1].EnemyBiodrone = true

	if err := storage.RemoveResource(); err != nil {
		t.Fatal(err)
	}

	if storage.Cells[0].Filled {
		t.Fatal("ресурс из ближайшей доступной ячейки должен быть извлечён")
	}

	if !storage.Cells[1].Filled {
		t.Fatal("ресурс в ячейке с биодроном не должен извлекаться")
	}
}
func TestBoardValidateRejectsStorageCompartmentWithoutStorage(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	err := board.Validate()
	if err == nil {
		t.Fatal("ожидалась ошибка: складской отсек не имеет объекта Storage")
	}
}

func TestBoardValidateAcceptsStorageCompartmentWithStorage(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	if err := board.SetCompartmentResource("L1-C1", StoredResourceMetal); err != nil {
		t.Fatal(err)
	}

	if err := board.Validate(); err != nil {
		t.Fatalf("корректный склад не прошёл проверку: %v", err)
	}
}
func TestBoardValidateRejectsDuplicateStorages(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentStorage); err != nil {
		t.Fatal(err)
	}

	if err := board.SetCompartmentResource("L1-C1", StoredResourceMetal); err != nil {
		t.Fatal(err)
	}

	duplicate, err := NewStorage("L1-C1", StoredResourceMetal)
	if err != nil {
		t.Fatal(err)
	}

	board.Storages = append(board.Storages, duplicate)

	if err := board.Validate(); err == nil {
		t.Fatal("ожидалась ошибка при наличии двух складов для одного отсека")
	}
}
func TestIsValidCompartmentKind(t *testing.T) {
	validKinds := []CompartmentKind{
		"",
		KindLichen,
		KindDoubleLichen,
		KindChemicalReactor,
		KindDoubleChemicalReactor,
		KindAirFilter,
		KindBioCollector,
		KindUraniumMine,
		KindAtomicReactor,
		KindHeatGenerator,
		KindFoundry,
		KindDoubleFoundry,
		KindRocketWorkshop,
		KindSensorRoom,
		KindAtomicArmory,
		KindLaser,
		KindLaunchShaft,
		KindThermiteMine,
		KindEnergyShield,
		KindBiodroneCapsule,
		KindEspionage,
		KindSatellite,
		KindInterception,
		KindRepair,
		KindDoubleRepair,
		KindEnergyRepair,
		KindCounterEspionage,
	}

	for _, kind := range validKinds {
		if !IsValidCompartmentKind(kind) {
			t.Errorf("вид модуля %q должен быть допустимым", kind)
		}
	}

	invalidKinds := []CompartmentKind{
		CompartmentKind("invalid"),
		CompartmentKind("drill"),
		CompartmentKind("vibro_cannon"),
		CompartmentKind("explosives"),
		KindAirlock,
	}

	for _, kind := range invalidKinds {
		if IsValidCompartmentKind(kind) {
			t.Errorf("вид %q не должен считаться видом отсека", kind)
		}
	}
}
func TestValidateBoardAcceptsEmptyCompartmentKind(t *testing.T) {
	board := NewBoard()

	if err := board.Validate(); err != nil {
		t.Fatalf("станция с пустыми Kind должна пройти проверку: %v", err)
	}
}
func TestValidateBoardRejectsInvalidCompartmentKind(t *testing.T) {
	board := NewBoard()

	board.Levels[0].Compartments[0].Kind = CompartmentKind("invalid")

	if err := board.Validate(); !errors.Is(err, ErrInvalidBoard) {
		t.Fatalf("ожидалась ошибка ErrInvalidBoard, получено: %v", err)
	}
}

func TestSetCompartmentKind(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentProduction); err != nil {
		t.Fatalf("не удалось назначить тип отсека: %v", err)
	}

	err := board.SetCompartmentKind("L1-C1", KindLichen)
	if err != nil {
		t.Fatalf("не удалось назначить вид модуля: %v", err)
	}

	compartment, err := board.FindCompartment("L1-C1")
	if err != nil {
		t.Fatal(err)
	}

	if compartment.Kind != KindLichen {
		t.Errorf("ожидался KindLichen, получен %s", compartment.Kind)
	}
}

func TestSetInvalidCompartmentKind(t *testing.T) {
	board := NewBoard()

	err := board.SetCompartmentKind("L1-C1", CompartmentKind("invalid"))
	if !errors.Is(err, ErrInvalidBoard) {
		t.Errorf("ожидалась ошибка ErrInvalidBoard, получено: %v", err)
	}
}

func TestSetCompartmentKindNotFound(t *testing.T) {
	board := NewBoard()

	err := board.SetCompartmentKind("L99-C99", KindLichen)
	if !errors.Is(err, ErrCompartmentNotFound) {
		t.Errorf("ожидалась ошибка ErrCompartmentNotFound, получено: %v", err)
	}
}

func TestBoardValidateRejectsNilPassageGraph(t *testing.T) {
	board := NewBoard()
	board.PassageGraph = nil

	err := board.Validate()
	if !errors.Is(err, ErrInvalidBoard) {
		t.Fatalf("ожидалась ошибка ErrInvalidBoard, получено: %v", err)
	}
}

func TestBoardValidateRejectsInvalidSurfacePassageStationPosition(t *testing.T) {
	board := NewBoard()
	board.SurfacePassages[0].Compartment.Position = CompartmentsPerLevel + 1

	err := board.Validate()
	if !errors.Is(err, ErrInvalidBoard) {
		t.Fatalf("ожидалась ошибка ErrInvalidBoard, получено: %v", err)
	}
}

func TestBoardValidateRejectsInvalidSurfacePassageSurfacePosition(t *testing.T) {
	board := NewBoard()
	board.SurfacePassages[0].Surface.Position = CompartmentsPerLevel + 1

	err := board.Validate()
	if !errors.Is(err, ErrInvalidBoard) {
		t.Fatalf("ожидалась ошибка ErrInvalidBoard, получено: %v", err)
	}
}

func TestBoardValidateRejectsDuplicateSurfacePassage(t *testing.T) {
	board := NewBoard()
	board.SurfacePassages = append(
		board.SurfacePassages,
		board.SurfacePassages[0],
	)

	err := board.Validate()
	if !errors.Is(err, ErrInvalidBoard) {
		t.Fatalf("ожидалась ошибка ErrInvalidBoard, получено: %v", err)
	}
}

// Проверка совместимости типов отсеков и модулей.
func TestCompartmentKindCompatibility(t *testing.T) {
	tests := []struct {
		name            string
		compartmentType CompartmentType
		kind            CompartmentKind
		want            bool
	}{
		{
			name:            "производственный модуль",
			compartmentType: CompartmentProduction,
			kind:            KindLichen,
			want:            true,
		},
		{
			name:            "энергетический ремонт",
			compartmentType: CompartmentProduction,
			kind:            KindEnergyRepair,
			want:            true,
		},
		{
			name:            "боевой модуль",
			compartmentType: CompartmentCombat,
			kind:            KindLaser,
			want:            true,
		},
		{
			name:            "боевой ремонт",
			compartmentType: CompartmentCombat,
			kind:            KindRepair,
			want:            true,
		},
		{
			name:            "производственный модуль в боевом отсеке",
			compartmentType: CompartmentCombat,
			kind:            KindLichen,
			want:            false,
		},
		{
			name:            "боевой модуль в производственном отсеке",
			compartmentType: CompartmentProduction,
			kind:            KindLaser,
			want:            false,
		},
		{
			name:            "модуль в складе",
			compartmentType: CompartmentStorage,
			kind:            KindLichen,
			want:            false,
		},
		{
			name:            "модуль в проходе",
			compartmentType: CompartmentPassage,
			kind:            KindLaser,
			want:            false,
		},
		{
			name:            "модуль в оружейной",
			compartmentType: CompartmentWeaponry,
			kind:            KindLichen,
			want:            false,
		},
		{
			name:            "модуль в шлюзе",
			compartmentType: CompartmentAirlock,
			kind:            KindLichen,
			want:            false,
		},
		{
			name:            "модуль в неизвестном отсеке",
			compartmentType: CompartmentUnknown,
			kind:            KindLichen,
			want:            false,
		},
		{
			name:            "пустой модуль в неизвестном отсеке",
			compartmentType: CompartmentUnknown,
			kind:            "",
			want:            true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsCompartmentKindCompatible(tt.compartmentType, tt.kind)

			if got != tt.want {
				t.Errorf("получено %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

// Нельзя установить модуль в отсек с несовместимым типом.
func TestSetCompartmentKindRejectsIncompatibleType(t *testing.T) {
	board := NewBoard()

	err := board.SetCompartmentKind("L1-C1", KindLichen)

	if !errors.Is(err, ErrInvalidBoard) {
		t.Fatalf("ожидалась ошибка ErrInvalidBoard, получено: %v", err)
	}
}

// Нельзя изменить тип отсека так, чтобы установленный модуль
// стал несовместимым с новым типом.
func TestSetCompartmentTypeRejectsIncompatibleKind(t *testing.T) {
	board := NewBoard()

	if err := board.SetCompartmentType("L1-C1", CompartmentProduction); err != nil {
		t.Fatal(err)
	}

	if err := board.SetCompartmentKind("L1-C1", KindLichen); err != nil {
		t.Fatal(err)
	}

	err := board.SetCompartmentType("L1-C1", CompartmentCombat)

	if !errors.Is(err, ErrInvalidBoard) {
		t.Fatalf("ожидалась ошибка ErrInvalidBoard, получено: %v", err)
	}

	compartment, err := board.FindCompartment("L1-C1")
	if err != nil {
		t.Fatal(err)
	}

	if compartment.Type != CompartmentProduction {
		t.Errorf("тип отсека не должен был измениться, получен %s", compartment.Type)
	}
}

// Validate должен обнаруживать несовместимый модуль,
// даже если он был записан напрямую.
func TestValidateBoardRejectsIncompatibleKind(t *testing.T) {
	board := NewBoard()

	board.Levels[0].Compartments[0].Kind = KindLichen

	err := board.Validate()

	if !errors.Is(err, ErrInvalidBoard) {
		t.Fatalf("ожидалась ошибка ErrInvalidBoard, получено: %v", err)
	}
}

// Шлюз не должен считаться видом модуля.
func TestIsValidCompartmentKindRejectsAirlock(t *testing.T) {
	if IsValidCompartmentKind(KindAirlock) {
		t.Fatal("KindAirlock не должен считаться видом модуля")
	}
}
