package handoff

import (
	"fmt"
	"os"
	"strings"
)

// HandoffDebugEnabled reports whether injected PTY handoff text should be echoed to stderr.
func HandoffDebugEnabled() bool {
	s := strings.ToLower(strings.TrimSpace(os.Getenv("SAPIEN_HANDOFF_DEBUG")))
	switch s {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// LogInjectedHandoffPreview writes the exact string pasted into the next PTY session as the opening user message.
// Large payloads are truncated unless SAPIEN_HANDOFF_DEBUG_FULL=1.
func LogInjectedHandoffPreview(toProvider, body string) {
	if !HandoffDebugEnabled() {
		return
	}
	max := 24000
	if strings.TrimSpace(os.Getenv("SAPIEN_HANDOFF_DEBUG_FULL")) == "1" {
		max = len(body)
	}
	truncNote := ""
	out := body
	if len(out) > max {
		truncNote = fmt.Sprintf(" (preview truncated: first %d of %d chars; set SAPIEN_HANDOFF_DEBUG_FULL=1 for full dump)", max, len(body))
		out = body[:max]
	}
	fmt.Fprintf(os.Stderr, "\n\x1b[35m[sapien]\x1b[0m Handoff debug → next PTY %s%s (%d chars)\n%s\n\x1b[35m[sapien]\x1b[0m — end handoff debug —\n\n",
		toProvider, truncNote, len(body), out)
}
