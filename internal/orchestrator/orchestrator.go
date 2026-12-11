package orchestrator

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/providers"
	"github.com/logicalsapien/sapien-cli/internal/session"
	"github.com/logicalsapien/sapien-cli/internal/state"
)

type Options struct {
	Logger    *slog.Logger
	StartName string // preferred provider from --provider or $SAPIEN_PROVIDER (may be empty)
	// ExplicitProvider is true only when the user passed --provider. Cooldown in state is bypassed for that provider only; implicit default_provider still respects cooldown.
	ExplicitProvider bool
	NotifySwitch     bool

	// ProviderChain, if set, replaces providers loaded from config (used by tests).
	ProviderChain []providers.Provider

	// CompactionRun is set for internal distill passes after interactive quota signals.
	// Ignores saved cooldown so compaction can run when state marks providers limited; does not write MarkLimited/MarkActive.
	CompactionRun bool
}

// RunHeadless executes prompt across providers, rotating on rate limits (Phase 1).
func RunHeadless(ctx context.Context, cfg *config.Root, userPrompt string, resume *session.Session, st *state.Store, sessStore *session.Store, opt Options) (*session.Session, error) {
	if opt.Logger == nil {
		opt.Logger = slog.Default()
	}
	var sess *session.Session
	if resume != nil {
		sess = resume
	} else {
		wd, err := os.Getwd()
		if err != nil {
			wd = ""
		}
		sess = session.NewSession(wd)
	}

	list := providers.FromConfig(cfg)
	if len(opt.ProviderChain) > 0 {
		list = opt.ProviderChain
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("no enabled providers — edit ~/.sapien/config.yaml")
	}

	opt.StartName = normalizeProviderFlag(cfg, list, opt.StartName)

	resolvedStart, err := pickStart(list, opt.StartName, cfg.DefaultProvider, opt.ExplicitProvider)
	if err != nil {
		return nil, err
	}
	order := orderFrom(list, resolvedStart)

	var lastProv providers.Provider
	var lastReason string
	attempted := false
	var compactionTrail []string // only filled when opt.CompactionRun — stderr detail on distill failure

	for _, p := range order {
		ok, ent, err := st.IsAvailable(p.Name(), p.CooldownMinutes())
		if err != nil {
			return nil, err
		}
		if opt.CompactionRun {
			ok = true
		}
		if opt.ExplicitProvider && p.Name() == resolvedStart {
			ok = true
		}
		if !ok {
			if ent != nil && ent.AvailableAt != nil {
				opt.Logger.Debug("provider cooling down", "provider", p.Name(), "until", ent.AvailableAt.Format(time.RFC3339))
				if !opt.ExplicitProvider && opt.StartName != "" && p.Name() == resolvedStart {
					fmt.Fprintf(os.Stderr, "sapien: provider %q is cooling down until %s — trying the next configured provider\n",
						p.Name(), ent.AvailableAt.UTC().Format(time.RFC3339))
				}
			}
			continue
		}
		if !p.Available() {
			if opt.CompactionRun {
				compactionTrail = append(compactionTrail, fmt.Sprintf("%s: skipped — executable not on PATH (LookPath failed)", p.Name()))
			}
			if opt.StartName != "" && p.Name() == resolvedStart && !opt.ExplicitProvider {
				fmt.Fprintf(os.Stderr, "sapien: provider %q has no executable on PATH — trying the next configured provider\n", p.Name())
			}
			opt.Logger.Warn("provider binary not found in PATH; skipping", "provider", p.Name())
			continue
		}

		text := userPrompt
		if attempted && lastProv != nil {
			text = lastProv.BuildHandoffPrompt(sess, userPrompt)
			sess.RecordSwitch(lastProv.Name(), p.Name(), lastReason)
			if opt.NotifySwitch {
				fmt.Fprintf(os.Stderr, "↪ Switching to %s...\n", p.Name())
			}
		}

		sess.Append(session.RoleUser, text, p.Name())
		attempted = true

		out, sw, err := p.RunHeadless(ctx, text, sess)
		if sw == nil {
			if opt.CompactionRun {
				compactionTrail = append(compactionTrail, fmt.Sprintf("%s: nil SwitchResult — underlying error: %v", p.Name(), err))
				opt.Logger.Debug("missing switch result during compaction distill", "provider", p.Name(), "err", err)
			} else {
				opt.Logger.Error("missing switch result", "provider", p.Name(), "err", err)
			}
			lastProv = p
			lastReason = "exec_error"
			continue
		}

		if sw.RateLimitDetected {
			if opt.CompactionRun {
				compactionTrail = append(compactionTrail, fmt.Sprintf(
					"%s: classified_as_quota/ratelimit exit=%d stderr=%q stdout_tail=%q",
					p.Name(), sw.ExitCode, snippetForDebug(sw.Stderr, 320), snippetForDebug(out, 160)))
				opt.Logger.Debug("rate limit during compaction distill", "provider", p.Name(),
					"exit", sw.ExitCode, "stderr_snippet", snippetForDebug(sw.Stderr, 400))
			} else {
				_ = st.MarkLimited(p.Name(), time.Duration(p.CooldownMinutes())*time.Minute, sw.ResetHint)
				opt.Logger.Warn("rate limit detected", "provider", p.Name())
			}
			lastProv = p
			lastReason = "rate_limit"
			continue
		}

		if err != nil {
			if opt.CompactionRun {
				compactionTrail = append(compactionTrail, fmt.Sprintf(
					"%s: cmd_failed error=%v exit=%d stderr=%q stdout_tail=%q",
					p.Name(), err, sw.ExitCode, snippetForDebug(sw.Stderr, 320), snippetForDebug(out, 160)))
				opt.Logger.Debug("provider command failed during compaction distill", "provider", p.Name(), "err", err)
			} else {
				opt.Logger.Warn("provider command failed", "provider", p.Name(), "err", err)
			}
			lastProv = p
			lastReason = "exec_error"
			continue
		}

		if !opt.CompactionRun {
			if err := st.MarkActive(p.Name(), true); err != nil {
				opt.Logger.Warn("could not update state", "err", err)
			}
		}

		sess.Append(session.RoleAssistant, out, p.Name())
		if cfg.Session.AutoSave {
			if err := sessStore.Save(sess); err != nil {
				opt.Logger.Warn("save session failed", "err", err)
			}
		}
		return sess, nil
	}

	if !opt.CompactionRun {
		fmt.Fprintln(os.Stderr, allLimitedMessage(st, cfg, false))
		return nil, state.ErrWouldWait
	}
	detail := strings.Join(compactionTrail, "; ")
	if detail == "" {
		detail = "no per-provider attempts recorded (unexpected)"
	}
	return nil, fmt.Errorf("%w — distill_debug: %s", state.ErrWouldWait, detail)
}

