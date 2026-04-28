package session_test

import (
	"strings"
	"testing"
	"time"

	"github.com/logicalsapien/sapien-cli/internal/session"
)

func TestTrimForHandoff_TruncatesTail(t *testing.T) {
	s := session.NewSession("/tmp")
	for i := 0; i < 5; i++ {
		s.Append(session.RoleUser, strings.Repeat("a", 100), "claude")
		s.Append(session.RoleAssistant, strings.Repeat("b", 100), "claude")
	}
	out := session.TrimForHandoff(s, 4, 10_000)
	if len(out) != 4 {
		t.Fatalf("want 4 exchanges kept, got %d", len(out))
	}
}

func TestTrimForHandoff_FoldsWhenHuge(t *testing.T) {
	s := session.NewSession("/wd")
	s.Append(session.RoleUser, strings.Repeat("x", 8000), "p")
	s.Append(session.RoleAssistant, "done", "p")
	out := session.TrimForHandoff(s, 10, 500)
	if len(out) < 1 {
		t.Fatal("expected output")
	}
	if !strings.Contains(out[0].Content, "Earlier in this session") && len(out) > 1 {
		t.Fatalf("expected fold: %#v", out)
	}
}

func TestSessionAppendSetsTimestamps(t *testing.T) {
	s := session.NewSession("")
	s.Append(session.RoleUser, "hi", "claude")
	if len(s.Exchanges) != 1 || s.Exchanges[0].Timestamp.IsZero() {
		t.Fatal("timestamp missing")
	}
	if s.Exchanges[0].Timestamp.After(time.Now().Add(time.Minute)) {
		t.Fatal("clock skew")
	}
}
