package pty

import "testing"

func TestParseSwitchHotkeyString_ctrlG(t *testing.T) {
	t.Parallel()
	if parseSwitchHotkeyString("ctrl+g") != 0x07 {
		t.Fatal("want BEL")
	}
	if parseSwitchHotkeyString("^g") != 0x07 {
		t.Fatal("want BEL")
	}
}
