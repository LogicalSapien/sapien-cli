package transcripts

import (
	"strings"
	"testing"
)

func TestFilterClaude_keepsUserAssistantTurns(t *testing.T) {
	t.Parallel()
	raw := strings.Join([]string{
		`{"type":"last-prompt","leafUuid":"x"}`,
		`{"type":"user","message":{"role":"user","content":"whats 1+1"},"uuid":"u1"}`,
		`{"parentUuid":null,"attachment":{"type":"hook_success"},"type":"attachment"}`,
	}, "\n")
	got := FilterConversation("claude", raw)
	if !strings.Contains(got, "whats 1+1") {
		t.Fatalf("missing user text: %s", got)
	}
	if strings.Contains(got, "last-prompt") {
		t.Fatal("should omit metadata-only rows")
	}
}

func TestFilterCodex_keepsUserMessagesAndErrors(t *testing.T) {
	t.Parallel()
	raw := strings.Join([]string{
		`{"timestamp":"t","type":"session_meta","payload":{"id":"big"}}`,
		`{"type":"event_msg","payload":{"type":"user_message","message":"what answer?"}}`,
		`{"type":"event_msg","payload":{"type":"error","message":"usage limit exceeded"}}`,
	}, "\n")
	got := FilterConversation("codex", raw)
	if !strings.Contains(got, "what answer?") || !strings.Contains(got, "usage limit exceeded") {
		t.Fatalf("got %s", got)
	}
	if strings.Contains(got, "session_meta") {
		t.Fatal("session_meta should be stripped")
	}
}

func TestApplyRawTranscriptFilter_fullPreservesNoise(t *testing.T) {
	raw := `{"type":"session_meta","payload":true}`
	t.Setenv("SAPIEN_RAW_TRANSCRIPT_FILTER", "full")
	got := applyRawTranscriptFilter("codex", raw)
	if got != raw {
		t.Fatalf("want verbatim raw")
	}
}
