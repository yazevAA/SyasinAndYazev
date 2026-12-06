package ui

import (
	"image"
	"sort"

	e "rubezh/internal/engine"
)

type button struct {
	rect    image.Rectangle
	label   string
	onClick func()
	active  bool // подсветка (включённый переключатель, выбранный ресурс)
}

func containsPos(ps []e.Pos, p e.Pos) bool {
	for _, q := range ps {
		if q == p {
			return true
		}
	}
	return false
}

func (g *Game) pieceAt(p e.Pos) (e.Piece, bool) {
	if i, ok := g.st.PieceAt(p); ok {
		return g.st.Pieces[i], true
	}
	return e.Piece{}, false
}

// canExplode сообщает, есть ли у выбранной фигуры взрывчатка.
func (g *Game) canExplode(id int) bool {
	for _, a := range g.st.LegalActions() {
		if a.Piece == id && a.Explode {
			return true
		}
	}
	return false
}

// handleClick обрабатывает клик по клетке поля в ход человека.
func (g *Game) handleClick(p e.Pos) {
	s := g.st
	switch s.Phase {
	case e.PhSetup:
		g.apply(e.Action{Kind: e.ActPlace, To: p})
	case e.PhThaw:
		g.apply(e.Action{Kind: e.ActThaw, To: p})
	case e.PhMove, e.PhBio:
		kind := e.ActMove
		pk := e.Clone
		if s.Phase == e.PhBio {
			kind, pk = e.ActBioMove, e.Bio
		}
		if g.sel.piece >= 0 && containsPos(g.sel.dests, p) {
			g.apply(e.Action{Kind: kind, Piece: g.sel.piece, To: p, Explode: g.sel.explode})
			return
		}
		pc, ok := g.pieceAt(p)
		if ok && pc.Kind == pk && pc.Ctrl == s.Active {
			movable := false
			for _, a := range s.LegalActions() {
				movable = movable || a.Piece == pc.ID
			}
			if !movable {
				g.errMsg = "Эта фигура не может сходить на " + itoa(s.Die)
				return
			}
			g.sel.piece = pc.ID
			g.sel.dests = s.Destinations(pc.ID, s.Die)
			g.sel.explode = false
			g.errMsg = ""
			return
		}
		if g.sel.piece >= 0 {
			g.errMsg = "Сюда за " + itoa(s.Die) + " шагов не дойти"
		}
	case e.PhActivate:
		g.clickActivation(p)
	}
}

func (g *Game) clickActivation(p e.Pos) {
	s := g.st
	_, m, st, ok := s.Activation()
	if !ok {
		return
	}
	sp := e.Specs[m]
	pc, hasPc := g.pieceAt(p)
	switch {
	case sp.Gunner:
		for _, id := range s.Gunners(st) {
			if hasPc && pc.ID == id {
				if g.sel.gunners[id] {
					delete(g.sel.gunners, id)
					delete(g.sel.targets, id)
				} else {
					g.sel.gunners[id] = true
					if ts := s.GunnerTargets(m, st, p.Y); len(ts) > 0 {
						g.sel.targets[id] = ts[0]
					}
				}
				return
			}
		}
		if m == e.Espionage || m == e.Intercept {
			cands := map[int]bool{}
			for _, t := range s.GunnerTargets(m, st, p.Y) {
				cands[t] = true
			}
			var clicked []int
			if hasPc && cands[pc.ID] {
				clicked = append(clicked, pc.ID)
			}
			for _, i := range s.ObjsAt(p) {
				if cands[s.Objs[i].ID] {
					clicked = append(clicked, s.Objs[i].ID)
				}
			}
			if len(clicked) > 0 {
				for gid := range g.sel.gunners {
					gi, _ := s.PieceIdx(gid)
					if s.Pieces[gi].Pos.Y == p.Y {
						g.sel.targets[gid] = clicked[0]
					}
				}
			}
		}
	case m == e.Repair || m == e.DoubleRepair || m == e.EnergyRepair:
		if !s.Damaged[p.X][p.Y] {
			return
		}
		for i, c := range g.sel.cells {
			if c == p {
				g.sel.cells = append(g.sel.cells[:i], g.sel.cells[i+1:]...)
				return
			}
		}
		max := 1
		if m == e.DoubleRepair {
			max = 2
		}
		if len(g.sel.cells) >= max {
			g.sel.cells = g.sel.cells[1:]
		}
		g.sel.cells = append(g.sel.cells, p)
	case m == e.CounterSpy || m == e.SensorCabin:
		if hasPc {
			g.sel.target = pc.ID
		}
	}
}

