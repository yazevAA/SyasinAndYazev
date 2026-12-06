package engine

import "testing"

func hasN(l, c, l2, c2 int) bool {
	for _, n := range Neighbors(l, c) {
		if n == [2]int{l2, c2} {
			return true
		}
	}
	return false
}

func TestTopology(t *testing.T) {
	pairs := []struct {
		a, b [2]int
		want bool
	}{
		{[2]int{1, 0}, [2]int{2, 0}, true},
		{[2]int{1, 20}, [2]int{2, 20}, true},
		{[2]int{1, 5}, [2]int{2, 5}, false},
		{[2]int{7, 0}, [2]int{8, 0}, true},
		{[2]int{8, 20}, [2]int{9, 20}, true},
		{[2]int{8, 5}, [2]int{9, 5}, false},
		{[2]int{2, 10}, [2]int{3, 10}, true},
		{[2]int{6, 10}, [2]int{7, 10}, true},
		{[2]int{6, 10}, [2]int{6, 9}, false},
		{[2]int{2, 9}, [2]int{2, 10}, true},
		{[2]int{7, 9}, [2]int{7, 10}, true},
	}
	for _, p := range pairs {
		if got := hasN(p.a[0], p.a[1], p.b[0], p.b[1]); got != p.want {
			t.Errorf("%v-%v = %v", p.a, p.b, got)
		}
		if got := hasN(p.b[0], p.b[1], p.a[0], p.a[1]); got != p.want {
			t.Errorf("обратно %v-%v = %v", p.b, p.a, got)
		}
	}
	if Walkable(3, 9) || !Walkable(4, 10) || !Walkable(9, 0) {
		t.Fatal("Walkable")
	}
	if len(Locks(SideA)) != 4 || len(Locks(SideB)) != 4 {
		t.Fatal("шлюзов 4")
	}
	if ShaftCell(SideB, 5) != Global(SideB, 5, 10) {
		t.Fatal("ShaftCell")
	}
	gn := GlobalNeighbors(Global(SideB, 8, 0))
	if len(gn) != 3 {
		t.Fatalf("GlobalNeighbors B L8 c0: %v", gn)
	}
	if GlobalNeighbors(Pos{15, 3}) != nil {
		t.Fatal("в космосе соседей нет")
	}
}

func TestAllModulesReachable(t *testing.T) {
	seen := map[[2]int]bool{{5, 10}: true}
	q := [][2]int{{5, 10}}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		for _, n := range Neighbors(cur[0], cur[1]) {
			if !seen[n] {
				seen[n] = true
				q = append(q, n)
			}
		}
	}
	for l := 1; l <= 9; l++ {
		for c := 0; c < StationW; c++ {
			if Walkable(l, c) && !seen[[2]int{l, c}] {
				t.Errorf("недостижимо L%d c%d", l, c)
			}
		}
	}
}

func TestEveryWarehouseHasProducerNearShaft(t *testing.T) {
	dist := map[[2]int]int{{2, 10}: 0, {7, 10}: 0}
	q := [][2]int{{2, 10}, {7, 10}}
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		for _, n := range Neighbors(cur[0], cur[1]) {
			if _, ok := dist[n]; !ok {
				dist[n] = dist[cur] + 1
				q = append(q, n)
			}
		}
	}
	for _, r := range []Resource{Oxygen, Biomass, Rocket, Biodrone, Metal, Uranium, Energy} {
		found := false
		for cell, d := range dist {
			if d > 6 {
				continue
			}
			if Specs[ModuleAt(SideA, cell[0], cell[1])].Yield[r] > 0 {
				found = true
			}
		}
		if !found {
			t.Errorf("нет производителя %v в 6 шагах от шахты", r.Name())
		}
	}
}
