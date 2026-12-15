package statusview_test

import (
	"strings"
	"testing"
	"time"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/state"
	"github.com/logicalsapien/sapien-cli/internal/statusview"
)

func TestSnapshot_containsProviders(t *testing.T) {
	cfg := &config.Root{
		Providers: []config.Provider{
			{Name: "alpha", Enabled: true, Mode: "pty"},
		},
	}
	r := &state.Root{
		Providers: map[string]*state.ProviderEntry{
			"alpha": {Status: "active", RequestCountToday: 3},
		},
	}
	out := statusview.Snapshot(cfg, r, time.Date(2026, 4, 28, 12, 0, 0, 0, time.UTC))
	if !strings.Contains(out, "alpha") || !strings.Contains(out, "pty") || !strings.Contains(out, "3") {
		t.Fatalf("%s", out)
	}
}
