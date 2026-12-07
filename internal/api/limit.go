package api

import (
	"context"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// limiter — ограничение частоты запросов по адресу клиента (ведро с жетонами).
type limiter struct {
	mu      sync.Mutex
	rate    float64 // жетонов в секунду
	burst   float64
	buckets map[string]*bucket
}

type bucket struct {
	tokens float64
	last   time.Time
}

func newLimiter(perSec float64, burst int) *limiter {
	return &limiter{rate: perSec, burst: float64(burst), buckets: map[string]*bucket{}}
}

// allow тратит жетон адреса key, если он есть.
func (l *limiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) > 10000 { // не даём таблице расти бесконечно
			for k, v := range l.buckets {
				if now.Sub(v.last) > time.Minute {
					delete(l.buckets, k)
				}
			}
		}
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	b.tokens = min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.rate)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// wait ждёт свободный жетон (ключ общий); false, если ctx отменён.
func (l *limiter) wait(ctx context.Context) bool {
	step := time.Duration(float64(time.Second) / l.rate)
	for !l.allow("", time.Now()) {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(step):
		}
	}
	return true
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// limitKey возвращает ключ ограничения: токен игрока, если он есть, иначе адрес.
// За пробросом портов Windows все внешние клиенты видны с одного адреса,
// поэтому запросы с токеном считаются по игроку, а анонимные получают общий, более щедрый запас.
func limitKey(r *http.Request) (key string, anonymous bool) {
	tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if tok == "" {
		tok = r.URL.Query().Get("token")
	}
	if tok != "" {
		return "t:" + tok, false
	}
	return "ip:" + clientIP(r), true
}

// rateLimit ограничивает все запросы и отдельно, строже, регистрацию игроков.
func rateLimit(next http.Handler) http.Handler {
	player := newLimiter(30, 60) // 30 запросов в секунду, запас 60
	anon := newLimiter(100, 200) // анонимные запросы (лобби, рейтинг, health)
	// за пробросом портов Windows все внешние клиенты видны с одного адреса,
	// поэтому лимит регистраций с запасом на целую группу игроков
	register := newLimiter(30.0/60, 20) // 30 регистраций в минуту, запас 20
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key, anonymous := limitKey(r)
		now := time.Now()
		lim := player
		if anonymous {
			lim = anon
		}
		if !lim.allow(key, now) || (r.Method == http.MethodPost && r.URL.Path == "/api/players" && !register.allow(clientIP(r), now)) {
			w.Header().Set("Retry-After", "60")
			writeErr(w, http.StatusTooManyRequests, "слишком много запросов, подождите")
			return
		}
		next.ServeHTTP(w, r)
	})
}
