package logx

import (
	"log/slog"
	"os"
	"strings"
)

func LevelFromEnv() slog.Level {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SAPIEN_LOG_LEVEL"))) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelWarn
	}
}

func New() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: LevelFromEnv()}))
}

// NewInteractive returns a logger for interactive (TTY) runs so stderr stays quiet while nested TUIs own the screen.
// If SAPIEN_LOG_LEVEL is unset, only errors log; if set, LevelFromEnv applies.
func NewInteractive() *slog.Logger {
	var lvl slog.Level
	if _, ok := os.LookupEnv("SAPIEN_LOG_LEVEL"); ok {
		lvl = LevelFromEnv()
	} else {
		lvl = slog.LevelError
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: lvl}))
}
