package orchestrator

import (
	"context"
	"testing"

	"github.com/logicalsapien/sapien-cli/internal/providers"
	"github.com/logicalsapien/sapien-cli/internal/session"
)

type tp struct {
	n string
}

func (tp) Enabled() bool               { return true }
func (tp) Priority() int               { return 1 }
func (tp) CooldownMinutes() int        { return 60 }
func (tp) RateLimitPatterns() []string { return nil }
func (tp) Available() bool             { return true }
func (tp) SupportsInteractive() bool   { return true }
func (tp) RunInteractive(context.Context, *session.Session) (*providers.SwitchResult, error) {
	return &providers.SwitchResult{}, nil
}
func (tp) RunHeadless(context.Context, string, *session.Session) (string, *providers.SwitchResult, error) {
	return "", nil, nil
}
func (tp) BuildHandoffPrompt(*session.Session, string) string { return "" }
func (t tp) Name() string                                     { return t.n }

func TestOrderFrom_rotatesStart(t *testing.T) {
	list := []providers.Provider{tp{n: "a"}, tp{n: "b"}, tp{n: "c"}}
	got := orderFrom(list, "b")
	if len(got) != 3 || got[0].Name() != "b" || got[1].Name() != "c" || got[2].Name() != "a" {
		t.Fatalf("unexpected order: %+v", names(got))
	}
}

func names(ps []providers.Provider) []string {
	out := make([]string, len(ps))
	for i := range ps {
		out[i] = ps[i].Name()
	}
	return out
}
