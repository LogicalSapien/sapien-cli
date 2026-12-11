package ratelimit

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	reTryAgainClock = regexp.MustCompile(`(?i)try\s+again\s+at\s+(\d{1,2}):(\d{2})\s*(AM|PM)\b`)
	reRFC3339Z      = regexp.MustCompile(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z`)
)

// ParseResetHint extracts a suggested cooldown end time from agent/API text (stdout/stderr or stripped PTY tail).
// Handles phrases like Codex/OpenAI: "try again at 4:04 PM" (interpreted in loc, default Local) and UTC RFC3339 timestamps.
func ParseResetHint(now time.Time, loc *time.Location, text string) (time.Time, bool) {
	if strings.TrimSpace(text) == "" {
		return time.Time{}, false
	}
	if loc == nil {
		loc = time.Local
	}
	text = strings.TrimSpace(text)

	if m := reRFC3339Z.FindString(text); m != "" {
		t, err := time.Parse(time.RFC3339, m)
		if err == nil && t.After(now.UTC()) && t.Sub(now.UTC()) < 8*24*time.Hour {
			return t.UTC(), true
		}
	}

	m := reTryAgainClock.FindStringSubmatch(text)
	if len(m) < 4 {
		return time.Time{}, false
	}
	hour, err1 := strconv.Atoi(m[1])
	min, err2 := strconv.Atoi(m[2])
	if err1 != nil || err2 != nil || hour < 1 || hour > 12 || min < 0 || min > 59 {
		return time.Time{}, false
	}
	ampm := strings.ToUpper(m[3])
	switch ampm {
	case "PM":
		if hour != 12 {
			hour += 12
		}
	case "AM":
		if hour == 12 {
			hour = 0
		}
	}

	ref := now.In(loc)
	y, mo, d := ref.Date()
	t := time.Date(y, mo, d, hour, min, 0, 0, loc)
	if !t.After(now.In(loc)) {
		t = t.Add(24 * time.Hour)
	}
	if t.Sub(now.In(loc)) > 8*24*time.Hour {
		return time.Time{}, false
	}
	return t.UTC(), true
}
