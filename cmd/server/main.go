// Команда server запускает игровой сервер «Уранового рубежа»: HTTP API, Swagger UI, WebSocket.
//
// Настройки (файл -config в формате КЛЮЧ=ЗНАЧЕНИЕ или переменные окружения):
//
//	RUBEZH_ADDR   адрес HTTP, по умолчанию :8095
//	DATABASE_URL  PostgreSQL; если пусто, данные хранятся в памяти
//	AMQP_URL      RabbitMQ; если пусто, события не публикуются
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rubezh/internal/api"
	"rubezh/internal/broker"
	"rubezh/internal/config"
	"rubezh/internal/hub"
	"rubezh/internal/store"
)

func main() {
	cfgPath := flag.String("config", "server.env", "файл настроек КЛЮЧ=ЗНАЧЕНИЕ")
	flag.Parse()
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var st store.Store = store.NewMemory()
	if dsn := config.Get(cfg, "DATABASE_URL", ""); dsn != "" {
		var pg *store.Postgres
		for i := 0; ; i++ { // база в docker может подниматься дольше сервера
			pg, err = store.OpenPostgres(ctx, dsn)
			if err == nil || i >= 30 || ctx.Err() != nil {
				break
			}
			log.Printf("база недоступна (%v), повтор", err)
			time.Sleep(2 * time.Second)
		}
		if err != nil {
			log.Fatalf("база: %v", err)
		}
		st = pg
		log.Print("хранилище: PostgreSQL")
	} else {
		log.Print("хранилище: память (DATABASE_URL не задан)")
	}
	defer st.Close()
	if n, err := st.AbortStale(ctx); err != nil {
		log.Printf("не удалось закрыть прерванные партии: %v", err)
	} else if n > 0 {
		log.Printf("партий, прерванных перезапуском: %d", n)
	}

	var pub broker.Publisher = broker.Nop{}
	if url := config.Get(cfg, "AMQP_URL", ""); url != "" {
		pub = broker.NewRabbit(url, 10000)
		log.Print("события: RabbitMQ")
	}
	defer pub.Close()

	h := hub.New(ctx, st, pub)
	addr := config.Get(cfg, "RUBEZH_ADDR", ":8095")
	srv := api.NewHTTPServer(addr, api.New(st, h, pub))
	go func() {
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shut)
	}()
	log.Printf("сервер слушает %s, Swagger UI по пути /swagger/index.html", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
