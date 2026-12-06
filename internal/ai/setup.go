package ai

import e "rubezh/internal/engine"

// Предпочтительные клетки расстановки: у выходов наверх, у боевых отсеков, у шахты и производства.
var setupPrefs = [][2]int{{8, 2}, {8, 18}, {7, 10}, {2, 6}, {2, 14}, {7, 5}, {7, 15}, {1, 10}}

func (b *Bot) setupAction(s *e.State) e.Action {
	start := b.rng.IntN(3)
	for k := 0; k < len(setupPrefs); k++ {
		pr := setupPrefs[(start+k)%len(setupPrefs)]
		p := e.Global(b.Side, pr[0], pr[1])
		for _, a := range s.LegalActions() {
			if a.To == p {
				return a
			}
		}
	}
	la := s.LegalActions()
	return la[b.rng.IntN(len(la))]
}
