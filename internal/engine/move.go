package engine

var noPos = Pos{-1, -1}

func isLockOf(side Side, p Pos) bool {
	for _, l := range Locks(side) {
		if l == p {
			return true
		}
	}
	return false
}

func whOf(p Pos) (wh int, idx int, ok bool) {
	_, l, c, in := Local(p)
	if !in {
		return 0, 0, false
	}
	return WarehouseAt(l, c)
}

// canPass сообщает, может ли фигура pc пройти через клетку p.
func (s *State) canPass(pc Piece, p Pos) bool {
	sd, l, c, in := Local(p)
	if !in || sd != pc.Station() || s.isDamaged(p) {
		return false
	}
	if _, _, isWh := WarehouseAt(l, c); isWh {
		if pc.Kind != Bio || !pc.InWh || pc.LeftWh {
			return false
		}
	} else if !Walkable(l, c) {
		return false
	}
	i, occ := s.PieceAt(p)
	if !occ || s.Pieces[i].ID == pc.ID {
		return true
	}
	q := s.Pieces[i]
	if pc.Kind == Clone {
		return q.Kind == Clone // клоны станции и шпионы проходят друг сквозь друга
	}
	return q.Kind == Bio && q.Color == pc.Color // биодрон проходит только сквозь своих биодронов
}

// canStop сообщает, может ли фигура pc закончить ход в клетке p.
func (s *State) canStop(pc Piece, p Pos) bool {
	if !s.canPass(pc, p) {
		return false
	}
	i, occ := s.PieceAt(p)
	return !occ || s.Pieces[i].ID == pc.ID
}

// stepNeighbors возвращает клетки, куда фигура может шагнуть из cur.
func (s *State) stepNeighbors(pc Piece, cur Pos) []Pos {
	if wh, idx, ok := whOf(cur); ok {
		var out []Pos
		side := pc.Station()
		if idx > 0 {
			out = append(out, WhPos(side, wh, idx-1))
		}
		if idx < 9 {
			out = append(out, WhPos(side, wh, idx+1))
		}
		if idx == 0 {
			l, _ := WhCell(wh, 0)
			out = append(out, ShaftCell(side, l))
		}
		return out
	}
	return GlobalNeighbors(cur)
}

// Destinations возвращает клетки, где фигура может закончить ход ровно за steps шагов.
func (s *State) Destinations(pieceID int, steps int) []Pos {
	i, ok := s.PieceIdx(pieceID)
	if !ok || steps <= 0 {
		return nil
	}
	pc := s.Pieces[i]
	seen := map[Pos]bool{}
	var out []Pos
	var walk func(cur, prev Pos, left int)
	walk = func(cur, prev Pos, left int) {
		if left == 0 {
			if !seen[cur] && cur != pc.Pos && s.canStop(pc, cur) {
				seen[cur] = true
				out = append(out, cur)
			}
			return
		}
		_, _, curWh := whOf(cur)
		for _, n := range s.stepNeighbors(pc, cur) {
			if n == prev {
				continue
			}
			if _, _, nWh := whOf(n); nWh && !curWh {
				continue // в склад снаружи не входят
			}
			if s.canPass(pc, n) {
				walk(n, cur, left-1)
			}
		}
	}
	walk(pc.Pos, noPos, steps)
	if pc.Kind == Clone && isLockOf(pc.Color, pc.Pos) {
		for _, l := range Locks(pc.Color) {
			if l == pc.Pos {
				continue
			}
			if _, occ := s.PieceAt(l); occ || s.isDamaged(l) {
				continue
			}
			walk(l, noPos, steps-1)
		}
	}
	return out
}
