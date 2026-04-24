package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/auth"
)

// tokenBucket 은 토큰별 간단한 고정 윈도우 레이트 리미터.
// 분산 배포 시에는 프록시(Caddy/nginx) 단의 rate limit 을 추가로 쓸 것.
type tokenBucket struct {
	mu      sync.Mutex
	windows map[string]*bucket
	limit   int
	window  time.Duration
}

type bucket struct {
	count     int
	resetAt   time.Time
}

func newTokenBucket(limit int, window time.Duration) *tokenBucket {
	return &tokenBucket{
		windows: make(map[string]*bucket),
		limit:   limit,
		window:  window,
	}
}

// allow 는 key 에 대해 이번 요청을 허용할지 판단한다.
func (t *tokenBucket) allow(key string) (bool, time.Duration) {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()
	b, ok := t.windows[key]
	if !ok || now.After(b.resetAt) {
		t.windows[key] = &bucket{count: 1, resetAt: now.Add(t.window)}
		return true, 0
	}
	if b.count >= t.limit {
		return false, time.Until(b.resetAt)
	}
	b.count++
	return true, 0
}

// sweep 은 주기적으로 만료된 윈도우를 정리한다. 호출 측에서 go 루틴으로 돌린다.
func (t *tokenBucket) sweep(stop <-chan struct{}) {
	ticker := time.NewTicker(t.window)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case now := <-ticker.C:
			t.mu.Lock()
			for k, b := range t.windows {
				if now.After(b.resetAt) {
					delete(t.windows, k)
				}
			}
			t.mu.Unlock()
		}
	}
}

// tokenKey 는 토큰을 직접 키로 쓰지 않고 해시로 변환한다(메모리 맵에 토큰이 남지 않도록).
func tokenKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:8]) // 상위 8바이트면 충돌 무시 가능
}

// rateLimitMiddleware 는 /mcp 에 들어오는 요청을 토큰별로 제한한다.
// limit 이 0 이하면 비활성화.
func rateLimitMiddleware(limit int, window time.Duration, next http.Handler) http.Handler {
	if limit <= 0 {
		return next
	}
	tb := newTokenBucket(limit, window)
	// 애플리케이션 수명 동안 sweep 을 돌려야 하지만 서버 종료 훅은 생략.
	// 최대 메모리는 "유니크 토큰 수 * 수십바이트" 로 충분히 작다.
	go tb.sweep(make(chan struct{}))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := auth.Extract(r)
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		allowed, retryAfter := tb.allow(tokenKey(token))
		if !allowed {
			w.Header().Set("Retry-After", retryAfterSeconds(retryAfter))
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error":       "rate_limited",
				"retry_after": retryAfter.Round(time.Second).Seconds(),
				"message":     "요청이 많습니다. 잠시 후 다시 시도하세요.",
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func retryAfterSeconds(d time.Duration) string {
	secs := int(d.Round(time.Second).Seconds())
	if secs < 1 {
		secs = 1
	}
	return jsonNumber(secs)
}

func jsonNumber(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
