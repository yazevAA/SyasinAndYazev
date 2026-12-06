# «Урановый рубеж»: план реализации

> **Для агентов-исполнителей:** обязательный навык: superpowers:subagent-driven-development (рекомендуется) или superpowers:executing-plans. Шаги отмечены чекбоксами (`- [ ]`).

**Цель:** игра на Go для двух сторон с механикой «Септикона», окно на Ebitengine, бот и режим вдвоём.

**Архитектура:** чистый движок правил `internal/engine` (без графики, с seed и `Clone()`), бот `internal/ai` поверх движка, интерфейс `internal/ui` на Ebitengine. Сгенерированные картинки встраиваются через `go:embed`, при их отсутствии рисуется процедурная замена.

**Технологии:** Go 1.27, `github.com/hajimehoshi/ebiten/v2` (последняя стабильная v2.x), `golang.org/x/image` (gofont, draw), `math/rand/v2` (PCG).

**Спецификация:** `docs/superpowers/specs/2026-12-06-uranovyj-rubezh-design.md`. Читать вместе с планом. Справка по правилам: `docs/reference/rules.txt`, `docs/reference/faq.txt`.

## Общие ограничения

- Только Go: никаких Python/JS/shell-скриптов в репозитории. Внешняя команда `freeai image` вызывается один раз при генерации картинок, результат лежит в `assets/`.
- Название «Урановый рубеж». Слова «Септикон», «КлонДайк» и арт оригинала нигде не появляются: ни в коде, ни в текстах, ни в промптах картинок.
- Модуль `rubezh`, корень `/home/rs/Sirgay/rubezh`.
- Сетка 31×21: A слева (L*k* в X=k−1, поверхность X=8), космос X=9..21 (13 клеток), B справа (поверхность X=22, L*k* в X=31−k). Локальная колонка c → Y=c у A, Y=20−c у B.
- Количество и цены отсеков: таблицы §2 спецификации, двойной ремонт = металл + кислород.
- Тексты интерфейса и журнала на русском, без длинных тире.
- Git не используется (репозиторий не создан, пользователь не просил). Шагов «commit» нет.
- Все команды запускать из `/home/rs/Sirgay/rubezh`.

## Фокус проверки

1. Ни у одной фигуры нет легального хода на выпавшее число: ход не зависает, ракеты и капсулы летят, биодроны могут ходить (FAQ 6). Тест в задаче 9.
2. Шпион активирует отсек противника: платит хозяин станции, объекты принадлежат хозяину и летят в мою сторону. Тест в задаче 7.
3. Производство не срабатывает (склад полон или закрыт): событие с понятной причиной попадает в журнал, ресурсы не тратятся. Тест в задаче 6.
4. Окно растянуто или сжато: клик попадает в ту клетку, под которой курсор. Тест в задаче 14 (`screenToCell`).
5. Интерфейс шлёт недопустимое действие: `Apply` возвращает ошибку, состояние не меняется, паники нет. Тест в задаче 9.

---

### Задача 1: каркас проекта и пробное окно

**Файлы:**
- Создать: `go.mod`, `cmd/rubezh/main.go`, `internal/ui/smoke.go`

**Интерфейсы:**
- Даёт: флаги `-seed int64`, `-screenshot string` (путь PNG: отрисовать первый кадр, сохранить, выйти), `-scene string` (имя тестовой сцены для снимка, позже задаётся задачей 13).

- [ ] **Шаг 1:** `go mod init rubezh`, `go get github.com/hajimehoshi/ebiten/v2@latest golang.org/x/image@latest`.
- [ ] **Шаг 2:** `internal/ui/smoke.go`: `type smokeGame struct{ shot string; done bool }`, реализует `ebiten.Game`. Логический размер 1440×860, рисует сетку 31×21 клеток по 34 px и надпись «Урановый рубеж» шрифтом gofont через `text/v2`. Если `shot != ""`, в первом `Draw` читает пиксели экрана (`ReadPixels`), пишет PNG и в следующем `Update` возвращает `ebiten.Termination`.
- [ ] **Шаг 3:** `cmd/rubezh/main.go` разбирает флаги и запускает `ebiten.RunGame` с заголовком окна «Урановый рубеж», `SetWindowResizingMode(EnabledResizingModeEnabled)`.
- [ ] **Шаг 4:** Проверка: `go build ./... && go run ./cmd/rubezh -screenshot /tmp/claude-1000/rubezh-smoke.png`. Ожидается: выход с кодом 0, PNG 1440×860, на нём сетка и кириллица. Открыть PNG и посмотреть. Если сборка падает на cgo/X11, установить недостающие заголовки нельзя без пользователя: остановиться и сообщить.

### Задача 2: геометрия, раскладка, топология

**Файлы:**
- Создать: `internal/engine/geom.go`, `internal/engine/layout.go`, `internal/engine/topology.go`
- Тест: `internal/engine/layout_test.go`, `internal/engine/topology_test.go`

