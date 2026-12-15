package handoff

import (
	"strings"
	"testing"

	"github.com/logicalsapien/sapien-cli/internal/session"
)

func TestBuild_emptySessionExplainsNoTranscript(t *testing.T) {
	t.Parallel()
	s := session.NewSession("/tmp/wd")
	got := Build(s, "claude", "", 10, 3000)
	if !strings.Contains(got, "Interactive PTY mode does not mirror nested CLI chat logs") {
		t.Fatalf("expected transcript explanation, got:\n%s", got)
	}
	if strings.Contains(got, "due to a rate limit") {
		t.Fatal("should not claim rate limit only")
	}
}

func TestBuild_withExchangeShowsConversation(t *testing.T) {
	t.Parallel()
	s := session.NewSession("/wd")
	s.Append(session.RoleUser, "fix the bug", "codex")
	got := Build(s, "claude", "", 10, 3000)
	if !strings.Contains(got, "fix the bug") {
		t.Fatalf("missing user content: %s", got)
	}
}

func TestBuild_usesLastCapturedQuestion(t *testing.T) {
	t.Parallel()
	s := session.NewSession("/wd")
	s.LastCapturedQuestion = "what is 10+5"
	got := Build(s, "claude", "", 10, 3000)
	if !strings.Contains(got, "what is 10+5") {
		t.Fatalf("missing captured question: %s", got)
	}
}

func TestBuild_compactionSummaryConsumed(t *testing.T) {
	t.Parallel()
	s := session.NewSession("/wd")
	s.CompactionSummary = "Brief recap bullets."
	got := Build(s, "codex", "", 10, 3000)
	if !strings.Contains(got, "Brief recap bullets.") || !strings.Contains(got, "PRIOR CLI EXPORT") {
		t.Fatalf("missing compaction block: %s", got)
	}
	if s.CompactionSummary != "" {
		t.Fatal("expected compaction summary cleared after Build")
	}
}

func TestPickBracketUserTask_prefersArithmeticOverVagueFollowup(t *testing.T) {
	t.Parallel()
	blob := strings.Join([]string{
		"[USER] please answer the arithmetic question",
		"[USER] what 10+3",
	}, "\n")
	if pickBracketUserTask(blob) != "what 10+3" {
		t.Fatalf("got %q", pickBracketUserTask(blob))
	}
}

func TestPickBracketUserTask_priorityLineFallback(t *testing.T) {
	t.Parallel()
	blob := `x
PRIORITY — Answer this first (prior agent stopped at quota): what 10+3
tail`
	if pickBracketUserTask(blob) != "what 10+3" {
		t.Fatalf("priority fallback, got %q", pickBracketUserTask(blob))
	}
}

func TestBuild_currentTaskSkipsInjectedHandoffExchange(t *testing.T) {
	t.Parallel()
	s := session.NewSession("/wd")
	s.Append(session.RoleUser, "=== SAPIEN SESSION HANDOFF ===\nPRIOR CLI EXPORT (attached by sapien — x)\n\n=== END HANDOFF ===", "claude")
	s.CompactionSummary = "(Claude extract)\n\n[USER] what 1+1\n"
	got := Build(s, "codex", "", 10, 3000)
	if !strings.Contains(got, "CURRENT TASK: what 1+1") {
		t.Fatalf("want compaction [USER] line as task, got:\n%s", got)
	}
}
