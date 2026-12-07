package ui

import (
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"time"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"rubezh/internal/ai"
	"rubezh/internal/client"
	e "rubezh/internal/engine"
	"rubezh/internal/proto"
)

// textField — поле ввода в лобби.
type textField struct {
	label string
	value string
	rect  image.Rectangle
	max   int
}

// lobby — экран сетевой игры.
type lobby struct {
	fields   [2]textField // адрес сервера, имя
	focus    int
	cl       *client.Client
	status   string
	busy     bool
	games    []proto.Game
	top      []proto.Player
	settings client.Settings
	lastPoll time.Time
}

// netGame — идущая сетевая партия.
type netGame struct {
	cl        *client.Client
	conn      *client.Conn
	gameID    string
	side      e.Side
	waiting   bool // ждём ответа сервера на своё действие
	oppOnline bool
	status    string
	seq       int
	lost      bool
	retries   int
}

// job — результат сетевого запроса, применяемый в игровом цикле.
type job func(g *Game)

func (g *Game) runJob(f func() job) {
	go func() { g.jobs <- f() }()
}

func (g *Game) drainJobs() {
	for {
		select {
		case j := <-g.jobs:
			j(g)
		default:
			return
		}
	}
}

func (g *Game) openLobby() {
	if g.lobby == nil {
		s, _ := client.LoadSettings(g.settingsPath)
		g.lobby = &lobby{settings: s}
		g.lobby.fields[0] = textField{label: "Сервер", value: s.Server, max: 64}
		g.lobby.fields[1] = textField{label: "Имя", value: s.Name, max: 24}
	}
	g.mode = modeLobby
	g.netRefresh()
}

func (g *Game) saveSettings() {
	l := g.lobby
	l.settings.Server, l.settings.Name = l.fields[0].value, l.fields[1].value
	if l.cl != nil && l.cl.Token != "" {
		l.settings.SetToken(l.cl.Addr, l.cl.Name, l.cl.Token)
	}
	if err := l.settings.Save(g.settingsPath); err != nil {
		l.status = "настройки не сохранены: " + err.Error()
	}
}

// netLogin входит под именем: берёт сохранённый токен или регистрирует игрока.
func (g *Game) netLogin() {
	l := g.lobby
	if l.busy {
		return
	}
	addr, name := l.fields[0].value, l.fields[1].value
	l.busy, l.status = true, "Подключение..."
	tok := l.settings.Token(addr, name)
	g.runJob(func() job {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cl := client.New(addr)
		var err error
		if tok != "" {
			cl.Name, cl.Token = name, tok
			err = cl.Health(ctx)
		} else {
			err = cl.Login(ctx, name)
		}
		return func(g *Game) {
			l := g.lobby
			l.busy = false
			switch {
			case errors.Is(err, client.ErrNameTaken):
				l.status = "Имя «" + name + "» уже занято. Выберите другое."
			case err != nil:
				l.status = err.Error()
			default:
				l.cl = cl
				l.status = "Вы вошли как " + cl.Name
				g.saveSettings()
				g.netRefresh()
			}
		}
	})
}

// netRefresh обновляет список партий и рейтинг.
func (g *Game) netRefresh() {
	l := g.lobby
	addr := l.fields[0].value
	l.lastPoll = time.Now()
	g.runJob(func() job {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cl := client.New(addr)
		games, err1 := cl.Games(ctx)
		top, err2 := cl.Leaderboard(ctx)
		return func(g *Game) {
			if err1 == nil {
				g.lobby.games = games
			}
			if err2 == nil {
				g.lobby.top = top
			}
			if err1 != nil && g.lobby.cl == nil && !g.lobby.busy {
				g.lobby.status = "Сервер не отвечает: " + addr
			}
		}
	})
}

// netCreate создаёт партию и ждёт соперника.
func (g *Game) netCreate() {
	l := g.lobby
	if l.cl == nil || l.busy {
		l.status = "Сначала войдите"
		return
	}
	l.busy, l.status = true, "Создаём партию..."
	cl := l.cl
	opts := g.opts
	g.runJob(func() job {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		lull := opts.LullLimit
		gm, err := cl.Create(ctx, proto.CreateGameRequest{BeginnerWin: opts.BeginnerWin, LullLimit: &lull})
		return func(g *Game) {
			g.lobby.busy = false
			if err != nil {
				g.lobby.status = err.Error()
				return
			}
			g.lobby.status = "Ждём соперника. Партия видна всем в сети."
			g.netConnect(cl, gm.ID)
		}
	})
}

// netJoin входит в чужую партию.
func (g *Game) netJoin(id string) {
	l := g.lobby
	if l.cl == nil || l.busy {
		l.status = "Сначала войдите"
		return
	}
	l.busy, l.status = true, "Входим в партию..."
	cl := l.cl
	g.runJob(func() job {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, err := cl.Join(ctx, id)
		return func(g *Game) {
			g.lobby.busy = false
			if err != nil {
				g.lobby.status = err.Error()
				return
			}
			g.netConnect(cl, id)
		}
	})
}

