package board

import (
	"errors"
	"fmt"
)

const (
	// Количество уровней станции.
	LevelCount = 9

	// Количество подземных уровней.
	UndergroundLevels = 8

	// Количество отсеков на каждом подземном уровне.
	CompartmentsPerLevel = 21

	// Количество ячеек в одном складе.
	StorageCellCount = 10
)

var (
	ErrCompartmentNotFound    = errors.New("отсек не найден")
	ErrInvalidCompartmentType = errors.New("недопустимый тип отсека")
	ErrInvalidBoard           = errors.New("некорректная структура станции")
)

// Типы отсеков.
type CompartmentType string

const (
	CompartmentUnknown    CompartmentType = "unknown"
	CompartmentProduction CompartmentType = "production"
	CompartmentCombat     CompartmentType = "combat"

	// Специальные типы отсеков.
	CompartmentStorage  CompartmentType = "storage"
	CompartmentPassage  CompartmentType = "passage"
	CompartmentWeaponry CompartmentType = "weaponry"
	CompartmentAirlock  CompartmentType = "airlock"

	// Старые типы. Оставлены для совместимости
	// с существующим кодом на время миграции.
	CompartmentEnergy   CompartmentType = "energy"
	CompartmentResource CompartmentType = "resource"
	CompartmentRocket   CompartmentType = "rocket"
	CompartmentCommand  CompartmentType = "command"
)

// Тип ресурса, хранящегося на складе.
type StoredResourceType string

const (
	StoredResourceOxygen   StoredResourceType = "oxygen"
	StoredResourceBiomass  StoredResourceType = "biomass"
	StoredResourceRocket   StoredResourceType = "rocket"
	StoredResourceBiodrone StoredResourceType = "biodrone"
	StoredResourceMetal    StoredResourceType = "metal"
	StoredResourceUranium  StoredResourceType = "uranium"
	StoredResourceEnergy   StoredResourceType = "energy"
)

// Проверка допустимости типа хранимого ресурса.
func IsValidStoredResourceType(resourceType StoredResourceType) bool {
	switch resourceType {
	case StoredResourceOxygen,
		StoredResourceBiomass,
		StoredResourceRocket,
		StoredResourceBiodrone,
		StoredResourceMetal,
		StoredResourceUranium,
		StoredResourceEnergy:
		return true
	default:
		return false
	}
}

// Проверка допустимости типа отсека.
func IsValidCompartmentType(compartmentType CompartmentType) bool {
	switch compartmentType {
	case CompartmentUnknown,
		CompartmentProduction,
		CompartmentCombat,
		CompartmentStorage,
		CompartmentPassage,
		CompartmentWeaponry,
		CompartmentAirlock,
		CompartmentEnergy,
		CompartmentResource,
		CompartmentRocket,
		CompartmentCommand:
		return true
	default:
		return false
	}
}

// Проверка допустимости конкретного вида модуля.
func IsValidCompartmentKind(kind CompartmentKind) bool {
	switch kind {
	case "":
		return true

	// Производственные модули.
	case KindLichen,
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
		KindEnergyRepair:
		return true

	// Боевые модули.
	case KindLaser,
		KindLaunchShaft,
		KindThermiteMine,
		KindEnergyShield,
		KindBiodroneCapsule,
		KindEspionage,
		KindSatellite,
		KindInterception,
		KindRepair,
		KindDoubleRepair,
		KindCounterEspionage:
		return true

	default:
		return false
	}
}

// Проверка совместимости типа отсека и установленного модуля.
func IsCompartmentKindCompatible(
	compartmentType CompartmentType,
	kind CompartmentKind,
) bool {
	if kind == "" {
		return true
	}

	switch compartmentType {
	case CompartmentProduction:
		switch kind {
		case KindLichen,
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
			KindEnergyRepair:
			return true
		}

	case CompartmentCombat:
		switch kind {
		case KindLaser,
			KindLaunchShaft,
			KindThermiteMine,
			KindEnergyShield,
			KindBiodroneCapsule,
			KindEspionage,
			KindSatellite,
			KindInterception,
			KindRepair,
			KindDoubleRepair,
			KindCounterEspionage:
			return true
		}

	case CompartmentAirlock:
		return false

	case CompartmentStorage,
		CompartmentPassage,
		CompartmentWeaponry:
		return false
	}

	return false
}

