package hub

import (
	"context"
	"errors"
	"testing"
	"time"

	"rubezh/internal/broker"
	"rubezh/internal/engine"
	"rubezh/internal/proto"
	"rubezh/internal/store"
)

func setup(t *testing.T, st store.Store) (*Hub, store.Player, store.Player) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	h := New(ctx, st, broker.Nop{})
	a, _ := st.CreatePlayer(ctx, "Аня")
	b, _ := st.CreatePlayer(ctx, "Боря")
	return h, a, b
}

func TestActionAfterDetachDoesNotPanic(t *testing.T) {
	h, a, _ := setup(t, store.NewMemory())
	g, _ := h.Create(context.Background(), a, engine.DefaultOptions())
	s, err := h.Attach(context.Background(), g.ID, a)
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	s.Send(engine.Action{}) // отклонение уходит в уже закрытый канал сессии
	time.Sleep(50 * time.Millisecond)
	s2, err := h.Attach(context.Background(), g.ID, a) // комната жива
	if err != nil {
		t.Fatalf("комната должна пережить ход после отключения: %v", err)
	}
	s2.Close()
}

// slowAbort медлит при записи отменённой партии, чтобы запрос попал в момент закрытия комнаты.
type slowAbort struct{ *store.Memory }

func (s slowAbort) UpdateGame(ctx context.Context, g proto.Game) error {
	if g.Status == proto.StatusAborted {
		time.Sleep(300 * time.Millisecond)
	}
	return s.Memory.UpdateGame(ctx, g)
}

func TestAttachDuringAbortDoesNotHang(t *testing.T) {
	oldTTL, oldTick := WaitingTTL, tickEvery
	WaitingTTL, tickEvery = 50*time.Millisecond, 20*time.Millisecond
	t.Cleanup(func() { WaitingTTL, tickEvery = oldTTL, oldTick })
	for i := 0; i < 5; i++ {
		h, a, _ := setup(t, slowAbort{store.NewMemory()})
		g, _ := h.Create(context.Background(), a, engine.DefaultOptions())
		time.Sleep(150 * time.Millisecond) // идёт отмена
		done := make(chan error, 1)
		go func() {
			_, err := h.Attach(context.Background(), g.ID, a)
			done <- err
		}()
		select {
		case err := <-done:
			if err == nil {
				t.Fatal("подключение к отменённой партии должно вернуть ошибку")
			}
		case <-time.After(2 * time.Second):
			t.Fatal("Attach завис при закрытии комнаты")
		}
	}
}

func TestOneWaitingGamePerPlayerAndRoomCap(t *testing.T) {
	h, a, b := setup(t, store.NewMemory())
	if _, err := h.Create(context.Background(), a, engine.DefaultOptions()); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Create(context.Background(), a, engine.DefaultOptions()); !errors.Is(err, ErrHasWaiting) {
		t.Fatalf("вторая ожидающая партия: %v", err)
	}
	old := MaxRooms
	MaxRooms = 1
	t.Cleanup(func() { MaxRooms = old })
	if _, err := h.Create(context.Background(), b, engine.DefaultOptions()); !errors.Is(err, ErrServerFull) {
		t.Fatalf("предел комнат: %v", err)
	}
}

func TestOversizedActionRejected(t *testing.T) {
	h, a, b := setup(t, store.NewMemory())
	g, _ := h.Create(context.Background(), a, engine.DefaultOptions())
	h.Join(context.Background(), g.ID, b)
	sa, _ := h.Attach(context.Background(), g.ID, a)
	sb, _ := h.Attach(context.Background(), g.ID, b)
	defer sa.Close()
	defer sb.Close()
	first := <-sa.Out
	side := sa
	if first.State != nil && first.Type == proto.MsgState {
		// ходит тот, чья очередь; огромное действие должно быть отклонено до движка
	}
	big := engine.Action{Kind: engine.ActPlace, Gunners: make([]int, 5000)}
	side.Send(big)
	sb.Send(big)
	got := 0
	timeout := time.After(2 * time.Second)
	for got < 2 {
		select {
		case m := <-sa.Out:
			if m.Type == proto.MsgReject {
				got++
			}
		case m := <-sb.Out:
			if m.Type == proto.MsgReject {
				got++
			}
		case <-timeout:
			t.Fatalf("ожидались отказы, получено %d", got)
		}
	}
}

func TestActionCapAbortsGame(t *testing.T) {
	old := MaxActions
	MaxActions = 3
	t.Cleanup(func() { MaxActions = old })
	st := store.NewMemory()
	h, a, b := setup(t, st)
	g, _ := h.Create(context.Background(), a, engine.DefaultOptions())
	h.Join(context.Background(), g.ID, b)
	sa, _ := h.Attach(context.Background(), g.ID, a)
	sb, _ := h.Attach(context.Background(), g.ID, b)
	sessions := map[int]*Session{int(sa.Side): sa, int(sb.Side): sb}
	deadline := time.After(3 * time.Second)
	for {
		rec, _ := st.GetGame(context.Background(), g.ID)
		if rec.Status == proto.StatusAborted {
			return
		}
		select {
		case m, ok := <-sa.Out:
			if ok && m.Type == proto.MsgState && m.State != nil {
				play(t, sessions, m)
			}
		case m, ok := <-sb.Out:
			if ok && m.Type == proto.MsgState && m.State != nil {
				play(t, sessions, m)
			}
		case <-deadline:
			t.Fatal("партия должна быть отменена после MaxActions действий")
		}
	}
}

func play(t *testing.T, sessions map[int]*Session, m proto.ServerMsg) {
	s := decode(t, m)
	if int(s.Active) == m.Side && s.Phase != engine.PhOver {
		sessions[m.Side].Send(s.LegalActions()[0])
	}
}
