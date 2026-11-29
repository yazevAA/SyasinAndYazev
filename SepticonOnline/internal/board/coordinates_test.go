package board

import (
	"errors"
	"testing"
)

func TestValidateUndergroundPosition(t *testing.T) {
	tests := []struct {
		name     string
		level    int
		position int
		wantErr  bool
	}{
		{
			name:     "первая позиция",
			level:    1,
			position: 1,
		},
		{
			name:     "последняя позиция",
			level:    8,
			position: 21,
		},
		{
			name:     "нулевой уровень",
			level:    0,
			position: 1,
			wantErr:  true,
		},
		{
			name:     "поверхность",
			level:    9,
			position: 1,
			wantErr:  true,
		},
		{
			name:     "нулевая позиция",
			level:    1,
			position: 0,
			wantErr:  true,
		},
		{
			name:     "позиция за пределами уровня",
			level:    1,
			position: 22,
			wantErr:  true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateUndergroundPosition(
				test.level,
				test.position,
			)

			if test.wantErr && !errors.Is(err, ErrInvalidPosition) {
				t.Fatalf("ожидалась ошибка ErrInvalidPosition, получено: %v", err)
			}

			if !test.wantErr && err != nil {
				t.Fatalf("не ожидалась ошибка, получено: %v", err)
			}
		})
	}
}

func TestFindCompartmentAt(t *testing.T) {
	b := NewBoard()

	compartment, err := b.FindCompartmentAt(3, 7)
	if err != nil {
		t.Fatalf("не удалось найти отсек: %v", err)
	}

	if compartment.ID != "L3-C7" {
		t.Errorf("ожидался L3-C7, получен %s", compartment.ID)
	}

	if compartment.Level != 3 {
		t.Errorf("ожидался уровень 3, получен %d", compartment.Level)
	}

	if compartment.Position != 7 {
		t.Errorf("ожидалась позиция 7, получена %d", compartment.Position)
	}
}

func TestFindCompartmentAtInvalidCoordinates(t *testing.T) {
	b := NewBoard()

	_, err := b.FindCompartmentAt(9, 1)

	if !errors.Is(err, ErrInvalidPosition) {
		t.Errorf("ожидалась ErrInvalidPosition, получено: %v", err)
	}
}

func TestFindCompartmentAtInvalidBoard(t *testing.T) {
	b := NewBoard()
	b.Levels = b.Levels[:7]

	_, err := b.FindCompartmentAt(1, 1)

	if !errors.Is(err, ErrInvalidBoard) {
		t.Errorf("ожидалась ErrInvalidBoard, получено: %v", err)
	}
}