// Отдельный отсек станции.
type Compartment struct {
	ID            string             `json:"id"`
	Level         int                `json:"level"`
	Position      int                `json:"position"`
	Type          CompartmentType    `json:"type"`
	ResourceType  StoredResourceType `json:"resourceType,omitempty"`
	Damaged       bool               `json:"damaged"`
	EnemyBiodrone bool               `json:"enemyBiodrone"`
	Kind          CompartmentKind    `json:"kind,omitempty"`
}

// Конкретный вид модуля станции.
type CompartmentKind string

const (
	// Производственные модули.
	KindLichen                CompartmentKind = "lichen"
	KindDoubleLichen          CompartmentKind = "double_lichen"
	KindChemicalReactor       CompartmentKind = "chemical_reactor"
	KindDoubleChemicalReactor CompartmentKind = "double_chemical_reactor"
	KindAirFilter             CompartmentKind = "air_filter"
	KindBioCollector          CompartmentKind = "bio_collector"
	KindUraniumMine           CompartmentKind = "uranium_mine"
	KindAtomicReactor         CompartmentKind = "atomic_reactor"
	KindHeatGenerator         CompartmentKind = "heat_generator"
	KindFoundry               CompartmentKind = "foundry"
	KindDoubleFoundry         CompartmentKind = "double_foundry"
	KindRocketWorkshop        CompartmentKind = "rocket_workshop"
	KindSensorRoom            CompartmentKind = "sensor_room"
	KindAtomicArmory          CompartmentKind = "atomic_armory"

	// Боевые модули.
	KindLaser            CompartmentKind = "laser"
	KindLaunchShaft      CompartmentKind = "launch_shaft"
	KindThermiteMine     CompartmentKind = "thermite_mine"
	KindEnergyShield     CompartmentKind = "energy_shield"
	KindBiodroneCapsule  CompartmentKind = "biodrone_capsule"
	KindEspionage        CompartmentKind = "espionage"
	KindSatellite        CompartmentKind = "satellite"
	KindInterception     CompartmentKind = "interception"
	KindRepair           CompartmentKind = "repair"
	KindDoubleRepair     CompartmentKind = "double_repair"
	KindEnergyRepair     CompartmentKind = "energy_repair"
	KindCounterEspionage CompartmentKind = "counter_espionage"

	// Особые отсеки.
	KindAirlock CompartmentKind = "airlock"

	// Оружейная для биодронов и клонов.
	KindDrill       CompartmentKind = "drill"
	KindVibroCannon CompartmentKind = "vibro_cannon"
	KindExplosives  CompartmentKind = "explosives"
)

// Проверка, может ли отсек использоваться.
func (c Compartment) IsOperational() bool {
	return !c.Damaged && c.Type != CompartmentUnknown
}

// Проверка целостности структуры склада.
func (s *Storage) Validate() error {
	if s.CompartmentID == "" {
		return errors.New("не указан ID складского отсека")
	}

	if !IsValidStoredResourceType(s.ResourceType) {
		return errors.New("недопустимый тип ресурса")
	}

	if len(s.Cells) != StorageCellCount {
		return fmt.Errorf(
			"склад должен содержать %d ячеек, получено %d",
			StorageCellCount,
			len(s.Cells),
		)
	}

	for i, cell := range s.Cells {
		expectedPosition := i + 1

		if cell.Position != expectedPosition {
			return fmt.Errorf(
				"неверная позиция ячейки: ожидалась %d, получена %d",
				expectedPosition,
				cell.Position,
			)
		}
	}

	return nil
}

// Подземный уровень станции.
type Level struct {
	Number       int           `json:"number"`
	Compartments []Compartment `json:"compartments"`
}

// Одна ячейка складской линии.
type StorageCell struct {
	Position      int  `json:"position"`
	Filled        bool `json:"filled"`
	Damaged       bool `json:"damaged"`
	EnemyBiodrone bool `json:"enemyBiodrone"`
}

// Склад определённого ресурса.
type Storage struct {
	CompartmentID string             `json:"compartmentId"`
	ResourceType  StoredResourceType `json:"resourceType"`
	Cells         []StorageCell      `json:"cells"`
}

