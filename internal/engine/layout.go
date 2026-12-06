package engine

// Resource это вид ресурса.
type Resource int

const (
	Oxygen Resource = iota
	Biomass
	Rocket
	Biodrone
	Metal
	Uranium
	Energy
	NumRes
)

var resNames = [...]string{"кислород", "биомасса", "ракеты", "биодроны", "металл", "уран", "энергия"}

// Name возвращает название ресурса.
func (r Resource) Name() string { return resNames[r] }

// Module это вид клетки станции.
type Module int

const (
	None Module = iota
	// производство
	Lichen
	DoubleLichen
	ChemReactor
	DoubleChem
	AirFilter
	BioCollector
	UraniumMine
	Reactor
	HeatGen
	Foundry
	DoubleFoundry
	RocketWorks
	NukeArmory
	SensorCabin
	EnergyRepair
	// бой
	Laser
	Launcher
	Thermite
	ShieldGen
	PodBay
	SatelliteBay
	Espionage
	Intercept
	Repair
	DoubleRepair
	CounterSpy
	// прочее
	Lock
	ArmDrill
	ArmVibro
	ArmExplosive
	WarehouseCell
	Surface
	NumModules
)

// ModuleSpec описывает отсек.
type ModuleSpec struct {
	Name, Short, Desc string
	Cost, Yield       map[Resource]int
	Combat            bool // боевой: активация по желанию
	Gunner            bool // нужен наводчик
	Mandatory         bool // срабатывает обязательно
}

type rm = map[Resource]int

