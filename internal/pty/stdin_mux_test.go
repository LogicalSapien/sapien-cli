package pty

import (
	"bytes"
	"strings"
	"testing"
)

func TestReadSwitchChoice(t *testing.T) {
	t.Parallel()
	in := strings.NewReader("2")
	var stderr bytes.Buffer
	got := readSwitchChoice([]string{"alpha", "beta", "gamma"}, in, &stderr)
	if got != "beta" {
		t.Fatalf("got %q want beta", got)
	}
}

func TestReadSwitchChoice_cancel(t *testing.T) {
	t.Parallel()
	in := strings.NewReader("q")
	var stderr bytes.Buffer
	got := readSwitchChoice([]string{"a", "b"}, in, &stderr)
	if got != "" {
		t.Fatalf("got %q want empty", got)
	}
}

func TestSwitchHotkeyFromEnv(t *testing.T) {
	t.Setenv("SAPIEN_SWITCH_HOTKEY", "none")
	if v := switchHotkeyFromEnv(); v != 0 {
		t.Fatalf("got %d want 0", v)
	}
}

func TestSwitchHotkeyCtrlB(t *testing.T) {
	t.Setenv("SAPIEN_SWITCH_HOTKEY", "ctrl+b")
	if v := switchHotkeyFromEnv(); v != 0x02 {
		t.Fatalf("got %#x want 0x02", v)
	}
}
