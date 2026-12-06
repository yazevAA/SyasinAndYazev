package api

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"rubezh/internal/proto"
)

func TestRegistrationRateLimited(t *testing.T) {
	e := newEnv(t)
	limited := 0
	for i := 0; i < 30; i++ {
		code := e.call(t, "POST", "/api/players", "", proto.RegisterRequest{Name: fmt.Sprintf("Игрок%d", i)}, nil)
		if code == http.StatusTooManyRequests {
			limited++
		}
	}
	if limited == 0 {
		t.Fatal("30 регистраций подряд с одного адреса должны упереться в ограничение")
	}
}

func TestGeneralRateLimit(t *testing.T) {
	e := newEnv(t)
	limited := 0
	for i := 0; i < 120; i++ {
		if e.call(t, "GET", "/api/health", "", nil, nil) == http.StatusTooManyRequests {
			limited++
		}
	}
	if limited == 0 {
		t.Fatal("120 запросов подряд должны упереться в ограничение")
	}
}

func TestBucketRefills(t *testing.T) {
	b := newLimiter(10, 2) // 10 в секунду, запас 2
	now := time.Now()
	if !b.allow("ip", now) || !b.allow("ip", now) || b.allow("ip", now) {
		t.Fatal("запас 2")
	}
	if !b.allow("ip", now.Add(150*time.Millisecond)) {
		t.Fatal("через 150 мс восстанавливается 1 запрос")
	}
	if !b.allow("другой", now) {
		t.Fatal("у каждого адреса свой запас")
	}
}