// buildActivation собирает действие активации из выбора игрока.
func (g *Game) buildActivation() e.Action {
	a := e.Action{Kind: e.ActActivate, Target: g.sel.target, Res: g.sel.res}
	ids := sortedKeys(g.sel.gunners)
	for _, id := range ids {
		a.Gunners = append(a.Gunners, id)
		t, ok := g.sel.targets[id]
		if !ok {
			t = -1
		}
		a.Targets = append(a.Targets, t)
	}
	a.Cells = append(a.Cells, g.sel.cells...)
	return a
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

// layoutButtons строит кнопки текущего экрана.
func (g *Game) layoutButtons() {
	g.buttons = g.buttons[:0]
	switch g.mode {
	case modeMenu:
		g.menuButtons()
		return
	case modeHelp, modeSettings:
		g.subButtons()
		return
	case modeLobby:
		g.lobbyButtons()
		return
	}
	add := func(label string, f func(), active bool) {
		y := 470 + 34*len(g.buttons)
		g.buttons = append(g.buttons, button{rect: image.Rect(SideX+8, y, ScreenW-12, y+28), label: label, onClick: f, active: active})
	}
	g.buttons = append(g.buttons, button{rect: image.Rect(ScreenW-100, 12, ScreenW-12, 40), label: "Меню", onClick: func() { g.mode = modeMenu }})
	if g.st == nil {
		return
	}
	s := g.st
	if s.Phase == e.PhOver {
		if g.net != nil {
			add("В лобби", func() { g.leaveNet(); g.openLobby() }, false)
			return
		}
		add("Новая партия", func() { g.startMatch(g.vsBot) }, false)
		return
	}
	if !g.humanTurn() {
		return
	}
	switch s.Phase {
	case e.PhSteal:
		for _, a := range s.LegalActions() {
			a := a
			if a.Kind == e.ActSkip {
				add("Не красть", func() { g.apply(a) }, false)
				continue
			}
			i, _ := s.PieceIdx(a.Piece)
			_, lvl, _, _ := e.Local(s.Pieces[i].Pos)
			r := e.WarehouseRes[e.WhIndex(lvl, a.FromWh)]
			lbl := "Украсть: " + r.Name()
			if e.WarehouseRes[e.WhIndex(lvl, 0)] == e.WarehouseRes[e.WhIndex(lvl, 1)] {
				lbl += [2]string{" (склад 1)", " (склад 2)"}[a.FromWh]
			}
			add(lbl, func() { g.apply(a) }, false)
		}
	case e.PhMove, e.PhBio:
		if g.sel.piece >= 0 && g.canExplode(g.sel.piece) {
			lbl := "Подорвать клетку при уходе: нет"
			if g.sel.explode {
				lbl = "Подорвать клетку при уходе: да"
			}
			add(lbl, func() { g.sel.explode = !g.sel.explode }, g.sel.explode)
		}
		if s.Phase == e.PhBio {
			add("Закончить ход", func() { g.apply(e.Action{Kind: e.ActEndBio}) }, false)
		}
	case e.PhActivate:
		_, m, _, _ := s.Activation()
		if m == e.SensorCabin {
			for r := e.Resource(0); r < e.NumRes; r++ {
				r := r
				add("Получить: "+r.Name(), func() { g.sel.res = r }, g.sel.res == r)
			}
		}
		add("Применить", func() { g.apply(g.buildActivation()) }, false)
		if m != e.SensorCabin {
			add("Не активировать", func() { g.apply(e.Action{Kind: e.ActSkip}) }, false)
		}
	}
}

// phaseHint объясняет игроку, что делать сейчас.
func (g *Game) phaseHint() string {
	s := g.st
	if s.Phase == e.PhOver {
		return "Партия окончена."
	}
	if !g.humanTurn() {
		if g.net != nil {
			switch {
			case g.net.conn == nil:
				return "Нет связи с сервером..."
			case g.net.waiting:
				return "Отправили ход, ждём сервер..."
			case !g.net.oppOnline:
				return "Соперник не в сети. Если он не вернётся за 5 минут, партия будет отменена."
			}
			return "Ходит соперник..."
		}
		return "Ходит бот..."
	}
	switch s.Phase {
	case e.PhSetup:
		return "Поставьте клона на любую свободную клетку своей станции (не на поверхность и не на склад)."
	case e.PhSteal:
		return "Ваш шпион стоит у складов противника: можно украсть один ресурс до броска."
	case e.PhMove:
		if g.sel.piece >= 0 {
			return "Выберите подсвеченную клетку. Правый клик снимает выбор."
		}
		return "Кубик: " + itoa(s.Die) + ". Выберите своего клона или шпиона."
	case e.PhThaw:
		return "Кислорода стало больше, чем клонов: выберите шлюз для нового клона."
	case e.PhBio:
		return "Биодроны на станции врага могут сделать ход. Или закончите ход."
	case e.PhActivate:
		_, m, _, _ := s.Activation()
		sp := e.Specs[m]
		switch {
		case sp.Gunner && (m == e.Espionage || m == e.Intercept):
			return sp.Name + ": отметьте наводчиков, затем цель в их линии."
		case sp.Gunner:
			return sp.Name + ": отметьте наводчиков на поверхности (каждый даёт одну активацию)."
		case m == e.SensorCabin:
			return "Сенсорная рубка: выберите вражеского биодрона и ресурс."
		case m == e.CounterSpy:
			return "Контршпионаж: выберите завербованного клона."
		}
		return sp.Name + ": выберите повреждения для ремонта."
	}
	return ""
}

func sortPos(ps []e.Pos) {
	sort.Slice(ps, func(i, j int) bool {
		if ps[i].X != ps[j].X {
			return ps[i].X < ps[j].X
		}
		return ps[i].Y < ps[j].Y
	})
}