**Интерфейсы:**
- Даёт:
  - `type Side int` (`SideA=0`, `SideB=1`), `func (s Side) Other() Side`.
  - `type Pos struct{ X, Y int }`; константы `GridW=31, GridH=21, Levels=8, SpaceW=13, StationW=21`.
  - `func Global(s Side, level, col int) Pos` (level 1..9), `func Local(p Pos) (s Side, level, col int, inStation bool)` (inStation=false для космоса), `func SurfaceX(s Side) int`, `func Toward(s Side) int` (+1 у A, −1 у B).
  - `type Resource int`: `Oxygen, Biomass, Rocket, Biodrone, Metal, Uranium, Energy`; `func (r Resource) Name() string`.
  - `type Module int`: все виды отсеков из §2 плюс `Corridor` не нужен (каждая клетка коридора: отсек), `Lock`, `ArmDrill`, `ArmVibro`, `ArmExplosive`, `WarehouseCell`, `Surface`, `None`.
  - `type ModuleSpec struct{ Name, Desc string; Cost, Yield map[Resource]int; Combat, Gunner, Mandatory bool }`, `var Specs map[Module]ModuleSpec`.
  - `func ModuleAt(s Side, level, col int) Module`; `func WarehouseAt(level, col int) (wh int, idx int, ok bool)`: `wh` 0..7, `idx` 0 у шахты, 9 у борта; `var WarehouseRes [8]Resource` по таблице складов §2 (L6: биомасса слева / кислород справа, L5: биодроны / ракеты, L4: уран / металл, L3: энергия / энергия).
  - `func Walkable(level, col int) bool` (коридоры, шахта, шлюзы, поверхность), `func Neighbors(level, col int) [][2]int` (локальные), `func GlobalNeighbors(p Pos) []Pos`.
  - `func Locks(s Side) []Pos` (4 шт.), `func ShaftCell(s Side, level int) Pos`.

Раскладку отсеков L1, L2, L7, L8 придумать самостоятельно по требованиям §13 п.16 спецификации.

- [ ] **Шаг 1: тесты**
  - `TestModuleCounts`: подсчёт по L1, L2, L7, L8 совпадает с таблицами §2 (лазер 10, пусковая 4, термит 3, щит 5, капсула 3, сателлит 4, шпионаж 2, перехват 2, ремонт 5, двойной ремонт 1, контршпионаж 1; лишайник 7, двойной лишайник 1, химреактор 2, двойной химреактор 1, фильтр 2, биосборщик 4, урановая шахта 3, реактор 5, теплогенератор 1, литейная 4, двойная литейная 1, ракетная мастерская 5, атомная оружейная 3, сенсорная рубка 1, энергоремонт 1).
  - `TestSpecsCosts`: `Specs[DoubleRepair].Cost == {Metal:1, Oxygen:1}`, `Specs[Espionage].Cost == {Biomass:3}`, `Specs[Intercept].Cost == {Energy:2}`, `Specs[NukeArmory].Cost == {Oxygen:1, Energy:1, Uranium:1}`, `Specs[AirFilter]` cost `{Oxygen:2}` yield `{Oxygen:3}`.
  - `TestGlobalLocalRoundTrip`: для обеих сторон, всех level 1..9 и col 0..20 `Local(Global(...))` возвращает исходное; `Global(SideA,1,0)=={0,0}`, `Global(SideA,9,5)=={8,5}`, `Global(SideB,9,5)=={22,15}`, `Global(SideB,1,0)=={30,20}`; `Local({15,3})` даёт `inStation=false`.
  - `TestTopology`: L1(0)-L2(0) соседи, L1(5)-L2(5) нет; L7(0)-L8(0) и L8(20)-L9(20) соседи; шахта L2(10)-L3(10)-…-L6(10)-L7(10) цепочка; L3(9) непроходим; `Neighbors(6,10)` не содержит L6(9).
  - `TestAllModulesReachable`: BFS по `Neighbors` из L5(10) обходит все проходимые клетки станции (L1, L2, L7, L8, L9, шахта, шлюзы).
  - `TestEveryWarehouseHasProducerNearShaft`: для каждого типа ресурса, кроме ракет-боеголовок, есть производящий отсек на расстоянии ≤6 шагов от L2(10) или L7(10).
- [ ] **Шаг 2:** `go test ./internal/engine/ -run 'Module|Specs|Global|Topology|Reachable|Producer'`: падает (нет кода).
- [ ] **Шаг 3:** реализовать файлы.
- [ ] **Шаг 4:** те же тесты проходят.

### Задача 3: склады

**Файлы:**
- Создать: `internal/engine/warehouse.go`
- Тест: `internal/engine/warehouse_test.go`

**Интерфейсы:**
- Потребляет: `Pos`, `Resource`, `WarehouseRes`, `Global`.
- Даёт:
  - `type WCell struct{ Full, Nuke bool }`, `type Warehouse struct{ Cells [10]WCell }`.
  - На `State` (тип вводится здесь минимально и расширяется в задаче 4): поле `Wh [2][8]Warehouse`, поле `Damaged [GridW][GridH]bool`.
  - `func (s *State) whBad(side Side, wh, idx int) bool`: ячейка повреждена или на ней биодрон противника.
  - `func (s *State) WhWorking(side Side, wh int) (limit int, ok bool)`: `limit` = индекс первой плохой ячейки или 10; `ok=false`, если плохая есть, а в [0,limit) пусто.
  - `func (s *State) Count(side Side, r Resource, workingOnly bool) int`.
  - `func (s *State) CanTake(side Side, cost map[Resource]int) bool`, `func (s *State) Take(side Side, r Resource) (nuke bool, ok bool)`: из ближайшей ко входу заполненной ячейки рабочей части; для энергии из любого работающего склада (сначала из того, где больше).
  - `func (s *State) HasRoom(side Side, r Resource) bool`, `func (s *State) Put(side Side, r Resource) bool`: в самую дальнюю пустую ячейку рабочей части; энергия в работающий склад с большим числом свободных мест.
  - `func (s *State) InitialFill(side Side)`: по 5 единиц каждого ресурса с дальнего края (энергия по 5 в оба склада).

