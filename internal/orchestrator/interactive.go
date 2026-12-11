package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/handoff"
	"github.com/logicalsapien/sapien-cli/internal/livestatus"
	"github.com/logicalsapien/sapien-cli/internal/providers"
	"github.com/logicalsapien/sapien-cli/internal/pty"
	"github.com/logicalsapien/sapien-cli/internal/session"
	"github.com/logicalsapien/sapien-cli/internal/state"
)

// RunInteractive runs configured PTY-capable providers until the user exits cleanly or all fail (Phase 2).
func RunInteractive(ctx context.Context, cfg *config.Root, seedPrompt string, resume *session.Session, st *state.Store, sessStore *session.Store, opt Options) (*session.Session, error) {
	if opt.Logger == nil {
		opt.Logger = slog.Default()
	}
	defer func() { _ = livestatus.Clear() }()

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

	var (
		lastProv       providers.Provider
		lastReason     string
		attempted      bool
		pendingJump    string
		bypassCooldown string // provider name: bypass saved cooldown once (explicit --provider or hotkey jump)
	)

restartInteractive:
	resolvedStart, err := pickStart(list, opt.StartName, cfg.DefaultProvider, opt.ExplicitProvider)
	if err != nil {
		return nil, err
	}
	if pendingJump != "" {
		resolvedStart = pendingJump
		bypassCooldown = pendingJump
		pendingJump = ""
	}
	order := orderFrom(list, resolvedStart)

	for i, p := range order {
		ok, ent, err := st.IsAvailable(p.Name(), p.CooldownMinutes())
		if err != nil {
			return nil, err
		}
		isBypass := bypassCooldown != "" && p.Name() == bypassCooldown
		if opt.ExplicitProvider && p.Name() == resolvedStart {
			ok = true
		}
		if isBypass {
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
			if isBypass {
				bypassCooldown = ""
			}
			continue
		}
		if !p.Available() {
			if opt.StartName != "" && p.Name() == resolvedStart && !opt.ExplicitProvider {
				fmt.Fprintf(os.Stderr, "sapien: provider %q has no executable on PATH — trying the next configured provider\n", p.Name())
			}
			opt.Logger.Error("provider binary not found in PATH; skipping", "provider", p.Name())
			if isBypass {
				bypassCooldown = ""
			}
			continue
		}
		if !p.SupportsInteractive() {
			if opt.ExplicitProvider && p.Name() == resolvedStart {
				fmt.Fprintf(os.Stderr, "sapien: provider %q is headless-only — plain interactive `sapien` cannot launch it; continuing with the next PTY agent.\n"+
					"       To run Cursor’s CLI: `sapien \"<prompt>\" --provider %s` (binary on PATH is usually `agent`).\n",
					p.Name(), p.Name())
			} else {
				opt.Logger.Debug("provider is headless-only; skipping in interactive mode", "provider", p.Name())
			}
			if isBypass {
				bypassCooldown = ""
			}
			continue
		}

		text := seedPrompt
		if attempted && lastProv != nil {
			text = lastProv.BuildHandoffPrompt(sess, seedPrompt)
			handoff.LogInjectedHandoffPreview(p.Name(), text)
			sess.RecordSwitch(lastProv.Name(), p.Name(), lastReason)
			if opt.NotifySwitch {
				opt.Logger.Debug("switching provider", "to", p.Name())
			}
		}

		if text != "" {
			sess.Append(session.RoleUser, text, p.Name())
		}

		sess.InteractiveSwitchTargets = interactiveSwitchTargets(list, p.Name())
		if livestatus.StatusBarEnabled() {
			sess.PTYStatusBarLine = livestatus.TTYBarLine(st, p.Name(), sess.WorkingDir)
		} else {
			sess.PTYStatusBarLine = ""
		}
		_ = livestatus.WritePTY(st, p.Name(), sess.WorkingDir)
		if term.IsTerminal(int(os.Stderr.Fd())) {
			n := len(sess.InteractiveSwitchTargets)
			hk := pty.DescribeSwitchHotkey()
			switch {
			case strings.HasPrefix(hk, "disabled"):
				fmt.Fprintf(os.Stderr, "\x1b[90m── sapien · active PTY: %s · switch menu disabled ──\x1b[0m\n", p.Name())
			case n == 0:
				fmt.Fprintf(os.Stderr, "\x1b[90m── sapien · active PTY: %s · add another agent on PATH to enable switching ──\x1b[0m\n", p.Name())
			default:
				fmt.Fprintf(os.Stderr, "\x1b[90m── sapien · active PTY: %s · press %s then digit 1-%d (not Ctrl+/) · try --switch-hotkey ctrl+b ──\x1b[0m\n", p.Name(), hk, n)
			}
		}
		sw, err := p.RunInteractive(ctx, sess)
		sess.InteractiveSwitchTargets = nil
		sess.PTYStatusBarLine = ""

		if isBypass {
			bypassCooldown = ""
		}

		if errors.Is(err, providers.ErrInteractiveSkip) {
			opt.Logger.Debug("skipping provider for interactive (headless-only or unsupported)", "provider", p.Name())
			continue
		}
		attempted = true

		if err != nil {
			opt.Logger.Error("interactive run failed", "provider", p.Name(), "err", err)
			lastProv = p
			lastReason = "exec_error"
			continue
		}
		if sw == nil {
			opt.Logger.Error("missing switch result", "provider", p.Name())
			lastProv = p
			lastReason = "exec_error"
			continue
		}

		if sw.SwitchToProvider != "" {
			lastProv = p
			lastReason = "hotkey_menu"
			sess.RecordSwitch(p.Name(), sw.SwitchToProvider, lastReason)
			pendingJump = sw.SwitchToProvider
			goto restartInteractive
		}

		if sw.RateLimitDetected {
			_ = st.MarkLimited(p.Name(), time.Duration(p.CooldownMinutes())*time.Minute, sw.ResetHint)
			lastProv = p
			lastReason = "rate_limit"
			opt.Logger.Debug("rate limit signal (interactive PTY ignores output patterns; see docs)", "provider", p.Name())
			// Nested TUIs may still be drawing to the terminal; reset modes before our stderr lines interleave with leftover pixels.
			pty.RecoverTerminal()
			time.Sleep(45 * time.Millisecond)
			sum, hadTranscript := tryCompactAfterInteractiveQuota(ctx, cfg, opt, order, i, p, sess, st, sessStore)
			if sum != "" {
				sess.CompactionSummary = sum
			} else if hadTranscript {
				sess.CompactionSummary = distillFallbackNotice(p.Name())
			}
			continue
		}

		if sw.ExitCode != 0 {
			opt.Logger.Debug("provider exited non-zero", "provider", p.Name(), "code", sw.ExitCode)
			lastProv = p
			lastReason = "exit_nonzero"
			continue
		}

		if err := st.MarkActive(p.Name(), true); err != nil {
			opt.Logger.Warn("could not update state", "err", err)
		}

		sess.Append(session.RoleAssistant, "(interactive session ended)", p.Name())
		if cfg.Session.AutoSave {
			if err := sessStore.Save(sess); err != nil {
				opt.Logger.Warn("save session failed", "err", err)
			}
		}
		return sess, nil
	}

	fmt.Fprintln(os.Stderr, allLimitedMessage(st, cfg, true))
	return nil, state.ErrWouldWait
}
