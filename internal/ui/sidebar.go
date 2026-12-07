package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	e "rubezh/internal/engine"
)

var phaseNames = map[e.Phase]string{
	e.PhSetup: "расстановка", e.PhSteal: "кража", e.PhMove: "ход", e.PhActivate: "активация",
	e.PhThaw: "новый клон", e.PhBio: "биодроны", e.PhOver: "конец партии",
}

func (g *Game) drawSidebar(dst *ebiten.Image) {
	s := g.st
	x := float64(SideX)
	fillRect(dst, x, 50, ScreenW-x-8, ScreenH-58, colPanel)
	y := 58.0
	if s.Phase == e.PhOver {
		msg := "Ничья"
		c := colText
		if s.Winner < 2 {
			msg = "Победа: " + e.Side(s.Winner).Name()
			c = colSide[s.Winner]
		}
		drawText(dst, msg, ft.big, x+12, y, c)
	} else {
		drawText(dst, "Ход "+itoa(s.Turn)+": "+s.Active.Name(), ft.big, x+12, y, colSide[s.Active])
		drawText(dst, "фаза: "+phaseNames[s.Phase], ft.small, x+12, y+26, colDim)
		if g.net != nil {
			opp := "соперник в сети"
			if !g.net.oppOnline {
				opp = "соперник не в сети"
			}
			drawText(dst, "сеть: вы "+g.net.side.Name()+", "+opp, ft.small, x+120, y+26, colSide[g.net.side])
		}
		if s.Die > 0 && s.Phase != e.PhSetup {
			fillRect(dst, ScreenW-70, y, 48, 48, color.RGBA{240, 240, 240, 255})
			drawTextCentered(dst, itoa(s.Die), ft.huge, ScreenW-46, y-6, color.RGBA{20, 20, 30, 255})
		}
	}
	y += 58
	// ресурсы
	drawText(dst, "Ресурсы (доступно/всего)", ft.small, x+12, y, colDim)
	drawText(dst, "Синие", ft.small, x+190, y, colSide[0])
	drawText(dst, "Красные", ft.small, x+270, y, colSide[1])
	y += 18
	for r := e.Resource(0); r < e.NumRes; r++ {
		fillRect(dst, x+12, y+3, 10, 10, colRes[r])
		drawText(dst, r.Name(), ft.small, x+28, y, colText)
		for sd := 0; sd < 2; sd++ {
			txt := itoa(s.Count(e.Side(sd), r, true)) + "/" + itoa(s.Count(e.Side(sd), r, false))
			drawText(dst, txt, ft.small, x+190+80*float64(sd), y, colText)
		}
		y += 17
	}
	y += 6
	rows := []struct {
		name string
		v    func(e.Side) int
	}{
		{"клоны", s.CloneCount},
		{"наводчики", func(sd e.Side) int { return len(s.Gunners(sd)) }},
		{"повреждения", s.DamageCount},
	}
	for _, r := range rows {
		drawText(dst, r.name, ft.small, x+28, y, colText)
		for sd := 0; sd < 2; sd++ {
			drawText(dst, itoa(r.v(e.Side(sd))), ft.small, x+190+80*float64(sd), y, colText)
		}
		y += 17
	}
	arm := func(sd e.Side) string {
		d, v, ex := s.Armed(sd)
		out := ""
		if d {
			out += "Б"
		}
		if v {
			out += "В"
		}
		if ex {
			out += "З"
		}
		if out == "" {
			return "нет"
		}
		return out
	}
	drawText(dst, "оружие (бур/вибро/взрыв)", ft.small, x+28, y, colText)
	drawText(dst, arm(0), ft.small, x+190, y, colText)
	drawText(dst, arm(1), ft.small, x+270, y, colText)
	y += 17
	if s.Opt.LullLimit > 0 {
		drawText(dst, "затишье: "+itoa(s.Lull)+" из "+itoa(s.Opt.LullLimit), ft.small, x+28, y, colDim)
	}
	y += 22
	// подсказка
	for _, line := range wrap(g.phaseHint(), ft.normal, ScreenW-x-32) {
		drawText(dst, line, ft.normal, x+12, y, colAccent)
		y += 19
	}
	if g.humanTurn() && g.st.Phase == e.PhActivate {
		_, m, st, _ := s.Activation()
		sp := e.Specs[m]
		cost := costText(sp.Cost)
		drawText(dst, sp.Name+" ("+st.Name()+"): "+cost, ft.small, x+12, y, colText)
	}
	// журнал
	ly := 640.0
	drawText(dst, "Журнал", ft.small, x+12, ly, colDim)
	ly += 16
	start := len(g.log) - 9
	if start < 0 {
		start = 0
	}
	for _, l := range g.log[start:] {
		c := colText
		if l.kind == e.EvDamage || l.kind == e.EvKill || l.kind == e.EvWin {
			c = colSide[l.side]
		}
		t := l.text
		if textW(t, ft.small) > ScreenW-x-28 {
			r := []rune(t)
			for len(r) > 4 && textW(string(r)+"…", ft.small) > ScreenW-x-28 {
				r = r[:len(r)-1]
			}
			t = string(r) + "…"
		}
		drawText(dst, t, ft.small, x+12, ly, c)
		ly += 16
	}
}

