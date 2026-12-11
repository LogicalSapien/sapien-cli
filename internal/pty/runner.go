package pty

import (
	"errors"
)

// ErrInteractiveUnsupported is returned on platforms without PTY passthrough (e.g. Windows).
var ErrInteractiveUnsupported = errors.New("interactive PTY mode is not supported on this platform")

// Options configures a PTY-backed interactive provider process.
type Options struct {
	Path          string
	Args          []string
	Dir           string
	Env           []string
	Patterns      []string
	RateExitCodes []int

	// SwitchMenu configures stdin interception for an in-session provider switch (Unix PTY).
	SwitchMenu SwitchMenuOptions

	// StatusTTYLine when non-empty and SAPIEN_STATUS_BAR=tty, redraws a dim footer on /dev/tty (experimental; may conflict with full-screen TUIs).
	StatusTTYLine string
}

// SwitchMenuOptions configures the manual CLI switch hotkey menu.
// A zero value disables the menu (plain stdin copy).
type SwitchMenuOptions struct {
	// Hotkey is the raw byte that opens the switch menu (e.g. 0x1c Ctrl+\). 0 disables.
	Hotkey byte
	// Targets lists other interactive provider names (caller excludes current).
	Targets []string
}

// Result summarizes how the child exited from Sapien's perspective.
type Result struct {
	RateLimitDetected bool
	ExitCode          int
	// SwitchToProvider is set when the user chose another PTY provider from the hotkey menu (Unix).
	SwitchToProvider string
	// CapturedQuestionGuess is a short heuristic parse of the last ›/❯/> prompt line from stripped PTY output (interactive).
	CapturedQuestionGuess string
	// StrippedTail is ANSI-stripped PTY output retained for rate-limit parsing (e.g. "try again at 4:04 PM"); only set when RateLimitDetected (Unix).
	StrippedTail string
}