// Создание нового склада.
func NewStorage(compartmentID string, resourceType StoredResourceType) (Storage, error) {
	if compartmentID == "" {
		return Storage{}, errors.New("не указан ID складского отсека")
	}

	if !IsValidStoredResourceType(resourceType) {
		return Storage{}, errors.New("недопустимый тип ресурса")
	}

	storage := Storage{
		CompartmentID: compartmentID,
		ResourceType:  resourceType,
		Cells:         make([]StorageCell, 0, StorageCellCount),
	}

	for position := 1; position <= StorageCellCount; position++ {
		storage.Cells = append(storage.Cells, StorageCell{
			Position: position,
			Filled:   false,
			Damaged:  false,
		})
	}

	return storage, nil
}

// Поиск склада по ID складского отсека.
func (b *Board) FindStorage(compartmentID string) (*Storage, error) {
	for i := range b.Storages {
		if b.Storages[i].CompartmentID == compartmentID {
			return &b.Storages[i], nil
		}
	}

	return nil, errors.New("склад не найден")
}

// Добавление ресурса в склад по ID складского отсека.
func (b *Board) AddResourceToStorage(compartmentID string) error {
	storage, err := b.FindStorage(compartmentID)
	if err != nil {
		return err
	}

	return storage.AddResource()
}

// Извлечение ресурса из склада по ID складского отсека.
func (b *Board) RemoveResourceFromStorage(compartmentID string) error {
	storage, err := b.FindStorage(compartmentID)
	if err != nil {
		return err
	}

	return storage.RemoveResource()
}

// Добавление ресурса в склад.
// Ресурс помещается в самую дальнюю свободную ячейку.
func (s *Storage) AddResource() error {
	if !s.IsOperational() {
		return errors.New("склад заблокирован")
	}
	for i := len(s.Cells) - 1; i >= 0; i-- {
		if !s.Cells[i].Filled && !s.Cells[i].Damaged && !s.Cells[i].EnemyBiodrone {
			s.Cells[i].Filled = true
			return nil
		}
	}

	return errors.New("на складе нет свободных ячеек")
}

// Извлечение ресурса из склада.
// Сначала используется ближайшая к входу заполненная ячейка.
func (s *Storage) RemoveResource() error {
	if !s.IsOperational() {
		return errors.New("склад заблокирован")
	}
	for i := 0; i < len(s.Cells); i++ {
		if s.Cells[i].Filled && !s.Cells[i].Damaged && !s.Cells[i].EnemyBiodrone {
			s.Cells[i].Filled = false
			return nil
		}
	}

	return errors.New("на складе нет доступных ресурсов")
}

// Проверка доступности склада.
// Склад блокируется, если перед повреждённой ячейкой
// нет ни одной заполненной ячейки со стороны входа.
func (s *Storage) IsOperational() bool {
	for i, cell := range s.Cells {
		if !cell.Damaged && !cell.EnemyBiodrone {
			continue
		}

		hasResourceBeforeDamage := false

		for j := 0; j < i; j++ {
			if s.Cells[j].Filled {
				hasResourceBeforeDamage = true
				break
			}
		}

		if !hasResourceBeforeDamage {
			return false
		}
	}

	return true
}

// Поверхность астероида.
type Surface struct {
	Level   int  `json:"level"`
	Present bool `json:"present"`
}

// Игровое поле одной станции.
type Board struct {
	Levels          []Level          `json:"levels"`
	Surface         Surface          `json:"surface"`
	Storages        []Storage        `json:"storages"`
	PassageGraph    *PassageGraph    `json:"-"`
	SurfacePassages []SurfacePassage `json:"surfacePassages"`
}

