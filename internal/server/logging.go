package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/PARKPARKWOO/gitlab-mcp-server/internal/auth"
)

// accessLogMiddleware 는 /mcp 요청마다 구조화 로그를 남긴다.
// 토큰 자체는 남기지 않고, 토큰 해시 prefix(user_key)만 기록해 멀티유저 트레이스를 가능하게 한다.
func accessLogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		var userKey string
		if token, ok := auth.Extract(r); ok {
			userKey = tokenKey(token)
		}

		next.ServeHTTP(rw, r)

		slog.InfoContext(r.Context(), "mcp request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rw.status,
			"duration_ms", time.Since(start).Milliseconds(),
			"user_key", userKey, // 토큰 해시의 prefix (로그 상관관계용)
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status  int
	written bool
}

func (r *statusRecorder) WriteHeader(code int) {
	if !r.written {
		r.status = code
		r.written = true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if !r.written {
		r.status = http.StatusOK
		r.written = true
	}
	return r.ResponseWriter.Write(b)
}

// Flush 는 MCP Streamable HTTP 의 SSE 출력을 위해 필요.
func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
