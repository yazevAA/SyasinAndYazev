package ui

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"rubezh/assets"
	e "rubezh/internal/engine"
)

var iconNames = map[e.Module]string{
	e.Lichen: "mod_lichen", e.DoubleLichen: "mod_lichen2", e.ChemReactor: "mod_chem", e.DoubleChem: "mod_chem2",
	e.AirFilter: "mod_airfilter", e.BioCollector: "mod_biocollector", e.UraniumMine: "mod_uraniummine",
	e.Reactor: "mod_reactor", e.HeatGen: "mod_heatgen", e.Foundry: "mod_foundry", e.DoubleFoundry: "mod_foundry2",
	e.RocketWorks: "mod_rocketworks", e.NukeArmory: "mod_nukearmory", e.SensorCabin: "mod_sensor",
	e.EnergyRepair: "mod_erepair", e.Laser: "mod_laser", e.Launcher: "mod_launcher", e.Thermite: "mod_thermite",
	e.ShieldGen: "mod_shield", e.PodBay: "mod_pod", e.SatelliteBay: "mod_satellite", e.Espionage: "mod_espionage",
	e.Intercept: "mod_intercept", e.Repair: "mod_repair", e.DoubleRepair: "mod_repair2", e.CounterSpy: "mod_counterspy",
	e.Lock: "mod_lock", e.ArmDrill: "mod_drill", e.ArmVibro: "mod_vibro", e.ArmExplosive: "mod_explosive",
}

var imgCache = map[string]*ebiten.Image{}

func icon(name string) *ebiten.Image {
	if img, ok := imgCache[name]; ok {
		return img
	}
	var out *ebiten.Image
	if src, ok := assets.Icon(name); ok {
		out = ebiten.NewImageFromImage(src)
	}
	imgCache[name] = out
	return out
}

func moduleTint(m e.Module) color.RGBA {
	sp := e.Specs[m]
	switch {
	case m == e.Lock:
		return color.RGBA{60, 50, 90, 255}
	case m == e.ArmDrill || m == e.ArmVibro || m == e.ArmExplosive:
		return color.RGBA{70, 40, 80, 255}
	case m == e.Surface:
		return color.RGBA{48, 44, 40, 230}
	case m == e.WarehouseCell:
		return color.RGBA{22, 28, 40, 255}
	case sp.Combat:
		return color.RGBA{24, 52, 36, 255}
	default:
		return color.RGBA{64, 30, 26, 255}
	}
}

func (g *Game) drawBackground(dst *ebiten.Image) {
	if bg := icon("bg_space"); bg != nil {
		op := &ebiten.DrawImageOptions{}
		op.ColorScale.Scale(0.45, 0.45, 0.5, 1)
		dst.DrawImage(bg, op)
	}
}

func (g *Game) drawBoard(dst *ebiten.Image) {
	g.drawBackground(dst)
	s := g.st
	midX, _ := cellCenter(e.Pos{X: e.GridW / 2, Y: 0})
	drawTextCentered(dst, "Урановый рубеж", ft.big, midX, 12, colAccent)
	// подписи уровней
	for x := 0; x < e.GridW; x++ {
		p := e.Pos{X: x, Y: 0}
		_, l, _, in := e.Local(p)
		if !in {
			continue
		}
		lbl := itoa(l)
		if l == 9 {
			lbl = "П"
		}
		cx, _ := cellCenter(p)
		drawTextCentered(dst, lbl, ft.small, cx, BoardY0-16, colDim)
	}
	ax, _ := cellCenter(e.Pos{X: 4, Y: 0})
	bx, _ := cellCenter(e.Pos{X: e.GridW - 5, Y: 0})
	drawTextCentered(dst, "Синие", ft.big, ax, 12, colSide[0])
	drawTextCentered(dst, "Красные", ft.big, bx, 12, colSide[1])
	for x := 0; x < e.GridW; x++ {
		for y := 0; y < e.GridH; y++ {
			g.drawCell(dst, e.Pos{X: x, Y: y})
		}
	}
	g.drawHighlights(dst)
	for _, o := range s.Objs {
		cx, cy := cellCenter(o.Pos)
		drawObj(dst, o.Kind, o.Owner, o.Nuke, cx, cy, 1)
	}
	dr := [2]bool{}
	vb := [2]bool{}
	for sd := 0; sd < 2; sd++ {
		dr[sd], vb[sd], _ = s.Armed(e.Side(sd))
	}
	for _, p := range s.Pieces {
		g.drawPiece(dst, p, dr[p.Color] || vb[p.Color])
	}
}

