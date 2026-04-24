package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr      string
	GitLabURL string
	LogLevel  string
	DocsURL   string

	// Rate limit: 사용자(토큰) 당 허용 요청 수 / 윈도우.
	// RateLimit <= 0 이면 비활성화.
	RateLimit       int
	RateLimitWindow time.Duration

	// TLS 옵션 (모두 선택 사항):
	// - CACertFile: 사내 CA 인증서 파일 경로. 시스템 trust store 에 추가로 합쳐진다.
	// - InsecureSkipVerify: 개발용. 프로덕션에서는 절대 사용 금지.
	CACertFile         string
	InsecureSkipVerify bool
}

func Load() (*Config, error) {
	cfg := &Config{
		Addr:            getenv("MCP_ADDR", ":8080"),
		GitLabURL:       strings.TrimRight(getenv("GITLAB_URL", ""), "/"),
		LogLevel:        getenv("LOG_LEVEL", "info"),
		DocsURL:         getenv("DOCS_URL", ""),
		RateLimit:          getenvInt("RATE_LIMIT", 120),
		RateLimitWindow:    getenvDuration("RATE_LIMIT_WINDOW", time.Minute),
		CACertFile:         getenv("GITLAB_CA_CERT", ""),
		InsecureSkipVerify: getenvBool("GITLAB_INSECURE_SKIP_VERIFY", false),
	}

	if cfg.GitLabURL == "" {
		return nil, fmt.Errorf("GITLAB_URL is required (e.g. https://gitlab.example.com)")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func getenvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}
