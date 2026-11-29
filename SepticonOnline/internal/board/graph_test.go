package board

import (
	"errors"
	"fmt"
	"testing"
)

func TestConnectCreatesBidirectionalPassage(t *testing.T) {
	graph := NewPassageGraph()

	a := StationPosition{Level: 1, Position: 1}
	b := StationPosition{Level: 1, Position: 2}

	if err := graph.Connect(a, b); err != nil {
		t.Fatal(err)
	}

	if !graph.IsConnected(a, b) {
		t.Fatal("не создан проход от A к B")
	}

	if !graph.IsConnected(b, a) {
		t.Fatal("не создан обратный проход от B к A")
	}
}

func TestConnectRejectsInvalidPositions(t *testing.T) {
	tests := []struct {
		name string
		from StationPosition
		to   StationPosition
	}{
		{
			name: "нулевой уровень",
			from: StationPosition{Level: 0, Position: 1},
			to:   StationPosition{Level: 1, Position: 1},
		},
		{
			name: "поверхность не является подземным уровнем",
			from: StationPosition{Level: 9, Position: 1},
			to:   StationPosition{Level: 8, Position: 1},
		},
		{
			name: "позиция меньше единицы",
			from: StationPosition{Level: 1, Position: 0},
			to:   StationPosition{Level: 1, Position: 1},
		},
		{
			name: "позиция больше 21",
			from: StationPosition{Level: 1, Position: 22},
			to:   StationPosition{Level: 1, Position: 1},
		},
		{
			name: "позиция соединяется сама с собой",
			from: StationPosition{Level: 1, Position: 1},
			to:   StationPosition{Level: 1, Position: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			graph := NewPassageGraph()

			if err := graph.Connect(tt.from, tt.to); err == nil {
				t.Fatal("ожидалась ошибка")
			}
		})
	}
}

func TestConnectRejectsDuplicatePassage(t *testing.T) {
	graph := NewPassageGraph()

	a := StationPosition{Level: 1, Position: 1}
	b := StationPosition{Level: 1, Position: 2}

	if err := graph.Connect(a, b); err != nil {
		t.Fatal(err)
	}

	if err := graph.Connect(a, b); !errors.Is(err, ErrPassageAlreadyExists) {
		t.Fatalf("ожидалась ErrPassageAlreadyExists, получено %v", err)
	}
}