func (g *Game) drawCell(dst *ebiten.Image, p e.Pos) {
	s := g.st
	r := cellRect(p)
	x, y := float64(r.Min.X), float64(r.Min.Y)
	side, l, c, in := e.Local(p)
	if !in {
		strokeRect(dst, x+0.5, y+0.5, Cell-1, Cell-1, 1, color.RGBA{30, 40, 70, 90})
		return
	}
	m := e.ModuleAt(side, l, c)
	fillRect(dst, x+1, y+1, Cell-2, Cell-2, moduleTint(m))
	if m == e.WarehouseCell {
		w, idx, _ := e.WarehouseAt(l, c)
		res := e.WarehouseRes[w]
		cl := s.Wh[side][w].Cells[idx]
		if !s.Working(side, w) {
			fillRect(dst, x+1, y+1, Cell-2, Cell-2, color.RGBA{60, 0, 0, 120})
		}
		if cl.Full {
			fillRect(dst, x+8, y+8, Cell-16, Cell-16, colRes[res])
			if cl.Nuke {
				vector.FillCircle(dst, float32(x+Cell/2), float32(y+Cell/2), 4, color.RGBA{20, 20, 20, 255}, true)
			}
		} else {
			strokeRect(dst, x+9, y+9, Cell-18, Cell-18, 1, withAlpha(colRes[res], 110))
		}
	} else if name, ok := iconNames[m]; ok {
		if img := icon(name); img != nil {
			op := &ebiten.DrawImageOptions{}
			sc := float64(Cell-6) / float64(img.Bounds().Dx())
			op.GeoM.Scale(sc, sc)
			op.GeoM.Translate(x+3, y+3)
			op.Filter = ebiten.FilterLinear
			dst.DrawImage(img, op)
		} else {
			drawTextCentered(dst, e.Specs[m].Short, ft.small, x+Cell/2, y+10, colText)
		}
	}
	if s.Damaged[p.X][p.Y] {
		fillRect(dst, x+1, y+1, Cell-2, Cell-2, color.RGBA{0, 0, 0, 150})
		vector.StrokeLine(dst, float32(x+6), float32(y+6), float32(x+Cell-6), float32(y+Cell-6), 3, colErr, true)
		vector.StrokeLine(dst, float32(x+Cell-6), float32(y+6), float32(x+6), float32(y+Cell-6), 3, colErr, true)
	}
	if g.hoverOK && g.hover == p {
		strokeRect(dst, x+1, y+1, Cell-2, Cell-2, 2, color.RGBA{255, 255, 255, 140})
	}
}

func (g *Game) drawHighlights(dst *ebiten.Image) {
	s := g.st
	mark := func(p e.Pos, c color.RGBA) {
		r := cellRect(p)
		strokeRect(dst, float64(r.Min.X)+2, float64(r.Min.Y)+2, Cell-4, Cell-4, 3, c)
	}
	if !g.humanTurn() {
		return
	}
	switch s.Phase {
	case e.PhSetup:
		for _, a := range s.LegalActions() {
			mark(a.To, color.RGBA{90, 230, 140, 90})
		}
	case e.PhThaw:
		for _, l := range s.FreeLocks(s.Active) {
			mark(l, colGood)
		}
	case e.PhMove, e.PhBio:
		movers := map[int]bool{}
		for _, a := range s.LegalActions() {
			if a.Kind == e.ActMove || a.Kind == e.ActBioMove {
				movers[a.Piece] = true
			}
		}
		for _, pc := range s.Pieces {
			if movers[pc.ID] && pc.ID != g.sel.piece {
				mark(pc.Pos, color.RGBA{255, 255, 255, 70})
			}
		}
		if g.sel.piece >= 0 {
			if i, ok := s.PieceIdx(g.sel.piece); ok {
				mark(s.Pieces[i].Pos, colAccent)
			}
			for _, d := range g.sel.dests {
				r := cellRect(d)
				fillRect(dst, float64(r.Min.X)+2, float64(r.Min.Y)+2, Cell-4, Cell-4, color.RGBA{40, 160, 80, 110})
				mark(d, colGood)
			}
		}
	case e.PhActivate:
		pid, m, st, ok := s.Activation()
		if !ok {
			return
		}
		if i, ok := s.PieceIdx(pid); ok {
			mark(s.Pieces[i].Pos, colAccent)
		}
		sp := e.Specs[m]
		if sp.Gunner {
			for _, id := range s.Gunners(st) {
				i, _ := s.PieceIdx(id)
				p := s.Pieces[i].Pos
				if g.sel.gunners[id] {
					mark(p, color.RGBA{60, 220, 255, 255})
					// линия огня
					x0, y0 := cellCenter(p)
					x1, _ := cellCenter(e.Pos{X: e.SurfaceX(st.Other()) + e.Toward(st)*e.Levels, Y: p.Y})
					vector.StrokeLine(dst, float32(x0), float32(y0), float32(x1), float32(y0), 1, color.RGBA{60, 220, 255, 120}, true)
					if t, ok := g.sel.targets[id]; ok {
						if j, ok := s.PieceIdx(t); ok {
							mark(s.Pieces[j].Pos, colErr)
						} else if j, ok := s.ObjIdx(t); ok {
							mark(s.Objs[j].Pos, colErr)
						}
					}
				} else {
					mark(p, color.RGBA{60, 220, 255, 90})
				}
			}
		}
		for _, c := range g.sel.cells {
			mark(c, colGood)
		}
		if g.sel.target >= 0 {
			if j, ok := s.PieceIdx(g.sel.target); ok {
				mark(s.Pieces[j].Pos, colErr)
			}
		}
	}
}

