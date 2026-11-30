package game

import (
	"testing"

	"septikon-online/internal/board"
)

func TestSatelliteCoversPosition(t *testing.T) {
	satellite := Satellite{
		ID:      "satellite-1",
		OwnerID: "player1",
		Active:  true,
		SpacePosition: &board.SpacePosition{
			Lane: 10,
			Step: 7,
		},
	}

	tests := []struct {
		name     string
		position board.SpacePosition
		expected bool
	}{
		{"same position", board.SpacePosition{Lane: 10, Step: 7}, true},
		{"three cells horizontally", board.SpacePosition{Lane: 13, Step: 7}, true},
		{"three cells vertically", board.SpacePosition{Lane: 10, Step: 10}, true},
		{"three cells diagonally", board.SpacePosition{Lane: 13, Step: 10}, true},
		{"outside horizontal range", board.SpacePosition{Lane: 14, Step: 7}, false},
		{"outside diagonal range", board.SpacePosition{Lane: 14, Step: 11}, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := satelliteCoversPosition(satellite, test.position)
			if got != test.expected {
				t.Fatalf("ожидалось %v, получено %v", test.expected, got)
			}
		})
	}
}

func TestInactiveSatelliteDoesNotCoverPosition(t *testing.T) {
	satellite := Satellite{
		ID:            "satellite-1",
		OwnerID:       "player1",
		Active:        false,
		SpacePosition: &board.SpacePosition{Lane: 10, Step: 7},
	}

	position := board.SpacePosition{Lane: 10, Step: 7}

	if satelliteCoversPosition(satellite, position) {
		t.Fatal("неактивный сателлит не должен контролировать клетки")
	}
}

func TestSatelliteWithoutSpacePositionDoesNotCoverPosition(t *testing.T) {
	satellite := Satellite{
		ID:      "satellite-1",
		OwnerID: "player1",
		Active:  true,
	}

	position := board.SpacePosition{Lane: 10, Step: 7}

	if satelliteCoversPosition(satellite, position) {
		t.Fatal("сателлит без координат не должен контролировать клетки")
	}
}
