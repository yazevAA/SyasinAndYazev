package store

import (
	"context"
	"os"
	"testing"
)

// Тест на настоящей базе: RUBEZH_TEST_PG=postgres://user:pass@host:port/db
func TestPostgresContract(t *testing.T) {
	dsn := os.Getenv("RUBEZH_TEST_PG")
	if dsn == "" {
		t.Skip("RUBEZH_TEST_PG не задан")
	}
	runContract(t, func(t *testing.T) Store {
		p, err := OpenPostgres(context.Background(), dsn)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(p.Close)
		return p
	})
	p, err := OpenPostgres(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	abortStaleContract(t, p)
}