func TestStandardPassageGraph(t *testing.T) {
	graph := NewStandardPassageGraph()

	tests := []struct {
		name string
		a    StationPosition
		b    StationPosition
		want bool
	}{
		{
			name: "соседние отсеки",
			a:    StationPosition{Level: 1, Position: 1},
			b:    StationPosition{Level: 1, Position: 2},
			want: true,
		},
		{
			name: "переход 1-2 слева",
			a:    StationPosition{Level: 1, Position: 1},
			b:    StationPosition{Level: 2, Position: 1},
			want: true,
		},
		{
			name: "переход 1-2 справа",
			a:    StationPosition{Level: 1, Position: 21},
			b:    StationPosition{Level: 2, Position: 21},
			want: true,
		},
		{
			name: "переход 7-8 слева",
			a:    StationPosition{Level: 7, Position: 1},
			b:    StationPosition{Level: 8, Position: 1},
			want: true,
		},
		{
			name: "переход 7-8 справа",
			a:    StationPosition{Level: 7, Position: 21},
			b:    StationPosition{Level: 8, Position: 21},
			want: true,
		},
		{
			name: "центральная шахта 2-3",
			a:    StationPosition{Level: 2, Position: 11},
			b:    StationPosition{Level: 3, Position: 11},
			want: true,
		},
		{
			name: "центральная шахта 3-4",
			a:    StationPosition{Level: 3, Position: 11},
			b:    StationPosition{Level: 4, Position: 11},
			want: true,
		},
		{
			name: "центральная шахта 4-5",
			a:    StationPosition{Level: 4, Position: 11},
			b:    StationPosition{Level: 5, Position: 11},
			want: true,
		},
		{
			name: "центральная шахта 5-6",
			a:    StationPosition{Level: 5, Position: 11},
			b:    StationPosition{Level: 6, Position: 11},
			want: true,
		},
		{
			name: "центральная шахта 6-7",
			a:    StationPosition{Level: 6, Position: 11},
			b:    StationPosition{Level: 7, Position: 11},
			want: true,
		},
		{
			name: "нет прямого перехода 2-7",
			a:    StationPosition{Level: 2, Position: 11},
			b:    StationPosition{Level: 7, Position: 11},
			want: false,
		},
		{
			name: "нет перехода 3-4 вне шахты",
			a:    StationPosition{Level: 3, Position: 5},
			b:    StationPosition{Level: 4, Position: 5},
			want: false,
		},
		{
			name: "нет перехода 6-7 вне шахты",
			a:    StationPosition{Level: 6, Position: 5},
			b:    StationPosition{Level: 7, Position: 5},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := graph.IsConnected(tt.a, tt.b)

			if got != tt.want {
				t.Fatalf("IsConnected() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

func TestSurfaceIsSeparateFromUndergroundGraph(t *testing.T) {
	graph := NewStandardPassageGraph()

	if _, err := graph.Neighbors(
		StationPosition{Level: 9, Position: 1},
	); err == nil {
		t.Fatal("уровень 9 не должен приниматься как подземный отсек")
	}

	passages := StandardSurfacePassages()

	if len(passages) != 2 {
		t.Fatalf("ожидалось 2 шлюза, получено %d", len(passages))
	}

	if passages[0].Compartment != (StationPosition{Level: 8, Position: 1}) {
		t.Fatal("неверный левый шлюз")
	}

	if passages[1].Compartment != (StationPosition{Level: 8, Position: 21}) {
		t.Fatal("неверный правый шлюз")
	}
}

func TestSurfaceNeighbors(t *testing.T) {
	neighbors, err := SurfaceNeighbors(SurfacePosition{Position: 10})
	if err != nil {
		t.Fatal(err)
	}

	if len(neighbors) != 2 {
		t.Fatalf("ожидалось 2 соседа, получено %d", len(neighbors))
	}

	if neighbors[0].Position != 9 || neighbors[1].Position != 11 {
		t.Fatalf("неверные соседи: %+v", neighbors)
	}
}

func TestSurfaceNeighborsAtEdges(t *testing.T) {
	left, err := SurfaceNeighbors(SurfacePosition{Position: 1})
	if err != nil {
		t.Fatal(err)
	}

	if len(left) != 1 || left[0].Position != 2 {
		t.Fatalf("неверные соседи левого края: %+v", left)
	}

	right, err := SurfaceNeighbors(SurfacePosition{Position: 21})
	if err != nil {
		t.Fatal(err)
	}

	if len(right) != 1 || right[0].Position != 20 {
		t.Fatalf("неверные соседи правого края: %+v", right)
	}
}

func TestValidateSurfacePosition(t *testing.T) {
	tests := []struct {
		name     string
		position SurfacePosition
		wantErr  bool
	}{
		{
			name:     "первая позиция",
			position: SurfacePosition{Position: 1},
		},
		{
			name:     "последняя позиция",
			position: SurfacePosition{Position: 21},
		},
		{
			name:     "нулевая позиция",
			position: SurfacePosition{Position: 0},
			wantErr:  true,
		},
		{
			name:     "позиция за пределами",
			position: SurfacePosition{Position: 22},
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSurfacePosition(tt.position)

			if (err != nil) != tt.wantErr {
				t.Fatalf("получена ошибка %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
func TestStandardPassageGraphHorizontalConnectionsAllLevels(t *testing.T) {
	graph := NewStandardPassageGraph()

	for level := 1; level <= UndergroundLevels; level++ {
		t.Run(fmt.Sprintf("level_%d", level), func(t *testing.T) {
			for position := 1; position < CompartmentsPerLevel; position++ {
				a := StationPosition{
					Level:    level,
					Position: position,
				}

				b := StationPosition{
					Level:    level,
					Position: position + 1,
				}

				if !graph.IsConnected(a, b) {
					t.Fatalf("нет горизонтального прохода: %+v -> %+v", a, b)
				}
			}
		})
	}
}

func TestStandardSurfacePassagePositions(t *testing.T) {
	passages := StandardSurfacePassages()

	expected := []SurfacePosition{
		{Position: 1},
		{Position: 21},
	}

	if len(passages) != len(expected) {
		t.Fatalf("ожидалось %d выходов, получено %d", len(expected), len(passages))
	}

	for i, passage := range passages {
		if err := ValidateStationPosition(passage.Compartment); err != nil {
			t.Fatalf("некорректная позиция отсека: %v", err)
		}

		if err := ValidateSurfacePosition(passage.Surface); err != nil {
			t.Fatalf("некорректная позиция поверхности: %v", err)
		}

		if passage.Compartment.Level != UndergroundLevels {
			t.Errorf("ожидался выход с уровня %d", UndergroundLevels)
		}

		if passage.Surface != expected[i] {
			t.Errorf("ожидалась позиция поверхности %+v, получена %+v",
				expected[i], passage.Surface)
		}
	}
}

func TestValidateStationPosition(t *testing.T) {
	tests := []struct {
		name     string
		position StationPosition
		wantErr  bool
	}{
		{
			name:     "first_position",
			position: StationPosition{Level: 1, Position: 1},
		},
		{
			name:     "last_position",
			position: StationPosition{Level: 8, Position: 21},
		},
		{
			name:     "level_zero",
			position: StationPosition{Level: 0, Position: 1},
			wantErr:  true,
		},
		{
			name:     "surface_level",
			position: StationPosition{Level: 9, Position: 1},
			wantErr:  true,
		},
		{
			name:     "position_zero",
			position: StationPosition{Level: 1, Position: 0},
			wantErr:  true,
		},
		{
			name:     "position_too_large",
			position: StationPosition{Level: 1, Position: 22},
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateStationPosition(tt.position)

			if (err != nil) != tt.wantErr {
				t.Fatalf("получена ошибка %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
