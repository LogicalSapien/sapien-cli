package orchestrator

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/providers"
	"github.com/logicalsapien/sapien-cli/internal/session"
	"github.com/logicalsapien/sapien-cli/internal/state"
)

type Options struct {
	Logger       *slog.Logger
	StartName    string // preferred provider (default or flag)
	NotifySwitch bool

	// ProviderChain, if set, replaces providers loaded from config (used by tests).
	ProviderChain []providers.Provider
}

// RunHeadless executes prompt across providers, rotating on rate limits (Phase 1).
func RunHeadless(ctx context.Context, cfg *config.Root, userPrompt string, st *state.Store, sessStore *session.Store, opt Options) (*session.Session, error) {
	if opt.Logger == nil {
		opt.Logger = slog.Default()
	}
	wd, err := os.Getwd()
	if err != nil {
		wd = ""
	}
	sess := session.NewSession(wd)

	list := providers.FromConfig(cfg)
	if len(opt.ProviderChain) > 0 {
		list = opt.ProviderChain
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("no enabled providers — edit ~/.sapien/config.yaml")
	}

	start := pickStart(list, opt.StartName, cfg.DefaultProvider)
	order := orderFrom(list, start)

	var lastProv providers.Provider
	var lastReason string
	attempted := false

	for _, p := range order {
		ok, ent, err := st.IsAvailable(p.Name(), p.CooldownMinutes())
		if err != nil {
			return nil, err
		}
		if !ok {
			if ent != nil && ent.AvailableAt != nil {
				opt.Logger.Warn("provider cooling down", "provider", p.Name(), "until", ent.AvailableAt.Format(time.RFC3339))
			}
			continue
		}
		if !p.Available() {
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
			opt.Logger.Error("missing switch result", "provider", p.Name(), "err", err)
			lastProv = p
			lastReason = "exec_error"
			continue
		}

		if sw.RateLimitDetected {
			_ = st.MarkLimited(p.Name(), time.Duration(p.CooldownMinutes())*time.Minute)
			lastProv = p
			lastReason = "rate_limit"
			opt.Logger.Warn("rate limit detected", "provider", p.Name())
			continue
		}

		if err != nil {
			opt.Logger.Warn("provider command failed", "provider", p.Name(), "err", err)
			lastProv = p
			lastReason = "exec_error"
			continue
		}

		if err := st.MarkActive(p.Name(), true); err != nil {
			opt.Logger.Warn("could not update state", "err", err)
		}

		sess.Append(session.RoleAssistant, out, p.Name())
		if cfg.Session.AutoSave {
			if err := sessStore.Save(sess); err != nil {
				opt.Logger.Warn("save session failed", "err", err)
			}
		}
		return sess, nil
	}

	fmt.Fprintln(os.Stderr, allLimitedMessage(st, cfg))
	return nil, state.ErrWouldWait
}

func pickStart(list []providers.Provider, startName, defaultName string) string {
	if startName != "" {
		return startName
	}
	return defaultName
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

func allLimitedMessage(st *state.Store, cfg *config.Root) string {
	r, err := st.Load()
	if err != nil {
		return "All configured providers are unavailable (could not load state)."
	}
	msg := "All providers are rate limited or unavailable.\n"
	for _, def := range cfg.Providers {
		if !def.Enabled {
			continue
		}
		e := r.Providers[def.Name]
		if e != nil && e.Status == "limited" && e.AvailableAt != nil {
			left := time.Until(*e.AvailableAt)
			if left < 0 {
				left = 0
			}
			msg += fmt.Sprintf("  - %s: limited, resets in ~%s\n", def.Name, left.Round(time.Minute))
		}
	}
	msg += "Wait for cooldown or edit ~/.sapien/state.json after verifying limits cleared."
	return msg
}
