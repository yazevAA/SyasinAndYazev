// Package proto описывает сообщения между клиентом и сервером (JSON).
package proto

import (
	"encoding/json"
	"time"

	"rubezh/internal/engine"
)

// Version — версия сетевого протокола. Клиент и сервер должны совпадать.
const Version = 1

// Player — игрок в API.
type Player struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Rating int    `json:"rating"`
	Wins   int    `json:"wins"`
	Losses int    `json:"losses"`
	Draws  int    `json:"draws"`
}

// RegisterRequest — запрос регистрации.
type RegisterRequest struct {
	Name string `json:"name"`
}

// RegisterResponse — ответ регистрации с токеном.
type RegisterResponse struct {
	Player
	Token string `json:"token"`
}

// Статусы партии.
const (
	StatusWaiting  = "waiting"
	StatusPlaying  = "playing"
	StatusFinished = "finished"
	StatusAborted  = "aborted"
)

// Game — партия в API.
type Game struct {
	ID         string         `json:"id"`
	Status     string         `json:"status"`
	PlayerA    string         `json:"player_a"`
	PlayerB    string         `json:"player_b,omitempty"`
	Options    engine.Options `json:"options"`
	Winner     *int           `json:"winner,omitempty"` // 0 синие, 1 красные, 2 ничья
	Turns      int            `json:"turns"`
	CreatedAt  time.Time      `json:"created_at"`
	FinishedAt *time.Time     `json:"finished_at,omitempty"`
}

// CreateGameRequest — параметры новой партии.
type CreateGameRequest struct {
	BeginnerWin bool `json:"beginner_win"`
	LullLimit   *int `json:"lull_limit,omitempty"` // по умолчанию 40
}

// Move — принятое действие.
type Move struct {
	Seq    int           `json:"seq"`
	Side   int           `json:"side"`
	Action engine.Action `json:"action"`
	At     time.Time     `json:"at"`
}

// Error — ответ с ошибкой.
type Error struct {
	Error string `json:"error"`
}

// Типы сообщений WebSocket.
const (
	MsgAction   = "action"
	MsgPing     = "ping"
	MsgState    = "state"
	MsgReject   = "reject"
	MsgOpponent = "opponent"
	MsgPong     = "pong"
)

// ClientMsg — сообщение клиента по WebSocket.
type ClientMsg struct {
	Type   string         `json:"type"`
	Action *engine.Action `json:"action,omitempty"`
}

// ServerMsg — сообщение сервера по WebSocket.
type ServerMsg struct {
	Type   string          `json:"type"`
	Seq    int             `json:"seq,omitempty"`
	Side   int             `json:"side"`             // сторона получателя
	State  json.RawMessage `json:"state,omitempty"`  // engine.State
	Events []engine.Event  `json:"events,omitempty"` // события последнего действия
	Error  string          `json:"error,omitempty"`
	Online bool            `json:"online,omitempty"`
	Status string          `json:"status,omitempty"`
}

// Событие брокера.
type Event struct {
	Type    string         `json:"type"` // game.created, game.started, game.move, game.finished, game.aborted
	GameID  string         `json:"game_id"`
	At      time.Time      `json:"at"`
	PlayerA string         `json:"player_a,omitempty"`
	PlayerB string         `json:"player_b,omitempty"`
	Seq     int            `json:"seq,omitempty"`
	Side    int            `json:"side,omitempty"`
	Action  *engine.Action `json:"action,omitempty"`
	Text    string         `json:"text,omitempty"` // человекочитаемое описание для журнала
	Winner  *int           `json:"winner,omitempty"`
	Turns   int            `json:"turns,omitempty"`
}

// Ключи маршрутизации событий.
const (
	EvGameCreated  = "game.created"
	EvGameStarted  = "game.started"
	EvGameMove     = "game.move"
	EvGameFinished = "game.finished"
	EvGameAborted  = "game.aborted"
)