- [ ] **Шаг 1: тесты**
  - `TestInitialFill`: после `InitialFill(SideA)` `Count(A, Energy, true)==10`, `Count(A, Oxygen, true)==5`, ячейки 5..9 склада кислорода заполнены, 0..4 пусты.
  - `TestTakeNearestToEntrance`, `TestPutFarthestEmpty`: склад с ячейками {5..9}: `Take` освобождает 5; `Put` занимает 4.
  - `TestDamageSplitsWarehouse` (рисунок книги): заполнены 0,1,3,4, повреждена 2 → `limit=2, ok=true`, `Take` берёт 0, `Put` кладёт в 1 после взятия; ресурсы 3,4 недоступны (`Count(...,true)==` только [0,2)).
  - `TestDepressurized`: заполнены 5..9, повреждена 3 → `ok=false`, `Take` и `Put` возвращают false.
  - `TestEnemyBiodroneBlocksLikeDamage`: биодрон противника на ячейке ведёт себя как повреждение.
  - `TestFAQ18RepairedCellRefilled`: повреждена 9 (ресурс там уничтожен), ремонт, `Put` кладёт в 9.
  - `TestEnergyTwoWarehouses`: один склад энергии закрыт, `Take(Energy)` берёт из второго; `Put` при 3 и 7 свободных местах кладёт туда, где 7.
- [ ] **Шаг 2:** тесты падают. **Шаг 3:** реализация. **Шаг 4:** тесты проходят.

### Задача 4: состояние, фигуры, расстановка, каркас действий

**Файлы:**
- Создать: `internal/engine/state.go`, `internal/engine/actions.go`, `internal/engine/events.go`, `internal/engine/setup.go`
- Тест: `internal/engine/state_test.go`, `internal/engine/testutil_test.go`

**Интерфейсы:**
- Даёт:
  - `type PieceKind int` (`Clone`, `Bio`); `type Piece struct{ ID int; Kind PieceKind; Color, Ctrl Side; Pos Pos; InWh bool; LeftWh bool }`. Клон: Color=Ctrl. Шпион: `Kind==Clone && Ctrl!=Color`. Биодрон: Color=Ctrl=тот, кто запустил.
  - `type ObjKind int` (`Rocket`, `Pod`, `Satellite`, `Shield`); `type Obj struct{ ID int; Kind ObjKind; Owner Side; Pos Pos; Nuke bool; Launched int }` (`Launched` = номер хода запуска).
  - `type Phase int`: `PhSetup, PhSteal, PhMove, PhActivate, PhThaw, PhBio, PhOver`.
  - `type Options struct{ BeginnerWin bool; LullLimit int }` (по умолчанию `false`, `40`).
  - `type State struct{ Opt Options; Turn int; Active Side; Phase Phase; Die int; Damaged [GridW][GridH]bool; Wh [2][8]Warehouse; Pieces []Piece; Objs []Obj; NextID int; Lull int; Winner int /* -1 нет, 0/1 сторона, 2 ничья */; pending pendingState; rng rand.PCG }`. Без указателей, `Clone()`: копия срезов.
  - `func New(opt Options, seed uint64) *State`: `InitialFill` обеим сторонам, `Phase=PhSetup`, первый расставляющий выбирается rng.
  - `func (s *State) Clone() *State`.
  - `type ActKind int`: `ActPlace, ActSteal, ActSkip, ActMove, ActActivate, ActThaw, ActBioMove, ActEndBio`.
  - `type Action struct{ Kind ActKind; Piece int; To Pos; Explode bool; Gunners []int; Targets []int; Cells []Pos; Res Resource; Target int; FromWh int /* для кражи: 0 левый, 1 правый склад */ }`.
  - `type EvKind int` и `type Event struct{ Kind EvKind; Side Side; From, To Pos; Text string }` (Text по-русски для журнала).
  - `func (s *State) LegalActions() []Action`, `func (s *State) Apply(a Action) ([]Event, error)`; ошибка не меняет состояние (Apply работает на копии и подменяет при успехе).
  - `func (s *State) PieceAt(p Pos) (int, bool)` (индекс в `Pieces`), `func (s *State) ObjsAt(p Pos) []int`.
  - Тестовые помощники в `testutil_test.go`: `blank()`: состояние без фигур, склады пусты, `Phase=PhMove`; `addClone(s, side, level, col) int`; `addBio(s, owner, pos) int`; `addObj(s, kind, owner, pos) int`; `fill(s, side, wh, idxs...)`; `dmg(s, side, level, col)`; `setDie(s, d)`.
