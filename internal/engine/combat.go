package engine

// Gunners возвращает ID наводчиков станции: фигуры её цвета на её поверхности.
func (s *State) Gunners(station Side) []int {
	var out []int
	for _, p := range s.Pieces {
		if p.Kind != Clone || p.Color != station {
			continue
		}
		if sd, l, _, in := Local(p.Pos); in && sd == station && l == 9 {
			out = append(out, p.ID)
		}
	}
	return out
}

func levelX(side Side, level int) int { return Global(side, level, 0).X }

func mulCost(c map[Resource]int, n int) map[Resource]int {
	out := map[Resource]int{}
	for r, v := range c {
		out[r] = v * n
	}
	return out
}

// gunnerTargets возвращает допустимые цели наводчика для целевых отсеков.
func (s *State) gunnerTargets(m Module, st Side, y int) []int {
	enemy := st.Other()
	var out []int
	switch m {
	case Espionage:
		for _, p := range s.Pieces {
			if p.Kind == Clone && p.Color == enemy && p.Ctrl == enemy && p.Pos.Y == y && p.Station() == enemy {
				out = append(out, p.ID)
			}
		}
	case Intercept:
		for _, o := range s.Objs {
			if o.Kind == ObjSatellite && o.Owner == enemy && o.Pos.Y == y {
				out = append(out, o.ID)
			}
		}
	}
	return out
}

// gunnerUseful сообщает, может ли наводчик что-то сделать этим отсеком.
func (s *State) gunnerUseful(m Module, st Side, y int) bool {
	switch m {
	case Espionage, Intercept:
		return len(s.gunnerTargets(m, st, y)) > 0
	case Thermite:
		return !s.isDamaged(Pos{levelX(st.Other(), s.Die), y})
	case ShieldGen, SatelliteBay:
		return len(s.ObjsAt(Pos{SurfaceX(st) + s.Die*Toward(st), y})) == 0
	}
	return true
}

func (s *State) combatOptions(m Module, st Side) []Action {
	sp := Specs[m]
	if !sp.Gunner {
		if m == CounterSpy {
			if !s.CanTake(st, sp.Cost) {
				return nil
			}
			out := []Action{{Kind: ActSkip}}
			for _, p := range s.Pieces {
				if p.IsSpy() && p.Color == st {
					out = append(out, Action{Kind: ActActivate, Target: p.ID})
				}
			}
			if len(out) == 1 {
				return nil
			}
			return out
		}
		return nil
	}
	type gt struct{ id, target int }
	var usable []gt
	for _, id := range s.Gunners(st) {
		i, _ := s.PieceIdx(id)
		y := s.Pieces[i].Pos.Y
		if !s.gunnerUseful(m, st, y) {
			continue
		}
		t := -1
		if ts := s.gunnerTargets(m, st, y); len(ts) > 0 {
			t = ts[0]
		}
		usable = append(usable, gt{id, t})
	}
	if len(usable) == 0 || !s.CanTake(st, sp.Cost) {
		return nil
	}
	out := []Action{{Kind: ActSkip}}
	afford := len(usable)
	for afford > 1 && !s.CanTake(st, mulCost(sp.Cost, afford)) {
		afford--
	}
	if afford > 1 {
		a := Action{Kind: ActActivate}
		for _, u := range usable[:afford] {
			a.Gunners = append(a.Gunners, u.id)
			a.Targets = append(a.Targets, u.target)
		}
		out = append(out, a)
	}
	for _, u := range usable {
		out = append(out, Action{Kind: ActActivate, Gunners: []int{u.id}, Targets: []int{u.target}})
	}
	return out
}

