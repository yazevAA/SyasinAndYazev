package ui

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"rubezh/internal/api"
	"rubezh/internal/broker"
	"rubezh/internal/client"
	e "rubezh/internal/engine"
	"rubezh/internal/hub"
	"rubezh/internal/proto"
	"rubezh/internal/store"
)

func testServer(t *testing.T) string {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	st := store.NewMemory()
	srv := httptest.NewServer(api.New(st, hub.New(ctx, st, broker.Nop{}), broker.Nop{}))
	t.Cleanup(srv.Close)
	return srv.Listener.Addr().String()
}

// pump крутит игровой цикл, пока cond не станет истинным.
func pump(t *testing.T, g *Game, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("не дождались: %s (ошибка: %q, статус лобби: %q)", what, g.errMsg, g.lobby.status)
		}
		g.step(0.05)
		time.Sleep(5 * time.Millisecond)
	}
}

func TestNetLobbyCreateAndPlay(t *testing.T) {
	addr := testServer(t)
	g := NewGame(Config{Seed: 1})
	g.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	g.openLobby()
	g.lobby.fields[0].value = addr
	g.lobby.fields[1].value = "Аня"
	g.netLogin()
	pump(t, g, "вход", func() bool { return g.lobby.cl != nil && g.lobby.cl.Token != "" })
	// токен сохранён в JSON-файл настроек
	s, _ := client.LoadSettings(g.settingsPath)
	if s.Token(addr, "Аня") == "" {
		t.Fatal("токен не сохранён")
	}
	g.netCreate()
	pump(t, g, "создание партии", func() bool { return g.net != nil && g.net.gameID != "" })
	if g.mode == modePlay {
		t.Fatal("до прихода соперника игра не начинается")
	}
	// соперник входит через клиентскую библиотеку
	ctx := context.Background()
	b := client.New(addr)
	if err := b.Login(ctx, "Боря"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Join(ctx, g.net.gameID); err != nil {
		t.Fatal(err)
	}
	bc, err := b.Connect(ctx, g.net.gameID)
	if err != nil {
		t.Fatal(err)
	}
	defer bc.Close()
	pump(t, g, "начало партии", func() bool { return g.mode == modePlay && g.st != nil })
	if g.net.side != e.SideA {
		t.Fatal("создатель играет синими")
	}
	// делаем ход, когда наша очередь; иначе ходит соперник
	for k := 0; k < 4; k++ {
		if g.humanTurn() {
			before := g.net.seq
			g.apply(g.st.LegalActions()[0])
			if g.humanTurn() {
				t.Fatal("пока ход не подтверждён, ходить нельзя")
			}
			pump(t, g, "подтверждение хода", func() bool { return g.net.seq > before })
			continue
		}
		// соперник читает сообщения, пока не дойдёт до текущего состояния партии
		var m proto.ServerMsg
		for m = range bc.In {
			if m.Type == proto.MsgState && m.State != nil && m.Seq == g.net.seq {
				break
			}
		}
		st := decodeState(t, m)
		if st.Active == e.SideB {
			bc.Send(st.LegalActions()[0])
		}
		before := g.net.seq
		pump(t, g, "ход соперника", func() bool { return g.net.seq > before || g.humanTurn() })
	}
	if g.net.seq < 2 {
		t.Fatalf("партия не продвинулась: seq %d", g.net.seq)
	}
}

func TestNetLoginNameTaken(t *testing.T) {
	addr := testServer(t)
	other := client.New(addr)
	other.Login(context.Background(), "Аня")
	g := NewGame(Config{Seed: 1})
	g.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	g.openLobby()
	g.lobby.fields[0].value = addr
	g.lobby.fields[1].value = "Аня"
	g.netLogin()
	pump(t, g, "ответ сервера", func() bool { return !g.lobby.busy })
	if g.lobby.cl != nil && g.lobby.cl.Token != "" {
		t.Fatal("чужое имя без токена войти не должно")
	}
	if g.lobby.status == "" {
		t.Fatal("нужно сообщение об ошибке")
	}
}

func decodeState(t *testing.T, m proto.ServerMsg) *e.State {
	t.Helper()
	s, err := parseState(m)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
