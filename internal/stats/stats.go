// Package stats — сервис статистики: читает события партий из RabbitMQ,
// пересчитывает рейтинг Эло и ведёт текстовые журналы партий.
package stats

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"rubezh/internal/broker"
	"rubezh/internal/proto"
	"rubezh/internal/store"
)

// K — коэффициент Эло.
const K = 32

// Elo пересчитывает рейтинги: winner 0 — победили синие (a), 1 — красные (b), 2 — ничья.
func Elo(ra, rb, winner int) (int, int) {
	ea := 1 / (1 + math.Pow(10, float64(rb-ra)/400))
	sa := 0.5
	switch winner {
	case 0:
		sa = 1
	case 1:
		sa = 0
	}
	d := int(math.Round(K * (sa - ea)))
	return ra + d, rb - d
}

// Journal пишет события в текстовые файлы: <dir>/<партия>.txt и общий <dir>/events.log.
type Journal struct {
	dir string
	mu  sync.Mutex
}

// NewJournal создаёт журнал в папке dir.
func NewJournal(dir string) *Journal { return &Journal{dir: dir} }

var safeID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func line(ev proto.Event) string {
	at := ev.At
	if at.IsZero() {
		at = time.Now()
	}
	s := fmt.Sprintf("%s [%s]", at.Local().Format("2006-01-02 15:04:05"), ev.Type)
	if ev.Seq > 0 {
		s += fmt.Sprintf(" #%d", ev.Seq)
	}
	if ev.Type == proto.EvGameMove {
		s += [2]string{" синие", " красные"}[ev.Side&1]
	}
	if ev.Text != "" {
		s += ": " + ev.Text
	}
	return s + "\n"
}

func appendLine(path, text string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Write дописывает событие в журнал партии и в общий журнал.
func (j *Journal) Write(ev proto.Event) error {
	if !safeID.MatchString(ev.GameID) {
		return errors.New("недопустимый номер партии: " + ev.GameID)
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := os.MkdirAll(j.dir, 0o755); err != nil {
		return err
	}
	l := line(ev)
	if err := appendLine(filepath.Join(j.dir, ev.GameID+".txt"), l); err != nil {
		return err
	}
	return appendLine(filepath.Join(j.dir, "events.log"), ev.GameID+" "+l)
}

// Handler обрабатывает событие: журнал для всех, рейтинг для оконченных партий.
func Handler(st store.Store, j *Journal) broker.Handler {
	return func(ctx context.Context, ev proto.Event) error {
		if err := j.Write(ev); err != nil {
			return err
		}
		if ev.Type != proto.EvGameFinished {
			return nil
		}
		_, err := st.ApplyResult(ctx, ev.GameID, Elo)
		return err
	}
}
