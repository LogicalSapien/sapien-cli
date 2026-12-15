package livestatus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/logicalsapien/sapien-cli/internal/state"
)

func TestFormatOneLine(t *testing.T) {
	t.Parallel()
	s := Snapshot{
		Phase:             "pty",
		ActivePTYProvider: "codex",
		TranscriptHandoff: "distill",
		SwitchHotkey:      "Ctrl+B [0x02]",
		LimitedProviders: []LimitedRow{
			{Name: "codex", RetryIn: "~26m0s"},
		},
	}
	got := FormatOneLine(s)
	if !strings.Contains(got, "PTY:codex") || !strings.Contains(got, "handoff:distill") {
		t.Fatalf("unexpected: %q", got)
	}
}

func TestWritePTY_skipsWhenHUDOff(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SAPIEN_DATA_DIR", dir)
	t.Setenv("SAPIEN_HUD", "0")
	st := state.NewStore(filepath.Join(dir, "state.json"))
	if err := WritePTY(st, "codex", "/tmp"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "live-status.json")); !os.IsNotExist(err) {
		t.Fatal("expected no json when HUD off")
	}
}

func TestTTYBarLine_prefix(t *testing.T) {
	t.Parallel()
	st := state.NewStore("")
	got := TTYBarLine(st, "codex", "/home/u/proj")
	if !strings.HasPrefix(got, "● PTY:codex") {
		t.Fatalf("unexpected %q", got)
	}
}