// Specs описывает все виды клеток.
var Specs = map[Module]ModuleSpec{
	Lichen:        {Name: "Лишайник", Short: "Лш", Desc: "Выращивает биомассу без затрат.", Yield: rm{Biomass: 1}, Mandatory: true},
	DoubleLichen:  {Name: "Двойной лишайник", Short: "Лш2", Desc: "Выращивает две биомассы без затрат.", Yield: rm{Biomass: 2}, Mandatory: true},
	ChemReactor:   {Name: "Химреактор", Short: "Хр", Desc: "Перерабатывает биомассу в кислород.", Cost: rm{Biomass: 1}, Yield: rm{Oxygen: 1}, Mandatory: true},
	DoubleChem:    {Name: "Двойной химреактор", Short: "Хр2", Desc: "Две биомассы в два кислорода.", Cost: rm{Biomass: 2}, Yield: rm{Oxygen: 2}, Mandatory: true},
	AirFilter:     {Name: "Воздушный фильтр", Short: "Фл", Desc: "Чистит воздух: два кислорода в три.", Cost: rm{Oxygen: 2}, Yield: rm{Oxygen: 3}, Mandatory: true},
	BioCollector:  {Name: "Биосборщик", Short: "Бс", Desc: "Собирает биодрона из кислорода и биомассы.", Cost: rm{Oxygen: 1, Biomass: 1}, Yield: rm{Biodrone: 1}, Mandatory: true},
	UraniumMine:   {Name: "Урановая шахта", Short: "Уш", Desc: "Добывает уран за кислород и энергию.", Cost: rm{Oxygen: 1, Energy: 1}, Yield: rm{Uranium: 1}, Mandatory: true},
	Reactor:       {Name: "Атомный реактор", Short: "Ар", Desc: "Сжигает уран, даёт три энергии.", Cost: rm{Uranium: 1}, Yield: rm{Energy: 3}, Mandatory: true},
	HeatGen:       {Name: "Теплогенератор", Short: "Тг", Desc: "Запасной источник: биомасса в энергию.", Cost: rm{Biomass: 1}, Yield: rm{Energy: 1}, Mandatory: true},
	Foundry:       {Name: "Литейная", Short: "Лт", Desc: "Плавит металл за энергию.", Cost: rm{Energy: 1}, Yield: rm{Metal: 1}, Mandatory: true},
	DoubleFoundry: {Name: "Двойная литейная", Short: "Лт2", Desc: "Две энергии в два металла.", Cost: rm{Energy: 2}, Yield: rm{Metal: 2}, Mandatory: true},
	RocketWorks:   {Name: "Ракетная мастерская", Short: "Рм", Desc: "Собирает ракету за энергию.", Cost: rm{Energy: 1}, Yield: rm{Rocket: 1}, Mandatory: true},
	NukeArmory:    {Name: "Атомная оружейная", Short: "Ао", Desc: "Ставит ядерную боеголовку на ракету, которая полетит следующей. Бьёт крестом из пяти клеток.", Cost: rm{Oxygen: 1, Energy: 1, Uranium: 1}, Mandatory: true},
	SensorCabin:   {Name: "Сенсорная рубка", Short: "Ср", Desc: "Снимает вражеского биодрона со станции и даёт любой ресурс."},
	EnergyRepair:  {Name: "Сварочный ремонт", Short: "Рэ", Desc: "Снимает одно повреждение за энергию. Не обязателен.", Cost: rm{Energy: 1}},
	Laser:         {Name: "Лазер", Short: "Лз", Desc: "Бьёт по линии наводчика: первый вражеский объект в космосе или первый целый отсек.", Cost: rm{Energy: 1}, Combat: true, Gunner: true},
	Launcher:      {Name: "Пусковая шахта", Short: "Пш", Desc: "Запускает ракету от наводчика на число с кубика.", Cost: rm{Rocket: 1}, Combat: true, Gunner: true},
	Thermite:      {Name: "Термитная мина", Short: "Тм", Desc: "Повреждает отсек врага на уровне, равном кубику (1-6), в линии наводчика.", Cost: rm{Biomass: 2}, Combat: true, Gunner: true},
	ShieldGen:     {Name: "Энергощит", Short: "Щт", Desc: "Ставит щит на число с кубика от наводчика. Щит гасит ракету, капсулу или луч.", Cost: rm{Energy: 1}, Combat: true, Gunner: true},
	PodBay:        {Name: "Десантная капсула", Short: "Дк", Desc: "Отправляет биодрона к врагу на число с кубика.", Cost: rm{Biodrone: 1}, Combat: true, Gunner: true},
	SatelliteBay:  {Name: "Сателлит", Short: "Ст", Desc: "Ставит сателлит, который сбивает врагов в радиусе 3.", Cost: rm{Metal: 1}, Combat: true, Gunner: true},
	Espionage:     {Name: "Шпионаж", Short: "Шп", Desc: "Вербует вражеского клона в линии наводчика.", Cost: rm{Biomass: 3}, Combat: true, Gunner: true},
	Intercept:     {Name: "Перехват", Short: "Пх", Desc: "Захватывает вражеский сателлит в линии наводчика.", Cost: rm{Energy: 2}, Combat: true, Gunner: true},
	Repair:        {Name: "Ремонт", Short: "Рм", Desc: "Снимает одно повреждение за металл.", Cost: rm{Metal: 1}, Combat: true},
	DoubleRepair:  {Name: "Двойной ремонт", Short: "Р2", Desc: "Снимает до двух повреждений за металл и кислород.", Cost: rm{Metal: 1, Oxygen: 1}, Combat: true},
	CounterSpy:    {Name: "Контршпионаж", Short: "Кш", Desc: "Возвращает своего завербованного клона.", Cost: rm{Biomass: 1, Oxygen: 1}, Combat: true},
	Lock:          {Name: "Шлюз", Short: "Шл", Desc: "Здесь появляются новые клоны. С шлюза можно перейти на другой шлюз за один шаг."},
	ArmDrill:      {Name: "Бур", Short: "Бр", Desc: "Пока здесь стоит клон, клоны и биодроны стороны бьют врагов вплотную (радиус 1)."},
	ArmVibro:      {Name: "Вибропушка", Short: "Вп", Desc: "Пока здесь стоит клон, клоны и биодроны стороны бьют врагов ровно через клетку."},
	ArmExplosive:  {Name: "Взрывчатка", Short: "Вз", Desc: "Пока здесь стоит клон, фигуры стороны могут подорвать клетку, с которой уходят."},
	WarehouseCell: {Name: "Склад", Short: "", Desc: "Ячейка склада."},
	Surface:       {Name: "Поверхность", Short: "", Desc: "Отсюда наводчики направляют оружие."},
}

