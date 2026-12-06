package ui

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"rubezh/internal/ai"
	"rubezh/internal/client"
	e "rubezh/internal/engine"
)

type mode int

const (
	modeMenu mode = iota
	modePlay
	modeHelp
	modeSettings
	modeLobby
)

// Config — параметры запуска.
type Config struct {
	Seed       uint64
	Screenshot string
	Scene      string
}

type logLine struct {
	text string
	side e.Side
	kind e.EvKind
}

type selection struct {
	piece   int
	dests   []e.Pos
	gunners map[int]bool
	targets map[int]int
	cells   []e.Pos
	target  int
	explode bool
	res     e.Resource
}

// Game реализует ebiten.Game.
type Game struct {
	cfg          Config
	mode         mode
	st           *e.State
	vsBot        bool
	human        e.Side
	bots         [2]*ai.Bot
	helper       *ai.Bot
	level        ai.Level
	opts         e.Options
	sel          selection
	log          []logLine
	anims        []anim
	botTimer     float64
	autoT        float64
	errMsg       string
	hover        e.Pos
	hoverOK      bool
	canvas       *ebiten.Image
	frames       int
	buttons      []button
	games        uint64
	jobs         chan job
	lobby        *lobby
	net          *netGame
	settingsPath string
}

// NewGame создаёт игру (окно не требуется до RunGame).
func NewGame(cfg Config) *Game {
	if cfg.Seed == 0 {
		cfg.Seed = 1
	}
	g := &Game{cfg: cfg, mode: modeMenu, level: ai.Normal, opts: e.DefaultOptions(), human: e.SideA, jobs: make(chan job, 64), settingsPath: client.SettingsPath()}
	g.sel.piece = -1
	if cfg.Scene != "" {
		buildScene(g, cfg.Scene)
	}
	return g
}

// startMatch начинает партию: против бота (человек за синих) или вдвоём.
func (g *Game) startMatch(vsBot bool) {
	g.games++
	seed := g.cfg.Seed*1000 + g.games
	g.st = e.New(g.opts, seed)
	g.vsBot = vsBot
	g.bots = [2]*ai.Bot{}
	if vsBot {
		g.bots[g.human.Other()] = ai.New(g.human.Other(), g.level, seed+1)
	}
	g.log = nil
	g.anims = nil
	g.errMsg = ""
	g.mode = modePlay
	g.pushLog(logLine{text: "Расставьте по 5 клонов: кликайте по свободным клеткам своей станции.", side: g.st.Active})
	g.syncSelection()
}

func (g *Game) helperBot() *ai.Bot {
	if g.helper == nil || g.helper.Side != g.st.Active {
		g.helper = ai.New(g.st.Active, ai.Normal, 77)
	}
	return g.helper
}

func (g *Game) humanTurn() bool {
	if g.mode != modePlay || g.st == nil || g.st.Phase == e.PhOver {
		return false
	}
	if g.net != nil {
		return g.st.Active == g.net.side && !g.net.waiting && g.net.conn != nil
	}
	return g.bots[g.st.Active] == nil
}

func (g *Game) pushLog(l logLine) {
	if l.text == "" {
		return
	}
	g.log = append(g.log, l)
	if len(g.log) > 200 {
		g.log = g.log[len(g.log)-200:]
	}
}

// apply применяет действие и запускает анимации.
func (g *Game) apply(a e.Action) {
	if g.net != nil {
		g.netSend(a)
		return
	}
	evs, err := g.st.Apply(a)
	if err != nil {
		g.errMsg = err.Error()
		return
	}
	g.errMsg = ""
	for _, ev := range evs {
		g.pushLog(logLine{text: ev.Text, side: ev.Side, kind: ev.Kind})
		g.addAnim(ev)
	}
	g.syncSelection()
}

// syncSelection сбрасывает выбор под текущую фазу.
func (g *Game) syncSelection() {
	g.sel = selection{piece: -1, gunners: map[int]bool{}, targets: map[int]int{}, target: -1}
}

