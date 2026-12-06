package ui

import (
	"time"

	"rubezh/internal/ai"
	e "rubezh/internal/engine"
)

// runBots играет за обе стороны, пока cond истинно.
func runBots(g *Game, cond func() bool) {
	bots := [2]*ai.Bot{ai.New(e.SideA, ai.Normal, 11), ai.New(e.SideB, ai.Normal, 12)}
	for k := 0; k < 20000 && cond() && g.st.Phase != e.PhOver; k++ {
		g.apply(bots[g.st.Active].Choose(g.st))
	}
	g.anims = nil
}

// buildScene готовит позицию для снимка экрана.
func buildScene(g *Game, name string) {
	switch name {
	case "menu":
		g.mode = modeMenu
	case "help":
		g.mode = modeHelp
	case "settings":
		g.mode = modeSettings
	case "lobby":
		g.openLobby()
		// для снимка ждём ответ сервера (список партий и рейтинг)
		select {
		case j := <-g.jobs:
			j(g)
		case <-time.After(5 * time.Second):
		}
	case "setup":
		g.startMatch(true)
	case "start", "select":
		g.startMatch(true)
		runBots(g, func() bool { return g.st.Phase == e.PhSetup || g.st.Active != g.human || g.st.Phase != e.PhMove })
		if name == "select" {
			for _, a := range g.st.LegalActions() {
				if a.Kind == e.ActMove {
					i, _ := g.st.PieceIdx(a.Piece)
					g.handleClick(g.st.Pieces[i].Pos)
					break
				}
			}
		}
	case "battle":
		g.startMatch(true)
		runBots(g, func() bool { return g.st.Turn < 24 || g.st.Active != g.human || g.st.Phase != e.PhMove })
		g.hover, g.hoverOK = e.Global(e.SideB, 8, 5), true
	case "activate":
		g.startMatch(false)
		runBots(g, func() bool { return g.st.Phase == e.PhSetup })
		s := g.st
		s.Pieces = s.Pieces[:0]
		s.Active, s.Phase, s.Die = e.SideA, e.PhActivate, 3
		add := func(side e.Side, l, c int) int {
			s.NextID++
			s.Pieces = append(s.Pieces, e.Piece{ID: s.NextID, Kind: e.Clone, Color: side, Ctrl: side, Pos: e.Global(side, l, c)})
			return s.NextID
		}
		s.P.Mover = add(e.SideA, 8, 5)
		add(e.SideA, 9, 3)
		add(e.SideA, 9, 12)
		add(e.SideB, 9, 4)
		add(e.SideB, 2, 6)
		g.syncSelection()
		g.handleClick(e.Global(e.SideA, 9, 3))
	case "over":
		g.opts.LullLimit = 20
		g.startMatch(true)
		runBots(g, func() bool { return true })
	}
}
