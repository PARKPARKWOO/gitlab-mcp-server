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
}

func Load() (*Config, error) {
	cfg := &Config{
		Addr:            getenv("MCP_ADDR", ":8080"),
		GitLabURL:       strings.TrimRight(getenv("GITLAB_URL", ""), "/"),
		LogLevel:        getenv("LOG_LEVEL", "info"),
		DocsURL:         getenv("DOCS_URL", ""),
		RateLimit:       getenvInt("RATE_LIMIT", 120),
		RateLimitWindow: getenvDuration("RATE_LIMIT_WINDOW", time.Minute),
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
