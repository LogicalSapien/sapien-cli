package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/logx"
	"github.com/logicalsapien/sapien-cli/internal/orchestrator"
	"github.com/logicalsapien/sapien-cli/internal/session"
	"github.com/logicalsapien/sapien-cli/internal/state"
)

var (
	version = "dev"
	commit  = "none"

	providerFlag string
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var rootCmd = cobra.Command{
	Use:   "sapien [prompt ...]",
	Short: "Rate-limit-aware AI coding CLI multiplexer (Phase 1: headless)",
	Long:  `Sapien runs coding provider CLIs and rotates on rate limits with session handoff.`,
	RunE:  runHeadless,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&providerFlag, "provider", "", "override default provider ($SAPIEN_PROVIDER)")
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(providersCmd)
	rootCmd.AddCommand(versionCmd)
}

func runHeadless(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf(`phase 1 requires a prompt — example: sapien "summarize the repo"`)
	}
	cfg, cfgPath, err := config.Load()
	if err != nil {
		return err
	}
	config.WarnWorldReadable(cfgPath)

	if err := config.EnsureDirs(cfg); err != nil {
		return err
	}

	start := providerFlag
	if start == "" {
		start = os.Getenv("SAPIEN_PROVIDER")
	}

	logger := logx.New()

	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	st := state.NewStore("")
	sessStore := session.NewStore(cfg)

	opt := orchestrator.Options{
		Logger:       logger,
		StartName:    start,
		NotifySwitch: cfg.UI.NotifyOnSwitch,
	}

	prompt := strings.Join(args, " ")
	sess, err := orchestrator.RunHeadless(ctx, cfg, prompt, st, sessStore, opt)
	if err != nil {
		return err
	}

	if sess != nil && len(sess.Exchanges) > 0 {
		last := sess.Exchanges[len(sess.Exchanges)-1]
		if last.Role == session.RoleAssistant {
			fmt.Print(last.Content + "\n")
		}
	}
	return nil
}
