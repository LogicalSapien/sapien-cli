package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/logicalsapien/sapien-cli/internal/paths"
	"github.com/logicalsapien/sapien-cli/internal/state"
)

var localStateCmd = &cobra.Command{
	Use:   "state",
	Short: "Local provider cooldown bookkeeping",
	Long:  fmt.Sprintf("Reads/writes %s (override data dir with XDG_DATA_HOME).", paths.StatePath()),
}

var localStateResetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Clear rate-limit cooldowns",
	Long:  "Clears limited/unavailable markers so the next run starts from a clean rotation. Use after quotas reset or when state is stale.",
	RunE: func(cmd *cobra.Command, args []string) error {
		st := state.NewStore("")
		if err := st.Reset(); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Cleared provider cooldown state (%s).\n", paths.StatePath())
		return nil
	},
}
