package providers

import (
	"testing"

	"github.com/logicalsapien/sapien-cli/internal/ratelimit"
)

func TestInteractivePTYPatterns_filtersShortTokens(t *testing.T) {
	t.Parallel()
	got := InteractivePTYPatterns("claude", []string{"429", "usage limit exceeded", "x"})
	want := []string{
		"You've hit your org's monthly usage limit",
		"You\u2019ve hit your org\u2019s monthly usage limit",
		"You've reached your",
		"You\u2019ve reached your",
		"usage limit exceeded",
		"upgrade to increase your usage limit",
		"monthly usage limit",
		"org's monthly usage limit",
	}
	// merged contributes only long phrase
	if len(got) < len(want) {
		t.Fatalf("got %#v", got)
	}
	seen := map[string]struct{}{}
	for _, s := range got {
		seen[s] = struct{}{}
	}
	for _, w := range want {
		if _, ok := seen[w]; !ok {
			t.Fatalf("missing %q in %#v", w, got)
		}
	}
	if _, ok := seen["429"]; ok {
		t.Fatal("short token 429 should not appear")
	}
}

func TestInteractivePTYPatterns_codexIncludesUsageLimitPhrase(t *testing.T) {
	t.Parallel()
	got := InteractivePTYPatterns("codex", nil)
	seen := map[string]struct{}{}
	for _, s := range got {
		seen[s] = struct{}{}
	}
	if _, ok := seen["You've hit your usage limit"]; !ok {
		t.Fatalf("missing codex builtin: %#v", got)
	}
}

func TestInteractivePTYPatterns_unicodeApostropheDetectedByScanner(t *testing.T) {
	t.Parallel()
	patterns, err := ratelimit.CompilePatterns(InteractivePTYPatterns("claude", nil))
	if err != nil {
		t.Fatal(err)
	}
	sc := ratelimit.NewScanner(patterns, func() {})
	text := []byte("prefix You\u2019ve hit your org\u2019s monthly usage limit suffix")
	if !sc.Feed(text) {
		t.Fatal("unicode apostrophe variant should trigger scanner")
	}
}

func TestInteractivePTYPatterns_providerNameCaseInsensitive(t *testing.T) {
	t.Parallel()
	a := InteractivePTYPatterns("claude", nil)
	b := InteractivePTYPatterns("Claude", nil)
	c := InteractivePTYPatterns("CLAUDE", nil)
	if len(a) != len(b) || len(a) != len(c) {
		t.Fatalf("case-sensitive builtin lookup: %d vs %d vs %d", len(a), len(b), len(c))
	}
}

func TestInteractivePhraseProviderKey_aliases(t *testing.T) {
	t.Parallel()
	if interactivePhraseProviderKey("Claude") != "claude" {
		t.Fatal()
	}
	if interactivePhraseProviderKey("claude-code") != "claude" {
		t.Fatal()
	}
	if interactivePhraseProviderKey("cursor") != "cursor-agent" {
		t.Fatal()
	}
}
