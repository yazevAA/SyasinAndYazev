package engine

// Activation возвращает фигуру, отсек и станцию текущей активации (для интерфейса).
func (s *State) Activation() (pieceID int, m Module, station Side, ok bool) {
	pc, m, st, ok := s.actContext()
	return pc.ID, m, st, ok
}

// GunnerTargets возвращает возможные цели наводчика в линии y для шпионажа и перехвата.
func (s *State) GunnerTargets(m Module, station Side, y int) []int {
	return s.gunnerTargets(m, station, y)
}

// EnemyBios возвращает ID вражеских биодронов на станции side.
func (s *State) EnemyBios(side Side) []int { return s.enemyBios(side) }

// FreeLocks возвращает свободные целые шлюзы стороны.
func (s *State) FreeLocks(side Side) []Pos { return s.freeLocks(side) }

// Armed возвращает ручное оружие стороны.
func (s *State) Armed(color Side) (drill, vibro, explosive bool) { return s.armed(color) }

// Working сообщает, работает ли склад.
func (s *State) Working(side Side, wh int) bool { _, ok := s.WhWorking(side, wh); return ok }
