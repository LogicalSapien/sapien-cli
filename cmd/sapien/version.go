package main

import (
	"fmt"

	"github.com/spf13/cobra"

	apiver "github.com/logicalsapien/sapien-cli/internal/version"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		v, c := apiver.Resolve(version, commit)
		fmt.Printf("sapien %s (%s)\n", v, c)
	},
}
