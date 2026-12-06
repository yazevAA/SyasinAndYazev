package engine

// blank возвращает пустое состояние: фигур нет, склады пусты, фаза хода.
func blank() *State {
	s := New(Options{LullLimit: 0}, 1)
	s.Pieces = nil
	s.Objs = nil
	s.Wh = [2][8]Warehouse{}
	s.Phase = PhMove
	s.Turn = 1
	s.Active = SideA
	s.Die = 1
	s.P = pending{Mover: -1}
	return s
}

func addClone(s *State, side Side, level, col int) int {
	return s.addPiece(Piece{Kind: Clone, Color: side, Ctrl: side, Pos: Global(side, level, col)})
}

func addSpy(s *State, color Side, level, col int) int {
	return s.addPiece(Piece{Kind: Clone, Color: color, Ctrl: color.Other(), Pos: Global(color, level, col)})
}

// addBio ставит биодрона стороны owner на клетку станции противника.
func addBio(s *State, owner Side, level, col int) int {
	p := Global(owner.Other(), level, col)
	_, _, inWh := WarehouseAt(level, col)
	return s.addPiece(Piece{Kind: Bio, Color: owner, Ctrl: owner, Pos: p, InWh: inWh})
}

func addObj(s *State, kind ObjKind, owner Side, p Pos) int {
	s.NextID++
	s.Objs = append(s.Objs, Obj{ID: s.NextID, Kind: kind, Owner: owner, Pos: p, Launched: 0})
	return s.NextID
}

func fill(s *State, side Side, wh int, idxs ...int) {
	for _, i := range idxs {
		s.Wh[side][wh].Cells[i].Full = true
	}
}

func fillN(s *State, side Side, r Resource, n int) {
	for wh, wr := range WarehouseRes {
		if wr != r {
			continue
		}
		for i := 9; i >= 0 && n > 0; i-- {
			if !s.Wh[side][wh].Cells[i].Full {
				s.Wh[side][wh].Cells[i].Full = true
				n--
			}
		}
	}
}

func dmg(s *State, side Side, level, col int) {
	p := Global(side, level, col)
	s.Damaged[p.X][p.Y] = true
}

func isDmg(s *State, side Side, level, col int) bool {
	p := Global(side, level, col)
	return s.Damaged[p.X][p.Y]
}

func setDie(s *State, d int) { s.Die = d }

func pieceByID(s *State, id int) (Piece, bool) {
	for _, p := range s.Pieces {
		if p.ID == id {
			return p, true
		}
	}
	return Piece{}, false
}

func objByID(s *State, id int) (Obj, bool) {
	for _, o := range s.Objs {
		if o.ID == id {
			return o, true
		}
	}
	return Obj{}, false
}

func wh(level, half int) int { return WhIndex(level, half) }

// Склады стороны A по ресурсам (раскладка одинакова у обеих сторон).
var (
	whOxygen   = WhIndex(6, 1)
	whBiomass  = WhIndex(6, 0)
	whRocket   = WhIndex(5, 1)
	whBiodrone = WhIndex(5, 0)
	whMetal    = WhIndex(4, 1)
	whUranium  = WhIndex(4, 0)
	whEnergy1  = WhIndex(3, 0)
	whEnergy2  = WhIndex(3, 1)
)
