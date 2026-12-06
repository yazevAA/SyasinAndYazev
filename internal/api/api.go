// Package api — HTTP API игрового сервера, Swagger UI и WebSocket партий.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	apidoc "rubezh/api"
	"rubezh/internal/broker"
	"rubezh/internal/engine"
	"rubezh/internal/hub"
	"rubezh/internal/proto"
	"rubezh/internal/store"
)

// Server обслуживает HTTP API.
type Server struct {
	st  store.Store
	hub *hub.Hub
	pub broker.Publisher
	mux *http.ServeMux
}

// New собирает обработчик со всеми маршрутами.
func New(st store.Store, h *hub.Hub, pub broker.Publisher) http.Handler {
	s := &Server{st: st, hub: h, pub: pub, mux: http.NewServeMux()}
	s.mux.HandleFunc("GET /api/health", s.health)
	s.mux.HandleFunc("POST /api/players", s.register)
	s.mux.HandleFunc("GET /api/players/{name}", s.player)
	s.mux.HandleFunc("GET /api/leaderboard", s.leaderboard)
	s.mux.HandleFunc("GET /api/games", s.listGames)
	s.mux.HandleFunc("POST /api/games", s.auth(s.createGame))
	s.mux.HandleFunc("GET /api/games/{id}", s.getGame)
	s.mux.HandleFunc("POST /api/games/{id}/join", s.auth(s.joinGame))
	s.mux.HandleFunc("GET /api/games/{id}/moves", s.moves)
	s.mux.HandleFunc("GET /ws/games/{id}", s.ws)
	s.mux.HandleFunc("GET /swagger/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		w.Write(apidoc.OpenAPI)
	})
	s.mux.Handle("GET /swagger/", httpSwagger.Handler(httpSwagger.URL("/swagger/openapi.yaml")))
	s.mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/index.html", http.StatusFound)
	})
	return logRequests(rateLimit(s.mux))
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		if !strings.HasPrefix(r.URL.Path, "/swagger/") {
			log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
		}
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, proto.Error{Error: msg})
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	out := map[string]any{"status": "ok", "version": proto.Version, "active_games": s.hub.Active()}
	if err := s.st.Ping(ctx); err != nil {
		out["status"] = "degraded"
		out["db"] = err.Error()
	} else {
		out["db"] = "ok"
	}
	if rb, ok := s.pub.(*broker.Rabbit); ok {
		sent, dropped := rb.Stats()
		out["events_sent"], out["events_dropped"] = sent, dropped
	}
	code := http.StatusOK
	if out["status"] != "ok" {
		code = http.StatusServiceUnavailable
	}
	writeJSON(w, code, out)
}

var nameRe = regexp.MustCompile(`^[\p{L}\p{N} _\-]+$`)

func validName(n string) bool {
	l := utf8.RuneCountInString(n)
	return l >= 2 && l <= 24 && nameRe.MatchString(n) && strings.TrimSpace(n) == n
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var req proto.RegisterRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if !validName(req.Name) {
		writeErr(w, http.StatusBadRequest, "имя: от 2 до 24 символов, буквы, цифры, пробел, _ и -")
		return
	}
	p, err := s.st.CreatePlayer(r.Context(), req.Name)
	if errors.Is(err, store.ErrNameTaken) {
		writeErr(w, http.StatusConflict, "имя уже занято")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, proto.RegisterResponse{Player: p.Player, Token: p.Token})
}

func (s *Server) player(w http.ResponseWriter, r *http.Request) {
	p, err := s.st.PlayerByName(r.Context(), r.PathValue("name"))
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "игрок не найден")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p.Player)
}

func (s *Server) leaderboard(w http.ResponseWriter, r *http.Request) {
	top, err := s.st.Leaderboard(r.Context(), 50)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if top == nil {
		top = []proto.Player{}
	}
	writeJSON(w, http.StatusOK, top)
}

type authed func(w http.ResponseWriter, r *http.Request, p store.Player)

func (s *Server) playerFromToken(ctx context.Context, tok string) (store.Player, bool) {
	if tok == "" {
		return store.Player{}, false
	}
	p, err := s.st.PlayerByToken(ctx, tok)
	return p, err == nil
}

