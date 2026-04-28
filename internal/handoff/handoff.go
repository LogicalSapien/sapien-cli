package handoff

import (
	"fmt"
	"strings"

	"github.com/logicalsapien/sapien-cli/internal/session"
)

// Build renders the PRD §10 handoff prompt for injection into the next provider.
func Build(sess *session.Session, previousProvider, newPrompt string, maxExchanges, maxTokens int) string {
	wd := ""
	if sess != nil {
		wd = sess.WorkingDir
	}
	var exchanges []session.Exchange
	if sess != nil {
		exchanges = session.TrimForHandoff(sess, maxExchanges, maxTokens)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "=== SAPIEN SESSION HANDOFF ===\n")
	fmt.Fprintf(&b, "You are continuing a coding session that was handed off from %s due to a rate limit.\n\n", previousProvider)
	fmt.Fprintf(&b, "WORKING DIRECTORY: %s\n\n", wd)
	fmt.Fprintf(&b, "RECENT CONVERSATION (last %d exchanges):\n", len(exchanges))
	for _, e := range exchanges {
		fmt.Fprintf(&b, "[%s] %s\n---\n", strings.ToUpper(string(e.Role)), e.Content)
	}
	fmt.Fprintf(&b, "\nFILES MODIFIED IN THIS SESSION:\n")
	if sess != nil {
		for _, f := range sess.ModifiedFiles {
			fmt.Fprintf(&b, "- %s\n", f)
		}
	}
	lastUser := lastUserMessage(sess)
	fmt.Fprintf(&b, "\nCURRENT TASK: %s\n\n", coalesce(newPrompt, lastUser))
	fmt.Fprintf(&b, "Please continue where the previous assistant left off. Do not repeat completed work.\n=== END HANDOFF ===\n")
	return b.String()
}

func coalesce(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func lastUserMessage(s *session.Session) string {
	if s == nil {
		return ""
	}
	for i := len(s.Exchanges) - 1; i >= 0; i-- {
		if s.Exchanges[i].Role == session.RoleUser {
			return s.Exchanges[i].Content
		}
	}
	return ""
}
