package statusview

import (
	"fmt"
	"strings"
	"time"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/state"
)

// Snapshot renders a multi-line status summary for TUI or stdout.
func Snapshot(cfg *config.Root, r *state.Root, now time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Sapien status · %s\n\n", now.UTC().Format(time.RFC3339))
	fmt.Fprintf(&b, "%-14s %-12s %-14s %s\n", "Provider", "Mode", "Cooldown", "Requests")
	fmt.Fprintf(&b, "%s\n", strings.Repeat("─", 72))

	for _, def := range cfg.Providers {
		if !def.Enabled {
			fmt.Fprintf(&b, "%-14s %-12s %-14s %s\n", def.Name, def.Mode, "—", "disabled")
			continue
		}
		ent := r.Providers[def.Name]
		mode := def.Mode
		if mode == "" {
			mode = "pty"
		}
		cd := "—"
		req := "—"
		if ent != nil {
			req = fmt.Sprintf("%d", ent.RequestCountToday)
			if ent.Status == "limited" && ent.AvailableAt != nil {
				left := ent.AvailableAt.Sub(now)
				if left < 0 {
					left = 0
				}
				cd = left.Round(time.Minute).String()
			}
		}
		st := "active"
		if ent != nil && ent.Status != "" {
			st = ent.Status
		}
		fmt.Fprintf(&b, "%-14s %-12s %-14s %s (%s)\n", def.Name, mode, cd, req, st)
	}
	return b.String()
}
