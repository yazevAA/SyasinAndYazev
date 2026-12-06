// Package client — сетевой клиент игры: HTTP API сервера и WebSocket партии.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"rubezh/internal/engine"
	"rubezh/internal/proto"
)

// Ошибки клиента.
var (
	ErrNameTaken = errors.New("имя уже занято другим игроком")
	ErrNoToken   = errors.New("сначала войдите")
)

// Client обращается к игровому серверу.
type Client struct {
	Addr  string // хост:порт
	Name  string
	Token string
	http  *http.Client
}

// New создаёт клиента сервера addr (хост:порт или http://хост:порт).
func New(addr string) *Client {
	addr = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(addr, "http://"), "ws://"), "/")
	return &Client{Addr: addr, http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://"+c.Addr+path, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("сервер %s недоступен: %w", c.Addr, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		var e proto.Error
		json.NewDecoder(resp.Body).Decode(&e)
		if resp.StatusCode == http.StatusConflict && path == "/api/players" {
			return ErrNameTaken
		}
		if e.Error == "" {
			e.Error = resp.Status
		}
		return errors.New(e.Error)
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

// Login регистрирует игрока и запоминает токен.
func (c *Client) Login(ctx context.Context, name string) error {
	var r proto.RegisterResponse
	if err := c.do(ctx, "POST", "/api/players", proto.RegisterRequest{Name: name}, &r); err != nil {
		return err
	}
	c.Name, c.Token = r.Name, r.Token
	return nil
}

// Health проверяет связь с сервером.
func (c *Client) Health(ctx context.Context) error { return c.do(ctx, "GET", "/api/health", nil, nil) }

// Games возвращает ожидающие и идущие партии.
func (c *Client) Games(ctx context.Context) ([]proto.Game, error) {
	var gs []proto.Game
	return gs, c.do(ctx, "GET", "/api/games", nil, &gs)
}

// Leaderboard возвращает рейтинг.
func (c *Client) Leaderboard(ctx context.Context) ([]proto.Player, error) {
	var ps []proto.Player
	return ps, c.do(ctx, "GET", "/api/leaderboard", nil, &ps)
}

// Create создаёт партию (мы играем синими).
func (c *Client) Create(ctx context.Context, req proto.CreateGameRequest) (proto.Game, error) {
	var g proto.Game
	if c.Token == "" {
		return g, ErrNoToken
	}
	return g, c.do(ctx, "POST", "/api/games", req, &g)
}

// Join входит в партию красными.
func (c *Client) Join(ctx context.Context, id string) (proto.Game, error) {
	var g proto.Game
	if c.Token == "" {
		return g, ErrNoToken
	}
	return g, c.do(ctx, "POST", "/api/games/"+url.PathEscape(id)+"/join", nil, &g)
}

// Conn — WebSocket партии. Сообщения сервера приходят в In; канал закрывается при обрыве.
type Conn struct {
	In     <-chan proto.ServerMsg
	ws     *websocket.Conn
	cancel context.CancelFunc
	err    error
	ctx    context.Context
}

// Connect подключается к своей партии.
func (c *Client) Connect(ctx context.Context, id string) (*Conn, error) {
	if c.Token == "" {
		return nil, ErrNoToken
	}
	u := "ws://" + c.Addr + "/ws/games/" + url.PathEscape(id) + "?token=" + url.QueryEscape(c.Token)
	dctx, dcancel := context.WithTimeout(ctx, 10*time.Second)
	ws, resp, err := websocket.Dial(dctx, u, nil)
	dcancel()
	if err != nil {
		if resp != nil {
			var e proto.Error
			json.NewDecoder(resp.Body).Decode(&e)
			if e.Error != "" {
				return nil, errors.New(e.Error)
			}
		}
		return nil, err
	}
	ws.SetReadLimit(4 << 20)
	cctx, cancel := context.WithCancel(context.Background())
	in := make(chan proto.ServerMsg, 64)
	conn := &Conn{In: in, ws: ws, cancel: cancel, ctx: cctx}
	go func() { // чтение
		defer close(in)
		defer cancel()
		for {
			var m proto.ServerMsg
			if err := wsjson.Read(cctx, ws, &m); err != nil {
				conn.err = err
				return
			}
			select {
			case in <- m:
			case <-cctx.Done():
				return
			}
		}
	}()
	go func() { // проверка связи
		t := time.NewTicker(15 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				wsjson.Write(cctx, ws, proto.ClientMsg{Type: proto.MsgPing})
			case <-cctx.Done():
				return
			}
		}
	}()
	return conn, nil
}

// Send отправляет действие.
func (c *Conn) Send(a engine.Action) error {
	ctx, cancel := context.WithTimeout(c.ctx, 5*time.Second)
	defer cancel()
	return wsjson.Write(ctx, c.ws, proto.ClientMsg{Type: proto.MsgAction, Action: &a})
}

// Close закрывает соединение.
func (c *Conn) Close() {
	c.ws.Close(websocket.StatusNormalClosure, "")
	c.cancel()
}

// GameByID возвращает сведения о партии.
func GameByID(ctx context.Context, c *Client, id string) (proto.Game, error) {
	var g proto.Game
	return g, c.do(ctx, "GET", "/api/games/"+url.PathEscape(id), nil, &g)
}
