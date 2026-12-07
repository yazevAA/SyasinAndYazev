package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"rubezh/internal/ai"
	"rubezh/internal/broker"
	"rubezh/internal/engine"
	"rubezh/internal/hub"
	"rubezh/internal/proto"
	"rubezh/internal/store"
)

type env struct {
	srv *httptest.Server
	st  *store.Memory
	pub *broker.Memory
}

func newEnv(t *testing.T) *env {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	st := store.NewMemory()
	pub := &broker.Memory{}
	h := hub.New(ctx, st, pub)
	srv := httptest.NewServer(New(st, h, pub))
	t.Cleanup(srv.Close)
	return &env{srv: srv, st: st, pub: pub}
}

func (e *env) call(t *testing.T, method, path, token string, body any, out any) int {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, e.srv.URL+path, &buf)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if out != nil {
		json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode
}

func (e *env) register(t *testing.T, name string) proto.RegisterResponse {
	var r proto.RegisterResponse
	if code := e.call(t, "POST", "/api/players", "", proto.RegisterRequest{Name: name}, &r); code != http.StatusCreated {
		t.Fatalf("регистрация %s: %d", name, code)
	}
	return r
}

func TestHealthAndSwagger(t *testing.T) {
	e := newEnv(t)
	var h map[string]any
	if code := e.call(t, "GET", "/api/health", "", nil, &h); code != 200 || h["status"] != "ok" {
		t.Fatalf("%d %v", code, h)
	}
	resp, err := http.Get(e.srv.URL + "/swagger/openapi.yaml")
	if err != nil || resp.StatusCode != 200 {
		t.Fatal("нет openapi.yaml")
	}
	resp.Body.Close()
	resp, _ = http.Get(e.srv.URL + "/swagger/index.html")
	if resp.StatusCode != 200 {
		t.Fatalf("Swagger UI: %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestRegisterValidation(t *testing.T) {
	e := newEnv(t)
	e.register(t, "Аня")
	if code := e.call(t, "POST", "/api/players", "", proto.RegisterRequest{Name: "Аня"}, nil); code != http.StatusConflict {
		t.Fatalf("повтор имени: %d", code)
	}
	for _, bad := range []string{"", "a", strings.Repeat("я", 30), "<script>"} {
		if code := e.call(t, "POST", "/api/players", "", proto.RegisterRequest{Name: bad}, nil); code != http.StatusBadRequest {
			t.Fatalf("имя %q: %d", bad, code)
		}
	}
	var p proto.Player
	if code := e.call(t, "GET", "/api/players/Аня", "", nil, &p); code != 200 || p.Rating != 1000 {
		t.Fatalf("%d %+v", code, p)
	}
}

func TestCreateJoinFlow(t *testing.T) {
	e := newEnv(t)
	a, b := e.register(t, "Синий"), e.register(t, "Красный")
	if code := e.call(t, "POST", "/api/games", "", proto.CreateGameRequest{}, nil); code != http.StatusUnauthorized {
		t.Fatalf("без токена: %d", code)
	}
	var g proto.Game
	if code := e.call(t, "POST", "/api/games", a.Token, proto.CreateGameRequest{}, &g); code != http.StatusCreated || g.Status != proto.StatusWaiting || g.Options.LullLimit != 40 {
		t.Fatalf("%d %+v", code, g)
	}
	var list []proto.Game
	e.call(t, "GET", "/api/games", "", nil, &list)
	if len(list) != 1 || list[0].ID != g.ID {
		t.Fatalf("список: %+v", list)
	}
	if code := e.call(t, "POST", "/api/games/"+g.ID+"/join", a.Token, nil, nil); code != http.StatusConflict {
		t.Fatalf("сам с собой: %d", code)
	}
	var joined proto.Game
	if code := e.call(t, "POST", "/api/games/"+g.ID+"/join", b.Token, nil, &joined); code != 200 || joined.Status != proto.StatusPlaying || joined.PlayerB != "Красный" {
		t.Fatalf("%d %+v", code, joined)
	}
	if code := e.call(t, "GET", "/api/games/нет", "", nil, nil); code != http.StatusNotFound {
		t.Fatal("404")
	}
}

// player играет за свою сторону ботом, пока партия не кончится.
func player(t *testing.T, ctx context.Context, url string, lvl ai.Level, seed uint64, last *engine.State, mu *sync.Mutex, rejects *int) error {
	c, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		return err
	}
	defer c.CloseNow()
	c.SetReadLimit(1 << 20)
	var bot *ai.Bot
	for {
		var m proto.ServerMsg
		if err := wsjson.Read(ctx, c, &m); err != nil {
			return err
		}
		switch m.Type {
		case proto.MsgReject:
			mu.Lock()
			*rejects++
			mu.Unlock()
		case proto.MsgState:
			if m.State == nil {
				continue
			}
			var s engine.State
			if err := json.Unmarshal(m.State, &s); err != nil {
				return err
			}
			mu.Lock()
			*last = s
			mu.Unlock()
			if s.Phase == engine.PhOver || m.Status == proto.StatusFinished {
				return nil
			}
			if int(s.Active) != m.Side {
				continue
			}
			if bot == nil {
				bot = ai.New(engine.Side(m.Side), lvl, seed)
			}
			a := bot.Choose(&s)
			if err := wsjson.Write(ctx, c, proto.ClientMsg{Type: proto.MsgAction, Action: &a}); err != nil {
				return err
			}
		}
	}
}

func TestFullGameOverWebSocket(t *testing.T) {
	t.Run("short", func(t *testing.T) { fullGame(t, 6) })
	t.Run("full", func(t *testing.T) {
		if testing.Short() {
			t.Skip("долгая партия")
		}
		fullGame(t, 40)
	})
}

func fullGame(t *testing.T, lull int) {
	e := newEnv(t)
	a, b := e.register(t, "Синий"), e.register(t, "Красный")
	var g proto.Game
	e.call(t, "POST", "/api/games", a.Token, proto.CreateGameRequest{LullLimit: &lull}, &g)
	e.call(t, "POST", "/api/games/"+g.ID+"/join", b.Token, nil, nil)
	ws := strings.Replace(e.srv.URL, "http", "ws", 1) + "/ws/games/" + g.ID + "?token="
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	var mu sync.Mutex
	var sa, sb engine.State
	rejects := 0
	errs := make(chan error, 2)
	go func() { errs <- player(t, ctx, ws+a.Token, ai.Easy, 1, &sa, &mu, &rejects) }()
	go func() { errs <- player(t, ctx, ws+b.Token, ai.Easy, 2, &sb, &mu, &rejects) }()
	for i := 0; i < 2; i++ {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	if sa.Phase != engine.PhOver || sb.Phase != engine.PhOver || sa.Turn != sb.Turn || sa.Winner != sb.Winner {
		t.Fatalf("клиенты видят разный итог: %v/%v ход %d/%d", sa.Phase, sb.Phase, sa.Turn, sb.Turn)
	}
	if rejects != 0 {
		t.Fatalf("сервер отклонил %d ходов ботов", rejects)
	}
	var moves []proto.Move
	e.call(t, "GET", "/api/games/"+g.ID+"/moves", "", nil, &moves)
	// повтор ходов из базы даёт ту же партию
	rec, _ := e.st.GetGame(context.Background(), g.ID)
	replay := engine.New(rec.Options, rec.Seed)
	for _, m := range moves {
		if _, err := replay.Apply(m.Action); err != nil {
			t.Fatalf("ход %d не повторяется: %v", m.Seq, err)
		}
	}
	t.Logf("сыграно действий %d, ходов %d, победитель %d", len(moves), sa.Turn, sa.Winner)
	if len(moves) < 20 {
		t.Fatalf("слишком короткая партия: %d действий", len(moves))
	}
	if replay.Phase != engine.PhOver || replay.Winner != sa.Winner {
		t.Fatal("повтор ходов из базы не совпал с партией")
	}
	time.Sleep(50 * time.Millisecond)
	var fin proto.Game
	e.call(t, "GET", "/api/games/"+g.ID, "", nil, &fin)
	if fin.Status != proto.StatusFinished || fin.Winner == nil {
		t.Fatalf("партия в базе: %+v", fin)
	}
	kinds := map[string]int{}
	for _, ev := range e.pub.Snapshot() {
		kinds[ev.Type]++
	}
	if kinds[proto.EvGameCreated] != 1 || kinds[proto.EvGameStarted] != 1 || kinds[proto.EvGameFinished] != 1 || kinds[proto.EvGameMove] != len(moves) {
		t.Fatalf("события: %v, ходов %d", kinds, len(moves))
	}
}

func TestWebSocketRejectsWrongSideAndStranger(t *testing.T) {
	e := newEnv(t)
	a, b, c := e.register(t, "A1"), e.register(t, "B1"), e.register(t, "C1")
	var g proto.Game
	e.call(t, "POST", "/api/games", a.Token, proto.CreateGameRequest{}, &g)
	e.call(t, "POST", "/api/games/"+g.ID+"/join", b.Token, nil, nil)
	ws := strings.Replace(e.srv.URL, "http", "ws", 1) + "/ws/games/" + g.ID + "?token="
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, resp, err := websocket.Dial(ctx, ws+c.Token, nil); err == nil || resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("посторонний подключился: %v", err)
	}
	if _, resp, err := websocket.Dial(ctx, ws+"плохой", nil); err == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatal("неверный токен")
	}
	conn, _, err := websocket.Dial(ctx, ws+a.Token, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 20)
	var m proto.ServerMsg
	wsjson.Read(ctx, conn, &m)
	var s engine.State
	json.Unmarshal(m.State, &s)
	side := engine.Side(m.Side)
	// ходим, когда не наша очередь, или недопустимым действием
	bad := engine.Action{Kind: engine.ActMove, Piece: 999}
	if s.Active == side {
		bad = engine.Action{Kind: engine.ActPlace, To: engine.Global(side.Other(), 1, 1)}
	}
	wsjson.Write(ctx, conn, proto.ClientMsg{Type: proto.MsgAction, Action: &bad})
	for {
		if err := wsjson.Read(ctx, conn, &m); err != nil {
			t.Fatal(err)
		}
		if m.Type == proto.MsgReject {
			if m.Error == "" {
				t.Fatal("причина отказа пуста")
			}
			return
		}
	}
}
