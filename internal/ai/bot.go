package ai

import (
	"math/rand/v2"
	"sort"

	e "rubezh/internal/engine"
)

// Level это уровень бота.
type Level int

const (
	Easy Level = iota
	Normal
)

// Bot выбирает действия за одну сторону.
type Bot struct {
	Side  e.Side
	Level Level
	rng   *rand.Rand
}

// New создаёт бота.
func New(side e.Side, lvl Level, seed uint64) *Bot {
	return &Bot{Side: side, Level: lvl, rng: rand.New(rand.NewPCG(seed, 12345))}
}

func (b *Bot) depth() int {
	if b.Level == Easy {
		return 0
	}
	return 1
}

type scored struct {
	a e.Action
	v float64
}

// Choose возвращает действие для текущей фазы (активной должна быть сторона бота).
func (b *Bot) Choose(s *e.State) e.Action {
	la := s.LegalActions()
	if len(la) == 0 {
		return e.Action{Kind: e.ActEndBio}
	}
	if s.Phase == e.PhSetup {
		return b.setupAction(s)
	}
	if len(la) == 1 {
		return la[0]
	}
	depth := b.depth()
	if s.Phase != e.PhMove && len(la) <= maxBranch {
		depth++ // мелкие решения внутри хода дешёвые, смотрим чуть глубже
	}
	var res []scored
	for _, a := range la {
		c := s.Clone()
		if _, err := c.Apply(a); err != nil {
			continue
		}
		finish(c, s.Active, depth)
		res = append(res, scored{a, Evaluate(c, s.Active)})
	}
	if len(res) == 0 {
		return la[0]
	}
	sort.SliceStable(res, func(i, j int) bool { return res[i].v > res[j].v })
	if b.Level == Easy {
		return res[b.rng.IntN(min(5, len(res)))].a
	}
	return res[0].a
}

// maxBranch ограничивает перебор внутри хода: при большем числе вариантов
// (например, много биодронов) используется простая политика, чтобы бот не думал секундами.
const maxBranch = 12

// finish доигрывает ход стороны me до передачи хода.
func finish(c *e.State, me e.Side, depth int) {
	for k := 0; k < 40 && c.Phase != e.PhOver && c.Active == me; k++ {
		la := c.LegalActions()
		if len(la) == 0 {
			return
		}
		a := defaultAction(c, la)
		if depth > 0 && len(la) > 1 && len(la) <= maxBranch && c.Phase != e.PhMove {
			best := -1e18
			for _, cand := range la {
				cc := c.Clone()
				if _, err := cc.Apply(cand); err != nil {
					continue
				}
				finish(cc, me, depth-1)
				if v := Evaluate(cc, me); v > best {
					best, a = v, cand
				}
			}
		}
		if _, err := c.Apply(a); err != nil {
			return
		}
	}
}

// defaultAction — простая политика без перебора.
func defaultAction(c *e.State, la []e.Action) e.Action {
	switch c.Phase {
	case e.PhActivate:
		if len(la) > 1 && la[0].Kind == e.ActSkip {
			return la[1]
		}
	case e.PhBio:
		return la[len(la)-1] // закончить ход
	}
	return la[0]
}