// Создание нового игрового поля.
func NewBoard() Board {
	board := Board{
		Levels:          make([]Level, 0, UndergroundLevels),
		Storages:        make([]Storage, 0),
		PassageGraph:    NewStandardPassageGraph(),
		SurfacePassages: StandardSurfacePassages(),
		Surface: Surface{
			Level:   LevelCount,
			Present: true,
		},
	}

	for levelNumber := 1; levelNumber <= UndergroundLevels; levelNumber++ {
		level := Level{
			Number:       levelNumber,
			Compartments: make([]Compartment, 0, CompartmentsPerLevel),
		}

		for position := 1; position <= CompartmentsPerLevel; position++ {
			compartment := Compartment{
				ID:       fmt.Sprintf("L%d-C%d", levelNumber, position),
				Level:    levelNumber,
				Position: position,
				Type:     CompartmentUnknown,
				Damaged:  false,
			}

			level.Compartments = append(level.Compartments, compartment)
		}

		board.Levels = append(board.Levels, level)
	}

	return board
}

// Настройка типа отсека по его идентификатору.
func (b *Board) SetCompartmentType(
	id string,
	compartmentType CompartmentType,
) error {
	if !IsValidCompartmentType(compartmentType) {
		return ErrInvalidCompartmentType
	}

	compartment, err := b.FindCompartment(id)
	if err != nil {
		return err
	}

	if !IsCompartmentKindCompatible(compartmentType, compartment.Kind) {
		return fmt.Errorf(
			"%w: модуль %s несовместим с типом отсека %s",
			ErrInvalidBoard,
			compartment.Kind,
			compartmentType,
		)
	}

	compartment.Type = compartmentType
	return nil
}

// Настройка конкретного вида модуля по ID отсека.
func (b *Board) SetCompartmentKind(
	id string,
	kind CompartmentKind,
) error {
	if !IsValidCompartmentKind(kind) {
		return fmt.Errorf(
			"%w: недопустимый вид модуля %s",
			ErrInvalidBoard,
			kind,
		)
	}

	compartment, err := b.FindCompartment(id)
	if err != nil {
		return err
	}

	if !IsCompartmentKindCompatible(compartment.Type, kind) {
		return fmt.Errorf(
			"%w: модуль %s несовместим с типом отсека %s",
			ErrInvalidBoard,
			kind,
			compartment.Type,
		)
	}

	compartment.Kind = kind
	return nil
}

// Проверка, является ли отсек складом.
func IsStorageCompartment(compartmentType CompartmentType) bool {
	return compartmentType == CompartmentStorage
}

// Назначение ресурса складу.
// Назначение ресурса складскому отсеку и создание его склада.
func (b *Board) SetCompartmentResource(id string, resourceType StoredResourceType) error {
	if !IsValidStoredResourceType(resourceType) {
		return errors.New("недопустимый тип ресурса")
	}

	compartment, err := b.FindCompartment(id)
	if err != nil {
		return err
	}

	if compartment.Type != CompartmentStorage {
		return errors.New("ресурс можно назначить только складскому отсеку")
	}

	// Проверяем, существует ли склад для этого отсека.
	for _, storage := range b.Storages {
		if storage.CompartmentID == id {
			if storage.ResourceType != resourceType {
				return errors.New("складу уже назначен другой тип ресурса")
			}

			return nil
		}
	}

	// Создаём новый склад.
	storage, err := NewStorage(id, resourceType)
	if err != nil {
		return err
	}

	b.Storages = append(b.Storages, storage)
	compartment.ResourceType = resourceType

	return nil
}

// Проверка доступности отсека для игровых действий.
func (b *Board) IsCompartmentOperational(id string) (bool, error) {
	compartment, err := b.FindCompartment(id)
	if err != nil {
		return false, err
	}

	return compartment.IsOperational(), nil
}

