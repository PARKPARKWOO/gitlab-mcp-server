package logging

import (
	"log/slog"
	"os"
	"strings"
)

func Setup(level string) {
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: lvl,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// Authorization 헤더 등 민감 정보 마스킹 방어선
			if a.Key == "authorization" || a.Key == "Authorization" || a.Key == "token" {
				return slog.String(a.Key, "***")
			}
			return a
		},
	})
	slog.SetDefault(slog.New(handler))
}
