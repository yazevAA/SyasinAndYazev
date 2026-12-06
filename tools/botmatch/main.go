// Команда botmatch играет партию двумя ботами через игровой сервер.
// Нужна для сквозной проверки развёрнутого сервера и для демонстрации.
//
//	go run ./tools/botmatch -server 170.168.13.61:8095 -lull 40
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"rubezh/internal/ai"
	"rubezh/internal/client"
	"rubezh/internal/engine"
	"rubezh/internal/proto"
)

func main() {
	addr := flag.String("server", client.DefaultServer, "адрес сервера хост:порт")
	lull := flag.Int("lull", 40, "лимит затишья партии")
	timeout := flag.Duration("timeout", 10*time.Minute, "предел времени партии")
	flag.Parse()
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	stamp := time.Now().Format("150405")
	a, b := client.New(*addr), client.New(*addr)
	must(a.Login(ctx, "Бот-синий-"+stamp))
	must(b.Login(ctx, "Бот-красный-"+stamp))
	g, err := a.Create(ctx, proto.CreateGameRequest{LullLimit: lull})
	must(err)
	_, err = b.Join(ctx, g.ID)
	must(err)
	log.Printf("партия %s: %s против %s", g.ID, a.Name, b.Name)
	done := make(chan *engine.State, 2)
	for i, cl := range []*client.Client{a, b} {
		go func(cl *client.Client, seed uint64) {
			s, err := play(ctx, cl, g.ID, seed)
			if err != nil {
				log.Fatalf("%s: %v", cl.Name, err)
			}
			done <- s
		}(cl, uint64(i+1))
	}
	sa, sb := <-done, <-done
	if sa.Winner != sb.Winner || sa.Turn != sb.Turn {
		log.Fatalf("клиенты видят разный итог")
	}
	time.Sleep(2 * time.Second) // сервис статистики успевает пересчитать рейтинг
	fin, err := getGame(ctx, a, g.ID)
	must(err)
	top, err := a.Leaderboard(ctx)
	must(err)
	res := map[int]string{0: "победили синие", 1: "победили красные", 2: "ничья"}[sa.Winner]
	fmt.Printf("партия %s окончена: %s, ходов %d, статус в базе: %s\n", g.ID, res, sa.Turn, fin.Status)
	for _, p := range top {
		if p.Name == a.Name || p.Name == b.Name {
			fmt.Printf("  %s: рейтинг %d, В/П/Н %d/%d/%d\n", p.Name, p.Rating, p.Wins, p.Losses, p.Draws)
		}
	}
	if fin.Status != proto.StatusFinished {
		os.Exit(1)
	}
}

func play(ctx context.Context, cl *client.Client, id string, seed uint64) (*engine.State, error) {
	conn, err := cl.Connect(ctx, id)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	var bot *ai.Bot
	for m := range conn.In {
		if m.Type == proto.MsgReject {
			return nil, fmt.Errorf("сервер отклонил ход: %s", m.Error)
		}
		if m.Type != proto.MsgState || m.State == nil {
			continue
		}
		var s engine.State
		if err := json.Unmarshal(m.State, &s); err != nil {
			return nil, err
		}
		if s.Phase == engine.PhOver {
			return &s, nil
		}
		if int(s.Active) != m.Side {
			continue
		}
		if bot == nil {
			bot = ai.New(engine.Side(m.Side), ai.Easy, seed)
		}
		if err := conn.Send(bot.Choose(&s)); err != nil {
			return nil, err
		}
	}
	return nil, fmt.Errorf("соединение закрыто до конца партии")
}

func getGame(ctx context.Context, cl *client.Client, id string) (proto.Game, error) {
	gs, err := cl.Games(ctx)
	if err != nil {
		return proto.Game{}, err
	}
	for _, g := range gs {
		if g.ID == id {
			return g, nil
		}
	}
	return client.GameByID(ctx, cl, id)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
