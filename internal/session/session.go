package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/paths"
)

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

type Exchange struct {
	ID        string    `json:"id"`
	Role      Role      `json:"role"`
	Content   string    `json:"content"`
	Provider  string    `json:"provider"`
	Timestamp time.Time `json:"timestamp"`
	Truncated bool      `json:"truncated,omitempty"`
}

type ProviderSwitch struct {
	From          string    `json:"from"`
	To            string    `json:"to"`
	Reason        string    `json:"reason"`
	At            time.Time `json:"at"`
	ExchangeIndex int       `json:"exchange_index"`
}

type Session struct {
	ID               string           `json:"id"`
	StartedAt        time.Time        `json:"started_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
	SwitchCount      int              `json:"switch_count"`
	Exchanges        []Exchange       `json:"exchanges"`
	ProviderSwitches []ProviderSwitch `json:"provider_switches"`
	ModifiedFiles    []string         `json:"modified_files,omitempty"`
	WorkingDir       string           `json:"working_dir,omitempty"`
	// LastCapturedQuestion is a short heuristic extract (›/❯/>) from stripped PTY stdout before the last switch (Interactive PTY).
	LastCapturedQuestion string `json:"last_captured_question,omitempty"`
	// CompactionSummary is distill text or raw-export payload from the prior CLI (set on quota rotation; consumed on next handoff).
	CompactionSummary string `json:"compaction_summary,omitempty"`

	// PTYStatusBarLine is a tmux-style status snapshot for in-terminal footer drawing (not persisted).
	PTYStatusBarLine string `json:"-"`

	// InteractiveSwitchTargets lists other PTY provider names for the hotkey switch menu (set each RunInteractive; not persisted).
	InteractiveSwitchTargets []string `json:"-"`
}

func NewSession(wd string) *Session {
	id := uuid.New().String()[:8]
	now := time.Now().UTC()
	return &Session{
		ID:         id,
		StartedAt:  now,
		UpdatedAt:  now,
		WorkingDir: wd,
	}
}

func (s *Session) Append(role Role, content, provider string) {
	s.Exchanges = append(s.Exchanges, Exchange{
		ID:        "ex_" + uuid.New().String()[:6],
		Role:      role,
		Content:   content,
		Provider:  provider,
		Timestamp: time.Now().UTC(),
	})
	s.UpdatedAt = time.Now().UTC()
}

func (s *Session) RecordSwitch(from, to, reason string) {
	idx := len(s.Exchanges)
	s.ProviderSwitches = append(s.ProviderSwitches, ProviderSwitch{
		From:          from,
		To:            to,
		Reason:        reason,
		At:            time.Now().UTC(),
		ExchangeIndex: idx,
	})
	s.SwitchCount++
	s.UpdatedAt = time.Now().UTC()
}

type Store struct {
	dir string
}

func NewStore(cfg *config.Root) *Store {
	dir := cfg.Session.SessionsDir
	if dir == "" {
		dir = paths.SessionsDir()
	} else {
		dir = paths.ExpandHome(dir)
	}
	return &Store{dir: dir}
}

func (st *Store) pathFor(s *Session) string {
	ts := s.StartedAt.UTC().Format("2006-01-02T15-04-05Z")
	name := ts + "_" + s.ID + ".json"
	return filepath.Join(st.dir, name)
}

func (st *Store) Save(s *Session) error {
	if err := os.MkdirAll(st.dir, 0o700); err != nil {
		return err
	}
	s.UpdatedAt = time.Now().UTC()
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	p := st.pathFor(s)
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func LoadFile(path string) (*Session, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var sess Session
	if err := json.Unmarshal(data, &sess); err != nil {
		return nil, err
	}
	return &sess, nil
}
