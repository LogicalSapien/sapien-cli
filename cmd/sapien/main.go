package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/mattn/go-isatty"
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

	providerFlag         string
	sessionFlag          string
	switchHotkeyArg      string
	transcriptHandoffArg string
	handoffDebug         bool
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var rootCmd = cobra.Command{
	Use:   "sapien [prompt ...]",
	Short: "Rate-limit-aware AI coding CLI multiplexer",
	Long: `Sapien wraps coding agent CLIs: headless prompts, interactive PTY sessions,
and rotation when rate limits are detected.`,
	RunE: routeRoot,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&providerFlag, "provider", "", "use this provider first; bypasses saved cooldown for this name only ($SAPIEN_PROVIDER orders without bypass)")
	rootCmd.PersistentFlags().StringVar(&sessionFlag, "session", "", "resume a saved session by short id")
	rootCmd.PersistentFlags().StringVar(&switchHotkeyArg, "switch-hotkey", "", "interactive PTY only: provider-switch chord (sets SAPIEN_SWITCH_HOTKEY for this process). Examples: ctrl+b, ctrl+g, ctrl+\\\\, none")
	rootCmd.PersistentFlags().StringVar(&transcriptHandoffArg, "transcript-handoff", "", `after PTY quota: "distill" (default, LLM summary), "raw" (attach transcript export, no distill), or "off" — sets SAPIEN_TRANSCRIPT_HANDOFF`)
	rootCmd.PersistentFlags().BoolVar(&handoffDebug, "handoff-debug", false, "interactive PTY: echo injected handoff text to stderr (sets SAPIEN_HANDOFF_DEBUG)")
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(providersCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(sessionCmd)
	rootCmd.AddCommand(uiCmd)
	rootCmd.AddCommand(localStateCmd)
	localStateCmd.AddCommand(localStateResetCmd)
}

func routeRoot(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return runHeadless(cmd, args)
	}
	if !isatty.IsTerminal(os.Stdin.Fd()) {
		return fmt.Errorf(`stdin is not a terminal — pass a prompt for headless mode (example: sapien "review README")`)
	}
	return runInteractive(cmd)
}

func loadResume(cfg *config.Root, sessStore *session.Store) (*session.Session, error) {
	if sessionFlag == "" {
		return nil, nil
	}
	path, err := sessStore.FindByID(sessionFlag)
	if err != nil {
		return nil, fmt.Errorf("session %q: %w", sessionFlag, err)
	}
	return session.LoadFile(path)
}

func runInteractive(cmd *cobra.Command) error {
	cfg, cfgPath, err := config.Load()
	if err != nil {
		return err
	}
	config.WarnWorldReadable(cfgPath)

	if err := config.EnsureDirs(cfg); err != nil {
		return err
	}

	start := strings.TrimSpace(providerFlag)
	if start == "" {
		start = strings.TrimSpace(os.Getenv("SAPIEN_PROVIDER"))
	}
	explicitProvider := strings.TrimSpace(providerFlag) != ""

	if strings.TrimSpace(switchHotkeyArg) != "" {
		_ = os.Setenv("SAPIEN_SWITCH_HOTKEY", strings.TrimSpace(switchHotkeyArg))
	}
	if strings.TrimSpace(transcriptHandoffArg) != "" {
		_ = os.Setenv("SAPIEN_TRANSCRIPT_HANDOFF", strings.TrimSpace(transcriptHandoffArg))
	}
	if handoffDebug {
		_ = os.Setenv("SAPIEN_HANDOFF_DEBUG", "1")
	}

	logger := logx.NewInteractive()

	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	st := state.NewStore("")
	sessStore := session.NewStore(cfg)

	resume, err := loadResume(cfg, sessStore)
	if err != nil {
		return err
	}

	opt := orchestrator.Options{
		Logger:           logger,
		StartName:        start,
		ExplicitProvider: explicitProvider,
		NotifySwitch:     cfg.UI.NotifyOnSwitch,
	}

	_, err = orchestrator.RunInteractive(ctx, cfg, "", resume, st, sessStore, opt)
	return err
}

func runHeadless(cmd *cobra.Command, args []string) error {
	cfg, cfgPath, err := config.Load()
	if err != nil {
		return err
	}
	config.WarnWorldReadable(cfgPath)

	if err := config.EnsureDirs(cfg); err != nil {
		return err
	}

	start := strings.TrimSpace(providerFlag)
	if start == "" {
		start = strings.TrimSpace(os.Getenv("SAPIEN_PROVIDER"))
	}
	explicitProvider := strings.TrimSpace(providerFlag) != ""

	logger := logx.New()

	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	st := state.NewStore("")
	sessStore := session.NewStore(cfg)

	resume, err := loadResume(cfg, sessStore)
	if err != nil {
		return err
	}

	opt := orchestrator.Options{
		Logger:           logger,
		StartName:        start,
		ExplicitProvider: explicitProvider,
		NotifySwitch:     cfg.UI.NotifyOnSwitch,
	}

	prompt := strings.Join(args, " ")
	sess, err := orchestrator.RunHeadless(ctx, cfg, prompt, resume, st, sessStore, opt)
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
