package hub

import (
	"context"
	"fmt"
	"log"
	"time"

	"rubezh/internal/engine"
	"rubezh/internal/proto"
	"rubezh/internal/store"
)

type cmdJoin struct {
	player store.Player
	reply  chan joinReply
}

type joinReply struct {
	game proto.Game
	err  error
}

type cmdAttach struct {
	player store.Player
	out    chan proto.ServerMsg
	reply  chan attachReply
}

type attachReply struct {
	side engine.Side
	err  error
}

type cmdDetach struct {
	side engine.Side
	out  chan proto.ServerMsg
}

type cmdAction struct {
	side   engine.Side
	action engine.Action
	out    chan proto.ServerMsg
}

// room — партия-актор.
type room struct {
	h        *Hub
	rec      store.GameRecord
	st       *engine.State
	seq      int
	cmds     chan any
	done     chan struct{}
	outs     [2][]chan proto.ServerMsg
	lastSeen [2]time.Time
	lastEvs  []engine.Event
	warned   bool // предупреждение о медленном клиенте уже в логе
}

func newRoom(h *Hub, rec store.GameRecord) *room {
	now := time.Now()
	return &room{h: h, rec: rec, cmds: make(chan any, 64), done: make(chan struct{}), lastSeen: [2]time.Time{now, now}}
}

// send доставляет команду; false, если партия уже закрыта.
func (r *room) send(c any) bool {
	select {
	case r.cmds <- c:
		return true
	case <-r.done:
		return false
	}
}

func (r *room) run() {
	defer close(r.done)
	defer r.h.drop(r.rec.ID)
	defer func() {
		if rec := recover(); rec != nil {
			// ошибка в одной партии не должна ронять сервер
			log.Printf("room %s: внутренняя ошибка: %v", r.rec.ID, rec)
			func() {
				defer func() { recover() }()
				r.abort("внутренняя ошибка сервера")
			}()
			r.closeAll()
		}
	}()
	tick := time.NewTicker(tickEvery)
	defer tick.Stop()
	for {
		select {
		case c := <-r.cmds:
			switch c := c.(type) {
			case cmdJoin:
				c.reply <- r.join(c.player)
			case cmdAttach:
				c.reply <- r.attach(c.player, c.out)
			case cmdDetach:
				r.detach(c.side, c.out)
			case cmdAction:
				r.action(c.side, c.action, c.out)
			}
		case <-tick.C:
			r.checkTimeouts()
		case <-r.h.ctx.Done():
			r.closeAll()
			return
		}
		if r.rec.Status == proto.StatusFinished || r.rec.Status == proto.StatusAborted {
			// даём клиентам получить последнее сообщение и закрываем каналы
			r.closeAll()
			return
		}
	}
}

func (r *room) ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 5*time.Second)
}

func (r *room) join(p store.Player) joinReply {
	if r.rec.Status != proto.StatusWaiting {
		return joinReply{err: ErrNotWaiting}
	}
	if p.Name == r.rec.PlayerA {
		return joinReply{err: ErrOwnGame}
	}
	r.rec.PlayerB = p.Name
	r.rec.Status = proto.StatusPlaying
	r.h.clearWaiting(r.rec.PlayerA)
	r.st = engine.New(r.rec.Options, r.rec.Seed)
	r.lastSeen[1] = time.Now()
	ctx, cancel := r.ctx()
	defer cancel()
	if err := r.h.store.UpdateGame(ctx, r.rec.Game); err != nil {
		log.Printf("room %s: %v", r.rec.ID, err)
	}
	r.h.publish(proto.Event{Type: proto.EvGameStarted, GameID: r.rec.ID, PlayerA: r.rec.PlayerA, PlayerB: p.Name,
		Text: fmt.Sprintf("%s (синие) против %s (красные), первыми ставят %s", r.rec.PlayerA, p.Name, r.st.Active.Name())})
	r.broadcast()
	return joinReply{game: r.rec.Game}
}

func (r *room) sideOf(name string) (engine.Side, bool) {
	switch name {
	case r.rec.PlayerA:
		return engine.SideA, true
	case r.rec.PlayerB:
		return engine.SideB, true
	}
	return 0, false
}

func (r *room) attach(p store.Player, out chan proto.ServerMsg) attachReply {
	side, ok := r.sideOf(p.Name)
	if !ok {
		return attachReply{err: ErrNotInGame}
	}
	r.outs[side] = append(r.outs[side], out)
	r.lastSeen[side] = time.Now()
	r.push(out, r.stateMsg(side))
	r.notifyOpponent(side.Other())
	return attachReply{side: side}
}

func (r *room) detach(side engine.Side, out chan proto.ServerMsg) {
	list := r.outs[side]
	for i, o := range list {
		if o == out {
			r.outs[side] = append(list[:i], list[i+1:]...)
			close(out)
			break
		}
	}
	r.lastSeen[side] = time.Now()
	r.notifyOpponent(side.Other())
}

func (r *room) online(side engine.Side) bool { return len(r.outs[side]) > 0 }

func (r *room) notifyOpponent(side engine.Side) {
	for _, o := range r.outs[side] {
		r.push(o, proto.ServerMsg{Type: proto.MsgOpponent, Side: int(side), Online: r.online(side.Other())})
	}
}

