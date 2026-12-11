package ratelimit

import (
	"testing"
	"time"
)

func TestParseResetHint_tryAgainAtPM(t *testing.T) {
	loc := time.Local
	// Fixed "now" afternoon so 4:04 PM same day is in the future
	now := time.Date(2026, 4, 28, 15, 0, 0, 0, loc)
	text := `something
You've hit your usage limit. To get more access now, send a request to your admin or try again at 4:04 PM.
`
	got, ok := ParseResetHint(now, loc, text)
	if !ok {
		t.Fatal("expected parse ok")
	}
	wantLocal := time.Date(2026, 4, 28, 16, 4, 0, 0, loc)
	if !got.Equal(wantLocal.UTC()) {
		t.Fatalf("got %v want %v", got, wantLocal.UTC())
	}
}

func TestParseResetHint_tryAgainRollsToNextDay(t *testing.T) {
	loc := time.Local
	now := time.Date(2026, 4, 28, 17, 0, 0, 0, loc)
	text := `try again at 4:04 PM`
	got, ok := ParseResetHint(now, loc, text)
	if !ok {
		t.Fatal("expected parse ok")
	}
	wantLocal := time.Date(2026, 4, 29, 16, 4, 0, 0, loc)
	if !got.Equal(wantLocal.UTC()) {
		t.Fatalf("got %v want %v", got, wantLocal.UTC())
	}
}

func TestParseResetHint_RFC3339(t *testing.T) {
	now := time.Date(2026, 4, 28, 12, 0, 0, 0, time.UTC)
	text := `{"error":"rate_limited","until":"2026-04-28T14:30:00Z"}`
	got, ok := ParseResetHint(now, time.UTC, text)
	if !ok {
		t.Fatal("expected parse ok")
	}
	want := time.Date(2026, 4, 28, 14, 30, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
