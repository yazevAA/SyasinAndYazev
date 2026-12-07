package ui

import (
	"testing"
	"time"

	"rubezh/internal/client"
	"rubezh/internal/proto"
)

func TestFailedReconnectKeepsRetrying(t *testing.T) {
	g := NewGame(Config{Seed: 1})
	cl := client.New("127.0.0.1:1") // никто не слушает
	cl.Token = "x"
	g.net = &netGame{cl: cl, gameID: "g", status: proto.StatusPlaying}
	g.netConnect(cl, "g")
	deadline := time.Now().Add(8 * time.Second)
	for g.net.retries < 2 {
		if time.Now().After(deadline) {
			t.Fatalf("после неудачного подключения повторы прекратились: retries=%d", g.net.retries)
		}
		g.step(0.05)
		time.Sleep(20 * time.Millisecond)
	}
}
