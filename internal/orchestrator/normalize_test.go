package orchestrator

import (
	"testing"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/providers"
)

func TestNormalizeProviderFlag_agentAlias(t *testing.T) {
	t.Parallel()
	cfg := &config.Root{
		Providers: []config.Provider{
			{Name: "cursor-agent", Enabled: true, Command: "agent"},
			{Name: "claude", Enabled: true, Command: "claude"},
		},
	}
	list := []providers.Provider{
		&stubProv{name: "claude", prio: 1},
		&stubProv{name: "cursor-agent", prio: 2},
	}
	got := normalizeProviderFlag(cfg, list, "agent")
	if got != "cursor-agent" {
		t.Fatalf("got %q want cursor-agent", got)
	}
}

func TestNormalizeProviderFlag_agentAlias_nameAgent(t *testing.T) {
	t.Parallel()
	cfg := &config.Root{
		Providers: []config.Provider{
			{Name: "agent", Enabled: true, Command: "cursor"},
			{Name: "claude", Enabled: true, Command: "claude"},
		},
	}
	list := []providers.Provider{
		&stubProv{name: "claude", prio: 1},
		&stubProv{name: "agent", prio: 2},
	}
	got := normalizeProviderFlag(cfg, list, "agent")
	if got != "agent" {
		t.Fatalf("got %q want agent", got)
	}
}

func TestNormalizeProviderFlag_agentAlias_legacyCursorAgentNameWithoutCommandAgent(t *testing.T) {
	t.Parallel()
	cfg := &config.Root{
		Providers: []config.Provider{
			{Name: "cursor-agent", Enabled: true, Command: "cursor"},
			{Name: "claude", Enabled: true, Command: "claude"},
		},
	}
	list := []providers.Provider{
		&stubProv{name: "claude", prio: 1},
		&stubProv{name: "cursor-agent", prio: 2},
	}
	got := normalizeProviderFlag(cfg, list, "agent")
	if got != "cursor-agent" {
		t.Fatalf("got %q want cursor-agent", got)
	}
}
