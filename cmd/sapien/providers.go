package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/providers"
)

var providersCmd = &cobra.Command{
	Use:   "providers",
	Short: "Inspect configured providers",
}

var providersListCmd = &cobra.Command{
	Use:   "list",
	Short: "List configured providers",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, _, err := config.Load()
		if err != nil {
			return err
		}

		list := providers.FromConfig(cfg)
		fmt.Printf("%-14s %-9s %-10s %-8s\n", "Name", "Enabled", "Priority", "Mode")
		for _, p := range list {
			def := findProvider(cfg, p.Name())
			mode := def.Mode
			if mode == "" {
				mode = "headless"
			}
			en := "true"
			if !p.Enabled() {
				en = "false"
			}
			fmt.Printf("%-14s %-9s %-10d %-8s\n", p.Name(), en, p.Priority(), mode)
		}

		for _, def := range cfg.Providers {
			if def.Enabled {
				continue
			}
			mode := def.Mode
			if mode == "" {
				mode = "headless"
			}
			fmt.Printf("%-14s %-9s %-10d %-8s\n", def.Name, "false", def.Priority, mode)
		}

		return nil
	},
}

func findProvider(cfg *config.Root, name string) config.Provider {
	for _, d := range cfg.Providers {
		if d.Name == name {
			return d
		}
	}
	return config.Provider{}
}

func init() {
	providersCmd.AddCommand(providersListCmd)
}
