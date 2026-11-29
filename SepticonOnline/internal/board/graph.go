package board

import (
	"errors"
	"fmt"
	"sort"
)

var (
	ErrInvalidStationPosition = errors.New("недопустимая позиция станции")
	ErrPassageAlreadyExists   = errors.New("проход уже существует")
	ErrPassageNotFound        = errors.New("проход не существует")
)

// StationPosition описывает подземный отсек.
// Поверхность намеренно не входит в этот тип.
type StationPosition struct {
	Level    int `json:"level"`
	Position int `json:"position"`
}

// SurfacePosition описывает позицию на поверхности.
// Это не отсек станции.
type SurfacePosition struct {
	Position int `json:"position"`
}

// SurfacePassage описывает выход из подземного уровня
// на поверхность через шлюз.
type SurfacePassage struct {
	Compartment StationPosition `json:"compartment"`
	Surface     SurfacePosition `json:"surface"`
}

// PassageGraph хранит двусторонние проходы
// между подземными отсеками.
type PassageGraph struct {
	adjacency map[StationPosition]map[StationPosition]struct{}
}

func NewPassageGraph() *PassageGraph {
	return &PassageGraph{
		adjacency: make(map[StationPosition]map[StationPosition]struct{}),
	}
}

func ValidateStationPosition(position StationPosition) error {
	if position.Level < 1 || position.Level > UndergroundLevels {
		return fmt.Errorf(
			"%w: подземный уровень должен быть от 1 до %d",
			ErrInvalidStationPosition,
			UndergroundLevels,
		)
	}

	if position.Position < 1 ||
		position.Position > CompartmentsPerLevel {
		return fmt.Errorf(
			"%w: позиция должна быть от 1 до %d",
			ErrInvalidStationPosition,
			CompartmentsPerLevel,
		)
	}

	return nil
}

func ValidateSurfacePosition(position SurfacePosition) error {
	if position.Position < 1 ||
		position.Position > CompartmentsPerLevel {
		return fmt.Errorf(
			"недопустимая позиция поверхности: должно быть от 1 до %d",
			CompartmentsPerLevel,
		)
	}

	return nil
}

func (g *PassageGraph) Connect(
	from StationPosition,
	to StationPosition,
) error {
	if g == nil {
		return ErrInvalidBoard
	}

	if err := ValidateStationPosition(from); err != nil {
		return err
	}

	if err := ValidateStationPosition(to); err != nil {
		return err
	}

	if from == to {
		return errors.New("нельзя соединить позицию саму с собой")
	}

	if g.adjacency == nil {
		g.adjacency = make(
			map[StationPosition]map[StationPosition]struct{},
		)
	}

	if _, exists := g.adjacency[from][to]; exists {
		return ErrPassageAlreadyExists
	}

	if g.adjacency[from] == nil {
		g.adjacency[from] = make(map[StationPosition]struct{})
	}

	if g.adjacency[to] == nil {
		g.adjacency[to] = make(map[StationPosition]struct{})
	}

	g.adjacency[from][to] = struct{}{}
	g.adjacency[to][from] = struct{}{}

	return nil
}

func (g *PassageGraph) IsConnected(
	from StationPosition,
	to StationPosition,
) bool {
	if g == nil {
		return false
	}

	_, exists := g.adjacency[from][to]
	return exists
}

func (g *PassageGraph) Neighbors(
	position StationPosition,
) ([]StationPosition, error) {
	if g == nil {
		return nil, ErrInvalidBoard
	}

	if err := ValidateStationPosition(position); err != nil {
		return nil, err
	}

	result := make([]StationPosition, 0, len(g.adjacency[position]))

	for neighbor := range g.adjacency[position] {
		result = append(result, neighbor)
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Level != result[j].Level {
			return result[i].Level < result[j].Level
		}

		return result[i].Position < result[j].Position
	})

	return result, nil
}

// NewStandardPassageGraph создаёт граф подземной станции.
//
// Горизонтальные проходы соединяют соседние отсеки.
// Межуровневые переходы задаются отдельно.

// NewStandardPassageGraph создаёт граф подземной станции.
//
// Горизонтальные проходы соединяют соседние позиции.
// Межуровневые переходы расположены по краям уровней 1–2 и 7–8.
// Центральная шахта проходит через позицию 11 уровней 2–7.
func NewStandardPassageGraph() *PassageGraph {
	graph := NewPassageGraph()

	// Горизонтальные проходы подземных уровней.
	for level := 1; level <= UndergroundLevels; level++ {
		for position := 1; position < CompartmentsPerLevel; position++ {
			from := StationPosition{
				Level:    level,
				Position: position,
			}

			to := StationPosition{
				Level:    level,
				Position: position + 1,
			}

			mustConnect(graph, from, to)
		}
	}

	// Переходы между уровнями 1 и 2.
	connectVerticalPassages(graph, 1, 2)

	// Переходы между уровнями 7 и 8.
	connectVerticalPassages(graph, 7, 8)

	// Центральная шахта: последовательные переходы
	// между позициями 11 уровней со второго по седьмой.
	for level := 2; level < 7; level++ {
		mustConnect(
			graph,
			StationPosition{Level: level, Position: 11},
			StationPosition{Level: level + 1, Position: 11},
		)
	}

	return graph
}

func connectVerticalPassages(
	graph *PassageGraph,
	lowerLevel int,
	upperLevel int,
) {
	for _, position := range []int{1, CompartmentsPerLevel} {
		mustConnect(
			graph,
			StationPosition{
				Level:    lowerLevel,
				Position: position,
			},
			StationPosition{
				Level:    upperLevel,
				Position: position,
			},
		)
	}
}

func mustConnect(
	graph *PassageGraph,
	from StationPosition,
	to StationPosition,
) {
	if err := graph.Connect(from, to); err != nil {
		panic(err)
	}
}

// StandardSurfacePassages возвращает два шлюза,
// соединяющих восьмой уровень с поверхностью.
func StandardSurfacePassages() []SurfacePassage {
	return []SurfacePassage{
		{
			Compartment: StationPosition{
				Level:    8,
				Position: 1,
			},
			Surface: SurfacePosition{
				Position: 1,
			},
		},
		{
			Compartment: StationPosition{
				Level:    8,
				Position: CompartmentsPerLevel,
			},
			Surface: SurfacePosition{
				Position: CompartmentsPerLevel,
			},
		},
	}
}

// SurfaceNeighbors возвращает соседние позиции поверхности.
// Поверхность является отдельной дорожкой, не набором отсеков.
func SurfaceNeighbors(
	position SurfacePosition,
) ([]SurfacePosition, error) {
	if err := ValidateSurfacePosition(position); err != nil {
		return nil, err
	}

	result := make([]SurfacePosition, 0, 2)

	if position.Position > 1 {
		result = append(result, SurfacePosition{
			Position: position.Position - 1,
		})
	}

	if position.Position < CompartmentsPerLevel {
		result = append(result, SurfacePosition{
			Position: position.Position + 1,
		})
	}

	return result, nil
}
