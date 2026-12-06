package engine

// WCell это ячейка склада.
type WCell struct{ Full, Nuke bool }

// Warehouse это склад из 10 ячеек: 0 у входа (шахты), 9 у борта.
type Warehouse struct{ Cells [10]WCell }

func (s *State) whBad(side Side, wh, idx int) bool {
	p := WhPos(side, wh, idx)
	if s.isDamaged(p) {
		return true
	}
	if i, ok := s.PieceAt(p); ok {
		pc := s.Pieces[i]
		return pc.Kind == Bio && pc.Color != side
	}
	return false
}

// WhWorking возвращает границу рабочей части склада и признак, что склад работает.
func (s *State) WhWorking(side Side, wh int) (limit int, ok bool) {
	limit = 10
	for i := 0; i < 10; i++ {
		if s.whBad(side, wh, i) {
			limit = i
			break
		}
	}
	if limit == 10 {
		return limit, true
	}
	for i := 0; i < limit; i++ {
		if s.Wh[side][wh].Cells[i].Full {
			return limit, true
		}
	}
	return limit, false
}

func (s *State) whAvail(side Side, wh int) (full, free int) {
	lim, ok := s.WhWorking(side, wh)
	if !ok {
		return 0, 0
	}
	for i := 0; i < lim; i++ {
		if s.Wh[side][wh].Cells[i].Full {
			full++
		} else {
			free++
		}
	}
	return
}

// Count возвращает число единиц ресурса: только доступных или всех.
func (s *State) Count(side Side, r Resource, workingOnly bool) int {
	n := 0
	for wh, wr := range WarehouseRes {
		if wr != r {
			continue
		}
		if workingOnly {
			f, _ := s.whAvail(side, wh)
			n += f
			continue
		}
		for _, c := range s.Wh[side][wh].Cells {
			if c.Full {
				n++
			}
		}
	}
	return n
}

// CanTake сообщает, хватает ли доступных ресурсов на цену.
func (s *State) CanTake(side Side, cost map[Resource]int) bool {
	for r, n := range cost {
		if s.Count(side, r, true) < n {
			return false
		}
	}
	return true
}

// Take забирает одну единицу ресурса.
func (s *State) Take(side Side, r Resource) (nuke bool, ok bool) {
	best, bestFull := -1, 0
	for wh, wr := range WarehouseRes {
		if wr != r {
			continue
		}
		if f, _ := s.whAvail(side, wh); f > bestFull {
			best, bestFull = wh, f
		}
	}
	if best < 0 {
		return false, false
	}
	lim, _ := s.WhWorking(side, best)
	for i := 0; i < lim; i++ {
		c := &s.Wh[side][best].Cells[i]
		if c.Full {
			nuke = c.Nuke
			*c = WCell{}
			return nuke, true
		}
	}
	return false, false
}

// TakeCost забирает всю цену; перед вызовом проверить CanTake.
func (s *State) TakeCost(side Side, cost map[Resource]int) {
	for r := Resource(0); r < NumRes; r++ {
		for k := 0; k < cost[r]; k++ {
			s.Take(side, r)
		}
	}
}

func (s *State) putTarget(side Side, r Resource) int {
	best, bestFree := -1, 0
	for wh, wr := range WarehouseRes {
		if wr != r {
			continue
		}
		if _, f := s.whAvail(side, wh); f > bestFree {
			best, bestFree = wh, f
		}
	}
	return best
}

// HasRoom сообщает, есть ли куда положить ресурс.
func (s *State) HasRoom(side Side, r Resource) bool { return s.putTarget(side, r) >= 0 }

// Put кладёт одну единицу ресурса в самую дальнюю пустую ячейку рабочей части.
func (s *State) Put(side Side, r Resource) bool {
	wh := s.putTarget(side, r)
	if wh < 0 {
		return false
	}
	lim, _ := s.WhWorking(side, wh)
	for i := lim - 1; i >= 0; i-- {
		c := &s.Wh[side][wh].Cells[i]
		if !c.Full {
			*c = WCell{Full: true}
			return true
		}
	}
	return false
}

// InitialFill заполняет каждый склад на половину с дальнего края.
func (s *State) InitialFill(side Side) {
	for wh := range WarehouseRes {
		s.Wh[side][wh] = Warehouse{}
		for i := 5; i < 10; i++ {
			s.Wh[side][wh].Cells[i].Full = true
		}
	}
}
