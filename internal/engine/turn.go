package engine

// startTurn начинает ход активного игрока.
func (s *State) startTurn() []Event {
	s.Phase = PhSteal
	s.P = pending{Mover: -1}
	evs := []Event{ev(EvInfo, s.Active, "Ход %d: %s", s.Turn, s.Active.Name())}
	if len(s.stealActions()) == 0 {
		return append(evs, s.rollAndMove()...)
	}
	return evs
}

func (s *State) rollAndMove() []Event {
	s.Die = s.roll()
	s.P.Rolled = true
	s.Phase = PhMove
	evs := []Event{ev(EvRoll, s.Active, "%s бросают кубик: %d", s.Active.Name(), s.Die)}
	if len(s.moveActions()) == 0 {
		evs = append(evs, ev(EvInfo, s.Active, "%s: ходить некому", s.Active.Name()))
		evs = append(evs, s.enterBio()...)
	}
	return evs
}

// stealOptions: шпионы активного игрока в шахте противника на уровнях 3..6.
func (s *State) stealActions() []Action {
	if s.P.Stolen {
		return nil
	}
	me, enemy := s.Active, s.Active.Other()
	var out []Action
	for _, p := range s.Pieces {
		if !p.IsSpy() || p.Ctrl != me {
			continue
		}
		for lvl := 3; lvl <= 6; lvl++ {
			if p.Pos != ShaftCell(enemy, lvl) {
				continue
			}
			for half := 0; half < 2; half++ {
				w := WhIndex(lvl, half)
				if f, _ := s.whAvail(enemy, w); f > 0 && s.HasRoom(me, WarehouseRes[w]) {
					out = append(out, Action{Kind: ActSteal, Piece: p.ID, FromWh: half})
				}
			}
		}
	}
	if len(out) > 0 {
		out = append(out, Action{Kind: ActSkip})
	}
	return out
}

func (s *State) takeFrom(side Side, w int) bool {
	lim, ok := s.WhWorking(side, w)
	if !ok {
		return false
	}
	for i := 0; i < lim; i++ {
		if s.Wh[side][w].Cells[i].Full {
			s.Wh[side][w].Cells[i] = WCell{}
			return true
		}
	}
	return false
}

func (s *State) applySteal(a Action) ([]Event, error) {
	if a.Kind == ActSkip {
		return s.rollAndMove(), nil
	}
	ok := false
	for _, o := range s.stealActions() {
		ok = ok || (o.Kind == ActSteal && o.Piece == a.Piece && o.FromWh == a.FromWh)
	}
	if !ok {
		return nil, errf("украсть отсюда нельзя")
	}
	i, _ := s.PieceIdx(a.Piece)
	_, lvl, _, _ := Local(s.Pieces[i].Pos)
	w := WhIndex(lvl, a.FromWh)
	r := WarehouseRes[w]
	s.takeFrom(s.Active.Other(), w)
	evs := []Event{ev(EvSteal, s.Active, "%s: шпион украл ресурс (%s)", s.Active.Name(), r.Name())}
	e, _ := s.putRes(s.Active, r)
	evs = append(evs, e...)
	s.P.Stolen = true
	if s.P.Thaw[s.Active] > 0 {
		s.Phase = PhThaw
		return evs, nil
	}
	return append(evs, s.rollAndMove()...), nil
}

func (s *State) moveActions() []Action {
	var out []Action
	for _, p := range s.Pieces {
		if p.Kind != Clone || p.Ctrl != s.Active {
			continue
		}
		_, _, expl := s.armed(p.Color)
		for _, d := range s.Destinations(p.ID, s.Die) {
			out = append(out, Action{Kind: ActMove, Piece: p.ID, To: d})
			if expl && IsStationCell(p.Pos) {
				out = append(out, Action{Kind: ActMove, Piece: p.ID, To: d, Explode: true})
			}
		}
	}
	return out
}

func contains(ps []Pos, p Pos) bool {
	for _, q := range ps {
		if q == p {
			return true
		}
	}
	return false
}