func (g *Game) drawPiece(dst *ebiten.Image, p e.Piece, armed bool) {
	cx, cy := cellCenter(p.Pos)
	x, y := float32(cx), float32(cy)
	if p.Kind == e.Bio {
		path := &vector.Path{}
		path.MoveTo(x, y-12)
		path.LineTo(x+11, y)
		path.LineTo(x, y+12)
		path.LineTo(x-11, y)
		path.Close()
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(color.RGBA{170, 90, 230, 255})
		vector.FillPath(dst, path, nil, op)
		sop := &vector.StrokeOptions{Width: 2.5}
		op2 := &vector.DrawPathOptions{AntiAlias: true}
		op2.ColorScale.ScaleWithColor(colSide[p.Color])
		vector.StrokePath(dst, path, sop, op2)
	} else {
		vector.FillCircle(dst, x, y, 11, colSide[p.Color], true)
		vector.StrokeCircle(dst, x, y, 11, 2, colSideDark[p.Color], true)
		vector.FillCircle(dst, x, y-3, 4, color.RGBA{255, 240, 220, 255}, true)
		if p.IsSpy() {
			vector.StrokeCircle(dst, x, y, 14, 3, colSide[p.Ctrl], true)
			drawTextCentered(dst, "Ш", ft.small, cx, cy, color.RGBA{20, 20, 20, 255})
		}
	}
	if armed {
		vector.FillCircle(dst, x+10, y-10, 3.5, colAccent, true)
	}
}

// drawObj рисует объект космоса; scale > 1 для анимаций.
func drawObj(dst *ebiten.Image, k e.ObjKind, owner e.Side, nuke bool, cx, cy float64, scale float64) {
	x, y := float32(cx), float32(cy)
	sc := float32(scale)
	c := colSide[owner]
	switch k {
	case e.ObjRocket:
		d := float32(e.Toward(owner))
		path := &vector.Path{}
		path.MoveTo(x+d*13*sc, y)
		path.LineTo(x-d*10*sc, y-8*sc)
		path.LineTo(x-d*6*sc, y)
		path.LineTo(x-d*10*sc, y+8*sc)
		path.Close()
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(c)
		vector.FillPath(dst, path, nil, op)
		if nuke {
			vector.FillCircle(dst, x, y, 4*sc, colAccent, true)
		}
	case e.ObjPod:
		vector.FillCircle(dst, x, y, 9*sc, color.RGBA{170, 90, 230, 255}, true)
		vector.StrokeCircle(dst, x, y, 9*sc, 2.5, c, true)
		vector.FillCircle(dst, x, y, 3*sc, color.RGBA{255, 255, 255, 255}, true)
	case e.ObjSatellite:
		for a := 0; a < 4; a++ {
			ang := float64(a)*math.Pi/2 + math.Pi/4
			vector.StrokeLine(dst, x, y, x+float32(math.Cos(ang))*13*sc, y+float32(math.Sin(ang))*13*sc, 2, c, true)
		}
		vector.FillCircle(dst, x, y, 6*sc, color.RGBA{220, 220, 230, 255}, true)
		vector.StrokeCircle(dst, x, y, 6*sc, 2, c, true)
	case e.ObjShield:
		fillRect(dst, cx-4, cy-15, 8, 30, withAlpha(colAccent, 200))
		strokeRect(dst, cx-5, cy-16, 10, 32, 2, c)
	}
}
