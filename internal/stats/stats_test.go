package stats

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"rubezh/internal/proto"
	"rubezh/internal/store"
)

func TestElo(t *testing.T) {
	a, b := Elo(1000, 1000, 0)
	if a != 1016 || b != 984 {
		t.Fatalf("равные, победа синих: %d %d", a, b)
	}
	a, b = Elo(1000, 1000, 2)
	if a != 1000 || b != 1000 {
		t.Fatal("ничья равных")
	}
	a, b = Elo(1400, 1000, 1) // слабый побеждает сильного: большой прирост
	if b-1000 < 28 || a+b != 2400 {
		t.Fatalf("сумма сохраняется, прирост большой: %d %d", a, b)
	}
}

func TestJournalWritesTextFiles(t *testing.T) {
	dir := t.TempDir()
	j := NewJournal(dir)
	at := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	j.Write(proto.Event{Type: proto.EvGameStarted, GameID: "g1", At: at, Text: "Аня против Бори"})
	j.Write(proto.Event{Type: proto.EvGameMove, GameID: "g1", At: at, Seq: 1, Side: 0, Text: "Синие ставят клона"})
	j.Write(proto.Event{Type: proto.EvGameCreated, GameID: "g2", At: at, Text: "x"})
	data, err := os.ReadFile(filepath.Join(dir, "g1.txt"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 || !strings.Contains(lines[1], "#1") || !strings.Contains(lines[1], "Синие ставят клона") {
		t.Fatalf("журнал партии: %q", lines)
	}
	all, _ := os.ReadFile(filepath.Join(dir, "events.log"))
	if strings.Count(string(all), "\n") != 3 {
		t.Fatalf("общий журнал: %q", all)
	}
	if _, err := os.Stat(filepath.Join(dir, "..", "g1.txt")); err == nil {
		t.Fatal("журнал вне папки")
	}
}

func TestJournalRejectsPathTraversal(t *testing.T) {
	dir := t.TempDir()
	j := NewJournal(dir)
	if err := j.Write(proto.Event{Type: proto.EvGameMove, GameID: "../evil", At: time.Now()}); err == nil {
		t.Fatal("номер партии с путём должен отклоняться")
	}
}

func TestJournalConcurrent(t *testing.T) {
	dir := t.TempDir()
	j := NewJournal(dir)
	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				j.Write(proto.Event{Type: proto.EvGameMove, GameID: "g", At: time.Now(), Seq: i})
			}
		}()
	}
	wg.Wait()
	data, _ := os.ReadFile(filepath.Join(dir, "g.txt"))
	if n := strings.Count(string(data), "\n"); n != 400 {
		t.Fatalf("строк %d, ожидалось 400", n)
	}
}

func TestHandlerRatesFinishedGameOnce(t *testing.T) {
	ctx := context.Background()
	st := store.NewMemory()
	a, _ := st.CreatePlayer(ctx, "Аня")
	b, _ := st.CreatePlayer(ctx, "Боря")
	w := 1
	st.CreateGame(ctx, store.GameRecord{Game: proto.Game{ID: "g", Status: proto.StatusFinished, PlayerA: a.Name, PlayerB: b.Name, Winner: &w}})
	h := Handler(st, NewJournal(t.TempDir()))
	ev := proto.Event{Type: proto.EvGameFinished, GameID: "g", At: time.Now(), Winner: &w}
	if err := h(ctx, ev); err != nil {
		t.Fatal(err)
	}
	if err := h(ctx, ev); err != nil { // повторная доставка
		t.Fatal(err)
	}
	pb, _ := st.PlayerByName(ctx, "Боря")
	if pb.Rating != 1016 || pb.Wins != 1 {
		t.Fatalf("%+v", pb)
	}
}
