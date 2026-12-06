package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	e "rubezh/internal/engine"
)

type anim struct {
	kind     e.EvKind
	from, to e.Pos
	obj      e.ObjKind
	side     e.Side
	t, dur   float64
}

func (g *Game) addAnim(ev e.Event) {
	switch ev.Kind {
	case e.EvFly:
		g.anims = append(g.anims, anim{kind: ev.Kind, from: ev.From, to: ev.To, obj: ev.ObjKind, side: ev.Side, dur: 0.35})
	case e.EvLaser:
		g.anims = append(g.anims, anim{kind: ev.Kind, from: ev.From, to: ev.To, side: ev.Side, dur: 0.3})
	case e.EvBoom, e.EvDamage, e.EvKill, e.EvLand:
		g.anims = append(g.anims, anim{kind: e.EvBoom, to: ev.To, side: ev.Side, dur: 0.3})
	}
}

func (g *Game) tickAnims(dt float64) {
	if len(g.anims) == 0 {
		return
	}
	// анимации идут по очереди: сначала полёт и лазеры, потом вспышки
	a := &g.anims[0]
	a.t += dt
	if a.t >= a.dur {
		g.anims = g.anims[1:]
	}
}

func (g *Game) drawAnims(dst *ebiten.Image) {
	if len(g.anims) == 0 {
		return
	}
	a := g.anims[0]
	k := a.t / a.dur
	if k > 1 {
		k = 1
	}
	switch a.kind {
	case e.EvFly:
		x0, y0 := cellCenter(a.from)
		x1, y1 := cellCenter(a.to)
		drawObj(dst, a.obj, a.side, false, x0+(x1-x0)*k, y0+(y1-y0)*k, 1.2)
	case e.EvLaser:
		x0, y0 := cellCenter(a.from)
		x1, y1 := cellCenter(a.to)
		al := uint8(255 * (1 - k*0.7))
		vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y1), 4, withAlpha(color.RGBA{255, 240, 120, 255}, al), true)
		vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y1), 1.5, withAlpha(color.RGBA{255, 255, 255, 255}, al), true)
	case e.EvBoom:
		x, y := cellCenter(a.to)
		r := float32(6 + 16*k)
		vector.FillCircle(dst, float32(x), float32(y), r, withAlpha(color.RGBA{255, 150, 40, 255}, uint8(220*(1-k))), true)
	}
}
