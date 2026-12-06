// Package engine реализует правила «Уранового рубежа» без графики.
package engine

// Side обозначает сторону: A слева, B справа.
type Side int

const (
	SideA Side = 0
	SideB Side = 1
)

// Other возвращает противника.
func (s Side) Other() Side { return 1 - s }

// Name возвращает имя стороны для журнала.
func (s Side) Name() string {
	if s == SideA {
		return "Синие"
	}
	return "Красные"
}

// Pos это клетка общей сетки.
type Pos struct{ X, Y int }

// Размеры поля.
const (
	Levels   = 8
	SpaceW   = 13
	StationW = 21
	GridW    = 2*(Levels+1) + SpaceW // 31
	GridH    = StationW              // 21
)

// Global переводит локальные координаты станции (уровень 1..9, колонка 0..20) в клетку сетки.
func Global(s Side, level, col int) Pos {
	if s == SideA {
		return Pos{level - 1, col}
	}
	return Pos{GridW - level, StationW - 1 - col}
}

// Local переводит клетку сетки в координаты станции; inStation=false для космоса и вне поля.
func Local(p Pos) (s Side, level, col int, inStation bool) {
	if p.Y < 0 || p.Y >= GridH || p.X < 0 || p.X >= GridW {
		return 0, 0, 0, false
	}
	switch {
	case p.X <= Levels:
		return SideA, p.X + 1, p.Y, true
	case p.X >= GridW-Levels-1:
		return SideB, GridW - p.X, StationW - 1 - p.Y, true
	}
	return 0, 0, 0, false
}

// InGrid сообщает, лежит ли клетка в пределах поля.
func InGrid(p Pos) bool { return p.X >= 0 && p.X < GridW && p.Y >= 0 && p.Y < GridH }

// SurfaceX возвращает X поверхности стороны.
func SurfaceX(s Side) int { return Global(s, 9, 0).X }

// Toward возвращает шаг по X в сторону противника.
func Toward(s Side) int {
	if s == SideA {
		return 1
	}
	return -1
}

// IsSpace сообщает, что клетка лежит в космосе.
func IsSpace(p Pos) bool {
	_, _, _, in := Local(p)
	return InGrid(p) && !in
}

// IsSurface сообщает, что клетка на поверхности какой-либо станции.
func IsSurface(p Pos) bool {
	_, l, _, in := Local(p)
	return in && l == 9
}

// IsStationCell сообщает, что клетка внутри станции (уровни 1..8).
func IsStationCell(p Pos) bool {
	_, l, _, in := Local(p)
	return in && l <= Levels
}

func cheb(a, b Pos) int {
	dx, dy := a.X-b.X, a.Y-b.Y
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	if dx > dy {
		return dx
	}
	return dy
}
