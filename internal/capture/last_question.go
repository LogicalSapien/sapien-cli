package capture

import (
	"regexp"
	"strings"
	"unicode"
)

const maxAutoPromptLen = 512

var (
	reCodexPrompt  = regexp.MustCompile(`^\s*›\s*(.+)$`)
	reClaudePrompt = regexp.MustCompile(`^\s*❯\s*(.+)$`)
	reGT           = regexp.MustCompile(`^\s*>\s*(.+)$`)
	reYesTrustMenu = regexp.MustCompile(`^\d+\.[yY]es[,]?[iI]`)
)

// ExtractLastLikelyPrompt finds the last line that looks like user input after a CLI prompt marker (Codex ›, Claude ❯, or >).
// Output should be ANSI-stripped text from PTY (caller feeds rolling tail). Empty when none found.
func ExtractLastLikelyPrompt(stripped string) string {
	stripped = strings.TrimSpace(stripped)
	if stripped == "" {
		return ""
	}
	lines := strings.Split(stripped, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" || isNoiseLine(line) {
			continue
		}
		for _, re := range []*regexp.Regexp{reCodexPrompt, reClaudePrompt, reGT} {
			if m := re.FindStringSubmatch(line); len(m) > 1 {
				q := strings.TrimSpace(m[1])
				if plausibleUserPrompt(q) {
					return truncate(q, maxAutoPromptLen)
				}
			}
		}
	}
	return ""
}

func isNoiseLine(line string) bool {
	if strings.HasPrefix(line, "──") || strings.HasPrefix(line, "━━") || strings.HasPrefix(line, "╭") || strings.HasPrefix(line, "╰") {
		return true
	}
	if strings.Contains(line, "http://") || strings.Contains(line, "https://") {
		return len(line) > 120 && strings.HasPrefix(line, "http")
	}
	return false
}

func plausibleUserPrompt(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) < 2 {
		return false
	}
	if isPromptNoise(s) {
		return false
	}
	alnum := 0
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			alnum++
		}
	}
	return alnum >= 2
}

// IsPromptNoise matches UI chrome sometimes captured after the › / ❯ / > marker (trust-folder menus,
// numbered confirmations, etc.) — not real user intent for handoff.
func IsPromptNoise(s string) bool { return isPromptNoise(s) }

func isPromptNoise(s string) bool {
	t := strings.TrimSpace(strings.ToLower(s))
	if t == "" {
		return true
	}
	if strings.Contains(t, "trustthisfolder") || strings.Contains(t, "trust this folder") {
		return true
	}
	if strings.Contains(t, "dont trust") || strings.Contains(t, "don't trust") {
		return true
	}
	// Numbered confirmation rows like "1. Yes, I trust..." collapsed without spaces in logs.
	if reYesTrustMenu.MatchString(strings.TrimSpace(s)) {
		return true
	}
	return false
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max]) + "…"
}
