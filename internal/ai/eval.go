// Package ai содержит бота для «Уранового рубежа».
package ai

import e "rubezh/internal/engine"

// Evaluate оценивает позицию с точки зрения стороны me.
func Evaluate(s *e.State, me e.Side) float64 {
	en := me.Other()
	if s.Phase == e.PhOver {
		switch s.Winner {
		case int(me):
			return 1000
		case int(en):
			return -1000
		}
		return -50
	}
	v := 10*float64(s.DamageCount(en)) - 10*float64(s.DamageCount(me))
	for r := e.Resource(0); r < e.NumRes; r++ {
		v += 0.3 * float64(min(s.Count(me, r, true), 8))
		v -= 0.1 * float64(min(s.Count(en, r, true), 8))
	}
	v += 3 * float64(s.CloneCount(me)-s.CloneCount(en))
	v += 2 * float64(min(len(s.Gunners(me)), 4))
	v -= 1 * float64(min(len(s.Gunners(en)), 4))
	for _, p := range s.Pieces {
		switch {
		case p.Kind == e.Bio && p.Color == me:
			v += 3
		case p.Kind == e.Bio && p.Color == en:
			v -= 3
		case p.IsSpy() && p.Ctrl == me:
			v += 3
		case p.IsSpy() && p.Ctrl == en:
			v -= 3
		}
	}
	for _, o := range s.Objs {
		w := 1.5
		if o.Kind == e.ObjRocket || o.Kind == e.ObjPod {
			w = 4
			if o.Nuke {
				w = 8
			}
		}
		if o.Owner == me {
			v += w
		} else {
			v -= w
		}
	}
	for side := 0; side < 2; side++ {
		for w := 0; w < 8; w++ {
			for _, c := range s.Wh[side][w].Cells {
				if c.Nuke {
					if e.Side(side) == me {
						v += 2
					} else {
						v -= 2
					}
				}
			}
		}
	}
	return v
}