func (s *State) applyCombat(st Side, m Module, a Action) ([]Event, error) {
	sp := Specs[m]
	if m == CounterSpy {
		i, ok := s.PieceIdx(a.Target)
		if !ok || !s.Pieces[i].IsSpy() || s.Pieces[i].Color != st {
			return nil, errf("выберите завербованного клона своей станции")
		}
		if !s.CanTake(st, sp.Cost) {
			return nil, errf("не хватает ресурсов")
		}
		s.TakeCost(st, sp.Cost)
		s.Pieces[i].Ctrl = st
		return []Event{evAt(EvSpy, st, s.Pieces[i].Pos, s.Pieces[i].Pos, "%s вернули завербованного клона", st.Name())}, nil
	}
	if !sp.Gunner {
		return nil, errPhase
	}
	if len(a.Gunners) == 0 {
		return nil, errf("выберите хотя бы одного наводчика")
	}
	valid := map[int]bool{}
	for _, id := range s.Gunners(st) {
		valid[id] = true
	}
	used := map[int]bool{}
	for k, id := range a.Gunners {
		if !valid[id] || used[id] {
			return nil, errf("наводчик выбран неверно или дважды")
		}
		used[id] = true
		if m == Espionage || m == Intercept {
			if k >= len(a.Targets) {
				return nil, errf("для каждого наводчика нужна цель")
			}
			i, _ := s.PieceIdx(id)
			ok := false
			for _, t := range s.gunnerTargets(m, st, s.Pieces[i].Pos.Y) {
				ok = ok || t == a.Targets[k]
			}
			if !ok {
				return nil, errf("цель не на линии наводчика")
			}
		}
	}
	if m == Espionage || m == Intercept {
		seen := map[int]bool{}
		for _, t := range a.Targets[:len(a.Gunners)] {
			if seen[t] {
				return nil, errf("одна цель выбрана дважды")
			}
			seen[t] = true
		}
	}
	if !s.CanTake(st, mulCost(sp.Cost, len(a.Gunners))) {
		return nil, errf("не хватает ресурсов на %d активаций", len(a.Gunners))
	}
	if m == ShieldGen || m == SatelliteBay {
		for _, id := range a.Gunners {
			i, _ := s.PieceIdx(id)
			if !s.gunnerUseful(m, st, s.Pieces[i].Pos.Y) {
				return nil, errf("клетка для установки занята")
			}
		}
	}
	var evs []Event
	for k, id := range a.Gunners {
		i, ok := s.PieceIdx(id)
		if !ok {
			continue // наводчик погиб от предыдущего выстрела
		}
		g := s.Pieces[i].Pos
		tgt := -1
		if k < len(a.Targets) {
			tgt = a.Targets[k]
		}
		evs = append(evs, s.fireOne(st, m, g, tgt)...)
	}
	return evs, nil
}

func (s *State) fireOne(st Side, m Module, g Pos, tgt int) []Event {
	sp := Specs[m]
	enemy := st.Other()
	switch m {
	case Laser:
		s.TakeCost(st, sp.Cost)
		return s.laserTrace(st, g)
	case Launcher, PodBay:
		r, kind := Rocket, ObjRocket
		if m == PodBay {
			r, kind = Biodrone, ObjPod
		}
		nuke, ok := s.Take(st, r)
		if !ok {
			return nil
		}
		return s.launch(kind, st, g, nuke)
	case Thermite:
		p := Pos{levelX(enemy, s.Die), g.Y}
		if s.isDamaged(p) {
			return []Event{ev(EvNoEffect, st, "Термитная мина: отсек уже разрушен")}
		}
		s.TakeCost(st, sp.Cost)
		return append([]Event{evAt(EvBoom, st, g, p, "%s: термитная мина", st.Name())}, s.damageCell(p, st)...)
	case ShieldGen, SatelliteBay:
		p := Pos{SurfaceX(st) + s.Die*Toward(st), g.Y}
		if len(s.ObjsAt(p)) > 0 {
			return nil
		}
		s.TakeCost(st, sp.Cost)
		kind, name := ObjShield, "энергощит"
		if m == SatelliteBay {
			kind, name = ObjSatellite, "сателлит"
		}
		s.addObj(Obj{Kind: kind, Owner: st, Pos: p, Launched: s.Turn})
		e := evAt(EvPlaceObj, st, g, p, "%s ставят %s", st.Name(), name)
		e.ObjKind = kind
		return []Event{e}
	case Espionage:
		i, ok := s.PieceIdx(tgt)
		if !ok {
			return nil
		}
		s.TakeCost(st, sp.Cost)
		s.Pieces[i].Ctrl = st
		return []Event{evAt(EvSpy, st, g, s.Pieces[i].Pos, "%s вербуют клона противника", st.Name())}
	case Intercept:
		i, ok := s.ObjIdx(tgt)
		if !ok {
			return nil
		}
		s.TakeCost(st, sp.Cost)
		s.Objs[i].Owner = st
		return []Event{evAt(EvCapture, st, g, s.Objs[i].Pos, "%s перехватили сателлит", st.Name())}
	}
	return nil
}

