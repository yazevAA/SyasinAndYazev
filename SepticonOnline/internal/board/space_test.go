package board

import "testing"

func TestValidateSpacePosition(t *testing.T) {
	tests := []struct {
		name     string
		position SpacePosition
		wantErr  bool
	}{
		{
			name:     "поверхность отправителя",
			position: SpacePosition{Lane: 1, Step: 0},
		},
		{
			name:     "первая клетка космоса",
			position: SpacePosition{Lane: 1, Step: 1},
		},
		{
			name:     "последняя клетка космоса",
			position: SpacePosition{Lane: 21, Step: 13},
		},
		{
			name:     "поверхность получателя",
			position: SpacePosition{Lane: 21, Step: 14},
		},
		{
			name:     "нулевая линия",
			position: SpacePosition{Lane: 0, Step: 1},
			wantErr:  true,
		},
		{
			name:     "линия за пределами поля",
			position: SpacePosition{Lane: 22, Step: 1},
			wantErr:  true,
		},
		{
			name:     "позиция перед началом маршрута",
			position: SpacePosition{Lane: 1, Step: -1},
			wantErr:  true,
		},
		{
			name:     "позиция после станции",
			position: SpacePosition{Lane: 1, Step: 15},
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSpacePosition(tt.position)

			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateSpacePosition() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAdvanceSpacePosition(t *testing.T) {
	tests := []struct {
		name     string
		start    SpacePosition
		dice     int
		expected SpacePosition
		wantErr  bool
	}{
		{
			name:     "движение на три клетки",
			start:    SpacePosition{Lane: 5, Step: 0},
			dice:     3,
			expected: SpacePosition{Lane: 5, Step: 3},
		},
		{
			name:     "движение по космосу",
			start:    SpacePosition{Lane: 5, Step: 10},
			dice:     2,
			expected: SpacePosition{Lane: 5, Step: 12},
		},
		{
			name:     "достижение станции",
			start:    SpacePosition{Lane: 5, Step: 12},
			dice:     4,
			expected: SpacePosition{Lane: 5, Step: 14},
		},
		{
			name:    "попытка движения после прибытия",
			start:   SpacePosition{Lane: 5, Step: 14},
			dice:    1,
			wantErr: true,
		},
		{
			name:    "некорректный результат кубика",
			start:   SpacePosition{Lane: 5, Step: 0},
			dice:    7,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := AdvanceSpacePosition(tt.start, tt.dice)

			if (err != nil) != tt.wantErr {
				t.Fatalf("AdvanceSpacePosition() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			if got != tt.expected {
				t.Fatalf("получена позиция %+v, ожидалась %+v", got, tt.expected)
			}
		})
	}
}

func TestSpacePositionHelpers(t *testing.T) {
	if (SpacePosition{Lane: 1, Step: 0}).IsInOpenSpace() {
		t.Fatal("поверхность отправителя не должна считаться космосом")
	}

	if !(SpacePosition{Lane: 1, Step: 1}).IsInOpenSpace() {
		t.Fatal("первая клетка должна считаться космосом")
	}

	if !(SpacePosition{Lane: 1, Step: 13}).IsInOpenSpace() {
		t.Fatal("последняя клетка космоса должна считаться космосом")
	}

	if !(SpacePosition{Lane: 1, Step: 14}).IsAtTargetStation() {
		t.Fatal("позиция 14 должна обозначать станцию-цель")
	}
}
