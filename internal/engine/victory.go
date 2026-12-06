package engine

// reachFrom возвращает клетки станции, достижимые от seeds по проходимым клеткам.
// pass решает, проходима ли клетка (без учёта фигур).
func reachFrom(side Side, seeds []Pos, pass func(Pos) bool) map[Pos]bool {
	seen := map[Pos]bool{}
	var q []Pos
	for _, p := range seeds {
		if !seen[p] && pass(p) {
			seen[p] = true
			q = append(q, p)
		}
	}
	locksAdded := false
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		next := GlobalNeighbors(cur)
		if !locksAdded && isLockOf(side, cur) {
			locksAdded = true
			next = append(next, Locks(side)...)
		}
		for _, n := range next {
			if !seen[n] && pass(n) {
				seen[n] = true
				q = append(q, n)
			}
		}
	}
	return seen
}

// CanEverDamage консервативно оценивает, может ли сторона p ещё нанести урон станции противника.
// «Нет» означает, что ни одного правдоподобного пути не найдено.
func (s *State) CanEverDamage(p Side) bool {
	q := p.Other()
	for _, o := range s.Objs {
		if o.Owner == p && (o.Kind == ObjRocket || o.Kind == ObjPod) {
			return true
		}
	}
	// шпионы p на станции q: подрыв станции q и кража ресурсов
	var stolen [NumRes]bool
	for _, pc := range s.Pieces {
		if !pc.IsSpy() || pc.Ctrl != p {
			continue
		}
		if _, _, ex := s.armed(q); ex && IsStationCell(pc.Pos) {
			return true // шпион уже вооружён взрывчаткой
		}
		reach, repairable := s.spyReach(q, pc.Pos)
		if ex := ShaftCell(q, 3); reach[ex] && (!s.isDamaged(ex) || repairable) {
			return true
		}
		for lvl := 3; lvl <= 6; lvl++ {
			if !reach[ShaftCell(q, lvl)] {
				continue
			}
			for half := 0; half < 2; half++ {
				w := WhIndex(lvl, half)
				if f, _ := s.whAvail(q, w); f > 0 {
					stolen[WarehouseRes[w]] = true
				}
			}
		}
	}
	reach, res, gunnerOK := s.fixpoint(p, stolen)
	hasBio := false
	for _, pc := range s.Pieces {
		if pc.Kind == Bio && pc.Color == p {
			hasBio = true
		}
	}
	if hasBio && reach[ShaftCell(p, 3)] {
		return true
	}
	if !gunnerOK {
		return false
	}
	for cell := range reach {
		m := ModuleAtPos(cell)
		switch m {
		case Laser, Launcher, Thermite, PodBay:
			ok := true
			for r := range Specs[m].Cost {
				ok = ok && res[r]
			}
			if ok {
				return true
			}
		}
	}
	return false
}

