package orchestrator

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/livestatus"
	"github.com/logicalsapien/sapien-cli/internal/providers"
	"github.com/logicalsapien/sapien-cli/internal/session"
	"github.com/logicalsapien/sapien-cli/internal/state"
	"github.com/logicalsapien/sapien-cli/internal/transcripts"
)

const compactionPromptIntro = `You are assisting another coding agent. Compress the agent transcript below into a concise handoff brief (bullet goals, key files/commands, errors, open questions). Max ~600 words. Plain text only.

IMPORTANT: Copy verbatim any explicit user questions or tasks from the transcript (arithmetic, quoted strings, file paths). If the user asked for a concrete answer (e.g. a numeric result), include both the question and answer if present so the next agent can respond without asking again.

---TRANSCRIPT---
%s
---
Reply only with the brief.`

func compactionDisabled() bool {
	s := strings.ToLower(strings.TrimSpace(os.Getenv("SAPIEN_COMPACT")))
	switch s {
	case "0", "false", "off", "no", "disable":
		return true
	default:
		return false
	}
}

// transcriptHandoffMode controls quota-time handoff:
//   - "distill" (default): fetch export → summarize via another headless agent (unless SAPIEN_COMPACT=off).
//   - "raw": fetch export → inject truncated raw text into the next PTY handoff (no distill LLM).
//   - "off": do neither (same as skipping tryCompact entirely).
func transcriptHandoffMode() string {
	s := strings.ToLower(strings.TrimSpace(os.Getenv("SAPIEN_TRANSCRIPT_HANDOFF")))
	switch s {
	case "", "distill", "compact", "summary":
		return "distill"
	case "raw", "full", "export":
		return "raw"
	case "off", "none", "disable", "skip":
		return "off"
	default:
		return "distill"
	}
}

func announceSapien(msg string) {
	fmt.Fprintf(os.Stderr, "\n\x1b[36m[sapien]\x1b[0m %s\n", msg)
}

func compactMaxInput() int {
	return 120_000
}

// distillFallbackNotice is injected into handoff when transcript export succeeded but no headless agent could distill it.
func distillFallbackNotice(prevProvider string) string {
	return fmt.Sprintf(
		"NOTE: Sapien could not distill the prior agent's transcript (other agents hit limits, returned empty output, or are unavailable). "+
			"PTY mode does not mirror the full nested chat log from %s. Ask the user to restate the question or paste key details before relying on tools.",
		prevProvider,
	)
}

func tryRawTranscriptOnly(prev providers.Provider) (string, bool) {
	announceSapien(fmt.Sprintf("Quota/limit on %s — attaching exported transcript to the next agent (SAPIEN_TRANSCRIPT_HANDOFF=raw; no distill).", prev.Name()))

	raw, src, err := transcripts.Fetch(prev.Name())
	if err != nil {
		announceSapien(fmt.Sprintf("Could not read transcript export: %v — continuing without attached transcript.", err))
		return "", false
	}
	if strings.TrimSpace(raw) == "" {
		announceSapien(fmt.Sprintf("No transcript file found for %s (%s). Continuing — next agent uses captured prompts/handoff only.", prev.Name(), src))
		return "", false
	}

	if len(raw) > compactMaxInput() {
		raw = raw[len(raw)-compactMaxInput():]
		announceSapien(fmt.Sprintf("Transcript truncated to last ~%d characters for handoff size.", compactMaxInput()))
	}

	announceSapien(fmt.Sprintf("Loaded transcript source for raw handoff: %s", src))

	payload := fmt.Sprintf("(Raw export attached by sapien — not distilled; source %s)\n\n%s", src, raw)
	return payload, true
}

// tryCompactAfterInteractiveQuota tries export→handoff before rotating away from failedProv.
// Returns summary text for CompactionSummary when distill succeeds or raw mode attaches payload.
// The bool is true when a non-empty transcript was considered so the caller may inject distillFallbackNotice if summary stays empty.
func tryCompactAfterInteractiveQuota(ctx context.Context, cfg *config.Root, opt Options, order []providers.Provider, failedIdx int, failedProv providers.Provider, sess *session.Session, st *state.Store, sessStore *session.Store) (string, bool) {
	if failedIdx < 0 || failedIdx >= len(order) {
		return "", false
	}
	defer func() {
		if sess != nil {
			_ = livestatus.WriteIdle(st, sess.WorkingDir)
		}
	}()

	switch transcriptHandoffMode() {
	case "off":
		return "", false
	case "raw":
		return tryRawTranscriptOnly(failedProv)
	default:
		// distill
	}

	if compactionDisabled() {
		return "", false
	}

	announceSapien(fmt.Sprintf("Quota/limit on %s — exporting local transcript (best-effort), then compacting with another agent.", failedProv.Name()))

	raw, src, err := transcripts.Fetch(failedProv.Name())
	if err != nil {
		announceSapien(fmt.Sprintf("Could not read transcript backup: %v — continuing without compaction.", err))
		return "", false
	}
	if strings.TrimSpace(raw) == "" {
		announceSapien(fmt.Sprintf("No transcript file found for %s (%s). Continuing — next agent uses captured prompts/handoff only.", failedProv.Name(), src))
		return "", false
	}
	distillAttempted := true

	announceSapien(fmt.Sprintf("Loaded transcript source: %s", src))

	if len(raw) > compactMaxInput() {
		raw = raw[len(raw)-compactMaxInput():]
	}

	candidates := order[failedIdx+1:]
	if len(candidates) == 0 {
		announceSapien("No further agents in rotation — cannot distill; next agent may lack prior CLI context.")
		return "", distillAttempted
	}

	for _, c := range candidates {
		if c == nil || !c.Available() {
			continue
		}
		_ = livestatus.WriteDistill(st, c.Name(), sess.WorkingDir)
		announceSapien(fmt.Sprintf("Compacting with %s (headless one-shot). Trying next agent if this fails.", c.Name()))

		cfgC := copyCfgNoAutosave(cfg)
		cs := session.NewSession(sess.WorkingDir)
		hOpt := Options{
			Logger:           opt.Logger,
			StartName:        c.Name(),
			ExplicitProvider: true,
			CompactionRun:    true,
			ProviderChain:    []providers.Provider{c},
		}
		prompt := fmt.Sprintf(compactionPromptIntro, raw)

		outSess, err := RunHeadless(ctx, cfgC, prompt, cs, st, sessStore, hOpt)
		if err != nil {
			announceSapien(fmt.Sprintf("Compaction via %s failed — %v — Trying next agent…", c.Name(), err))
			continue
		}
		text := lastAssistantContent(outSess)
		if text != "" {
			announceSapien(fmt.Sprintf("Compaction finished via %s — injecting summary into the next interactive handoff.", c.Name()))
			return strings.TrimSpace(text), true
		}
		announceSapien(fmt.Sprintf("Compaction via %s returned empty output. Trying next…", c.Name()))
	}

	announceSapien("Compaction finished without a distill summary — continuing rotation (next agent gets a fallback handoff notice).")
	return "", distillAttempted
}

func copyCfgNoAutosave(cfg *config.Root) *config.Root {
	if cfg == nil {
		return nil
	}
	c := *cfg
	s := cfg.Session
	s.AutoSave = false
	c.Session = s
	return &c
}

func lastAssistantContent(s *session.Session) string {
	if s == nil {
		return ""
	}
	for i := len(s.Exchanges) - 1; i >= 0; i-- {
		if s.Exchanges[i].Role == session.RoleAssistant {
			return s.Exchanges[i].Content
		}
	}
	return ""
}
