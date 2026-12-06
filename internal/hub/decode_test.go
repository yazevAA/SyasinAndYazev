package hub

import (
	"encoding/json"
	"testing"

	"rubezh/internal/engine"
	"rubezh/internal/proto"
)

func decode(t *testing.T, m proto.ServerMsg) *engine.State {
	t.Helper()
	var s engine.State
	if err := json.Unmarshal(m.State, &s); err != nil {
		t.Fatal(err)
	}
	return &s
}