// netConnect открывает WebSocket партии.
func (g *Game) netConnect(cl *client.Client, id string) {
	if g.net != nil && g.net.conn != nil && g.net.gameID != id {
		g.net.conn.Close()
	}
	if g.net == nil || g.net.gameID != id {
		g.net = &netGame{cl: cl, gameID: id, status: proto.StatusWaiting}
		g.bots = [2]*ai.Bot{}
		g.log = nil
	}
	n := g.net
	g.runJob(func() job {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		conn, err := cl.Connect(ctx, id)
		return func(g *Game) {
			if g.net != n {
				if conn != nil {
					conn.Close()
				}
				return
			}
			if err != nil {
				n.lost = true
				g.errMsg = "Нет связи с сервером: " + err.Error()
				if g.lobby != nil {
					g.lobby.status = g.errMsg
				}
				if n.status == proto.StatusPlaying || n.status == proto.StatusWaiting {
					g.reconnect() // следующая попытка, не больше пяти подряд
				}
				return
			}
			if n.conn != nil {
				n.conn.Close()
			}
			n.conn, n.lost = conn, false
		}
	})
}

func parseState(m proto.ServerMsg) (*e.State, error) {
	var s e.State
	if err := json.Unmarshal(m.State, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// pollNet разбирает сообщения сервера.
func (g *Game) pollNet() {
	n := g.net
	if n == nil || n.conn == nil {
		return
	}
	for {
		select {
		case m, ok := <-n.conn.In:
			if !ok {
				n.conn = nil
				if n.status == proto.StatusPlaying || n.status == proto.StatusWaiting {
					g.reconnect()
				}
				return
			}
			g.onServerMsg(m)
		default:
			return
		}
	}
}

func (g *Game) reconnect() {
	n := g.net
	n.lost = true
	if n.retries >= 5 {
		g.errMsg = "Связь с сервером потеряна. Вернитесь в меню."
		return
	}
	n.retries++
	g.errMsg = "Связь потеряна, переподключение..."
	wait := time.Duration(n.retries) * 2 * time.Second
	g.runJob(func() job {
		time.Sleep(wait)
		return func(g *Game) {
			if g.net == n {
				g.netConnect(n.cl, n.gameID)
			}
		}
	})
}

func (g *Game) onServerMsg(m proto.ServerMsg) {
	n := g.net
	switch m.Type {
	case proto.MsgState:
		n.side = e.Side(m.Side)
		n.status = m.Status
		n.oppOnline = m.Online
		n.retries = 0
		if n.lost {
			n.lost = false
			g.errMsg = ""
		}
		if m.State == nil {
			return // соперника ещё нет
		}
		s, err := parseState(m)
		if err != nil {
			g.errMsg = "сервер прислал непонятное состояние: " + err.Error()
			return
		}
		fresh := m.Seq != n.seq || g.st == nil
		g.st = s
		n.waiting = false
		if fresh {
			if m.Seq > n.seq {
				for _, ev := range m.Events {
					g.pushLog(logLine{text: ev.Text, side: ev.Side, kind: ev.Kind})
					g.addAnim(ev)
				}
			}
			n.seq = m.Seq
			g.syncSelection()
		}
		if g.mode == modeLobby {
			g.mode = modePlay
			g.pushLog(logLine{text: "Сетевая партия: вы играете за " + n.side.Name(), side: n.side})
		}
	case proto.MsgReject:
		n.waiting = false
		g.errMsg = m.Error
	case proto.MsgOpponent:
		n.oppOnline = m.Online
	}
}

// netSend отправляет действие на сервер; до ответа ходить нельзя.
func (g *Game) netSend(a e.Action) {
	n := g.net
	if n.conn == nil {
		g.errMsg = "нет связи с сервером"
		return
	}
	n.waiting = true
	conn := n.conn
	g.runJob(func() job {
		err := conn.Send(a)
		return func(g *Game) {
			if err != nil && g.net == n {
				n.waiting = false
				g.errMsg = "ход не отправлен: " + err.Error()
			}
		}
	})
}

func (g *Game) leaveNet() {
	if g.net != nil && g.net.conn != nil {
		g.net.conn.Close()
	}
	g.net = nil
	g.st = nil
}

// typeLobby обрабатывает клавиатуру в полях ввода.
func (g *Game) typeLobby() {
	l := g.lobby
	f := &l.fields[l.focus]
	for _, r := range ebiten.AppendInputChars(nil) {
		if utf8.RuneCountInString(f.value) < f.max && r >= ' ' {
			f.value += string(r)
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) || (ebiten.IsKeyPressed(ebiten.KeyBackspace) && inpututil.KeyPressDuration(ebiten.KeyBackspace) > 20 && inpututil.KeyPressDuration(ebiten.KeyBackspace)%3 == 0) {
		if r := []rune(f.value); len(r) > 0 {
			f.value = string(r[:len(r)-1])
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		l.focus = 1 - l.focus
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
		g.netLogin()
	}
}

func (g *Game) clickLobbyField(x, y int) bool {
	for i, f := range g.lobby.fields {
		if image.Pt(x, y).In(f.rect) {
			g.lobby.focus = i
			return true
		}
	}
	return false
}

func (g *Game) lobbyButtons() {
	l := g.lobby
	add := func(r image.Rectangle, label string, f func()) {
		g.buttons = append(g.buttons, button{rect: r, label: label, onClick: f})
	}
	x := 140
	for i := range l.fields {
		l.fields[i].rect = image.Rect(x+110, 150+i*50, x+560, 188+i*50)
	}
	add(image.Rect(x, 260, x+180, 300), "Войти", g.netLogin)
	add(image.Rect(x+190, 260, x+400, 300), "Создать игру", g.netCreate)
	add(image.Rect(x+410, 260, x+560, 300), "Обновить", g.netRefresh)
	y := 400
	shown := 0
	for _, gm := range l.games {
		if gm.Status != proto.StatusWaiting || shown >= 8 {
			continue
		}
		id := gm.ID
		mine := l.cl != nil && gm.PlayerA == l.cl.Name
		label := "Войти в игру: " + gm.PlayerA
		f := func() { g.netJoin(id) }
		if mine {
			label = "Ваша партия: продолжить ожидание"
			cl := l.cl
			f = func() { g.netConnect(cl, id) }
		}
		add(image.Rect(x, y, x+560, y+38), label, f)
		y += 46
		shown++
	}
	add(image.Rect(ScreenW/2-120, ScreenH-70, ScreenW/2+120, ScreenH-28), "Назад", func() {
		if g.net != nil && g.st == nil {
			g.leaveNet()
		}
		g.mode = modeMenu
	})
}

func (g *Game) drawLobby(dst *ebiten.Image) {
	g.drawBackground(dst)
	l := g.lobby
	x := 140.0
	fillRect(dst, x-30, 60, 620, ScreenH-150, color.RGBA{8, 11, 24, 225})
	drawText(dst, "Игра по сети", ft.big, x, 80, colAccent)
	drawText(dst, "Создайте партию или войдите в чужую. Создатель играет синими.", ft.small, x, 112, colDim)
	for i, f := range l.fields {
		drawText(dst, f.label, ft.normal, x, float64(f.rect.Min.Y)+9, colText)
		bg := color.RGBA{20, 28, 50, 255}
		if l.focus == i {
			bg = color.RGBA{36, 48, 86, 255}
		}
		fillRect(dst, float64(f.rect.Min.X), float64(f.rect.Min.Y), float64(f.rect.Dx()), float64(f.rect.Dy()), bg)
		strokeRect(dst, float64(f.rect.Min.X), float64(f.rect.Min.Y), float64(f.rect.Dx()), float64(f.rect.Dy()), 1, color.RGBA{120, 140, 200, 255})
		cursor := ""
		if l.focus == i && (g.frames/30)%2 == 0 {
			cursor = "|"
		}
		drawText(dst, f.value+cursor, ft.normal, float64(f.rect.Min.X)+8, float64(f.rect.Min.Y)+9, colText)
	}
	st := l.status
	if st == "" {
		st = "Введите адрес сервера и имя, нажмите «Войти»."
	}
	for i, line := range wrap(st, ft.normal, 560) {
		drawText(dst, line, ft.normal, x, 318+float64(i)*20, colAccent)
	}
	drawText(dst, "Ожидающие партии", ft.normal, x, 374, colText)
	any := false
	for _, gm := range l.games {
		any = any || gm.Status == proto.StatusWaiting
	}
	if !any {
		drawText(dst, "Пока никто не ждёт соперника.", ft.small, x, 404, colDim)
	}
	// рейтинг
	rx := 820.0
	fillRect(dst, rx-30, 60, 520, ScreenH-150, color.RGBA{8, 11, 24, 225})
	drawText(dst, "Рейтинг", ft.big, rx, 80, colAccent)
	drawText(dst, "игрок", ft.small, rx, 120, colDim)
	drawText(dst, "рейтинг", ft.small, rx+220, 120, colDim)
	drawText(dst, "В / П / Н", ft.small, rx+320, 120, colDim)
	for i, p := range l.top {
		if i >= 25 {
			break
		}
		y := 142 + float64(i)*22
		c := colText
		if l.cl != nil && p.Name == l.cl.Name {
			c = colGood
		}
		drawText(dst, itoa(i+1)+". "+p.Name, ft.normal, rx, y, c)
		drawText(dst, itoa(p.Rating), ft.normal, rx+220, y, c)
		drawText(dst, itoa(p.Wins)+" / "+itoa(p.Losses)+" / "+itoa(p.Draws), ft.normal, rx+320, y, c)
	}
}