- Расстановка: `ActPlace{Piece:-1, To}` ставит нового клона в проходимую клетку своей станции, не поверхность, не занятую. По 5 на сторону, по очереди; потом `Phase=PhSteal` для первого игрока, `Turn=1`.

- [ ] **Шаг 1: тесты**
  - `TestCloneIndependent`: изменение `Pieces`, `Objs`, `Wh` у копии не меняет оригинал.
  - `TestSameSeedSameGame`: два `New(opt, 42)`, одинаковая последовательность `Apply(LegalActions()[0])` 50 раз даёт состояния, равные по `reflect.DeepEqual` (включая rng).
  - `TestSetupPlacement`: `ActPlace` на поверхность и на ячейку склада даёт ошибку; на свободный коридор: нет; после 10 размещений `Phase==PhSteal`, у каждой стороны 5 клонов.
  - `TestApplyErrorKeepsState`: недопустимое действие → ошибка, `DeepEqual` с копией до вызова.
- [ ] **Шаг 2-4:** падают → реализация → проходят.

### Задача 5: движение

**Файлы:**
- Создать: `internal/engine/move.go`
- Тест: `internal/engine/move_test.go`

**Интерфейсы:**
- Потребляет: `GlobalNeighbors`, `Locks`, `WarehouseAt`, `State`.
- Даёт: `func (s *State) Destinations(pieceID int, steps int) []Pos` (без дублей, порядок стабильный), `func (s *State) canPass(pc Piece, p Pos) bool`, `func (s *State) canStop(pc Piece, p Pos) bool`.

Алгоритм: поиск по состояниям (клетка, предыдущая клетка, остаток шагов); шаг в предыдущую клетку запрещён. Для клона или шпиона на шлюзе в начале хода добавляется переход на любой другой свободный неповреждённый шлюз той же станции за 1 шаг, предыдущая клетка после него «нет». Правила проходимости и остановки: §4 спецификации и §13 п.12. Биодрон в складе ходит по ячейкам своего склада (0..9 линейно, ячейка 0 связана с клеткой шахты этого уровня); вышедший (`LeftWh`) в склад не входит.

- [ ] **Шаг 1: тесты**
  - `TestExactSteps`: клон в L1(5), d=3, станция пустая → назначения {L1(2), L1(8)} и ничего ближе.
  - `TestNoReverseFAQ4`: d=6, клон в L1(5): L1(5) не входит в назначения.
  - `TestForkTurns`: клон в L1(2), d=4: назначения включают L2(2) (через L1(0)→L2(0)→L2(1)→L2(2)).
  - `TestPassOwnCannotStop`: свой клон в L1(6), d=2 из L1(5): L1(7) есть, L1(6) нет (d=1).
  - `TestDamagedBlocks`: повреждена L1(6): из L1(5) с d=2 вправо пути нет.
  - `TestEnemyBioBlocksClone`, `TestBioCannotPassEnemyClone`, `TestSpyPassesOwnStationClones`.
  - `TestLockTeleport`: клон на шлюзе L8(0), d=1 → назначения включают свободные шлюзы L8(20), L6(10), L2(10); занятый шлюз не включён; клон не на шлюзе так не может.
  - `TestBioNoLocksFAQ39`: биодрон на шлюзе противника не телепортируется.
  - `TestBioInWarehouse`: биодрон в ячейке 4, d=3 → может в 1 или 7; d=6 из 4 → может выйти в шахту (4→0 четыре шага, шахта пятый, дальше по шахте) и не может вернуться; с `LeftWh=true` ячейки склада не входят в назначения.
  - `TestSurfaceReachableOnlyViaEdges`: из L7(10) с d=6 до поверхности не дойти; из L8(1) d=2 → L9(0) есть.
- [ ] **Шаг 2-4.**

### Задача 6: производство, кислород, особые производственные отсеки, ремонт

**Файлы:**
- Создать: `internal/engine/produce.go`
- Тест: `internal/engine/produce_test.go`

**Интерфейсы:**
- Даёт: `func (s *State) produce(side Side, m Module) (needChoice bool, evs []Event)`; `func (s *State) putOxygenAndThaw(side Side) []Event` (кладёт 1 кислород и при необходимости ставит `pending.thaw[side]++`); `func (s *State) freeLocks(side Side) []Pos`; `func (s *State) CloneCount(side Side) int` (фигуры цвета `side`, без биодронов).
- Событие `EvNoEffect` с причиной в `Text`: «склад кислорода полон», «нет биомассы», «склад закрыт».

