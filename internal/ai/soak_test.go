package ai

import (
	"fmt"
	"runtime"
	"sync"
	"testing"

	e "rubezh/internal/engine"
)

func checkInvariants(s *e.State) error {
	occ := map[e.Pos]bool{}
	for _, p := range s.Pieces {
		if occ[p.Pos] {
			return fmt.Errorf("две фигуры в клетке %v", p.Pos)
		}
		occ[p.Pos] = true
		sd, l, c, in := e.Local(p.Pos)
		if !in || sd != p.Station() {
			return fmt.Errorf("фигура %+v не на своей станции", p)
		}
		_, _, isWh := e.WarehouseAt(l, c)
		if !e.Walkable(l, c) && !(p.Kind == e.Bio && isWh) {
			return fmt.Errorf("фигура %+v на непроходимой клетке", p)
		}
		if p.Kind == e.Clone && s.Damaged[p.Pos.X][p.Pos.Y] {
			return fmt.Errorf("клон на разрушенной клетке %+v", p)
		}
	}
	for x := 0; x < e.GridW; x++ {
		for y := 0; y < e.GridH; y++ {
			if s.Damaged[x][y] && !e.IsStationCell(e.Pos{X: x, Y: y}) {
				return fmt.Errorf("повреждение вне станции %d,%d", x, y)
			}
		}
	}
	for side := 0; side < 2; side++ {
		for w := 0; w < 8; w++ {
			for i, c := range s.Wh[side][w].Cells {
				if c.Nuke && !c.Full {
					return fmt.Errorf("боеголовка без ракеты %d/%d/%d", side, w, i)
				}
			}
		}
	}
	for _, o := range s.Objs {
		if !e.IsSpace(o.Pos) && !e.IsSurface(o.Pos) {
			return fmt.Errorf("объект %+v внутри станции", o)
		}
	}
	return nil
}

type result struct {
	winner, turns int
	err           error
}

func playGame(seed uint64, lvlA, lvlB Level) result {
	s := e.New(e.DefaultOptions(), seed)
	bots := [2]*Bot{New(e.SideA, lvlA, seed), New(e.SideB, lvlB, seed+7)}
	for k := 0; k < 6000; k++ {
		if s.Phase == e.PhOver {
			return result{winner: s.Winner, turns: s.Turn}
		}
		a := bots[s.Active].Choose(s)
		if _, err := s.Apply(a); err != nil {
			return result{err: fmt.Errorf("seed %d: %+v: %v", seed, a, err)}
		}
		if err := checkInvariants(s); err != nil {
			return result{err: fmt.Errorf("seed %d ход %d: %v", seed, s.Turn, err)}
		}
	}
	return result{err: fmt.Errorf("seed %d: партия не закончилась", seed)}
}

func TestSoak(t *testing.T) {
	if testing.Short() {
		t.Skip("долгий прогон")
	}
	n := 500
	res := make([]result, n)
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			res[i] = playGame(uint64(i+1), Easy, Easy)
		}(i)
	}
	wg.Wait()
	var wins [3]int
	turns := 0
	for _, r := range res {
		if r.err != nil {
			t.Fatal(r.err)
		}
		wins[r.winner]++
		turns += r.turns
	}
	t.Logf("синие %d, красные %d, ничьи %d, средняя длина %d ходов", wins[0], wins[1], wins[2], turns/n)
	if wins[2]*2 > n {
		t.Fatalf("ничьих больше половины: %v", wins)
	}
}