// fixpoint считает достижимые клетки и получаемые ресурсы стороны p на её станции.
func (s *State) fixpoint(p Side, stolen [NumRes]bool) (reach map[Pos]bool, res [NumRes]bool, gunnerOK bool) {
	var seeds []Pos
	for _, pc := range s.Pieces {
		if pc.Kind == Clone && pc.Color == p && pc.Ctrl == p {
			seeds = append(seeds, pc.Pos)
		}
	}
	enemyBios := len(s.enemyBios(p)) > 0
	repairable, bioRemovable, oxyMade := false, false, false
	for iter := 0; iter < 20; iter++ {
		changed := false
		usable := func(x Pos) bool { return !s.isDamaged(x) || repairable }
		pass := func(x Pos) bool {
			_, l, c, _ := Local(x)
			return Walkable(l, c) && usable(x)
		}
		sd := seeds
		if oxyMade && len(seeds) > 0 || stolen[Oxygen] {
			sd = append(append([]Pos(nil), seeds...), Locks(p)...)
		}
		reach = reachFrom(p, sd, pass)
		whUsable := func(r Resource) bool {
			for w, wr := range WarehouseRes {
				if wr != r {
					continue
				}
				if _, ok := s.WhWorking(p, w); ok || repairable || (bioRemovable && !s.whDamagedOnly(p, w)) {
					return true
				}
			}
			return false
		}
		set := func(r Resource) {
			if !res[r] && whUsable(r) {
				res[r] = true
				changed = true
			}
		}
		for r := Resource(0); r < NumRes; r++ {
			if stolen[r] || s.Count(p, r, true) > 0 || (s.Count(p, r, false) > 0 && (repairable || bioRemovable)) {
				set(r)
			}
		}
		for cell := range reach {
			m := ModuleAtPos(cell)
			sp := Specs[m]
			if m == SensorCabin && enemyBios {
				for r := Resource(0); r < NumRes; r++ {
					set(r)
				}
			}
			if m == SensorCabin || m == ArmDrill || m == ArmVibro {
				if enemyBios && !bioRemovable {
					bioRemovable = true
					changed = true
				}
			}
			if isRepair(m) && !repairable {
				ok := true
				for r := range sp.Cost {
					ok = ok && res[r]
				}
				if ok {
					repairable = true
					changed = true
				}
			}
			if sp.Mandatory && len(sp.Yield) > 0 {
				ok := true
				for r := range sp.Cost {
					ok = ok && res[r]
				}
				if ok {
					for r := range sp.Yield {
						set(r)
						if r == Oxygen && res[Oxygen] && !oxyMade {
							oxyMade = true
							changed = true
						}
					}
				}
			}
		}
		if !changed {
			break
		}
	}
	gunnerOK = len(s.Gunners(p)) > 0
	for cell := range reach {
		gunnerOK = gunnerOK || IsSurface(cell)
	}
	return reach, res, gunnerOK
}

// spyReach возвращает клетки станции q, куда может дойти шпион, и может ли он чинить её
// отсеками ремонта за счёт хозяина (спек 13.1).
func (s *State) spyReach(q Side, from Pos) (map[Pos]bool, bool) {
	repairable := false
	var reach map[Pos]bool
	for iter := 0; iter < 2; iter++ {
		reach = reachFrom(q, []Pos{from}, func(x Pos) bool {
			_, l, c, _ := Local(x)
			return Walkable(l, c) && (!s.isDamaged(x) || repairable)
		})
		if repairable {
			break
		}
		for cell := range reach {
			if m := ModuleAtPos(cell); isRepair(m) && !s.isDamaged(cell) && s.CanTake(q, Specs[m].Cost) {
				repairable = true
			}
		}
		if !repairable {
			break
		}
	}
	return reach, repairable
}

// whDamagedOnly сообщает, что склад закрыт повреждением (а не биодроном).
func (s *State) whDamagedOnly(side Side, w int) bool {
	for i := 0; i < 10; i++ {
		if s.isDamaged(WhPos(side, w, i)) {
			return true
		}
		if s.whBad(side, w, i) {
			return false
		}
	}
	return false
}

func (s *State) finish(winner int, why string) []Event {
	s.Phase = PhOver
	s.Winner = winner
	text := "Ничья (" + why + ")"
	if winner < 2 {
		text = "Победа: " + Side(winner).Name() + " (" + why + ")"
	}
	return []Event{ev(EvWin, Side(winner%2), "%s", text)}
}

// checkEnd проверяет конец партии.
func (s *State) checkEnd() []Event {
	if s.Opt.BeginnerWin {
		da, db := s.DamageCount(SideA) >= 15, s.DamageCount(SideB) >= 15
		switch {
		case da && db:
			return s.finish(2, "обе станции разрушены")
		case da:
			return s.finish(1, "станция синих получила 15 повреждений")
		case db:
			return s.finish(0, "станция красных получила 15 повреждений")
		}
	}
	a, b := s.CanEverDamage(SideA), s.CanEverDamage(SideB)
	switch {
	case !a && !b:
		return s.finish(2, "никто больше не может нанести урон")
	case !a:
		return s.finish(1, "синие больше не могут нанести урон")
	case !b:
		return s.finish(0, "красные больше не могут нанести урон")
	}
	if s.Opt.LullLimit > 0 && s.Lull >= s.Opt.LullLimit {
		da, db := s.DamageCount(SideA), s.DamageCount(SideB)
		why := "затишье, сравнение повреждений"
		switch {
		case da < db:
			return s.finish(0, why)
		case db < da:
			return s.finish(1, why)
		}
		return s.finish(2, why)
	}
	return nil
}