func snippetForDebug(s string, maxRunes int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	if maxRunes <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= maxRunes {
		return string(r)
	}
	return string(r[:maxRunes]) + "…"
}

// normalizeProviderFlag maps CLI aliases (e.g. binary name "agent") to configured provider names.
func normalizeProviderFlag(cfg *config.Root, list []providers.Provider, flag string) string {
	flag = strings.TrimSpace(flag)
	if flag == "" {
		return ""
	}
	for _, p := range list {
		if p.Name() == flag {
			return flag
		}
	}
	if strings.EqualFold(flag, "agent") {
		for _, def := range cfg.Providers {
			if !def.Enabled {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(def.Command), "agent") {
				return def.Name
			}
		}
		for _, def := range cfg.Providers {
			if !def.Enabled {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(def.Name), "agent") {
				return def.Name
			}
		}
		for _, def := range cfg.Providers {
			if !def.Enabled {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(def.Name), "cursor-agent") {
				return def.Name
			}
		}
	}
	return flag
}

func pickStart(list []providers.Provider, startName, defaultName string, explicit bool) (string, error) {
	startName = strings.TrimSpace(startName)
	def := strings.TrimSpace(defaultName)
	if startName == "" {
		return def, nil
	}
	for _, p := range list {
		if p.Name() == startName {
			return startName, nil
		}
	}
	if explicit {
		return "", fmt.Errorf("sapien: unknown provider %q — no enabled provider with that name in config", startName)
	}
	return def, nil
}

func orderFrom(list []providers.Provider, start string) []providers.Provider {
	idx := -1
	for i, p := range list {
		if p.Name() == start {
			idx = i
			break
		}
	}
	if idx < 0 {
		idx = 0
	}
	out := append([]providers.Provider{}, list[idx:]...)
	out = append(out, list[:idx]...)
	return out
}

func allLimitedMessage(st *state.Store, cfg *config.Root, interactiveRun bool) string {
	r, err := st.Load()
	if err != nil {
		return "All configured providers are unavailable (could not load state)."
	}
	title := "All configured providers are rate limited or unavailable.\n"
	if interactiveRun {
		title = "All interactive (PTY) coding agents are rate limited or unavailable.\n"
	}
	msg := title
	for _, def := range cfg.Providers {
		if !def.Enabled {
			continue
		}
		if interactiveRun && !cfgProviderInteractive(def) {
			continue
		}
		e := r.Providers[def.Name]
		if e != nil && e.Status == "limited" && e.AvailableAt != nil {
			left := time.Until(*e.AvailableAt)
			if left < 0 {
				left = 0
			}
			localAt := e.AvailableAt.In(time.Local).Format("3:04 PM MST")
			msg += fmt.Sprintf("  - %s: limited — ~%s remaining (retry ~%s)\n",
				def.Name, left.Round(time.Minute), localAt)
		}
	}
	msg += "Wait for cooldown, or run `sapien state reset` after you confirmed quotas cleared."
	if interactiveRun {
		if hs := headlessProviderNames(cfg); len(hs) > 0 {
			msg += fmt.Sprintf("\n\nHeadless-only agents (%s) are not launched by plain `sapien` — they did not consume PTY rotation order here. Use `sapien \"<task>\"` or `sapien --provider %s \"<task>\"`.\n",
				strings.Join(hs, ", "), hs[0])
		}
	}
	return msg
}

func cfgProviderInteractive(def config.Provider) bool {
	return strings.ToLower(strings.TrimSpace(def.Mode)) != "headless"
}

func headlessProviderNames(cfg *config.Root) []string {
	var out []string
	for _, def := range cfg.Providers {
		if !def.Enabled {
			continue
		}
		if strings.ToLower(strings.TrimSpace(def.Mode)) == "headless" {
			out = append(out, def.Name)
		}
	}
	return out
}
