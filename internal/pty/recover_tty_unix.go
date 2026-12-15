//go:build !windows

package pty

import (
	"io"
	"os"
)

// RecoverTTY emits best-effort ANSI sequences so the terminal emulator drops modes nested TUIs
// often leave enabled (alternate screen, bracketed paste, focus events, kitty keyboard / modifyOtherKeys).
// Call only after stdin line discipline is restored (e.g. immediately after term.Restore).
func RecoverTTY(w io.Writer) {
	if w == nil {
		return
	}
	// Notes:
	// - ?25h   cursor visible
	// - ?1049l main screen (leave alternate buffer)
	// - ?2004l bracketed paste off
	// - ?1004l focus reporting off
	// - >4;0m  modifyOtherKeys off (reduces stray CSI like ";5;99~" leaking into the shell)
	// - <u     kitty keyboard protocol stack pop (best-effort; harmless if unsupported)
	_, _ = io.WriteString(w, "\x1b[?25h\x1b[?1049l\x1b[?2004l\x1b[?1004l\x1b[>4;0m\x1b[<u")
}

// RecoverTerminal writes recovery sequences to stdout, stderr, and /dev/tty when possible so the
// controlling terminal resets even if stdout/stderr were tweaked during the session.
func RecoverTerminal() {
	RecoverTTY(os.Stdout)
	RecoverTTY(os.Stderr)
	f, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if err != nil {
		return
	}
	defer f.Close()
	RecoverTTY(f)
}
