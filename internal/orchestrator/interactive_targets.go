package orchestrator

import "github.com/logicalsapien/sapien-cli/internal/providers"

// interactiveSwitchTargets returns names of other PTY-capable, available providers for the hotkey menu.
func interactiveSwitchTargets(list []providers.Provider, except string) []string {
	var out []string
	for _, p := range list {
		if !p.SupportsInteractive() || !p.Available() {
			continue
		}
		if p.Name() == except {
			continue
		}
		out = append(out, p.Name())
	}
	return out
}
