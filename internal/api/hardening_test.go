package api

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"rubezh/internal/engine"
	"rubezh/internal/proto"
)

func TestLullZeroRejectedForNetworkGames(t *testing.T) {
	e := newEnv(t)
	a := e.register(t, "Аня")
	zero := 0
	if code := e.call(t, "POST", "/api/games", a.Token, proto.CreateGameRequest{LullLimit: &zero}, nil); code != http.StatusBadRequest {
		t.Fatalf("бесконечная сетевая партия: %d", code)
	}
}

func TestSecondWaitingGameConflict(t *testing.T) {
	e := newEnv(t)
	a := e.register(t, "Аня")
	e.call(t, "POST", "/api/games", a.Token, proto.CreateGameRequest{}, nil)
	if code := e.call(t, "POST", "/api/games", a.Token, proto.CreateGameRequest{}, nil); code != http.StatusConflict {
		t.Fatalf("вторая ожидающая партия: %d", code)
	}
}

func TestRateLimitKeyedByToken(t *testing.T) {
	e := newEnv(t)
	a, b := e.register(t, "Аня"), e.register(t, "Боря")
	for i := 0; i < 100; i++ { // Аня выбирает свой запас
		e.call(t, "GET", "/api/games/нет", a.Token, nil, nil)
	}
	if code := e.call(t, "GET", "/api/games/нет", b.Token, nil, nil); code == http.StatusTooManyRequests {
		t.Fatal("другой игрок с того же адреса не должен попадать под чужой лимит")
	}
}

func wsDial(t *testing.T, e *env, gameID, token string) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, strings.Replace(e.srv.URL, "http", "ws", 1)+"/ws/games/"+gameID+"?token="+token, nil)
	if err != nil {
		t.Fatal(err)
	}
	c.SetReadLimit(1 << 20)
	return c
}

func game(t *testing.T, e *env) (proto.Game, proto.RegisterResponse, proto.RegisterResponse) {
	a, b := e.register(t, "Аня"), e.register(t, "Боря")
	var g proto.Game
	e.call(t, "POST", "/api/games", a.Token, proto.CreateGameRequest{}, &g)
	e.call(t, "POST", "/api/games/"+g.ID+"/join", b.Token, nil, nil)
	return g, a, b
}

func TestSilentClientDropped(t *testing.T) {
	old := wsReadTimeout
	wsReadTimeout = 300 * time.Millisecond
	t.Cleanup(func() { wsReadTimeout = old })
	e := newEnv(t)
	g, a, b := game(t, e)
	ca := wsDial(t, e, g.ID, a.Token)
	defer ca.CloseNow()
	cb := wsDial(t, e, g.ID, b.Token)
	defer cb.CloseNow()
	// Боря молчит (не шлёт даже ping); Аня читает сообщения, пока не увидит, что соперник вышел
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go func() {
		for ctx.Err() == nil {
			wsjson.Write(ctx, ca, proto.ClientMsg{Type: proto.MsgPing})
			time.Sleep(100 * time.Millisecond)
		}
	}()
	for {
		var m proto.ServerMsg
		if err := wsjson.Read(ctx, ca, &m); err != nil {
			t.Fatalf("молчащий соперник не был отключён: %v", err)
		}
		if m.Type == proto.MsgOpponent && !m.Online {
			return
		}
	}
}

func TestOversizedFrameClosesConnection(t *testing.T) {
	e := newEnv(t)
	g, a, _ := game(t, e)
	c := wsDial(t, e, g.ID, a.Token)
	defer c.CloseNow()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	huge := engine.Action{Kind: engine.ActActivate, Gunners: make([]int, 200000)}
	wsjson.Write(ctx, c, proto.ClientMsg{Type: proto.MsgAction, Action: &huge})
	for {
		var m proto.ServerMsg
		if err := wsjson.Read(ctx, c, &m); err != nil {
			if websocket.CloseStatus(err) == websocket.StatusMessageTooBig || strings.Contains(err.Error(), "close") || strings.Contains(err.Error(), "EOF") {
				return
			}
			t.Fatalf("ожидалось закрытие соединения, получено %v", err)
		}
	}
}

func TestActionFloodThrottledNotDropped(t *testing.T) {
	oldRate, oldBurst := wsActionRate, wsActionBurst
	wsActionRate, wsActionBurst = 50, 10
	t.Cleanup(func() { wsActionRate, wsActionBurst = oldRate, oldBurst })
	e := newEnv(t)
	g, a, _ := game(t, e)
	c := wsDial(t, e, g.ID, a.Token)
	defer c.CloseNow()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var first proto.ServerMsg
	wsjson.Read(ctx, c, &first) // начальное состояние
	const n = 60
	start := time.Now()
	go func() {
		for i := 0; i < n && ctx.Err() == nil; i++ {
			act := engine.Action{Kind: engine.ActEndBio}
			if wsjson.Write(ctx, c, proto.ClientMsg{Type: proto.MsgAction, Action: &act}) != nil {
				return
			}
		}
	}()
	// на каждое действие сервер отвечает (отказом или состоянием), соединение не рвётся
	for got := 0; got < n; {
		var m proto.ServerMsg
		if err := wsjson.Read(ctx, c, &m); err != nil {
			t.Fatalf("соединение закрыто после %d ответов: %v", got, err)
		}
		if m.Type == proto.MsgReject || m.Type == proto.MsgState {
			got++
		}
	}
	// (60 - 10 запаса) / 50 в секунду = 1 с: сервер притормаживает поток
	if el := time.Since(start); el < 800*time.Millisecond {
		t.Fatalf("поток не притормаживается: %v", el)
	}
}

func TestServerTimeouts(t *testing.T) {
	s := NewHTTPServer(":0", http.NotFoundHandler())
	if s.IdleTimeout <= 0 || s.ReadHeaderTimeout <= 0 {
		t.Fatalf("таймауты: idle %v header %v", s.IdleTimeout, s.ReadHeaderTimeout)
	}
}