func (r *room) stateMsg(side engine.Side) proto.ServerMsg {
	m := proto.ServerMsg{Type: proto.MsgState, Seq: r.seq, Side: int(side), Status: r.rec.Status, Online: r.online(side.Other())}
	if r.st != nil {
		m.State = marshalState(r.st)
		m.Events = r.lastEvs
	}
	return m
}

func (r *room) broadcast() {
	for side := 0; side < 2; side++ {
		for _, o := range r.outs[side] {
			r.push(o, r.stateMsg(engine.Side(side)))
		}
	}
}

// registered сообщает, что канал сессии ещё подключён (в закрытые каналы не пишем).
func (r *room) registered(out chan proto.ServerMsg) bool {
	for side := 0; side < 2; side++ {
		for _, o := range r.outs[side] {
			if o == out {
				return true
			}
		}
	}
	return false
}

// push не блокирует актор: медленный клиент теряет сообщение, но следующее состояние всё равно полное.
func (r *room) push(out chan proto.ServerMsg, m proto.ServerMsg) {
	if !r.registered(out) {
		return // сессия уже отключена, её канал закрыт
	}
	select {
	case out <- m:
	default:
		if !r.warned {
			r.warned = true
			log.Printf("room %s: клиент не успевает, сообщения пропускаются", r.rec.ID)
		}
	}
}

func (r *room) reject(out chan proto.ServerMsg, side engine.Side, err error) {
	r.push(out, proto.ServerMsg{Type: proto.MsgReject, Side: int(side), Error: err.Error()})
}

func (r *room) action(side engine.Side, a engine.Action, out chan proto.ServerMsg) {
	r.lastSeen[side] = time.Now()
	if r.st == nil {
		r.reject(out, side, fmt.Errorf("ждём второго игрока"))
		return
	}
	if r.st.Phase == engine.PhOver {
		r.reject(out, side, ErrGameIsOver)
		return
	}
	if r.st.Active != side {
		r.reject(out, side, fmt.Errorf("сейчас ход соперника"))
		return
	}
	if len(a.Gunners) > 32 || len(a.Targets) > 32 || len(a.Cells) > 8 {
		r.reject(out, side, fmt.Errorf("слишком большое действие"))
		return
	}
	evs, err := r.st.Apply(a)
	if err != nil {
		r.reject(out, side, err)
		return
	}
	r.seq++
	r.lastEvs = evs
	mv := proto.Move{Seq: r.seq, Side: int(side), Action: a, At: time.Now().UTC()}
	ctx, cancel := r.ctx()
	if err := r.h.store.AddMove(ctx, r.rec.ID, mv); err != nil {
		log.Printf("room %s: ход не сохранён: %v", r.rec.ID, err)
	}
	cancel()
	text := ""
	for _, e := range evs {
		if e.Text != "" {
			if text != "" {
				text += "; "
			}
			text += e.Text
		}
	}
	act := a
	r.h.publish(proto.Event{Type: proto.EvGameMove, GameID: r.rec.ID, Seq: r.seq, Side: int(side), Action: &act, Text: text})
	switch {
	case r.st.Phase == engine.PhOver:
		r.finish()
	case r.seq >= MaxActions:
		r.abort(fmt.Sprintf("партия превысила %d действий", MaxActions))
		return
	}
	r.broadcast()
}

func (r *room) finish() {
	w := r.st.Winner
	now := time.Now().UTC()
	r.rec.Status = proto.StatusFinished
	r.rec.Winner = &w
	r.rec.Turns = r.st.Turn
	r.rec.FinishedAt = &now
	ctx, cancel := r.ctx()
	defer cancel()
	if err := r.h.store.UpdateGame(ctx, r.rec.Game); err != nil {
		log.Printf("room %s: %v", r.rec.ID, err)
	}
	text := "ничья"
	if w < 2 {
		text = "победа: " + engine.Side(w).Name()
	}
	r.h.publish(proto.Event{Type: proto.EvGameFinished, GameID: r.rec.ID, PlayerA: r.rec.PlayerA, PlayerB: r.rec.PlayerB, Winner: &w, Turns: r.st.Turn, Text: text})
}

func (r *room) abort(why string) {
	now := time.Now().UTC()
	r.rec.Status = proto.StatusAborted
	r.rec.FinishedAt = &now
	if r.st != nil {
		r.rec.Turns = r.st.Turn
	}
	ctx, cancel := r.ctx()
	defer cancel()
	if err := r.h.store.UpdateGame(ctx, r.rec.Game); err != nil {
		log.Printf("room %s: %v", r.rec.ID, err)
	}
	r.h.publish(proto.Event{Type: proto.EvGameAborted, GameID: r.rec.ID, PlayerA: r.rec.PlayerA, PlayerB: r.rec.PlayerB, Text: why})
	r.broadcast()
}

func (r *room) checkTimeouts() {
	now := time.Now()
	switch r.rec.Status {
	case proto.StatusWaiting:
		if !r.online(engine.SideA) && now.Sub(r.lastSeen[engine.SideA]) > WaitingTTL {
			r.abort("никто не вошёл в партию")
		}
	case proto.StatusPlaying:
		for side := engine.Side(0); side < 2; side++ {
			if !r.online(side) && now.Sub(r.lastSeen[side]) > AbandonAfter {
				r.abort(side.Name() + " покинули партию")
				return
			}
		}
	}
}

func (r *room) closeAll() {
	for side := 0; side < 2; side++ {
		for _, o := range r.outs[side] {
			close(o)
		}
		r.outs[side] = nil
	}
}
