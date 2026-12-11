package providers

import "strings"

// minInteractivePatternLen avoids matching short tokens like "429" inside terminal escape sequences.
const minInteractivePatternLen = 14

// interactiveBuiltinPhrases are provider-specific strings that appear in quota/limit UX (PTY output is ANSI-stripped before match).
var interactiveBuiltinPhrases = map[string][]string{
	"claude": {
		"You've hit your org's monthly usage limit",
		// Claude Code often renders curly apostrophe (U+2019) in TUIs; match ASCII + Unicode forms.
		"You\u2019ve hit your org\u2019s monthly usage limit",
		"You've reached your",
		"You\u2019ve reached your",
		"usage limit exceeded",
		"upgrade to increase your usage limit",
		// Stable substrings if Claude tweaks primary wording (still ≥ minInteractivePatternLen).
		"monthly usage limit",
		"org's monthly usage limit",
	},
	"codex": {
		"You've hit your usage limit",
		"You\u2019ve hit your usage limit",
		"You've hit your org's monthly usage limit",
		"You\u2019ve hit your org\u2019s monthly usage limit",
		"insufficient_quota",
		"rate_limit_exceeded",
		"usage limit exceeded",
	},
	"cursor-agent": {
		"rate limit exceeded",
		"quota exceeded",
		"usage limit exceeded",
		"resource exhausted",
	},
}

// interactivePhraseProviderKey maps config provider names to builtin phrase keys (YAML name casing and aliases).
func interactivePhraseProviderKey(providerName string) string {
	k := strings.ToLower(strings.TrimSpace(providerName))
	switch k {
	case "claude-code", "claude_code", "anthropic-claude":
		return "claude"
	case "cursor":
		return "cursor-agent"
	default:
		return k
	}
}

// InteractivePTYPatterns returns phrase-length–safe patterns for scanning interactive PTY stdout.
// Includes builtins per provider plus config patterns that are long enough (short tokens are dropped).
func InteractivePTYPatterns(providerName string, merged []string) []string {
	seen := map[string]struct{}{}
	var out []string
	add := func(s string) {
		s = strings.TrimSpace(s)
		if len(s) < minInteractivePatternLen {
			return
		}
		if _, ok := seen[s]; ok {
			return
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	key := interactivePhraseProviderKey(providerName)
	for _, s := range interactiveBuiltinPhrases[key] {
		add(s)
	}
	for _, s := range merged {
		add(s)
	}
	return out
}