// Проверка целостности структуры станции.
func (b *Board) Validate() error {
	if len(b.Levels) != UndergroundLevels {
		return fmt.Errorf(
			"%w: ожидалось %d уровней, получено %d",
			ErrInvalidBoard,
			UndergroundLevels,
			len(b.Levels),
		)
	}

	if b.Surface.Level != LevelCount {
		return fmt.Errorf(
			"%w: поверхность должна находиться на уровне %d",
			ErrInvalidBoard,
			LevelCount,
		)
	}

	if b.PassageGraph == nil {
		return fmt.Errorf("%w: граф проходов не инициализирован", ErrInvalidBoard)
	}

	surfacePassages := make(map[SurfacePassage]struct{})

	for _, passage := range b.SurfacePassages {
		if err := ValidateStationPosition(passage.Compartment); err != nil {
			return fmt.Errorf(
				"%w: некорректная позиция отсека в выходе на поверхность: %v",
				ErrInvalidBoard,
				err,
			)
		}

		if err := ValidateSurfacePosition(passage.Surface); err != nil {
			return fmt.Errorf(
				"%w: некорректная позиция на поверхности: %v",
				ErrInvalidBoard,
				err,
			)
		}

		if _, exists := surfacePassages[passage]; exists {
			return fmt.Errorf(
				"%w: повторяется выход на поверхность из отсека L%d-C%d",
				ErrInvalidBoard,
				passage.Compartment.Level,
				passage.Compartment.Position,
			)
		}

		surfacePassages[passage] = struct{}{}
	}

	for i, level := range b.Levels {
		expectedLevel := i + 1

		if level.Number != expectedLevel {
			return fmt.Errorf(
				"%w: ожидался уровень %d, получен %d",
				ErrInvalidBoard,
				expectedLevel,
				level.Number,
			)
		}

		if len(level.Compartments) != CompartmentsPerLevel {
			return fmt.Errorf(
				"%w: уровень %d должен содержать %d отсеков",
				ErrInvalidBoard,
				level.Number,
				CompartmentsPerLevel,
			)
		}

		for j, compartment := range level.Compartments {
			expectedPosition := j + 1
			expectedID := fmt.Sprintf("L%d-C%d", level.Number, expectedPosition)

			if compartment.ID != expectedID {
				return fmt.Errorf(
					"%w: неверный ID отсека на уровне %d, позиции %d",
					ErrInvalidBoard,
					level.Number,
					expectedPosition,
				)
			}

			if compartment.Level != level.Number {
				return fmt.Errorf(
					"%w: неверный уровень отсека %s",
					ErrInvalidBoard,
					compartment.ID,
				)
			}

			if compartment.Position != expectedPosition {
				return fmt.Errorf(
					"%w: неверная позиция отсека %s",
					ErrInvalidBoard,
					compartment.ID,
				)
			}

			if !IsValidCompartmentType(compartment.Type) {
				return fmt.Errorf(
					"%w: отсек %s",
					ErrInvalidCompartmentType,
					compartment.ID,
				)
			}

			if !IsValidCompartmentKind(compartment.Kind) {
				return fmt.Errorf(
					"%w: недопустимый вид модуля в отсеке %s: %s",
					ErrInvalidBoard,
					compartment.ID,
					compartment.Kind,
				)
			}
			if !IsCompartmentKindCompatible(compartment.Type, compartment.Kind) {
				return fmt.Errorf(
					"%w: модуль %s несовместим с типом отсека %s (%s)",
					ErrInvalidBoard,
					compartment.Kind,
					compartment.Type,
					compartment.ID,
				)
			}
			if compartment.ResourceType != "" {
				if compartment.Type != CompartmentStorage {
					return fmt.Errorf(
						"%w: ресурс назначен не складскому отсеку %s",
						ErrInvalidBoard,
						compartment.ID,
					)
				}

				if !IsValidStoredResourceType(compartment.ResourceType) {
					return fmt.Errorf(
						"%w: недопустимый ресурс в отсеке %s",
						ErrInvalidBoard,
						compartment.ID,
					)
				}
			}
		}
	}
	// Проверяем отсутствие дублирующихся складов.
	storageIDs := make(map[string]bool)

	for i := range b.Storages {
		storage := &b.Storages[i]

		if storageIDs[storage.CompartmentID] {
			return fmt.Errorf(
				"%w: обнаружен дубликат склада для отсека %s",
				ErrInvalidBoard,
				storage.CompartmentID,
			)
		}

		storageIDs[storage.CompartmentID] = true

		if err := storage.Validate(); err != nil {
			return fmt.Errorf(
				"%w: склад отсека %s: %v",
				ErrInvalidBoard,
				storage.CompartmentID,
				err,
			)
		}

		compartment, err := b.FindCompartment(storage.CompartmentID)
		if err != nil {
			return fmt.Errorf(
				"%w: склад ссылается на несуществующий отсек",
				ErrInvalidBoard,
			)
		}

		if compartment.Type != CompartmentStorage {
			return fmt.Errorf(
				"%w: склад привязан к нескладскому отсеку %s",
				ErrInvalidBoard,
				compartment.ID,
			)
		}

		if compartment.ResourceType != storage.ResourceType {
			return fmt.Errorf(
				"%w: тип ресурса склада не совпадает с типом отсека %s",
				ErrInvalidBoard,
				compartment.ID,
			)
		}
	}

	// Проверяем, что каждый складской отсек имеет свой склад.
	for _, level := range b.Levels {
		for _, compartment := range level.Compartments {
			if compartment.Type != CompartmentStorage {
				continue
			}

			_, err := b.FindStorage(compartment.ID)
			if err != nil {
				return fmt.Errorf(
					"%w: для складского отсека %s не создан склад",
					ErrInvalidBoard,
					compartment.ID,
				)
			}
		}
	}
	return nil
}