// step продвигает время: анимации, ходы бота, автоматическое завершение хода.
func (g *Game) step(dt float64) {
	g.drainJobs()
	g.pollNet()
	if g.mode == modeLobby && g.lobby != nil && time.Since(g.lobby.lastPoll) > 3*time.Second {
		g.netRefresh()
	}
	g.tickAnims(dt)
	if g.mode != modePlay || g.st == nil || g.st.Phase == e.PhOver || len(g.anims) > 0 {
		return
	}
	if b := g.bots[g.st.Active]; b != nil {
		g.botTimer += dt
		if g.botTimer >= 0.35 {
			g.botTimer = 0
			g.apply(b.Choose(g.st))
		}
		return
	}
	if !g.humanTurn() {
		return
	}
	la := g.st.LegalActions()
	if g.st.Phase == e.PhBio && len(la) == 1 {
		g.autoT += dt
		if g.autoT >= 0.4 {
			g.autoT = 0
			g.apply(la[0])
		}
		return
	}
	g.autoT = 0
}

// Update вызывается Ebitengine 60 раз в секунду.
func (g *Game) Update() error {
	g.frames++
	if g.cfg.Screenshot != "" {
		g.anims = nil
		if g.frames > 3 && g.canvas != nil {
			if err := savePNG(g.canvas, g.cfg.Screenshot); err != nil {
				return err
			}
			return ebiten.Termination
		}
		return nil
	}
	g.step(1.0 / 60)
	mx, my := ebiten.CursorPosition()
	g.hover, g.hoverOK = screenToCell(mx, my)
	g.layoutButtons()
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		for _, b := range g.buttons {
			if b.rect.Min.X <= mx && mx < b.rect.Max.X && b.rect.Min.Y <= my && my < b.rect.Max.Y {
				if b.onClick != nil {
					b.onClick()
				}
				return g.quitIfRequested()
			}
		}
		if g.mode == modeLobby && g.clickLobbyField(mx, my) {
			return nil
		}
		if g.mode == modePlay && g.hoverOK && g.humanTurn() && len(g.anims) == 0 {
			g.handleClick(g.hover)
		}
	}
	if g.mode == modeLobby {
		g.typeLobby()
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		g.syncSelection()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if g.mode == modePlay {
			g.mode = modeMenu
		} else if g.mode != modeMenu {
			g.mode = modeMenu
		}
	}
	return g.quitIfRequested()
}

var quitRequested bool

func (g *Game) quitIfRequested() error {
	if quitRequested {
		return ebiten.Termination
	}
	return nil
}

// Draw рисует кадр.
func (g *Game) Draw(screen *ebiten.Image) {
	if g.canvas == nil {
		g.canvas = ebiten.NewImage(ScreenW, ScreenH)
	}
	c := g.canvas
	c.Fill(colBG)
	g.layoutButtons()
	switch g.mode {
	case modeMenu:
		g.drawMenu(c)
	case modeHelp:
		g.drawHelp(c)
	case modeSettings:
		g.drawSettings(c)
	case modeLobby:
		g.drawLobby(c)
	case modePlay:
		g.drawBoard(c)
		g.drawAnims(c)
		g.drawSidebar(c)
		g.drawBottom(c)
	}
	g.drawButtons(c)
	screen.DrawImage(c, nil)
}

// Layout задаёт логический размер экрана.
func (g *Game) Layout(int, int) (int, int) { return ScreenW, ScreenH }

func cellRect(p e.Pos) image.Rectangle {
	x := BoardX0 + p.X*Cell
	y := BoardY0 + p.Y*Cell
	return image.Rect(x, y, x+Cell, y+Cell)
}

func cellCenter(p e.Pos) (float64, float64) {
	r := cellRect(p)
	return float64(r.Min.X+r.Max.X) / 2, float64(r.Min.Y+r.Max.Y) / 2
}

func screenToCell(x, y int) (e.Pos, bool) {
	if x < BoardX0 || y < BoardY0 {
		return e.Pos{}, false
	}
	p := e.Pos{X: (x - BoardX0) / Cell, Y: (y - BoardY0) / Cell}
	return p, e.InGrid(p)
}

func savePNG(img *ebiten.Image, path string) error {
	b := img.Bounds()
	pix := make([]byte, 4*b.Dx()*b.Dy())
	img.ReadPixels(pix)
	rgba := &image.RGBA{Pix: pix, Stride: 4 * b.Dx(), Rect: image.Rect(0, 0, b.Dx(), b.Dy())}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := png.Encode(f, rgba); err != nil {
		return fmt.Errorf("png: %w", err)
	}
	return nil
}

func sortedKeys(m map[int]bool) []int {
	var out []int
	for k, v := range m {
		if v {
			out = append(out, k)
		}
	}
	sort.Ints(out)
	return out
}
