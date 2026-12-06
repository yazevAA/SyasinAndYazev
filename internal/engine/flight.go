package engine

// launch создаёт ракету или капсулу у наводчика и сразу проводит её на Die клеток.
func (s *State) launch(kind ObjKind, owner Side, g Pos, nuke bool) []Event {
	id := s.addObj(Obj{Kind: kind, Owner: owner, Pos: g, Nuke: nuke, Launched: s.Turn})
	what := "ракету"
	if kind == ObjPod {
		what = "капсулу с биодроном"
	} else if nuke {
		what = "ЯДЕРНУЮ ракету"
	}
	evs := []Event{ev(EvLaunch, owner, "%s запускают %s", owner.Name(), what)}
	i, _ := s.ObjIdx(id)
	return append(evs, s.flyOne(i, s.Die)...)
}

// flyOne проводит ракету или капсулу на steps клеток к противнику.
func (s *State) flyOne(idx int, steps int) []Event {
	o := s.Objs[idx]
	dir := Toward(o.Owner)
	start := o.Pos
	cur := o.Pos
	var evs []Event
	fly := func(to Pos) Event {
		e := evAt(EvFly, o.Owner, start, to, "")
		e.ObjKind = o.Kind
		return e
	}
	for k := 0; k < steps; k++ {
		next := Pos{cur.X + dir, cur.Y}
		if !InGrid(next) {
			break
		}
		if i, ok := s.enemyObjAt(o.Owner, next); ok && s.Objs[i].Kind == ObjShield {
			evs = append(evs, fly(next))
			evs = append(evs, s.hitShield(i, false)...)
			s.removeObjs(map[int]bool{o.ID: true})
			return append(evs, evAt(EvBoom, o.Owner, next, next, "%s: щит погасил %s", o.Owner.Other().Name(), objName(o.Kind)))
		}
		if o.Kind == ObjRocket && IsStationCell(next) {
			evs = append(evs, fly(next))
			s.removeObjs(map[int]bool{o.ID: true})
			return append(evs, s.impact(o, next)...)
		}
		cur = next
	}
	i, _ := s.ObjIdx(o.ID)
	s.Objs[i].Pos = cur
	if cur != start {
		evs = append(evs, fly(cur))
	}
	return append(evs, s.stopAt(o.ID)...)
}

// impact обрабатывает попадание ракеты в станцию.
func (s *State) impact(o Obj, p Pos) []Event {
	if !o.Nuke {
		return append([]Event{evAt(EvBoom, o.Owner, p, p, "%s: ракета попала в станцию", o.Owner.Name())}, s.damageCell(p, o.Owner)...)
	}
	evs := []Event{evAt(EvBoom, o.Owner, p, p, "%s: ЯДЕРНЫЙ удар", o.Owner.Name())}
	dir := Toward(o.Owner)
	for _, q := range []Pos{p, {p.X, p.Y - 1}, {p.X, p.Y + 1}, {p.X + dir, p.Y}, {p.X - dir, p.Y}} {
		if InGrid(q) {
			evs = append(evs, s.damageCell(q, o.Owner)...)
		}
	}
	return evs
}

// stopAt обрабатывает остановку объекта: столкновение или высадку.
func (s *State) stopAt(id int) []Event {
	i, ok := s.ObjIdx(id)
	if !ok {
		return nil
	}
	o := s.Objs[i]
	p := o.Pos
	if pi, ok := s.PieceAt(p); ok && s.Pieces[pi].Color != o.Owner && IsSurface(p) {
		s.removeObjs(map[int]bool{id: true})
		return append([]Event{evAt(EvBoom, o.Owner, p, p, "%s: столкновение", objName(o.Kind))}, s.killAt(p)...)
	}
	if j, ok := s.enemyObjAt(o.Owner, p); ok {
		evs := []Event{evAt(EvBoom, o.Owner, p, p, "%s столкнулась с целью", objName(o.Kind))}
		if s.Objs[j].Kind == ObjShield {
			evs = append(evs, s.hitShield(j, false)...)
		} else {
			evs = append(evs, s.destroyObj(j)...)
		}
		s.removeObjs(map[int]bool{id: true})
		return evs
	}
	if o.Kind != ObjPod {
		return nil
	}
	sd, _, _, in := Local(p)
	if !in || sd == o.Owner {
		return nil
	}
	return s.land(id)
}

// land высаживает биодрона из капсулы.
func (s *State) land(id int) []Event {
	i, _ := s.ObjIdx(id)
	o := s.Objs[i]
	p := o.Pos
	back := -Toward(o.Owner)
	if pi, occ := s.PieceAt(p); occ && s.Pieces[pi].Color != o.Owner {
		// остановка на чужой фигуре: гибнут оба (FAQ 34)
		s.removeObjs(map[int]bool{id: true})
		return append([]Event{evAt(EvBoom, o.Owner, p, p, "капсула врезалась в клона")}, s.killAt(p)...)
	}
	// на клетке свой биодрон: садимся на ближайшую свободную клетку раньше по линии (спек 13.12)
	for {
		if _, occ := s.PieceAt(p); !occ {
			break
		}
		p = Pos{p.X + back, p.Y}
		if sd, _, _, in := Local(p); !in || sd == o.Owner {
			s.Objs[i].Pos = p
			return nil
		}
	}
	s.removeObjs(map[int]bool{id: true})
	_, l, c, _ := Local(p)
	_, _, inWh := WarehouseAt(l, c)
	s.addPiece(Piece{Kind: Bio, Color: o.Owner, Ctrl: o.Owner, Pos: p, InWh: inWh})
	if inWh {
		sd, _, _, _ := Local(p)
		w, idx, _ := WarehouseAt(l, c)
		s.Wh[sd][w].Cells[idx] = WCell{}
	}
	return []Event{evAt(EvLand, o.Owner, p, p, "%s: биодрон высадился", o.Owner.Name())}
}

// flyAll продвигает ракеты и капсулы стороны, запущенные до этого хода, в порядке запуска.
func (s *State) flyAll(side Side) []Event {
	var ids []int
	for _, o := range s.Objs {
		if o.Owner == side && (o.Kind == ObjRocket || o.Kind == ObjPod) && o.Launched < s.Turn {
			ids = append(ids, o.ID)
		}
	}
	var evs []Event
	for _, id := range ids {
		if i, ok := s.ObjIdx(id); ok {
			evs = append(evs, s.flyOne(i, s.Die)...)
		}
	}
	return evs
}
