package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"rubezh/internal/api"
	"rubezh/internal/broker"
	"rubezh/internal/engine"
	"rubezh/internal/hub"
	"rubezh/internal/proto"
	"rubezh/internal/store"
)

func server(t *testing.T) string {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	st := store.NewMemory()
	srv := httptest.NewServer(api.New(st, hub.New(ctx, st, broker.Nop{}), broker.Nop{}))
	t.Cleanup(srv.Close)
	return srv.Listener.Addr().String()
}

func TestRegisterCreateJoinPlay(t *testing.T) {
	addr := server(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	a, b := New(addr), New(addr)
	if err := a.Login(ctx, "Аня"); err != nil {
		t.Fatal(err)
	}
	if err := b.Login(ctx, "Боря"); err != nil {
		t.Fatal(err)
	}
	if err := New(addr).Login(ctx, "Аня"); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("чужое имя: %v", err)
	}
	g, err := a.Create(ctx, proto.CreateGameRequest{})
	if err != nil {
		t.Fatal(err)
	}
	games, _ := b.Games(ctx)
	if len(games) != 1 || games[0].ID != g.ID {
		t.Fatalf("%+v", games)
	}
	if _, err := b.Join(ctx, g.ID); err != nil {
		t.Fatal(err)
	}
	ca, err := a.Connect(ctx, g.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer ca.Close()
	first := <-ca.In
	if first.Type != proto.MsgState || first.Side != 0 || first.State == nil {
		t.Fatalf("%+v", first)
	}
	var s engine.State
	json.Unmarshal(first.State, &s)
	if s.Phase != engine.PhSetup {
		t.Fatal("партия начинается с расстановки")
	}
	// ходит тот, чья очередь: если не мы, ждём ошибку
	act := s.LegalActions()[0]
	ca.Send(act)
	for m := range ca.In {
		if s.Active == 0 && m.Type == proto.MsgState && m.Seq == 1 {
			return
		}
		if s.Active != 0 && m.Type == proto.MsgReject {
			return
		}
	}
	t.Fatal("соединение закрылось без ответа")
}

func TestSettingsRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	s := Settings{Server: "192.168.3.5:8095", Name: "Аня"}
	s.SetToken("192.168.3.5:8095", "Аня", "tok")
	if err := s.Save(p); err != nil {
		t.Fatal(err)
	}
	back, err := LoadSettings(p)
	if err != nil || back.Server != s.Server || back.Token("192.168.3.5:8095", "Аня") != "tok" || back.Token("x", "Аня") != "" {
		t.Fatalf("%+v %v", back, err)
	}
	if d, err := LoadSettings(filepath.Join(t.TempDir(), "нет.json")); err != nil || d.Server != DefaultServer {
		t.Fatal("нет файла: значения по умолчанию")
	}
}
