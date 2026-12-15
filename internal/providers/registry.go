package providers

import (
	"sort"

	"github.com/logicalsapien/sapien-cli/internal/config"
)

var builtins = map[string][]string{
	"claude": {
		"rate limit",
		"usage limit",
		"you've reached",
		"429",
		"claude.ai/settings",
	},
	"codex": {
		"rate_limit_exceeded",
		"quota exceeded",
		"429",
		"insufficient_quota",
	},
	"cursor-agent": {
		"limit reached",
		"rate limited",
		"quota",
	},
	"gemini": {
		"RESOURCE_EXHAUSTED",
		"quota exceeded",
		"429",
	},
}

func builtinPatternsFor(name string) []string {
	if p, ok := builtins[name]; ok {
		return p
	}
	// Alias: some configs use name "cursor" with command "agent"
	if name == "cursor" {
		return builtins["cursor-agent"]
	}
	return nil
}

func mergePatterns(name string, cfg []string) []string {
	seen := map[string]struct{}{}
	var out []string
	add := func(s string) {
		if s == "" {
			return
		}
		if _, ok := seen[s]; ok {
			return
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	for _, p := range builtinPatternsFor(name) {
		add(p)
	}
	for _, p := range cfg {
		add(p)
	}
	return out
}

// FromConfig builds ordered provider adapters for enabled entries.
func FromConfig(cfg *config.Root) []Provider {
	type pair struct {
		prio int
		p    Provider
	}
	var pairs []pair
	maxHist := cfg.Session.MaxHistoryExchanges
	maxTok := cfg.Session.MaxHandoffTokens
	for _, def := range cfg.Providers {
		if !def.Enabled {
			continue
		}
		merged := mergePatterns(def.Name, def.RateLimitPatterns)
		ad := NewAdapter(def, merged, maxHist, maxTok)
		pr := def.Priority
		if pr == 0 {
			pr = 999
		}
		pairs = append(pairs, pair{prio: pr, p: ad})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].prio != pairs[j].prio {
			return pairs[i].prio < pairs[j].prio
		}
		return pairs[i].p.Name() < pairs[j].p.Name()
	})
	out := make([]Provider, 0, len(pairs))
	for _, x := range pairs {
		out = append(out, x.p)
	}
	return out
}
