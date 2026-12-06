package engine

func isRepair(m Module) bool { return m == Repair || m == DoubleRepair || m == EnergyRepair }

func repairMax(m Module) int {
	if m == DoubleRepair {
		return 2
	}
	return 1
}

// actContext возвращает фигуру, отсек и станцию текущей активации.
func (s *State) actContext() (Piece, Module, Side, bool) {
	i, ok := s.PieceIdx(s.P.Mover)
	if !ok {
		return Piece{}, None, 0, false
	}
	pc := s.Pieces[i]
	if pc.Kind != Clone {
		return pc, None, 0, false
	}
	return pc, ModuleAtPos(pc.Pos), pc.Station(), true
}

// activate срабатывает после хода фигуры.
func (s *State) activate() []Event {
	_, m, st, ok := s.actContext()
	if !ok {
		return s.afterActivation()
	}
	var evs []Event
	switch {
	case Specs[m].Mandatory:
		evs = s.produce(st, m)
	case m == SensorCabin || isRepair(m) || Specs[m].Combat:
		if len(s.activationActions()) > 0 && !(len(s.activationActions()) == 1 && s.activationActions()[0].Kind == ActSkip) {
			s.Phase = PhActivate
			return nil
		}
	}
	return append(evs, s.afterActivation()...)
}

func (s *State) afterActivation() []Event {
	if s.P.Thaw[s.Active] > 0 {
		s.Phase = PhThaw
		return nil
	}
	return s.enterBio()
}

func (s *State) activationActions() []Action {
	_, m, st, ok := s.actContext()
	if !ok {
		return nil
	}
	switch {
	case m == SensorCabin:
		var out []Action
		for _, b := range s.enemyBios(st) {
			n := len(out)
			for r := Resource(0); r < NumRes; r++ {
				if s.HasRoom(st, r) {
					out = append(out, Action{Kind: ActActivate, Target: b, Res: r})
				}
			}
			if len(out) == n { // класть некуда: биодрон всё равно снимается
				out = append(out, Action{Kind: ActActivate, Target: b, Res: Oxygen})
			}
		}
		return out
	case isRepair(m):
		dc := s.damagedCells(st)
		if len(dc) == 0 || !s.CanTake(st, Specs[m].Cost) {
			return nil
		}
		out := []Action{{Kind: ActSkip}}
		for _, p := range dc {
			out = append(out, Action{Kind: ActActivate, Cells: []Pos{p}})
		}
		if repairMax(m) == 2 && len(dc) >= 2 {
			out = append(out, Action{Kind: ActActivate, Cells: []Pos{dc[0], dc[1]}})
		}
		return out
	case Specs[m].Combat:
		return s.combatOptions(m, st)
	}
	return nil
}

func (s *State) applyActivate(a Action) ([]Event, error) {
	_, m, st, ok := s.actContext()
	if !ok {
		return nil, errPhase
	}
	if a.Kind == ActSkip {
		if m == SensorCabin {
			return nil, errf("сенсорная рубка срабатывает обязательно")
		}
		return s.afterActivation(), nil
	}
	var evs []Event
	var err error
	switch {
	case m == SensorCabin:
		evs, err = s.applySensor(st, a)
	case isRepair(m):
		evs, err = s.applyRepair(st, m, a)
	case Specs[m].Combat:
		evs, err = s.applyCombat(st, m, a)
	default:
		err = errPhase
	}
	if err != nil {
		return nil, err
	}
	return append(evs, s.afterActivation()...), nil
}

func (s *State) applySensor(st Side, a Action) ([]Event, error) {
	i, ok := s.PieceIdx(a.Target)
	if !ok || s.Pieces[i].Kind != Bio || s.Pieces[i].Station() != st {
		return nil, errf("выберите вражеского биодрона на своей станции")
	}
	if a.Res < 0 || a.Res >= NumRes {
		return nil, errf("неизвестный ресурс")
	}
	pos := s.Pieces[i].Pos
	s.removePieces(map[int]bool{a.Target: true})
	evs := []Event{evAt(EvKill, st, pos, pos, "%s: сенсорная рубка уничтожила биодрона", st.Name())}
	if e, ok := s.putRes(st, a.Res); ok {
		evs = append(evs, ev(EvProduce, st, "%s получают ресурс: %s", st.Name(), a.Res.Name()))
		evs = append(evs, e...)
	}
	return evs, nil
}

func (s *State) applyRepair(st Side, m Module, a Action) ([]Event, error) {
	if len(a.Cells) == 0 || len(a.Cells) > repairMax(m) {
		return nil, errf("выберите повреждения для ремонта (до %d)", repairMax(m))
	}
	seen := map[Pos]bool{}
	for _, p := range a.Cells {
		sd, l, _, in := Local(p)
		if !in || sd != st || l > Levels || !s.isDamaged(p) || seen[p] {
			return nil, errf("здесь нечего ремонтировать")
		}
		seen[p] = true
	}
	if !s.CanTake(st, Specs[m].Cost) {
		return nil, errf("не хватает ресурсов")
	}
	s.TakeCost(st, Specs[m].Cost)
	var evs []Event
	for _, p := range a.Cells {
		s.Damaged[p.X][p.Y] = false
		evs = append(evs, evAt(EvRepair, st, p, p, "%s ремонтируют отсек", st.Name()))
	}
	return evs, nil
}
