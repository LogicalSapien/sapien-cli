package pty

import (
	"fmt"
	"os"
	"strings"
)

// parseSwitchHotkeyString resolves SAPIEN_SWITCH_HOTKEY for documentation and the PTY runner.
func parseSwitchHotkeyString(env string) byte {
	s := strings.TrimSpace(strings.ToLower(env))
	switch s {
	case "", "default":
		return 0x1c // Ctrl+\
	case "none", "off", "disable", "0":
		return 0
	case "ctrl+\\", "ctrl+backslash", "ctrl+|", "^\\":
		return 0x1c
	case "ctrl+b", "^b":
		return 0x02
	case "ctrl+g", "^g":
		return 0x07
	case "ctrl+]", "^]":
		return 0x1d
	case "ctrl+^", "ctrl+6", "^6":
		return 0x1e
	}
	if len(s) == 1 {
		c := s[0]
		if c < 0x20 || c == 0x7f {
			return c
		}
	}
	return 0x1c
}

func switchHotkeyFromEnv() byte {
	return parseSwitchHotkeyString(os.Getenv("SAPIEN_SWITCH_HOTKEY"))
}

// DescribeSwitchHotkey reports how SAPIEN_SWITCH_HOTKEY resolves (for hints and docs).
func DescribeSwitchHotkey() string {
	b := switchHotkeyFromEnv()
	if b == 0 {
		return "disabled (SAPIEN_SWITCH_HOTKEY=none)"
	}
	return fmt.Sprintf("%s [0x%02x]", humanCtrl(b), b)
}

func humanCtrl(b byte) string {
	switch b {
	case 0x1c:
		return "Ctrl+Backslash"
	case 0x02:
		return "Ctrl+B"
	case 0x1d:
		return "Ctrl+]"
	case 0x1e:
		return "Ctrl+^"
	case 0x07:
		return "Ctrl+G"
	default:
		return fmt.Sprintf("Ctrl-0x%02x", b)
	}
}
