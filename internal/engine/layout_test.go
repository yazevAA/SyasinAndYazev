package engine

import (
	"reflect"
	"testing"
)

func TestModuleCounts(t *testing.T) {
	want := map[Module]int{
		Laser: 10, Launcher: 4, Thermite: 3, ShieldGen: 5, PodBay: 3, SatelliteBay: 4,
		Espionage: 2, Intercept: 2, Repair: 5, DoubleRepair: 1, CounterSpy: 1,
		Lichen: 7, DoubleLichen: 1, ChemReactor: 2, DoubleChem: 1, AirFilter: 2,
		BioCollector: 4, UraniumMine: 3, Reactor: 5, HeatGen: 1, Foundry: 4,
		DoubleFoundry: 1, RocketWorks: 5, NukeArmory: 3, SensorCabin: 1, EnergyRepair: 1,
		Lock: 4,
	}
	got := map[Module]int{}
	for _, lvl := range []int{1, 2, 6, 7, 8} {
		for c := 0; c < StationW; c++ {
			m := ModuleAt(SideA, lvl, c)
			if _, ok := want[m]; ok {
				got[m]++
			}
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("counts:\n got  %v\n want %v", got, want)
	}
	if ModuleAt(SideB, 7, 3) != ModuleAt(SideA, 7, 3) {
		t.Fatal("станции должны иметь одинаковую раскладку")
	}
}

func TestSpecsCosts(t *testing.T) {
	cases := []struct {
		m     Module
		cost  map[Resource]int
		yield map[Resource]int
	}{
		{DoubleRepair, map[Resource]int{Metal: 1, Oxygen: 1}, nil},
		{Espionage, map[Resource]int{Biomass: 3}, nil},
		{Intercept, map[Resource]int{Energy: 2}, nil},
		{NukeArmory, map[Resource]int{Oxygen: 1, Energy: 1, Uranium: 1}, nil},
		{AirFilter, map[Resource]int{Oxygen: 2}, map[Resource]int{Oxygen: 3}},
		{Reactor, map[Resource]int{Uranium: 1}, map[Resource]int{Energy: 3}},
		{Laser, map[Resource]int{Energy: 1}, nil},
		{CounterSpy, map[Resource]int{Biomass: 1, Oxygen: 1}, nil},
	}
	for _, c := range cases {
		sp := Specs[c.m]
		if !reflect.DeepEqual(nz(sp.Cost), nz(c.cost)) || !reflect.DeepEqual(nz(sp.Yield), nz(c.yield)) {
			t.Errorf("%v: cost %v yield %v", sp.Name, sp.Cost, sp.Yield)
		}
	}
	if !Specs[Laser].Gunner || !Specs[Laser].Combat || Specs[Repair].Gunner || !Specs[Lichen].Mandatory || Specs[EnergyRepair].Mandatory {
		t.Fatal("флаги отсеков неверны")
	}
}

func nz(m map[Resource]int) map[Resource]int {
	if len(m) == 0 {
		return nil
	}
	return m
}

func TestGlobalLocalRoundTrip(t *testing.T) {
	for _, s := range []Side{SideA, SideB} {
		for l := 1; l <= 9; l++ {
			for c := 0; c < StationW; c++ {
				p := Global(s, l, c)
				s2, l2, c2, in := Local(p)
				if !in || s2 != s || l2 != l || c2 != c {
					t.Fatalf("%v %d %d -> %v -> %v %d %d %v", s, l, c, p, s2, l2, c2, in)
				}
			}
		}
	}
	checks := map[Pos]Pos{
		Global(SideA, 1, 0): {0, 0}, Global(SideA, 9, 5): {8, 5},
		Global(SideB, 9, 5): {22, 15}, Global(SideB, 1, 0): {30, 20},
	}
	for got, want := range checks {
		if got != want {
			t.Errorf("got %v want %v", got, want)
		}
	}
	if _, _, _, in := Local(Pos{15, 3}); in {
		t.Fatal("космос не должен быть станцией")
	}
	if SurfaceX(SideA) != 8 || SurfaceX(SideB) != 22 || Toward(SideA) != 1 || Toward(SideB) != -1 {
		t.Fatal("поверхности/направления")
	}
}

func TestWarehouseMapping(t *testing.T) {
	wh, idx, ok := WarehouseAt(6, 9)
	if !ok || WarehouseRes[wh] != Biomass || idx != 0 {
		t.Fatalf("L6 c9: %v %v %v", wh, idx, ok)
	}
	wh, idx, ok = WarehouseAt(6, 20)
	if !ok || WarehouseRes[wh] != Oxygen || idx != 9 {
		t.Fatalf("L6 c20: %v %v %v", wh, idx, ok)
	}
	if _, _, ok := WarehouseAt(5, 10); ok {
		t.Fatal("шахта не склад")
	}
	if WarehouseRes[WhIndex(3, 0)] != Energy || WarehouseRes[WhIndex(3, 1)] != Energy || WarehouseRes[WhIndex(5, 1)] != Rocket {
		t.Fatal("WarehouseRes")
	}
	l, c := WhCell(WhIndex(4, 1), 0)
	if l != 4 || c != 11 {
		t.Fatalf("WhCell %d %d", l, c)
	}
}
