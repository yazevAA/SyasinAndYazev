package engine

// CloneCount возвращает число фигур цвета side (клоны и завербованные противником), без биодронов.
func (s *State) CloneCount(side Side) int {
	n := 0
	for _, p := range s.Pieces {
		if p.Kind == Clone && p.Color == side {
			n++
		}
	}
	return n
}

func (s *State) freeLocks(side Side) []Pos {
	var out []Pos
	for _, l := range Locks(side) {
		if s.isDamaged(l) {
			continue
		}
		if _, occ := s.PieceAt(l); occ {
			continue
		}
		out = append(out, l)
	}
	return out
}

// putRes кладёт ресурс; для кислорода проверяет появление нового клона.
func (s *State) putRes(side Side, r Resource) ([]Event, bool) {
	if !s.Put(side, r) {
		return nil, false
	}
	if r != Oxygen {
		return nil, true
	}
	return s.checkThaw(side), true
}

// whLimits запоминает границы рабочих частей складов; -1 для закрытых.
func (s *State) whLimits(side Side) [8]int {
	var out [8]int
	for w := range out {
		lim, ok := s.WhWorking(side, w)
		if !ok {
			lim = -1
		}
		out[w] = lim
	}
	return out
}

// putResPre кладёт ресурс по границам складов, запомненным до расхода.
func (s *State) putResPre(side Side, r Resource, pre [8]int) ([]Event, bool) {
	best, bestFree := -1, 0
	for w, wr := range WarehouseRes {
		if wr != r || pre[w] < 0 {
			continue
		}
		free := 0
		for i := 0; i < pre[w]; i++ {
			if !s.Wh[side][w].Cells[i].Full {
				free++
			}
		}
		if free > bestFree {
			best, bestFree = w, free
		}
	}
	if best < 0 {
		return nil, false
	}
	for i := pre[best] - 1; i >= 0; i-- {
		if c := &s.Wh[side][best].Cells[i]; !c.Full {
			*c = WCell{Full: true}
			break
		}
	}
	if r != Oxygen {
		return nil, true
	}
	return s.checkThaw(side), true
}

func (s *State) checkThaw(side Side) []Event {
	free := s.freeLocks(side)
	if s.Count(side, Oxygen, false) <= s.CloneCount(side)+s.P.Thaw[side] || len(free) <= s.P.Thaw[side] {
		return nil
	}
	if side == s.Active {
		s.P.Thaw[side]++
		return nil
	}
	// клона противнику будит шпион: шлюз выбирается автоматически
	l := free[0]
	s.addPiece(Piece{Kind: Clone, Color: side, Ctrl: side, Pos: l})
	return []Event{evAt(EvThaw, side, l, l, "%s: новый клон на шлюзе", side.Name())}
}

func missing(s *State, side Side, cost map[Resource]int) string {
	for r := Resource(0); r < NumRes; r++ {
		if n := cost[r]; n > 0 && s.Count(side, r, true) < n {
			return "не хватает: " + r.Name()
		}
	}
	return ""
}

// produce применяет производственный отсек станции side.
func (s *State) produce(side Side, m Module) []Event {
	sp := Specs[m]
	if why := missing(s, side, sp.Cost); why != "" {
		return []Event{ev(EvNoEffect, side, "%s не работает: %s", sp.Name, why)}
	}
	if m == NukeArmory {
		return s.armNuke(side)
	}
	for r := Resource(0); r < NumRes; r++ {
		if sp.Yield[r] > 0 && !s.HasRoom(side, r) {
			return []Event{ev(EvNoEffect, side, "%s не работает: склад «%s» полон или закрыт", sp.Name, r.Name())}
		}
	}
	// Склады проверяются на момент активации (FAQ 9): если расход опустошит рабочую часть
	// того же склада, продукция всё равно ложится туда.
	pre := s.whLimits(side)
	s.TakeCost(side, sp.Cost)
	var evs []Event
	got := 0
	for r := Resource(0); r < NumRes; r++ {
		for k := 0; k < sp.Yield[r]; k++ {
			e, ok := s.putResPre(side, r, pre)
			evs = append(evs, e...)
			if ok {
				got++
			}
		}
	}
	return append([]Event{ev(EvProduce, side, "%s: %s (+%d)", side.Name(), sp.Name, got)}, evs...)
}

func (s *State) nextRocketCell(side Side, nonNuke bool) (wh, idx int, ok bool) {
	for w, r := range WarehouseRes {
		if r != Rocket {
			continue
		}
		lim, work := s.WhWorking(side, w)
		if !work {
			continue
		}
		for i := 0; i < lim; i++ {
			c := s.Wh[side][w].Cells[i]
			if c.Full && (!nonNuke || !c.Nuke) {
				return w, i, true
			}
		}
	}
	return 0, 0, false
}

func (s *State) armNuke(side Side) []Event {
	w, i, ok := s.nextRocketCell(side, true)
	if !ok {
		return []Event{ev(EvNoEffect, side, "Атомная оружейная: нет ракеты без боеголовки")}
	}
	s.TakeCost(side, Specs[NukeArmory].Cost)
	s.Wh[side][w].Cells[i].Nuke = true
	return []Event{ev(EvProduce, side, "%s: на ракету поставлена ядерная боеголовка", side.Name())}
}

// enemyBios возвращает ID биодронов противника на станции side (включая поверхность).
func (s *State) enemyBios(side Side) []int {
	var out []int
	for _, p := range s.Pieces {
		if p.Kind == Bio && p.Station() == side {
			out = append(out, p.ID)
		}
	}
	return out
}

// damagedCells возвращает повреждённые клетки станции.
func (s *State) damagedCells(side Side) []Pos {
	var out []Pos
	for l := 1; l <= Levels; l++ {
		for c := 0; c < StationW; c++ {
			p := Global(side, l, c)
			if s.isDamaged(p) {
				out = append(out, p)
			}
		}
	}
	return out
}