// Раскладка: [уровень][колонка]. Уровни 3..6 и 9 заполняются в ModuleAt.
var layout = map[int][StationW]Module{
	8: {Lock, Laser, SatelliteBay, ShieldGen, Launcher, Laser, PodBay, Thermite, Laser, Repair, Intercept,
		Laser, ShieldGen, Espionage, SatelliteBay, Laser, Launcher, ShieldGen, Thermite, Laser, Lock},
	7: {SatelliteBay, Repair, Laser, PodBay, ShieldGen, Repair, Launcher, Laser, Espionage, DoubleRepair, Repair,
		CounterSpy, Laser, Thermite, Launcher, Repair, ShieldGen, PodBay, Laser, Intercept, SatelliteBay},
	2: {Lichen, Reactor, Foundry, ChemReactor, RocketWorks, BioCollector, UraniumMine, Lichen, Reactor, AirFilter, Lock,
		DoubleChem, Foundry, RocketWorks, Lichen, NukeArmory, Reactor, BioCollector, DoubleFoundry, UraniumMine, Lichen},
	1: {Lichen, RocketWorks, NukeArmory, Foundry, BioCollector, DoubleLichen, Reactor, ChemReactor, HeatGen, EnergyRepair, SensorCabin,
		AirFilter, UraniumMine, RocketWorks, Lichen, Foundry, BioCollector, Reactor, Lichen, NukeArmory, RocketWorks},
}

// ModuleAt возвращает вид клетки станции. Раскладка обеих станций одинакова.
func ModuleAt(_ Side, level, col int) Module {
	if col < 0 || col >= StationW {
		return None
	}
	switch level {
	case 1, 2, 7, 8:
		return layout[level][col]
	case 9:
		return Surface
	case 3, 4, 5, 6:
		if col == 10 {
			return [...]Module{ArmExplosive, ArmVibro, ArmDrill, Lock}[level-3]
		}
		return WarehouseCell
	}
	return None
}

// ModuleAtPos возвращает вид клетки по глобальной позиции.
func ModuleAtPos(p Pos) Module {
	s, l, c, in := Local(p)
	if !in {
		return None
	}
	return ModuleAt(s, l, c)
}

// WarehouseRes задаёт ресурс каждого склада: индекс = (уровень-3)*2 + (0 левый, 1 правый).
var WarehouseRes = [8]Resource{Energy, Energy, Uranium, Metal, Biodrone, Rocket, Biomass, Oxygen}

// WhIndex возвращает номер склада по уровню и стороне шахты (0 колонки 0..9, 1 колонки 11..20).
func WhIndex(level, half int) int { return (level-3)*2 + half }

// WarehouseAt возвращает склад и индекс ячейки (0 у шахты, 9 у борта).
func WarehouseAt(level, col int) (wh int, idx int, ok bool) {
	if level < 3 || level > 6 || col < 0 || col >= StationW || col == 10 {
		return 0, 0, false
	}
	if col < 10 {
		return WhIndex(level, 0), 9 - col, true
	}
	return WhIndex(level, 1), col - 11, true
}

// WhCell возвращает локальные координаты ячейки склада.
func WhCell(wh, idx int) (level, col int) {
	level = 3 + wh/2
	if wh%2 == 0 {
		return level, 9 - idx
	}
	return level, 11 + idx
}

// WhPos возвращает глобальную позицию ячейки склада.
func WhPos(s Side, wh, idx int) Pos {
	l, c := WhCell(wh, idx)
	return Global(s, l, c)
}
