package handoff

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/logicalsapien/sapien-cli/internal/capture"
	"github.com/logicalsapien/sapien-cli/internal/session"
)

// priorityTaskLineRE captures the concrete ask from a prior handoff block when [USER] lines are missing or noisy.
var priorityTaskLineRE = regexp.MustCompile(`(?m)PRIORITY — Answer this first \(prior agent stopped at quota\):\s*(.+)\s*$`)

// Build renders the handoff prompt injected into the next provider after a switch.
func Build(sess *session.Session, previousProvider, newPrompt string, maxExchanges, maxTokens int) string {
	wd := ""
	if sess != nil {
		wd = sess.WorkingDir
	}
	compactionSnap := ""
	if sess != nil {
		compactionSnap = strings.TrimSpace(sess.CompactionSummary)
	}
	var exchanges []session.Exchange
	if sess != nil {
		exchanges = session.TrimForHandoff(sess, maxExchanges, maxTokens)
	}
	taskHint := pickCurrentTask(sess, newPrompt, compactionSnap)

	var b strings.Builder
	fmt.Fprintf(&b, "=== SAPIEN SESSION HANDOFF ===\n")
	fmt.Fprintf(&b, "You are continuing after switching away from %s.\n\n", previousProvider)
	if th := strings.TrimSpace(taskHint); th != "" {
		fmt.Fprintf(&b, "PRIORITY — Answer this first (prior agent stopped at quota): %s\n\n", th)
	} else {
		fmt.Fprintf(&b, "PRIORITY — Infer the user's goal from PRIOR CLI EXPORT below (prior agent stopped at quota).\n\n")
	}
	fmt.Fprintf(&b, "NOTE: Nested PTY agents do not share the host Cursor/Composer chat — treat everything below as your prior context.\n\n")
	fmt.Fprintf(&b, "WORKING DIRECTORY: %s\n\n", wd)

	if sess != nil && compactionSnap != "" {
		fmt.Fprintf(&b, "PRIOR CLI EXPORT (attached by sapien — raw transcript and/or distill summary depending on settings):\n%s\n\n", compactionSnap)
		sess.CompactionSummary = ""
	}

	if len(exchanges) == 0 {
		fmt.Fprintf(&b, "TRANSCRIPT IN THIS SESSION FILE: (none)\n\n")
		fmt.Fprintf(&b, "IMPORTANT: Interactive PTY mode does not mirror nested CLI chat logs. "+
			"CURRENT TASK below may include a short auto-captured line parsed from the last visible › / ❯ / > prompt in stripped PTY output (best-effort, capped); otherwise ask the user to restate.\n\n")
	} else {
		fmt.Fprintf(&b, "RECENT CONVERSATION (last %d exchanges):\n", len(exchanges))
		for _, e := range exchanges {
			fmt.Fprintf(&b, "[%s] %s\n---\n", strings.ToUpper(string(e.Role)), e.Content)
		}
		fmt.Fprintf(&b, "\n")
	}

	fmt.Fprintf(&b, "FILES MODIFIED IN THIS SESSION:\n")
	if sess != nil {
		for _, f := range sess.ModifiedFiles {
			fmt.Fprintf(&b, "- %s\n", f)
		}
	}
	task := taskHint
	if task == "" && len(exchanges) == 0 {
		task = "(No prior task text recorded by sapien — ask the user to briefly restate what they need.)"
	} else if task == "" {
		task = "(See conversation above.)"
	}
	fmt.Fprintf(&b, "\nCURRENT TASK: %s\n\n", task)

	if len(exchanges) == 0 {
		fmt.Fprintf(&b, "Ask briefly what they need if context is missing before diving into tools.\n=== END HANDOFF ===\n")
	} else {
		fmt.Fprintf(&b, "Please continue where the previous assistant left off. Do not repeat completed work.\n=== END HANDOFF ===\n")
	}
	return b.String()
}

func pickCurrentTask(sess *session.Session, newPrompt, compactionSnap string) string {
	if t := strings.TrimSpace(newPrompt); t != "" {
		return t
	}
	blob := mergedUserBracketSources(sess, compactionSnap)
	if t := pickBracketUserTask(blob); t != "" {
		return t
	}
	if sess == nil {
		return ""
	}
	for i := len(sess.Exchanges) - 1; i >= 0; i-- {
		e := sess.Exchanges[i]
		if e.Role != session.RoleUser {
			continue
		}
		c := strings.TrimSpace(e.Content)
		if c == "" || isInjectedHandoffBlob(c) {
			continue
		}
		return c
	}
	if q := strings.TrimSpace(sess.LastCapturedQuestion); q != "" && !capture.IsPromptNoise(q) {
		return q
	}
	return ""
}

// mergedUserBracketSources puts pasted session exchanges *before* the newest export so we scan older
// [USER] lines (e.g. "what 10+3") before the latest agent's vague follow-up ("please answer…") in compactionSnap.
func mergedUserBracketSources(sess *session.Session, compactionSnap string) string {
	var b strings.Builder
	if sess != nil {
		for _, e := range sess.Exchanges {
			if e.Role == session.RoleUser {
				b.WriteString(e.Content)
				b.WriteByte('\n')
			}
		}
	}
	b.WriteString(compactionSnap)
	b.WriteByte('\n')
	return b.String()
}

// pickBracketUserTask prefers the first [USER] line with digits/operators; then embedded PRIORITY lines from
// prior rotations; else the last bare [USER] line seen.
func pickBracketUserTask(blob string) string {
	var last string
	for _, line := range strings.Split(blob, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "[USER]") {
			continue
		}
		u := strings.TrimSpace(strings.TrimPrefix(line, "[USER]"))
		last = u
		if hasArithmeticCue(u) {
			return u
		}
	}
	for _, m := range priorityTaskLineRE.FindAllStringSubmatch(blob, -1) {
		if len(m) < 2 {
			continue
		}
		t := strings.TrimSpace(m[1])
		if hasArithmeticCue(t) {
			return t
		}
	}
	return last
}

func hasArithmeticCue(s string) bool {
	s = strings.TrimSpace(s)
	for _, r := range s {
		if unicode.IsDigit(r) {
			return true
		}
	}
	return strings.ContainsAny(s, "+-*/×÷^")
}

func isInjectedHandoffBlob(c string) bool {
	c = strings.TrimSpace(c)
	if strings.HasPrefix(c, "=== SAPIEN SESSION HANDOFF ===") {
		return true
	}
	return strings.Contains(c, "PRIOR CLI EXPORT (attached by sapien") && strings.Contains(c, "=== END HANDOFF ===")
}
