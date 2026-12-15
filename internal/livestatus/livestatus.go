package livestatus

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/logicalsapien/sapien-cli/internal/paths"
	"github.com/logicalsapien/sapien-cli/internal/pty"
	"github.com/logicalsapien/sapien-cli/internal/state"
)

var mu sync.Mutex

// Snapshot is written to ~/.sapien/live-status.json for external HUDs (e.g. tmux status-right).
type Snapshot struct {
	Phase             string       `json:"phase"` // pty | distill | idle
	ActivePTYProvider string       `json:"active_pty_provider,omitempty"`
	DistillProvider   string       `json:"distill_provider,omitempty"`
	WorkingDir        string       `json:"working_dir,omitempty"`
	TranscriptHandoff string       `json:"transcript_handoff"`
	SwitchHotkey      string       `json:"switch_hotkey,omitempty"`
	LimitedProviders  []LimitedRow `json:"limited_providers,omitempty"`
	UpdatedAt         time.Time    `json:"updated_at"`
}

// LimitedRow summarizes cooldown state from state.json (best-effort).
type LimitedRow struct {
	Name       string `json:"name"`
	RetryAfter string `json:"retry_after_rfc3339,omitempty"`
	RetryIn    string `json:"retry_in_human,omitempty"`
}

func hudEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SAPIEN_HUD"))) {
	case "0", "false", "off", "no":
		return false
	default:
		return true
	}
}

func transcriptHandoffLabel() string {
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

func mergeLimited(st *state.Store) []LimitedRow {
	if st == nil {
		return nil
	}
	r, err := st.Load()
	if err != nil || r == nil {
		return nil
	}
	var out []LimitedRow
	for name, e := range r.Providers {
		if e == nil || e.Status != "limited" || e.AvailableAt == nil {
			continue
		}
		left := time.Until(*e.AvailableAt)
		if left < 0 {
			left = 0
		}
		out = append(out, LimitedRow{
			Name:       name,
			RetryAfter: e.AvailableAt.UTC().Format(time.RFC3339),
			RetryIn:    fmt.Sprintf("~%s", left.Round(time.Minute)),
		})
	}
	return out
}

func atomicWrite(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// FormatOneLine renders a short tmux-friendly line (also written to live-status-line.txt).
func FormatOneLine(s Snapshot) string {
	var b strings.Builder
	switch s.Phase {
	case "distill":
		fmt.Fprintf(&b, "distill→%s", s.DistillProvider)
	case "pty":
		fmt.Fprintf(&b, "PTY:%s", s.ActivePTYProvider)
	default:
		b.WriteString("idle")
	}
	b.WriteString(" | handoff:")
	b.WriteString(s.TranscriptHandoff)
	hk := strings.TrimSpace(s.SwitchHotkey)
	if hk != "" {
		b.WriteString(" | ")
		b.WriteString(hk)
	}
	if len(s.LimitedProviders) > 0 {
		b.WriteString(" | lim:")
		for i, lp := range s.LimitedProviders {
			if i > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, "%s(%s)", lp.Name, lp.RetryIn)
		}
	}
	return b.String()
}

// StatusBarEnabled is true when SAPIEN_STATUS_BAR requests an in-terminal footer (tmux-style strip).
func StatusBarEnabled() bool {
	s := strings.ToLower(strings.TrimSpace(os.Getenv("SAPIEN_STATUS_BAR")))
	switch s {
	case "", "0", "false", "off", "no":
		return false
	default:
		return true
	}
}

// TTYBarLine returns the same single-line snapshot as live-status-line.txt for the current PTY session.
func TTYBarLine(st *state.Store, activeProvider, wd string) string {
	snap := Snapshot{
		Phase:             "pty",
		ActivePTYProvider: activeProvider,
		WorkingDir:        wd,
		TranscriptHandoff: transcriptHandoffLabel(),
		SwitchHotkey:      pty.DescribeSwitchHotkey(),
		LimitedProviders:  mergeLimited(st),
	}
	return "● " + FormatOneLine(snap)
}

func writeSnap(s Snapshot) error {
	if !hudEnabled() {
		return nil
	}
	mu.Lock()
	defer mu.Unlock()
	s.UpdatedAt = time.Now().UTC()
	if s.TranscriptHandoff == "" {
		s.TranscriptHandoff = transcriptHandoffLabel()
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	dir := paths.DataDir()
	jpath := filepath.Join(dir, "live-status.json")
	if err := atomicWrite(jpath, data); err != nil {
		return err
	}
	line := FormatOneLine(s)
	lpath := filepath.Join(dir, "live-status-line.txt")
	return atomicWrite(lpath, []byte(line+"\n"))
}

// WritePTY updates HUD while the nested interactive CLI is front-most.
func WritePTY(st *state.Store, activeProvider, wd string) error {
	return writeSnap(Snapshot{
		Phase:             "pty",
		ActivePTYProvider: activeProvider,
		WorkingDir:        wd,
		TranscriptHandoff: transcriptHandoffLabel(),
		SwitchHotkey:      pty.DescribeSwitchHotkey(),
		LimitedProviders:  mergeLimited(st),
	})
}

// WriteDistill updates HUD while headless distill runs after a quota signal.
func WriteDistill(st *state.Store, distillProvider, wd string) error {
	return writeSnap(Snapshot{
		Phase:             "distill",
		DistillProvider:   distillProvider,
		WorkingDir:        wd,
		TranscriptHandoff: transcriptHandoffLabel(),
		SwitchHotkey:      pty.DescribeSwitchHotkey(),
		LimitedProviders:  mergeLimited(st),
	})
}

// WriteIdle marks post-distill / between-rotations state before the next PTY banner.
func WriteIdle(st *state.Store, wd string) error {
	return writeSnap(Snapshot{
		Phase:             "idle",
		WorkingDir:        wd,
		TranscriptHandoff: transcriptHandoffLabel(),
		SwitchHotkey:      pty.DescribeSwitchHotkey(),
		LimitedProviders:  mergeLimited(st),
	})
}

// Clear writes a minimal idle snapshot when leaving interactive mode.
func Clear() error {
	if !hudEnabled() {
		return nil
	}
	return writeSnap(Snapshot{Phase: "idle"})
}
