package session

import (
	"fmt"
	"strings"
	"time"
)

// ExportMarkdown renders session content as markdown for `session export`.
func ExportMarkdown(s *Session) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Session %s\n\n", s.ID)
	fmt.Fprintf(&b, "- **Started:** %s\n", s.StartedAt.UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "- **Updated:** %s\n", s.UpdatedAt.UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "- **Switches:** %d\n\n", s.SwitchCount)
	if s.WorkingDir != "" {
		fmt.Fprintf(&b, "**Working directory:** `%s`\n\n", s.WorkingDir)
	}
	for _, e := range s.Exchanges {
		fmt.Fprintf(&b, "## %s (%s / %s)\n\n%s\n\n", roleHeading(e.Role), e.Provider, e.Timestamp.UTC().Format(time.RFC3339), e.Content)
	}
	return b.String()
}

func roleHeading(r Role) string {
	switch r {
	case RoleUser:
		return "User"
	case RoleAssistant:
		return "Assistant"
	default:
		return string(r)
	}
}
