package proto

import (
	"encoding/json"
	"testing"

	"rubezh/internal/engine"
)

func TestStateRoundTripJSON(t *testing.T) {
	s := engine.New(engine.DefaultOptions(), 7)
	for s.Phase == engine.PhSetup {
		s.Apply(s.LegalActions()[0])
	}
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var back engine.State
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if back.Turn != s.Turn || back.Active != s.Active || len(back.Pieces) != 10 || back.Wh != s.Wh || back.Phase != s.Phase {
		t.Fatal("состояние не пережило JSON")
	}
	if len(back.LegalActions()) != len(s.LegalActions()) {
		t.Fatal("после JSON действия должны совпадать")
	}
}

func TestClientMsgJSON(t *testing.T) {
	m := ClientMsg{Type: MsgAction, Action: &engine.Action{Kind: engine.ActMove, Piece: 3, To: engine.Pos{X: 1, Y: 2}}}
	raw, _ := json.Marshal(m)
	var back ClientMsg
	if err := json.Unmarshal(raw, &back); err != nil || back.Action == nil || back.Action.Piece != 3 || back.Action.To.Y != 2 {
		t.Fatalf("%s %v", raw, err)
	}
}