// movePiece переносит фигуру и обрабатывает взрывчатку и ячейки склада.
func (s *State) movePiece(a Action) ([]Event, error) {
	i, ok := s.PieceIdx(a.Piece)
	if !ok {
		return nil, errf("нет такой фигуры")
	}
	pc := s.Pieces[i]
	if !contains(s.Destinations(pc.ID, s.Die), a.To) {
		return nil, errf("сюда за %d шагов не дойти", s.Die)
	}
	if a.Explode {
		if _, _, e := s.armed(pc.Color); !e || !IsStationCell(pc.Pos) {
			return nil, errf("взрывчатки нет")
		}
	}
	from := pc.Pos
	s.Pieces[i].Pos = a.To
	if pc.Kind == Bio {
		_, _, nowWh := whOf(a.To)
		if pc.InWh && !nowWh {
			s.Pieces[i].InWh = false
			s.Pieces[i].LeftWh = true
		}
		if w, idx, ok := whOf(a.To); ok {
			s.Wh[pc.Station()][w].Cells[idx] = WCell{}
		}
	}
	evs := []Event{evAt(EvMove, pc.Ctrl, from, a.To, "")}
	if a.Explode {
		evs = append(evs, evAt(EvBoom, pc.Ctrl, from, from, "%s: подрыв взрывчаткой", pc.Ctrl.Name()))
		evs = append(evs, s.damageCell(from, pc.Ctrl)...)
	}
	return evs, nil
}

func (s *State) applyMove(a Action) ([]Event, error) {
	if a.Kind == ActSkip {
		return nil, errf("пропускать ход нельзя, если есть куда идти")
	}
	if i, ok := s.PieceIdx(a.Piece); !ok || s.Pieces[i].Kind != Clone || s.Pieces[i].Ctrl != s.Active {
		return nil, errf("этой фигурой ходить нельзя")
	}
	evs, err := s.movePiece(a)
	if err != nil {
		return nil, err
	}
	s.P.Mover = a.Piece
	return append(evs, s.activate()...), nil
}

func (s *State) thawActions() []Action {
	var out []Action
	for _, l := range s.freeLocks(s.Active) {
		out = append(out, Action{Kind: ActThaw, To: l})
	}
	return out
}

func (s *State) applyThaw(a Action) ([]Event, error) {
	if !contains(s.freeLocks(s.Active), a.To) {
		return nil, errf("шлюз занят или разрушен")
	}
	s.addPiece(Piece{Kind: Clone, Color: s.Active, Ctrl: s.Active, Pos: a.To})
	s.P.Thaw[s.Active]--
	evs := []Event{evAt(EvThaw, s.Active, a.To, a.To, "%s: новый клон на шлюзе", s.Active.Name())}
	if len(s.freeLocks(s.Active)) == 0 {
		s.P.Thaw[s.Active] = 0
	}
	if s.P.Thaw[s.Active] > 0 {
		return evs, nil
	}
	if !s.P.Rolled {
		return append(evs, s.rollAndMove()...), nil
	}
	return append(evs, s.enterBio()...), nil
}

func (s *State) bioMoved(id int) bool {
	for _, b := range s.P.BioMoved {
		if b == id {
			return true
		}
	}
	return false
}

func (s *State) bioActions() []Action {
	var out []Action
	for _, p := range s.Pieces {
		if p.Kind != Bio || p.Ctrl != s.Active || s.bioMoved(p.ID) {
			continue
		}
		_, _, expl := s.armed(p.Color)
		for _, d := range s.Destinations(p.ID, s.Die) {
			out = append(out, Action{Kind: ActBioMove, Piece: p.ID, To: d})
			if expl && IsStationCell(p.Pos) {
				out = append(out, Action{Kind: ActBioMove, Piece: p.ID, To: d, Explode: true})
			}
		}
	}
	return append(out, Action{Kind: ActEndBio})
}

// enterBio переводит ход в фазу биодронов. Ход не завершается сам:
// даже если биодронов нет, нужно действие ActEndBio (иначе возможен бесконечный цикл ходов).
func (s *State) enterBio() []Event {
	s.Phase = PhBio
	return nil
}

func (s *State) applyBio(a Action) ([]Event, error) {
	if a.Kind == ActEndBio {
		return s.endTurn(), nil
	}
	i, ok := s.PieceIdx(a.Piece)
	if !ok || s.Pieces[i].Kind != Bio || s.Pieces[i].Ctrl != s.Active || s.bioMoved(a.Piece) {
		return nil, errf("этим биодроном ходить нельзя")
	}
	evs, err := s.movePiece(a)
	if err != nil {
		return nil, err
	}
	s.P.BioMoved = append(s.P.BioMoved, a.Piece)
	return evs, nil
}

// endTurn завершает ход: полёт, зоны огня, проверка победы, передача хода.
func (s *State) endTurn() []Event {
	evs := s.flyAll(s.Active)
	evs = append(evs, s.resolveZones()...)
	if s.P.Hits > 0 {
		s.Lull = 0
	} else {
		s.Lull++
	}
	evs = append(evs, s.checkEnd()...)
	if s.Phase == PhOver {
		return evs
	}
	s.Turn++
	s.Active = s.Active.Other()
	return append(evs, s.startTurn()...)
}


