package pty_test

import (
	"bytes"
	"sync"
	"testing"

	libpty "github.com/logicalsapien/sapien-cli/internal/pty"
	"github.com/logicalsapien/sapien-cli/internal/ratelimit"
)

func TestTeeWriter_feedsScannerAndUnderlying(t *testing.T) {
	re, err := ratelimit.CompilePatterns([]string{"429"})
	if err != nil {
		t.Fatal(err)
	}
	var fired sync.Mutex
	var detected bool
	sc := ratelimit.NewScanner(re, func() {
		fired.Lock()
		detected = true
		fired.Unlock()
	})
	var buf bytes.Buffer
	tw := &libpty.TeeWriter{W: &buf, S: sc}
	if _, err := tw.Write([]byte("HTTP 429")); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "HTTP 429" || !detected {
		t.Fatalf("buf=%q detected=%v", buf.String(), detected)
	}
}