- [ ] **Шаг 1: тесты**
  - `TestLichenNoCost`, `TestReactorUraniumToThreeEnergy`.
  - `TestFAQ19DoubleChemOverflow`: кислород 9, биомасса 9 → после двойного химреактора кислород 10, биомасса 7.
  - `TestFAQ11FullOutputNoActivation`: кислород 10, фильтр → ничего не тратится, `EvNoEffect`.
  - `TestFAQ10FilterThawsUpToThree`: клонов 2, кислорода 2, три свободных шлюза. Фильтр тратит 2 (остаётся 0) и кладёт 3 по одному: 1≤2, 2≤2, 3>2, итог `pending.thaw==1`. Второй случай: клонов 0, кислорода 2 → `pending.thaw==3`.
  - `TestFAQ8BlockedOxygenCounts`: 4 ячейки за повреждением с кислородом, 2 доступны, клонов 4; химреактор → 7>4 → клон.
  - `TestFAQ14SpiesCountAsClones`: 7 фигур цвета A, из них 2 шпиона B; кислород 6 → новый не появляется.
  - `TestThawNoFreeLock`: все шлюзы заняты → клона нет, `pending.thaw==0`.
  - `TestFAQ29NukeNoRocket`: нет ракет → оружейная не тратит ресурсы.
  - `TestNukeOnNextRocket`: ракеты в ячейках 5..9 → `Nuke` у ячейки 5.
  - `TestSensorCabin`: биодрон B на станции A → нужен выбор (`needChoice`), после `ActActivate{Target: bioID, Res: Metal}` биодрона нет, металла +1. Без биодронов: ничего.
  - `TestEnergyRepairOptional`, `TestFAQ30DoubleRepairOneDamage` (тратит металл и кислород, снимает 1), `TestRepairNoDamageNotOffered`.
- [ ] **Шаг 2-4.**

### Задача 7: боевые отсеки

**Файлы:**
- Создать: `internal/engine/combat.go`
- Тест: `internal/engine/combat_test.go`

**Интерфейсы:**
- Даёт: `func (s *State) Gunners(station Side) []int` (фигуры цвета `station` на её поверхности); `func (s *State) activationOptions(pieceID int) []Action` (канонический набор: «не активировать», «все доступные наводчики», каждый наводчик по одному; для целевых отсеков: с первой подходящей целью для каждого); `func (s *State) applyActivation(a Action) ([]Event, error)` (принимает любое корректное подмножество наводчиков и целей); `func (s *State) damageCell(p Pos) []Event` (§5 «Повреждение клетки»); `func (s *State) laserTrace(owner Side, y int) []Event`; `func (s *State) launch(kind ObjKind, owner Side, y int, nuke bool) []Event` (ставит у наводчика и сразу двигает на `Die`, см. задачу 8 `flyOne`).

Отсек активирует фигура, стоящая на нём. Станция отсека = `station`, платит `station`, наводчики `station`, владелец объектов `station`; цели выбирает `Active`.

- [ ] **Шаг 1: тесты**
  - `TestFAQ20LaserPerGunner`: 3 наводчика, все выбраны → энергия −3, три повреждения в трёх линиях.
  - `TestFAQ22OneShotPerGunner`: два одинаковых наводчика в `Gunners` → ошибка.
  - `TestLaserHitsObjectFirst`: щит B в линии → щит уничтожен и восстановлен за 1 энергию B (энергия B −1), станция B без повреждений; у B нет энергии → щит снят.
  - `TestFAQ44ShieldBurnsWhenEnergyClosed`.
  - `TestLaserThroughDamagedToWarehouse`: L8 и L7 линии повреждены, L6 в этой линии: ячейка склада → повреждена, ресурс в ней уничтожен.
  - `TestLaserIgnoresOwnObjects`.
  - `TestThermiteLiteralLevel`: d=4 → повреждена клетка L4 станции B в линии; если уже повреждена: биомасса не потрачена.
  - `TestShieldSatellitePlacement`: d=3 → объект в X=SurfaceX+3·Toward; `TestFAQ48OccupiedCell`: клетка занята любым объектом → ошибка.
  - `TestEspionageAnyLevel`: клон B в L2 линии наводчика → `Ctrl==A`, биомасса A −3.
  - `TestFAQ25InterceptOneOfTwo`, `TestFAQ26InterceptIgnoresShield`.
  - `TestCounterEspionage`: шпион B на станции A → снова `Ctrl==A`, биомасса и кислород A −1.
  - `TestSpyActivatesEnemyModule` (Фокус 2): шпион A стоит на лазере станции B → тратится энергия B, луч идёт от наводчиков B в сторону A, повреждение на станции A.
  - `TestDamageKillsOccupants`: клон на клетке, по которой попал лазер, погибает.
- [ ] **Шаг 2-4.**

### Задача 8: полёт, зоны огня, оружейная

**Файлы:**
- Создать: `internal/engine/flight.go`, `internal/engine/zones.go`
- Тест: `internal/engine/flight_test.go`, `internal/engine/zones_test.go`

**Интерфейсы:**
- Даёт: `func (s *State) flyOne(objIdx int, steps int) []Event`; `func (s *State) flyAll(side Side) []Event` (все объекты `side` типов Rocket/Pod с `Launched < Turn`, по возрастанию ID); `func (s *State) resolveZones() []Event`; `func (s *State) armed(color Side) (drill, vibro, explosive bool)`.

Правила: §6, §7, §13 п.8-12 спецификации. Ядерный крест: L8 центра, L8 у Y±1, L7 центра, поверхность центра.

