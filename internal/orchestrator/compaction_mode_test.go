package orchestrator

import (
	"testing"
)

func TestTranscriptHandoffMode_env(t *testing.T) {
	t.Run("defaultDistill", func(t *testing.T) {
		t.Setenv("SAPIEN_TRANSCRIPT_HANDOFF", "")
		if got := transcriptHandoffMode(); got != "distill" {
			t.Fatalf("default want distill, got %q", got)
		}
	})
	t.Run("raw", func(t *testing.T) {
		t.Setenv("SAPIEN_TRANSCRIPT_HANDOFF", "RAW")
		if got := transcriptHandoffMode(); got != "raw" {
			t.Fatalf("got %q", got)
		}
	})
	t.Run("off", func(t *testing.T) {
		t.Setenv("SAPIEN_TRANSCRIPT_HANDOFF", "off")
		if got := transcriptHandoffMode(); got != "off" {
			t.Fatalf("got %q", got)
		}
	})
}