func costText(c map[e.Resource]int) string {
	if len(c) == 0 {
		return "бесплатно"
	}
	out := ""
	for r := e.Resource(0); r < e.NumRes; r++ {
		if n := c[r]; n > 0 {
			if out != "" {
				out += ", "
			}
			out += itoa(n) + " " + r.Name()
		}
	}
	return out
}

func (g *Game) drawButtons(dst *ebiten.Image) {
	for _, b := range g.buttons {
		bg := color.RGBA{40, 52, 90, 255}
		if b.active {
			bg = color.RGBA{150, 110, 30, 255}
		}
		r := b.rect
		fillRect(dst, float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy()), bg)
		strokeRect(dst, float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy()), 1, color.RGBA{120, 140, 200, 255})
		f := ft.normal
		drawTextCentered(dst, b.label, f, float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y)+(float64(r.Dy())-19)/2, colText)
	}
}

// drawBottom выводит подсказку по клетке под курсором и ошибку.
func (g *Game) drawBottom(dst *ebiten.Image) {
	y := float64(BoardY0 + e.GridH*Cell + 8)
	if g.errMsg != "" {
		drawText(dst, g.errMsg, ft.normal, BoardX0, y, colErr)
		y += 20
	}
	if !g.hoverOK {
		return
	}
	info := g.describeCell(g.hover)
	for _, line := range wrap(info, ft.small, SideX-BoardX0-20) {
		drawText(dst, line, ft.small, BoardX0, y, colText)
		y += 16
	}
}

func (g *Game) describeCell(p e.Pos) string {
	s := g.st
	out := ""
	side, l, c, in := e.Local(p)
	if in {
		m := e.ModuleAt(side, l, c)
		sp := e.Specs[m]
		where := side.Name() + ", уровень " + itoa(l)
		if l == 9 {
			where = side.Name() + ", поверхность"
		}
		if m == e.WarehouseCell {
			w, idx, _ := e.WarehouseAt(l, c)
			out = where + ". Склад «" + e.WarehouseRes[w].Name() + "», ячейка " + itoa(idx+1) + " от входа."
			if !s.Working(side, w) {
				out += " Склад закрыт."
			}
		} else {
			out = where + ". " + sp.Name + ". " + sp.Desc
			if len(sp.Cost) > 0 || len(sp.Yield) > 0 {
				out += " Цена: " + costText(sp.Cost) + "."
				if len(sp.Yield) > 0 {
					out += " Даёт: " + costText(sp.Yield) + "."
				}
			}
		}
		if s.Damaged[p.X][p.Y] {
			out += " ПОВРЕЖДЁН."
		}
	} else {
		out = "Космос."
	}
	if pc, ok := g.pieceAt(p); ok {
		switch {
		case pc.Kind == e.Bio:
			out += " Биодрон: " + pc.Color.Name() + "."
		case pc.IsSpy():
			out += " Шпион: клон " + pc.Color.Name() + ", управляют " + pc.Ctrl.Name() + "."
		default:
			out += " Клон: " + pc.Color.Name() + "."
		}
	}
	for _, i := range s.ObjsAt(p) {
		o := s.Objs[i]
		name := map[e.ObjKind]string{e.ObjRocket: "Ракета", e.ObjPod: "Капсула с биодроном", e.ObjSatellite: "Сателлит (сбивает врагов в радиусе 3)", e.ObjShield: "Энергощит"}[o.Kind]
		if o.Nuke {
			name = "Ядерная ракета"
		}
		out += " " + name + ": " + o.Owner.Name() + "."
	}
	return out
}