- [ ] **Шаг 1: тесты**
  - `TestRocketHitsFirstStationCell`: ракета A в X=20, d=6 → удар в L8 (X=23), повреждение, ракета исчезла; если L8 уже повреждён: нового жетона нет.
  - `TestRocketStopsOnShield`: щит B в X=15, ракета из X=12, d=5 → обе уничтожены, щит восстановлен за энергию B.
  - `TestRocketStopOnEnemyObject`: остановка на клетке сателлита B → оба уничтожены; пролёт сквозь: оба целы.
  - `TestFAQ49OwnObjectsShareCell`.
  - `TestFAQ46NukeKillsGunnerBehind`: ядерная ракета в L8 линии y, наводчик B на поверхности y → наводчик погиб, жетонов 4 (если все целы), на поверхности жетона нет.
  - `TestFAQ47ShotNukeNoDetonation`: ракета с `Nuke` уничтожена лазером в полёте → повреждений нет.
  - `TestPodLandsDeep`: капсула A у поверхности B, d=4 → биодрон на L6 линии (это ячейка склада: `InWh=true`).
  - `TestFAQ34PodOnOccupied`: посадка на клон B → оба погибли.
  - `TestPodOwnBioShiftsBack` (§13 п.12).
  - `TestJustLaunchedDoesNotFlyAgain`.
  - `TestSatelliteZone`: сателлит A в X=12; ракета B в X=15 (Чебышёв 3) → уничтожена; в X=16: цела; клон B на поверхности B в зоне не бывает, клон-наводчик A вне зоны A не трогается.
  - `TestSatelliteDuelActiveWins`, `TestSatelliteKillsShieldNoRestore`, `TestFAQ42SatelliteNotThroughWalls` (биодрон B в L8 A рядом: жив).
  - `TestDrillKillsAdjacentDiagonal`, `TestVibroRingExactlyTwo` (на расстоянии 1: жив, 2: погиб).
  - `TestMutualActiveWins`, `TestFAQ38SpyVsOwnBioSpyDies`, `TestFAQ31LaserBeforeDrill` (активация лазера происходит, клон гибнет только в конце хода).
  - `TestArmoryWhileStanding`: клон A на буре → у биодронов A есть бур; ушёл: нет.
  - `TestExplosiveLeavesDamage`: вооружённый взрывчаткой ход с `Explode:true` → повреждение в стартовой клетке.
- [ ] **Шаг 2-4.**

### Задача 9: ход целиком

**Файлы:**
- Изменить: `internal/engine/actions.go`
- Создать: `internal/engine/turn.go`
- Тест: `internal/engine/turn_test.go`

**Интерфейсы:**
- Даёт полные `LegalActions`/`Apply` по фазам:
  - `PhSteal`: `ActSteal{Piece, FromWh}` для каждого шпиона Active на клетке шахты L3-L6 противника с допустимой кражей, плюс `ActSkip`. Одна кража за ход. После: бросок (`Die = 1 + rng%6`) и `PhMove`.
  - `PhMove`: `ActMove{Piece, To, Explode}` для каждой фигуры, которой управляет Active (свои клоны и свои шпионы), и каждого назначения; `Explode` вариант добавляется только при взрывчатке. Если ходов нет: автоматически `PhBio` с событием «ходить некому».
  - `PhActivate`: варианты из `activationOptions`; обязательное производство применяется сразу без запроса, если нет выбора.
  - `PhThaw`: `ActThaw{To: lock}` пока `pending.thaw[Active] > 0`; клоны противника от шпиона ставятся автоматически на первый свободный шлюз (порядок `Locks`).
  - `PhBio`: `ActBioMove{Piece, To, Explode}` для каждого биодрона Active, ещё не ходившего в этот ход, плюс `ActEndBio`.
  - После `ActEndBio`: `flyAll(Active)`, `resolveZones()`, проверка победы (задача 10), учёт затишья, `Turn++`, смена `Active`, `PhSteal`.

- [ ] **Шаг 1: тесты**
  - `TestFAQ5MustMoveExactly`: если есть ход, `ActSkip` в `PhMove` недопустим.
  - `TestFAQ6NoMovesFlightStillMoves` (Фокус 1): все клоны заперты, ракета A в полёте → после `ActEndBio` ракета продвинулась на `Die`.
  - `TestStealOncePerTurn`, `TestFAQ36NoStealFromBlocked`, `TestFAQ15StealOxygenThaws`.
  - `TestFAQ16SpyOxygenThawsForOwner`: шпион A на химреакторе B → клон B появился на первом свободном шлюзе B.
  - `TestBioMovesOptionalOncePerTurn`.
  - `TestIllegalActionError` (Фокус 5): `ActMove` в недостижимую клетку → ошибка, состояние неизменно; `Apply` во время `PhOver` → ошибка.
  - `TestRandomPlayNoPanic`: 200 случайных партий по 300 действий (`LegalActions()[rng]`) без паники, `LegalActions` не пуст, пока `Phase != PhOver`.
- [ ] **Шаг 2-4.**

### Задача 10: победа

**Файлы:**
- Создать: `internal/engine/victory.go`
- Тест: `internal/engine/victory_test.go`

**Интерфейсы:**
- Даёт: `func (s *State) CanEverDamage(p Side) bool` по §8 и §13 п.15; `func (s *State) checkEnd() []Event`: выставляет `Winner` и `PhOver`: обычное правило; при `Opt.BeginnerWin`: 15 жетонов на станции; при `Lull >= Opt.LullLimit` (если > 0): меньше жетонов побеждает, равенство = ничья (`Winner=2`).

