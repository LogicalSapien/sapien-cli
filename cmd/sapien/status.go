package main

import (
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/state"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show provider health and cooldown status",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, cfgPath, err := config.Load()
		if err != nil {
			return err
		}
		config.WarnWorldReadable(cfgPath)

		st := state.NewStore("")
		r, err := st.Load()
		if err != nil {
			return err
		}

		defs := append([]config.Provider(nil), cfg.Providers...)
		sort.Slice(defs, func(i, j int) bool {
			pi, pj := defs[i].Priority, defs[j].Priority
			if pi == 0 {
				pi = 999
			}
			if pj == 0 {
				pj = 999
			}
			if pi != pj {
				return pi < pj
			}
			return defs[i].Name < defs[j].Name
		})

		fmt.Printf("%-16s %-18s %-14s %s\n", "Provider", "Status", "Resets In", "Requests Today")
		fmt.Println(strings.Repeat("─", 72))

		for _, def := range defs {
			reset := "—"
			req := "—"
			status := "✗ disabled"

			if def.Enabled {
				ps := r.Providers[def.Name]
				status = "✓ active"
				if _, err := exec.LookPath(def.Command); err != nil {
					status = "⚠ missing binary"
				}
				if ps != nil {
					switch ps.Status {
					case "limited":
						status = "⏳ limited"
						if ps.AvailableAt != nil {
							left := time.Until(*ps.AvailableAt)
							if left < 0 {
								left = 0
							}
							reset = left.Round(time.Minute).String()
						}
					case "active":
						status = "✓ active"
					default:
						if ps.Status != "" {
							status = ps.Status
						}
					}
					req = fmt.Sprintf("%d", ps.RequestCountToday)
				}
			}

			fmt.Printf("%-16s %-18s %-14s %s\n", def.Name, status, reset, req)
		}

		fmt.Println()
		line := "no recent activity tracked"
		if r.ActiveProvider != "" {
			line = fmt.Sprintf("active provider (state): %s", r.ActiveProvider)
		}
		fmt.Printf("%s\n", line)
		fmt.Printf("Config: %s\n", cfgPath)
		return nil
	},
}
