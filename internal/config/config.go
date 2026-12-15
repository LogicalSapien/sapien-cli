package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"

	"github.com/logicalsapien/sapien-cli/internal/paths"
)

type Provider struct {
	Name               string   `mapstructure:"name" yaml:"name"`
	Enabled            bool     `mapstructure:"enabled" yaml:"enabled"`
	Command            string   `mapstructure:"command" yaml:"command"`
	Mode               string   `mapstructure:"mode" yaml:"mode"` // pty | headless
	InteractiveArgs    string   `mapstructure:"interactive_args" yaml:"interactive_args"`
	HeadlessFlag       string   `mapstructure:"headless_flag" yaml:"headless_flag"`
	RateLimitPatterns  []string `mapstructure:"rate_limit_patterns" yaml:"rate_limit_patterns"`
	RateLimitExitCodes []int    `mapstructure:"rate_limit_exit_codes" yaml:"rate_limit_exit_codes"`
	CooldownMinutes    int      `mapstructure:"cooldown_minutes" yaml:"cooldown_minutes"`
	Priority           int      `mapstructure:"priority" yaml:"priority"`
}

type Session struct {
	MaxHistoryExchanges int    `mapstructure:"max_history_exchanges" yaml:"max_history_exchanges"`
	MaxHandoffTokens    int    `mapstructure:"max_handoff_tokens" yaml:"max_handoff_tokens"`
	AutoSave            bool   `mapstructure:"auto_save" yaml:"auto_save"`
	SessionsDir         string `mapstructure:"sessions_dir" yaml:"sessions_dir"`
}

type Plugins struct {
	Dir   string   `mapstructure:"dir" yaml:"dir"`
	Hooks []string `mapstructure:"hooks" yaml:"hooks"`
}

type UI struct {
	ShowProviderBadge     bool `mapstructure:"show_provider_badge" yaml:"show_provider_badge"`
	NotifyOnSwitch        bool `mapstructure:"notify_on_switch" yaml:"notify_on_switch"`
	StatusIntervalSeconds int  `mapstructure:"status_interval_seconds" yaml:"status_interval_seconds"`
}

type Root struct {
	DefaultProvider string     `mapstructure:"default_provider" yaml:"default_provider"`
	Providers       []Provider `mapstructure:"providers" yaml:"providers"`
	Session         Session    `mapstructure:"session" yaml:"session"`
	Plugins         Plugins    `mapstructure:"plugins" yaml:"plugins"`
	UI              UI         `mapstructure:"ui" yaml:"ui"`
}

func DefaultYAML() string {
	return strings.TrimSpace(`
default_provider: claude

providers:
  - name: claude
    enabled: true
    command: claude
    mode: pty
    interactive_args: ""
    headless_flag: "--print"
    rate_limit_patterns:
      - "rate limit"
      - "429"
      - "too many requests"
      - "usage limit exceeded"
      - "you've reached your"
      - "quota exceeded"
      - "claude.ai/settings"
    rate_limit_exit_codes: [1]
    cooldown_minutes: 60
    priority: 1

  - name: codex
    enabled: true
    command: codex
    mode: pty
    interactive_args: ""
    headless_flag: "exec"
    rate_limit_patterns:
      - "rate_limit_exceeded"
      - "quota exceeded"
      - "429"
      - "insufficient_quota"
    rate_limit_exit_codes: [1]
    cooldown_minutes: 60
    priority: 2

  - name: cursor-agent
    enabled: true
    command: agent
    mode: pty
    interactive_args: ""
    headless_flag: "--print"
    rate_limit_patterns:
      - "limit reached"
      - "rate limited"
      - "quota"
    rate_limit_exit_codes: [1]
    cooldown_minutes: 60
    priority: 3

session:
  max_history_exchanges: 10
  max_handoff_tokens: 3000
  auto_save: true
  sessions_dir: ""

plugins:
  dir: ""
  hooks:
    - pre-switch
    - post-switch
    - session-start
    - session-end

ui:
  show_provider_badge: true
  notify_on_switch: true
  status_interval_seconds: 0
`)
}

func EnsureDirs(cfg *Root) error {
	dir := paths.DataDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}
	sdir := cfg.Session.SessionsDir
	if sdir == "" {
		sdir = paths.SessionsDir()
	}
	if err := os.MkdirAll(expandHome(sdir), 0o700); err != nil {
		return fmt.Errorf("create sessions dir: %w", err)
	}
	pdir := cfg.Plugins.Dir
	if pdir == "" {
		pdir = filepath.Join(dir, "plugins")
	}
	if err := os.MkdirAll(expandHome(pdir), 0o700); err != nil {
		return fmt.Errorf("create plugins dir: %w", err)
	}
	return nil
}

func expandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return p
		}
		return filepath.Join(home, strings.TrimPrefix(p, "~/"))
	}
	return p
}

func Load() (*Root, string, error) {
	cfgPath := paths.ConfigPath()
	v := viper.New()
	v.SetConfigFile(cfgPath)

	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(cfgPath), 0o700); err != nil {
			return nil, cfgPath, fmt.Errorf("create config dir: %w", err)
		}
		if err := os.WriteFile(cfgPath, []byte(DefaultYAML()+"\n"), 0o600); err != nil {
			return nil, cfgPath, fmt.Errorf("write default config: %w", err)
		}
	} else if err != nil {
		return nil, cfgPath, fmt.Errorf("stat config: %w", err)
	}

	if err := v.ReadInConfig(); err != nil {
		return nil, cfgPath, fmt.Errorf("read config: %w", err)
	}

	var root Root
	if err := v.Unmarshal(&root); err != nil {
		return nil, cfgPath, fmt.Errorf("parse config: %w", err)
	}
	migrateLegacyCursorAgent(&root)
	migrateLegacyCodexExec(&root)
	if root.Session.MaxHistoryExchanges <= 0 {
		root.Session.MaxHistoryExchanges = 10
	}
	if root.Session.MaxHandoffTokens <= 0 {
		root.Session.MaxHandoffTokens = 3000
	}
	for i := range root.Providers {
		if root.Providers[i].CooldownMinutes <= 0 {
			root.Providers[i].CooldownMinutes = 60
		}
		if root.Providers[i].Priority <= 0 {
			root.Providers[i].Priority = i + 1
		}
	}
	if err := validate(&root); err != nil {
		return nil, cfgPath, err
	}
	return &root, cfgPath, nil
}

// migrateLegacyCodexExec upgrades older configs that used `codex --print <prompt>`.
// Current Codex CLI expects `codex exec <prompt>` for non-interactive runs.
func migrateLegacyCodexExec(root *Root) {
	for i := range root.Providers {
		p := &root.Providers[i]
		name := strings.ToLower(strings.TrimSpace(p.Name))
		cmd := strings.ToLower(strings.TrimSpace(p.Command))
		if name != "codex" && cmd != "codex" {
			continue
		}
		hf := strings.TrimSpace(p.HeadlessFlag)
		if hf == "--print" {
			p.HeadlessFlag = "exec"
		}
	}
}

// migrateLegacyCursorAgent upgrades older defaults: Cursor `agent` was shipped headless + --message;
// the CLI supports interactive PTY; scripts use --print (Cursor CLI docs).
func migrateLegacyCursorAgent(root *Root) {
	for i := range root.Providers {
		p := &root.Providers[i]
		cmd := strings.ToLower(strings.TrimSpace(p.Command))
		name := strings.ToLower(strings.TrimSpace(p.Name))
		if name != "cursor-agent" && cmd != "agent" {
			continue
		}
		if strings.ToLower(strings.TrimSpace(p.Mode)) != "headless" {
			continue
		}
		p.Mode = "pty"
		hf := strings.TrimSpace(p.HeadlessFlag)
		if hf == "" || hf == "--message" {
			p.HeadlessFlag = "--print"
		}
	}
}

func validate(root *Root) error {
	if root.DefaultProvider == "" {
		return errors.New("default_provider is required")
	}
	if len(root.Providers) == 0 {
		return errors.New("at least one provider is required")
	}
	names := map[string]struct{}{}
	for _, p := range root.Providers {
		if p.Name == "" || p.Command == "" {
			return fmt.Errorf("provider name and command are required")
		}
		if _, ok := names[p.Name]; ok {
			return fmt.Errorf("duplicate provider name: %s", p.Name)
		}
		names[p.Name] = struct{}{}
	}
	return nil
}

func WarnWorldReadable(path string) {
	info, err := os.Stat(path)
	if err != nil {
		return
	}
	if info.Mode().Perm()&0o044 != 0 {
		fmt.Fprintf(os.Stderr, "warning: config %s is world-readable; consider chmod 600\n", path)
	}
}

// Serialize writes config back as YAML (used after programmatic edits).
func Serialize(root *Root) ([]byte, error) {
	return yaml.Marshal(root)
}
