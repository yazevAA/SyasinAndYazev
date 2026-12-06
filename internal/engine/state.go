package engine

import "math/rand/v2"

// PieceKind это вид фигуры.
type PieceKind int

const (
	Clone PieceKind = iota // клон или шпион
	Bio                    // биодрон на чужой станции
)

// Piece это фигура на станции или поверхности.
// Клон: Color == Ctrl. Шпион: Kind == Clone и Ctrl != Color. Биодрон: Color = Ctrl = запустивший.
type Piece struct {
	ID     int
	Kind   PieceKind
	Color  Side
	Ctrl   Side
	Pos    Pos
	InWh   bool // биодрон внутри склада
	LeftWh bool // биодрон уже выходил из склада
}

// IsSpy сообщает, что фигура завербована противником.
func (p Piece) IsSpy() bool { return p.Kind == Clone && p.Ctrl != p.Color }

// Station возвращает сторону станции, по которой ходит фигура.
func (p Piece) Station() Side {
	if p.Kind == Bio {
		return p.Color.Other()
	}
	return p.Color
}

// ObjKind это вид объекта в космосе.
type ObjKind int

const (
	ObjRocket ObjKind = iota
	ObjPod
	ObjSatellite
	ObjShield
)

// Obj это объект в космосе: ракета, капсула, сателлит или щит.
type Obj struct {
	ID       int
	Kind     ObjKind
	Owner    Side
	Pos      Pos
	Nuke     bool
	Launched int // номер хода запуска
}

// Phase это фаза хода.
type Phase int

const (
	PhSetup Phase = iota
	PhSteal
	PhMove
	PhActivate
	PhThaw
	PhBio
	PhOver
)

// Options это настройки партии.
type Options struct {
	BeginnerWin bool // проигрыш при 15 повреждениях
	LullLimit   int  // ходов без повреждений до конца партии; 0 = выключено
}

// DefaultOptions возвращает настройки по умолчанию.
func DefaultOptions() Options { return Options{LullLimit: 40} }

type pending struct {
	Mover     int // ID фигуры, сходившей в этот ход; -1 нет
	Thaw      [2]int
	Stolen    bool
	BioMoved  []int
	SetupLeft [2]int
	Hits      int // новых жетонов повреждений за ход
	Rolled    bool
}

// State это полное состояние партии. Копируется методом Clone.
type State struct {
	Opt     Options
	Turn    int
	Active  Side
	Phase   Phase
	Die     int
	Damaged [GridW][GridH]bool
	Wh      [2][8]Warehouse
	Pieces  []Piece
	Objs    []Obj
	NextID  int
	Lull    int
	Winner  int // -1 нет, 0/1 сторона, 2 ничья
	P       pending
	Rng     rand.PCG
}

// New создаёт партию: склады заполнены наполовину, фаза расстановки.
func New(opt Options, seed uint64) *State {
	s := &State{Opt: opt, Winner: -1, Turn: 0}
	s.Rng = *rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)
	s.InitialFill(SideA)
	s.InitialFill(SideB)
	s.Phase = PhSetup
	s.P = pending{Mover: -1, SetupLeft: [2]int{5, 5}}
	s.Active = Side(s.Rng.Uint64() % 2)
	return s
}

// Clone возвращает независимую копию.
func (s *State) Clone() *State {
	c := *s
	c.Pieces = append([]Piece(nil), s.Pieces...)
	c.Objs = append([]Obj(nil), s.Objs...)
	c.P.BioMoved = append([]int(nil), s.P.BioMoved...)
	return &c
}

func (s *State) roll() int { return int(s.Rng.Uint64()%6) + 1 }

func (s *State) addPiece(p Piece) int {
	s.NextID++
	p.ID = s.NextID
	s.Pieces = append(s.Pieces, p)
	return p.ID
}

func (s *State) addObj(o Obj) int {
	s.NextID++
	o.ID = s.NextID
	s.Objs = append(s.Objs, o)
	return o.ID
}

// PieceAt возвращает индекс фигуры в клетке.
func (s *State) PieceAt(p Pos) (int, bool) {
	for i := range s.Pieces {
		if s.Pieces[i].Pos == p {
			return i, true
		}
	}
	return -1, false
}

// PieceIdx возвращает индекс фигуры по ID.
func (s *State) PieceIdx(id int) (int, bool) {
	for i := range s.Pieces {
		if s.Pieces[i].ID == id {
			return i, true
		}
	}
	return -1, false
}

// ObjIdx возвращает индекс объекта по ID.
func (s *State) ObjIdx(id int) (int, bool) {
	for i := range s.Objs {
		if s.Objs[i].ID == id {
			return i, true
		}
	}
	return -1, false
}

// ObjsAt возвращает индексы объектов в клетке.
func (s *State) ObjsAt(p Pos) []int {
	var out []int
	for i := range s.Objs {
		if s.Objs[i].Pos == p {
			out = append(out, i)
		}
	}
	return out
}

func (s *State) removePieces(ids map[int]bool) {
	out := s.Pieces[:0]
	for _, p := range s.Pieces {
		if !ids[p.ID] {
			out = append(out, p)
		}
	}
	s.Pieces = out
}

func (s *State) removeObjs(ids map[int]bool) {
	out := s.Objs[:0]
	for _, o := range s.Objs {
		if !ids[o.ID] {
			out = append(out, o)
		}
	}
	s.Objs = out
}

func (s *State) isDamaged(p Pos) bool { return InGrid(p) && s.Damaged[p.X][p.Y] }

// DamageCount возвращает число жетонов повреждений на станции.
func (s *State) DamageCount(side Side) int {
	n := 0
	for x := 0; x < GridW; x++ {
		for y := 0; y < GridH; y++ {
			if s.Damaged[x][y] {
				if sd, _, _, in := Local(Pos{x, y}); in && sd == side {
					n++
				}
			}
		}
	}
	return n
}
