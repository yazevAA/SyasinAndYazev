package engine

func (s *State) canSetupAt(side Side, p Pos) bool {
	sd, l, c, in := Local(p)
	if !in || sd != side || l == 9 || !Walkable(l, c) {
		return false
	}
	_, occ := s.PieceAt(p)
	return !occ
}

func (s *State) setupActions() []Action {
	var out []Action
	for _, l := range []int{1, 2, 3, 4, 5, 6, 7, 8} {
		for c := 0; c < StationW; c++ {
			p := Global(s.Active, l, c)
			if s.canSetupAt(s.Active, p) {
				out = append(out, Action{Kind: ActPlace, To: p})
			}
		}
	}
	return out
}

func (s *State) applyPlace(a Action) ([]Event, error) {
	if !s.canSetupAt(s.Active, a.To) {
		return nil, errf("сюда клона ставить нельзя")
	}
	s.addPiece(Piece{Kind: Clone, Color: s.Active, Ctrl: s.Active, Pos: a.To})
	s.P.SetupLeft[s.Active]--
	evs := []Event{evAt(EvPlace, s.Active, a.To, a.To, "%s ставят клона", s.Active.Name())}
	if s.P.SetupLeft[s.Active.Other()] > 0 {
		s.Active = s.Active.Other()
		return evs, nil
	}
	if s.P.SetupLeft[s.Active] > 0 {
		return evs, nil
	}
	// расстановка окончена; первым ходит тот, кто первым ставил
	s.Active = s.Active.Other()
	if s.P.SetupLeft != [2]int{} {
		return evs, nil
	}
	s.Turn = 1
	return append(evs, s.startTurn()...), nil
}
