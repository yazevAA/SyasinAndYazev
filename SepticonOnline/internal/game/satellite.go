package game

import (
	"errors"
	"fmt"
	"math/rand"

	"septikon-online/internal/board"
)

// prepareSatelliteLaunch подготавливает запуск боевого сателлита.
func (g *Game) prepareSatelliteLaunch(
	playerID string,
	gunnerID string,
) (Satellite, error) {
	if gunnerID == "" {
		return Satellite{}, errors.New("ID наводчика не может быть пустым")
	}

	gunner, err := g.FindGunner(playerID, gunnerID)
	if err != nil {
		return Satellite{}, err
	}

	usedIDs := make(map[string]struct{}, len(g.Satellites))

	for _, existing := range g.Satellites {
		usedIDs[existing.ID] = struct{}{}
	}

	satelliteID := nextSatelliteID(usedIDs)

	satellite, err := NewSatellite(
		satelliteID,
		playerID,
		gunner.Position,
	)
	if err != nil {
		return Satellite{}, err
	}

	// Отдельный бросок кубика для запуска сателлита.
	diceResult := rand.Intn(6) + 1

	satellite.SpacePosition = &board.SpacePosition{
		Lane: gunner.Position.Position,
		Step: diceResult,
	}

	return satellite, nil
}

// nextSatelliteID генерирует свободный ID сателлита.
func nextSatelliteID(usedIDs map[string]struct{}) string {
	for number := 1; ; number++ {
		id := fmt.Sprintf("satellite-%d", number)

		if _, exists := usedIDs[id]; !exists {
			return id
		}
	}
}