// enemyObjAt возвращает индекс вражеского для owner объекта в клетке (щит первым).
func (s *State) enemyObjAt(owner Side, p Pos) (int, bool) {
	best := -1
	for _, i := range s.ObjsAt(p) {
		o := s.Objs[i]
		if o.Owner == owner {
			continue
		}
		if best < 0 || o.Kind == ObjShield {
			best = i
		}
	}
	return best, best >= 0
}

// hitShield уничтожает щит; владелец восстанавливает его за энергию, если может.
func (s *State) hitShield(i int, bySatellite bool) []Event {
	o := s.Objs[i]
	if !bySatellite {
		if _, ok := s.Take(o.Owner, Energy); ok {
			return []Event{evAt(EvShieldRestore, o.Owner, o.Pos, o.Pos, "%s восстановили щит за энергию", o.Owner.Name())}
		}
	}
	s.removeObjs(map[int]bool{o.ID: true})
	return []Event{evAt(EvBoom, o.Owner, o.Pos, o.Pos, "щит %s уничтожен", o.Owner.Name())}
}

// destroyObj уничтожает объект (щит по общим правилам).
func (s *State) destroyObj(i int) []Event {
	o := s.Objs[i]
	if o.Kind == ObjShield {
		return s.hitShield(i, false)
	}
	s.removeObjs(map[int]bool{o.ID: true})
	return []Event{evAt(EvBoom, o.Owner, o.Pos, o.Pos, "сбит объект: %s", objName(o.Kind))}
}

func objName(k ObjKind) string {
	return [...]string{"ракета", "капсула", "сателлит", "щит"}[k]
}

func (s *State) laserTrace(st Side, g Pos) []Event {
	enemy := st.Other()
	dir := Toward(st)
	for x := g.X + dir; x >= 0 && x < GridW; x += dir {
		p := Pos{x, g.Y}
		if IsStationCell(p) {
			if !s.isDamaged(p) {
				return append([]Event{evAt(EvLaser, st, g, p, "%s: лазер попал в станцию", st.Name())}, s.damageCell(p, st)...)
			}
			continue
		}
		if i, ok := s.enemyObjAt(st, p); ok {
			return append([]Event{evAt(EvLaser, st, g, p, "%s: лазер сбил цель", st.Name())}, s.destroyObj(i)...)
		}
		if i, ok := s.PieceAt(p); ok && s.Pieces[i].Color == enemy && s.Pieces[i].Kind == Clone {
			return append([]Event{evAt(EvLaser, st, g, p, "%s: лазер сбил наводчика", st.Name())}, s.killAt(p)...)
		}
	}
	return []Event{evAt(EvLaser, st, g, Pos{g.X + dir*(SpaceW+Levels+1), g.Y}, "%s: лазер ушёл в пустоту", st.Name())}
}

func (s *State) killAt(p Pos) []Event {
	var evs []Event
	dead := map[int]bool{}
	for _, pc := range s.Pieces {
		if pc.Pos == p {
			dead[pc.ID] = true
			what := "клон"
			if pc.Kind == Bio {
				what = "биодрон"
			}
			evs = append(evs, evAt(EvKill, pc.Color, p, p, "погиб %s (%s)", what, pc.Color.Name()))
		}
	}
	s.removePieces(dead)
	return evs
}

// damageCell повреждает клетку: гибнут фигуры, пропадает ресурс склада, кладётся жетон.
func (s *State) damageCell(p Pos, by Side) []Event {
	sd, l, c, in := Local(p)
	if !in {
		return nil
	}
	evs := s.killAt(p)
	if l > Levels {
		return evs
	}
	if w, idx, ok := WarehouseAt(l, c); ok {
		s.Wh[sd][w].Cells[idx] = WCell{}
	}
	if !s.Damaged[p.X][p.Y] {
		s.Damaged[p.X][p.Y] = true
		s.P.Hits++
		evs = append(evs, evAt(EvDamage, by, p, p, "%s: повреждён отсек «%s»", sd.Name(), Specs[ModuleAt(sd, l, c)].Name))
	}
	return evs
}
