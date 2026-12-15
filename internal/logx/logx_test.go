package logx

import (
	"context"
	"log/slog"
	"os"
	"testing"
)

func TestNewInteractive_DefaultQuiet(t *testing.T) {
	if err := os.Unsetenv("SAPIEN_LOG_LEVEL"); err != nil {
		t.Fatal(err)
	}
	logger := NewInteractive()
	if logger.Enabled(context.Background(), slog.LevelWarn) {
		t.Fatal("expected warn disabled when SAPIEN_LOG_LEVEL unset")
	}
	if !logger.Enabled(context.Background(), slog.LevelError) {
		t.Fatal("expected error enabled")
	}
}

func TestNewInteractive_RespectsEnv(t *testing.T) {
	t.Setenv("SAPIEN_LOG_LEVEL", "debug")
	logger := NewInteractive()
	if !logger.Enabled(context.Background(), slog.LevelDebug) {
		t.Fatal("expected debug when SAPIEN_LOG_LEVEL=debug")
	}
}
