package ratelimit_test

import (
	"testing"

	"github.com/logicalsapien/sapien-cli/internal/ratelimit"
)

func TestScannerDetectsPlainText(t *testing.T) {
	re, err := ratelimit.CompilePatterns([]string{"429", "rate limit"})
	if err != nil {
		t.Fatal(err)
	}
	var fired bool
	sc := ratelimit.NewScanner(re, func() { fired = true })
	if sc.Feed([]byte("ok")) {
		t.Fatal("unexpected detection")
	}
	if !sc.Feed([]byte("HTTP 429 Too Many")) || !fired {
		t.Fatal("expected 429 detection")
	}
}
