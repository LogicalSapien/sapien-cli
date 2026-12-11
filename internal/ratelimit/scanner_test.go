package ratelimit_test

import (
	"strings"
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

func TestScanner_quotaPhraseSurvivesTrailingRedrawStorm(t *testing.T) {
	msg := "You've hit your org's monthly usage limit"
	re, err := ratelimit.CompilePatterns([]string{msg})
	if err != nil {
		t.Fatal(err)
	}
	trailing := strings.Repeat("z", 32000)
	var fired bool
	sc := ratelimit.NewScanner(re, func() { fired = true })
	if !sc.Feed([]byte(msg+trailing)) || !fired {
		t.Fatal("expected detection when phrase is followed by large trailing noise within tail window")
	}
}

func TestScanner_smallTailScrollsPhraseAway(t *testing.T) {
	t.Setenv("SAPIEN_RATELIMIT_TAIL_BYTES", "4096")
	msg := "You've hit your org's monthly usage limit"
	re, err := ratelimit.CompilePatterns([]string{msg})
	if err != nil {
		t.Fatal(err)
	}
	trailing := strings.Repeat("z", 32000)
	var fired bool
	sc := ratelimit.NewScanner(re, func() { fired = true })
	if sc.Feed([]byte(msg+trailing)) || fired {
		t.Fatal("expected no detection when tail window forces quota phrase off the left edge")
	}
}
