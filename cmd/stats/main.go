// Команда stats — сервис статистики: потребитель RabbitMQ, рейтинг Эло, журналы партий.
//
// Настройки (файл -config КЛЮЧ=ЗНАЧЕНИЕ или окружение):
//
//	DATABASE_URL  PostgreSQL (обязательно)
//	AMQP_URL      RabbitMQ (обязательно)
//	JOURNAL_DIR   папка журналов, по умолчанию ./journals
//	WORKERS       число воркеров, по умолчанию 4
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"rubezh/internal/broker"
	"rubezh/internal/config"
	"rubezh/internal/stats"
	"rubezh/internal/store"
)

func main() {
	cfgPath := flag.String("config", "stats.env", "файл настроек КЛЮЧ=ЗНАЧЕНИЕ")
	flag.Parse()
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	dsn, url := config.Get(cfg, "DATABASE_URL", ""), config.Get(cfg, "AMQP_URL", "")
	if dsn == "" || url == "" {
		log.Fatal("нужны DATABASE_URL и AMQP_URL")
	}
	workers, _ := strconv.Atoi(config.Get(cfg, "WORKERS", "4"))
	if workers < 1 {
		workers = 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var st *store.Postgres
	for i := 0; ; i++ {
		st, err = store.OpenPostgres(ctx, dsn)
		if err == nil || i >= 30 || ctx.Err() != nil {
			break
		}
		log.Printf("база недоступна (%v), повтор", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("база: %v", err)
	}
	defer st.Close()
	j := stats.NewJournal(config.Get(cfg, "JOURNAL_DIR", "journals"))
	log.Printf("статистика: читаю %s, воркеров %d", broker.Exchange, workers)
	broker.Consume(ctx, url, "rubezh.stats", []string{"game.*"}, workers, stats.Handler(st, j))
}
