package engine

// Walkable сообщает, может ли клон ходить по клетке.
func Walkable(level, col int) bool {
	if col < 0 || col >= StationW {
		return false
	}
	switch level {
	case 1, 2, 7, 8, 9:
		return true
	case 3, 4, 5, 6:
		return col == 10
	}
	return false
}

// Neighbors возвращает соседние проходимые клетки (локально).
func Neighbors(level, col int) [][2]int {
	if !Walkable(level, col) {
		return nil
	}
	var out [][2]int
	add := func(l, c int) {
		if Walkable(l, c) {
			out = append(out, [2]int{l, c})
		}
	}
	switch level {
	case 1, 2, 7, 8, 9:
		add(level, col-1)
		add(level, col+1)
	}
	edge := col == 0 || col == StationW-1
	if edge {
		switch level {
		case 1:
			add(2, col)
		case 2:
			add(1, col)
		case 7:
			add(8, col)
		case 8:
			add(7, col)
			add(9, col)
		case 9:
			add(8, col)
		}
	}
	if col == 10 {
		if level >= 2 && level <= 6 {
			add(level+1, col)
		}
		if level >= 3 && level <= 7 {
			add(level-1, col)
		}
	}
	return out
}

// GlobalNeighbors возвращает соседей клетки по общей сетке (только по станции).
func GlobalNeighbors(p Pos) []Pos {
	s, l, c, in := Local(p)
	if !in {
		return nil
	}
	ns := Neighbors(l, c)
	if ns == nil {
		return nil
	}
	out := make([]Pos, len(ns))
	for i, n := range ns {
		out[i] = Global(s, n[0], n[1])
	}
	return out
}

// Locks возвращает шлюзы стороны в фиксированном порядке.
func Locks(s Side) []Pos {
	return []Pos{Global(s, 8, 0), Global(s, 8, StationW-1), Global(s, 6, 10), Global(s, 2, 10)}
}

// ShaftCell возвращает клетку шахты на уровне.
func ShaftCell(s Side, level int) Pos { return Global(s, level, 10) }
