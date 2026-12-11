package handoff

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestHandoffDebugEnabled(t *testing.T) {
	t.Setenv("SAPIEN_HANDOFF_DEBUG", "")
	if HandoffDebugEnabled() {
		t.Fatal()
	}
	t.Setenv("SAPIEN_HANDOFF_DEBUG", "1")
	if !HandoffDebugEnabled() {
		t.Fatal()
	}
}

func TestLogInjectedHandoffPreview_writesStderrWhenEnabled(t *testing.T) {
	t.Setenv("SAPIEN_HANDOFF_DEBUG", "1")
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	LogInjectedHandoffPreview("codex", "hello world")
	_ = w.Close()
	os.Stderr = old
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	_ = r.Close()
	s := string(out)
	if !strings.Contains(s, "codex") || !strings.Contains(s, "hello") {
		t.Fatalf("stderr: %q", s)
	}
}