func (s *Server) auth(next authed) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		p, ok := s.playerFromToken(r.Context(), tok)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "нужен токен игрока: Authorization: Bearer <token>")
			return
		}
		next(w, r, p)
	}
}

func (s *Server) listGames(w http.ResponseWriter, r *http.Request) {
	statuses := []string{proto.StatusWaiting, proto.StatusPlaying}
	if q := r.URL.Query().Get("status"); q != "" {
		statuses = strings.Split(q, ",")
	}
	gs, err := s.st.ListGames(r.Context(), statuses...)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if gs == nil {
		gs = []proto.Game{}
	}
	writeJSON(w, http.StatusOK, gs)
}

func (s *Server) createGame(w http.ResponseWriter, r *http.Request, p store.Player) {
	var req proto.CreateGameRequest
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "неверный JSON")
			return
		}
	}
	opt := engine.DefaultOptions()
	opt.BeginnerWin = req.BeginnerWin
	if req.LullLimit != nil {
		if *req.LullLimit < 0 || *req.LullLimit > 500 {
			writeErr(w, http.StatusBadRequest, "lull_limit от 0 до 500")
			return
		}
		opt.LullLimit = *req.LullLimit
	}
	g, err := s.hub.Create(r.Context(), p, opt)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (s *Server) getGame(w http.ResponseWriter, r *http.Request) {
	g, err := s.st.GetGame(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "партия не найдена")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, g.Game)
}

func (s *Server) joinGame(w http.ResponseWriter, r *http.Request, p store.Player) {
	g, err := s.hub.Join(r.Context(), r.PathValue("id"), p)
	switch {
	case errors.Is(err, hub.ErrNoGame):
		writeErr(w, http.StatusNotFound, err.Error())
	case errors.Is(err, hub.ErrNotWaiting), errors.Is(err, hub.ErrOwnGame), errors.Is(err, hub.ErrGameIsOver):
		writeErr(w, http.StatusConflict, err.Error())
	case err != nil:
		writeErr(w, http.StatusInternalServerError, err.Error())
	default:
		writeJSON(w, http.StatusOK, g)
	}
}

func (s *Server) moves(w http.ResponseWriter, r *http.Request) {
	ms, err := s.st.Moves(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if ms == nil {
		ms = []proto.Move{}
	}
	writeJSON(w, http.StatusOK, ms)
}

// ws подключает игрока к партии: читает действия, пишет состояние.
func (s *Server) ws(w http.ResponseWriter, r *http.Request) {
	p, ok := s.playerFromToken(r.Context(), r.URL.Query().Get("token"))
	if !ok {
		writeErr(w, http.StatusUnauthorized, "неверный токен")
		return
	}
	sess, err := s.hub.Attach(r.PathValue("id"), p)
	switch {
	case errors.Is(err, hub.ErrNoGame), errors.Is(err, hub.ErrGameIsOver):
		writeErr(w, http.StatusNotFound, "партия не идёт")
		return
	case errors.Is(err, hub.ErrNotInGame):
		writeErr(w, http.StatusForbidden, err.Error())
		return
	case err != nil:
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer sess.Close()
	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return
	}
	defer c.CloseNow()
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	pong := make(chan struct{}, 1)
	// чтение: действия игрока
	go func() {
		defer cancel()
		for {
			var m proto.ClientMsg
			if err := wsjson.Read(ctx, c, &m); err != nil {
				return
			}
			switch m.Type {
			case proto.MsgAction:
				if m.Action != nil {
					sess.Send(*m.Action)
				}
			case proto.MsgPing:
				select {
				case pong <- struct{}{}:
				default:
				}
			}
		}
	}()
	// запись: состояние партии
	for {
		select {
		case m, ok := <-sess.Out:
			if !ok {
				c.Close(websocket.StatusNormalClosure, "партия окончена")
				return
			}
			wctx, wcancel := context.WithTimeout(ctx, 10*time.Second)
			err := wsjson.Write(wctx, c, m)
			wcancel()
			if err != nil {
				return
			}
		case <-pong:
			wsjson.Write(ctx, c, proto.ServerMsg{Type: proto.MsgPong, Side: int(sess.Side)})
		case <-ctx.Done():
			return
		}
	}
}