- [ ] **Шаг 1: тесты**
  - `TestStartPositionBothCanDamage`.
  - `TestNoClonesNoOrdnanceCannot`.
  - `TestFAQ57RocketInFlightCan`.
  - `TestFAQ52BlockedLocksButRepairable`: наводчиков нет, оба крайних шлюза повреждены, металл и ремонт доступны → может.
  - `TestFAQ55Lost`: ресурсов нет, крайние шлюзы повреждены, склад биомассы закрыт, сенсорная рубка повреждена → не может.
  - `TestFAQ53SensorCabinSaves`: как выше, но рубка цела и биодрон противника на станции → может.
  - `TestFAQ56DugInBioWithExplosives`: у B все склады закрыты, но биодрон B в складе A, а клон B может дойти до взрывчатки → B может.
  - `TestWinAndDraw`: A не может, B может → `Winner==1`; оба не могут → `Winner==2`.
  - `TestBeginnerWin15`, `TestLullLimit`.
- [ ] **Шаг 2-4.**

### Задача 11: бот и прогон «бот против бота»

**Файлы:**
- Создать: `internal/ai/bot.go`, `internal/ai/eval.go`, `internal/ai/setup.go`
- Тест: `internal/ai/bot_test.go`, `internal/ai/soak_test.go`

**Интерфейсы:**
- Потребляет: `engine.State`, `LegalActions`, `Apply`, `Clone`, `CanEverDamage`.
- Даёт: `type Level int` (`Easy`, `Normal`); `type Bot struct{ Side engine.Side; Level Level; rng *rand.Rand }`; `func New(side engine.Side, lvl Level, seed uint64) *Bot`; `func (b *Bot) Choose(s *engine.State) engine.Action` (для любой фазы, где `Active==b.Side`; в `PhSetup`: по шаблону из `setup.go`); `func Evaluate(s *engine.State, side engine.Side) float64`.

В `PhMove` бот для каждого хода берёт копию, применяет ход, перебирает канонические активации, затем жадно ходы биодронов, затем `ActEndBio`, и оценивает. `Easy` выбирает случайный из пяти лучших. Веса оценки: повреждения противника +10, свои −10, доступные ресурсы +0.3 за единицу, клоны +3, наводчики +2 (до 4), свои ракеты и капсулы в полёте +4, чужие −4, победа ±1000.

- [ ] **Шаг 1: тесты**
  - `TestBotTakesFreeLaserShot`: позиция, где ход на лазер с наводчиком доступен, а остальные ходы пустые → бот выбирает лазер и стреляет.
  - `TestBotRepairsWhenDamaged`.
  - `TestBotAlwaysLegal`: 50 партий бот против бота, каждое действие бота проходит `Apply` без ошибки.
  - `TestSoak` (`-short` пропускает): 500 партий, seed 1..500, лимит 3000 действий на партию. После каждого `Apply` инварианты: не больше одной фигуры на клетке станции/поверхности; повреждения только на клетках станций (не поверхность, не космос); в каждом складе ≤10; фигуры только на проходимых клетках или в складах (биодроны); каждая партия закончилась (`PhOver`). Печатает статистику: победы A/B/ничьи, средняя длина.
- [ ] **Шаг 2:** падают. **Шаг 3:** реализация. **Шаг 4:** `go test ./internal/ai/ -run Soak -v` проходит; доля ничьих по лимиту затишья ниже 50% (иначе настроить оценку бота).

### Задача 12: картинки

**Файлы:**
- Создать: `assets/prompts.go` (список: имя файла → промпт), `tools/assetprep/main.go`, `assets/embed.go`, `assets/*.png`
- Тест: `assets/embed_test.go`

**Интерфейсы:**
- Даёт: `func assets.Icon(name string) (image.Image, bool)`, `func assets.Background() (image.Image, bool)`.

- [ ] **Шаг 1:** `assets/prompts.go`: промпты на английском для каждого вида отсека из `Specs` (имена файлов `mod_<snake>.png`), `bg_space.png`, `title.png`. Общий стиль: «flat vector game icon, single centered symbol, dark navy background, neon cyan and amber line art, no text, no letters». Ссылок на чужие игры нет.
- [ ] **Шаг 2:** генерация: для каждой записи `freeai image "<промпт>" -o assets/raw/<имя> --size 512x512` (фон 1344x768). Запуск вручную из Bash, в цикле по выводу `go run ./tools/assetprep -list`. Проверить несколько картинок глазами, переделать неудачные.
- [ ] **Шаг 3:** `tools/assetprep`: читает `assets/raw/*.png|jpg|webp`, масштабирует иконки до 64×64 (`x/image/draw.CatmullRom`), фон до 1440×860, пишет в `assets/`. Флаг `-list` печатает имена и промпты.
- [ ] **Шаг 4:** `embed.go` с `//go:embed *.png`; тест `TestAllModuleIconsPresent` проходит, если иконки есть, и `TestMissingIconFallback` проверяет `Icon("nope")` → `false`.
- [ ] **Шаг 5:** `go test ./assets/`.

