package engine

// armed сообщает, какое ручное оружие есть у фигур цвета color.
func (s *State) armed(color Side) (drill, vibro, explosive bool) {
	on := func(level int) bool {
		i, ok := s.PieceAt(ShaftCell(color, level))
		return ok && s.Pieces[i].Kind == Clone && s.Pieces[i].Color == color
	}
	return on(5), on(4), on(3)
}

func reaches(drill, vibro bool, d int) bool { return (drill && d == 1) || (vibro && d == 2) }

// resolveZones применяет зоны огня в конце хода: сателлиты и ручное оружие.
func (s *State) resolveZones() []Event {
	deadObj := map[int]bool{}
	deadPc := map[int]bool{}
	var evs []Event
	// сателлиты
	for _, sat := range s.Objs {
		if sat.Kind != ObjSatellite {
			continue
		}
		for _, o := range s.Objs {
			if o.Owner == sat.Owner || cheb(o.Pos, sat.Pos) > 3 {
				continue
			}
			if o.Kind == ObjSatellite && o.Owner == s.Active {
				continue // в дуэли выживает сателлит активного
			}
			deadObj[o.ID] = true
		}
		for _, p := range s.Pieces {
			if p.Color != sat.Owner && IsSurface(p.Pos) && cheb(p.Pos, sat.Pos) <= 3 {
				deadPc[p.ID] = true
			}
		}
	}
	// ручное оружие
	var dr, vb [2]bool
	dr[0], vb[0], _ = s.armed(SideA)
	dr[1], vb[1], _ = s.armed(SideB)
	// Сначала взаимные пары: проигравший гибнет, победитель защищён от ударов тех,
	// кто сам погиб в своей паре (спек 13.11). Потом односторонние удары.
	type hit struct{ shooter, victim int }
	var oneWay []hit
	lost := map[int]bool{}
	won := map[int]bool{}
	for _, b := range s.Pieces {
		if b.Kind != Bio {
			continue
		}
		P, Q := b.Color, b.Color.Other()
		for _, c := range s.Pieces {
			if c.Kind != Clone || c.Color != Q || c.Station() != Q {
				continue
			}
			d := cheb(b.Pos, c.Pos)
			bR := reaches(dr[P], vb[P], d)
			cR := reaches(dr[Q], vb[Q], d)
			switch {
			case bR && cR:
				if c.IsSpy() && c.Ctrl == P || s.Active == P {
					lost[c.ID], won[b.ID] = true, true
				} else {
					lost[b.ID], won[c.ID] = true, true
				}
			case bR:
				oneWay = append(oneWay, hit{b.ID, c.ID})
			case cR:
				oneWay = append(oneWay, hit{c.ID, b.ID})
			}
		}
	}
	for id := range lost {
		deadPc[id] = true
	}
	for _, h := range oneWay {
		if won[h.victim] && lost[h.shooter] {
			continue
		}
		deadPc[h.victim] = true
	}
	for _, o := range s.Objs {
		if deadObj[o.ID] {
			evs = append(evs, evAt(EvBoom, o.Owner, o.Pos, o.Pos, "сателлит сбил: %s", objName(o.Kind)))
		}
	}
	for _, p := range s.Pieces {
		if deadPc[p.ID] {
			what := "клон"
			if p.Kind == Bio {
				what = "биодрон"
			}
			evs = append(evs, evAt(EvKill, p.Color, p.Pos, p.Pos, "в бою погиб %s (%s)", what, p.Color.Name()))
		}
	}
	s.removeObjs(deadObj)
	s.removePieces(deadPc)
	return evs
}