// Создание игрового поля с проверкой структуры.

// NewConfiguredBoard создаёт игровое поле с базовой конфигурацией станции.
func NewConfiguredBoard() (Board, error) {
	board := NewBoard()

	// Уровни 1–2: производственная зона.
	for levelNumber := 1; levelNumber <= 2; levelNumber++ {
		for position := 1; position <= CompartmentsPerLevel; position++ {
			compartmentID := fmt.Sprintf("L%d-C%d", levelNumber, position)

			if err := board.SetCompartmentType(
				compartmentID,
				CompartmentProduction,
			); err != nil {
				return Board{}, err
			}
		}
	}

	// Уровни 3–6: склады и центральная шахта.
	storageResources := map[int][2]StoredResourceType{
		6: {StoredResourceOxygen, StoredResourceBiomass},
		5: {StoredResourceRocket, StoredResourceBiodrone},
		4: {StoredResourceMetal, StoredResourceUranium},
		3: {StoredResourceEnergy, StoredResourceEnergy},
	}

	for levelNumber, resourceTypes := range storageResources {
		for position := 1; position <= CompartmentsPerLevel; position++ {
			compartmentID := fmt.Sprintf("L%d-C%d", levelNumber, position)

			// Центральная шахта.
			if position == 11 {
				if err := board.SetCompartmentType(
					compartmentID,
					CompartmentPassage,
				); err != nil {
					return Board{}, err
				}

				continue
			}

			// Левая и правая складские линии.
			resourceType := resourceTypes[0]
			if position > 11 {
				resourceType = resourceTypes[1]
			}

			if err := board.SetCompartmentType(
				compartmentID,
				CompartmentStorage,
			); err != nil {
				return Board{}, err
			}

			if err := board.SetCompartmentResource(
				compartmentID,
				resourceType,
			); err != nil {
				return Board{}, err
			}
		}
	}

	// Уровни 7–8: боевая зона и пусковые шахты.
	for levelNumber := 7; levelNumber <= 8; levelNumber++ {
		for position := 1; position <= CompartmentsPerLevel; position++ {
			compartmentID := fmt.Sprintf("L%d-C%d", levelNumber, position)

			compartmentType := CompartmentCombat

			// Расположение пусковых шахт согласно игровому полю.
			if (levelNumber == 7 && (position == 5 || position == 12)) ||
				(levelNumber == 8 && (position == 11 || position == 17)) {
				compartmentType = CompartmentRocket
			}

			if err := board.SetCompartmentType(
				compartmentID,
				compartmentType,
			); err != nil {
				return Board{}, err
			}
		}
	}

	// Установка термитных мин.
	thermiteMineIDs := []string{
		"L8-C2",
		"L8-C8",
		"L7-C21",
	}

	for _, compartmentID := range thermiteMineIDs {
		if err := board.SetCompartmentKind(
			compartmentID,
			KindThermiteMine,
		); err != nil {
			return Board{}, err
		}
	}

	// Установка отсеков для боевых сателлитов.
	satelliteIDs := []string{
		"L8-C5",
		"L8-C18",
		"L7-C1",
		"L7-C15",
	}

	for _, compartmentID := range satelliteIDs {
		if err := board.SetCompartmentKind(
			compartmentID,
			KindSatellite,
		); err != nil {
			return Board{}, err
		}
	}

	if err := board.Validate(); err != nil {
		return Board{}, err
	}

	return board, nil
}