### Задача 13: отрисовка

**Файлы:**
- Создать: `internal/ui/game.go`, `internal/ui/board.go`, `internal/ui/sidebar.go`, `internal/ui/menu.go`, `internal/ui/theme.go`, `internal/ui/scenes.go`
- Изменить: `cmd/rubezh/main.go` (заменить smoke на `ui.NewGame`)
- Тест: `internal/ui/layout_test.go`

**Интерфейсы:**
- Потребляет: `engine.State` (только чтение), `assets.Icon`.
- Даёт: `func NewGame(cfg Config) *Game`, `type Config struct{ Seed uint64; Screenshot, Scene string }`; константы `ScreenW=1440, ScreenH=860, Cell=34, BoardX0=8, BoardY0=60, SideX=1070`; `func cellRect(p engine.Pos) image.Rectangle`; `func screenToCell(x, y int) (engine.Pos, bool)`.
- Сцены для снимков (`-scene`): `menu`, `start` (после расстановки), `battle` (позиция с ракетами, капсулой, щитом, сателлитом, повреждениями, биодроном в складе), `over`.
- Рисуется: фон, клетки станций по виду отсека (иконка или процедурная плитка с цветом группы и сокращением), склады с кубиками ресурсов, повреждения (крест), фигуры векторно (клон: круг цвета стороны, шпион: круг с обводкой цвета управляющего, биодрон: ромб, ракета: треугольник, ядерная: с символом, капсула, сателлит: звезда, щит: дуга), сайдбар: чей ход, кубик, полосы складов обеих сторон, журнал последних 14 событий, кнопки.

- [ ] **Шаг 1: тест** `TestScreenToCellRoundTrip`: для всех клеток центр `cellRect` → `screenToCell` возвращает ту же клетку; точка за полем → `false`.
- [ ] **Шаг 2-3:** тест падает → реализация → проходит.
- [ ] **Шаг 4:** снимки всех четырёх сцен: `go run ./cmd/rubezh -scene battle -screenshot /tmp/claude-1000/rubezh-battle.png` и т.д. Открыть каждый, проверить читаемость, наложения, кириллицу.

### Задача 14: взаимодействие, анимация, бот в игре

**Файлы:**
- Создать: `internal/ui/input.go`, `internal/ui/panel.go`, `internal/ui/anim.go`, `internal/ui/help.go`
- Тест: `internal/ui/input_test.go`

**Интерфейсы:**
- Потребляет: `engine.LegalActions/Apply`, `ai.Bot.Choose`.
- Даёт: `type selection struct{ piece int; dests []engine.Pos; gunners map[int]bool; targets map[int]int; cells []engine.Pos }`; `func (g *Game) handleClick(p engine.Pos)`; `func (g *Game) buildActivation() engine.Action`.

Поведение: расстановка кликами; клик по своей фигуре → подсветка назначений из `LegalActions`; клик по назначению → `Apply`. Активация: панель с названием отсека, ценой и кнопками «Применить» / «Не активировать», клик по наводчикам на поверхности переключает выбор, для целевых отсеков клик по цели, для ремонта клик по повреждениям, для рубки: выбор ресурса кнопками. Кража, выбор шлюза, ходы биодронов, «Закончить ход». Наведение на клетку: подсказка с названием, ценой и описанием из `Specs`. Ход бота: одно действие раз в 400 мс. Анимации по событиям: полёт (интерполяция 300 мс), лазер (линия 250 мс), взрыв (вспышка). Ошибка `Apply` показывается в сайдбаре красным. Меню: «Против бота», «Вдвоём», «Правила», «Настройки» (победа новичка, лимит затишья 0/40/80, уровень бота), «Выход». «Правила»: краткая справка своими словами.

- [ ] **Шаг 1: тесты** (без окна, на `Game` с состоянием из сцены):
  - `TestClickSelectsAndMoves`: клик по своему клону выделяет его, клик по назначению меняет позицию клона в `State`.
  - `TestClickWrongCellKeepsSelection`.
  - `TestGunnerToggleBuildsAction`: выбор двух наводчиков → `buildActivation().Gunners` из двух ID.
  - `TestBotTurnProgresses`: режим против бота, ход бота: после N вызовов `Update` с шагом времени `Phase`/`Active` сменились.
- [ ] **Шаг 2-4.**
- [ ] **Шаг 5:** снимки сцен `battle` и `start` с выделенной фигурой и открытой панелью активации (добавить в `scenes.go` сцены `select` и `activate`), просмотреть PNG.

### Задача 15: README и итоговая проверка

**Файлы:**
- Создать: `README.md`

- [ ] **Шаг 1:** README по-русски: что это, как собрать (`go build -o rubezh ./cmd/rubezh`), как играть (кратко), флаги, структура, откуда механика (настольная игра К. Селезнёва, своя графика и раскладка). Прогнать через humanizer-ru сканер, ≥85.
- [ ] **Шаг 2:** `go vet ./... && go test ./...` и `go test ./internal/ai -run Soak`: всё зелёное.
- [ ] **Шаг 3:** снимки всех сцен, просмотр.
- [ ] **Шаг 4:** ревью всего кода свежим проверяющим (`superpowers:requesting-code-review`).
