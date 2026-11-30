package game

import (
	"errors"

	"septikon-online/internal/player"
	"septikon-online/internal/rocket"
	"septikon-online/internal/turns"
)

// GameStatus — состояние игровой партии.
type GameStatus string

const (
	StatusWaiting  GameStatus = "waiting"
	StatusPlaying  GameStatus = "playing"
	StatusFinished GameStatus = "finished"
)

// Game — основная структура игровой партии.
type Game struct {
	ID          string          `json:"id"`
	Status      GameStatus      `json:"status"`
	Players     []player.Player `json:"players"`
	Rockets     []rocket.Rocket `json:"rockets"`
	Satellites  []Satellite     `json:"satellites"`
	Shields     []EnergyShield  `json:"shields"`
	Biodrones   []Biodrone      `json:"biodrones"`
	TurnManager *turns.Manager  `json:"turn"`
	WinnerID    string          `json:"winnerId,omitempty"`
	Repairs     []RepairTask    `json:"repairs"`
}

// NewGame создаёт новую игровую партию.
func NewGame(
	gameID string,
	player1ID string,
	player1Name string,
	player2ID string,
	player2Name string,
) (*Game, error) {
	if gameID == "" || player1ID == "" || player2ID == "" {
		return nil, errors.New("ID игры и игроков не могут быть пустыми")
	}

	if player1ID == player2ID {
		return nil, errors.New("игроки должны иметь разные ID")
	}

	if player1Name == "" || player2Name == "" {
		return nil, errors.New("имена игроков не могут быть пустыми")
	}

	player1, err := player.NewPlayer(player1ID, player1Name)
	if err != nil {
		return nil, err
	}

	player2, err := player.NewPlayer(player2ID, player2Name)
	if err != nil {
		return nil, err
	}

	players := []player.Player{
		player1,
		player2,
	}

	turnManager, err := turns.NewManager(
		[]string{player1ID, player2ID},
	)
	if err != nil {
		return nil, err
	}

	return &Game{
		ID:          gameID,
		Status:      StatusPlaying,
		Players:     players,
		Rockets:     make([]rocket.Rocket, 0),
		Satellites:  make([]Satellite, 0),
		Shields:     make([]EnergyShield, 0),
		Biodrones:   make([]Biodrone, 0),
		TurnManager: turnManager,
		Repairs:     make([]RepairTask, 0),
	}, nil
}

// FindPlayer находит игрока по ID.
func (g *Game) FindPlayer(playerID string) (*player.Player, error) {
	for i := range g.Players {
		if g.Players[i].ID == playerID {
			return &g.Players[i], nil
		}
	}

	return nil, errors.New("игрок не найден")
}

// CheckTurn проверяет, может ли игрок выполнять действия.
func (g *Game) CheckTurn(playerID string) error {
	if g.Status != StatusPlaying {
		return errors.New("партия не активна")
	}

	if g.TurnManager == nil {
		return errors.New("менеджер ходов не инициализирован")
	}

	if !g.TurnManager.IsPlayerTurn(playerID) {
		return errors.New("сейчас ход другого игрока")
	}

	return nil
}
