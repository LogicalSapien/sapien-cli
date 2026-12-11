package state

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/logicalsapien/sapien-cli/internal/paths"
)

type ProviderEntry struct {
	Status            string     `json:"status"`
	LimitedAt         *time.Time `json:"limited_at"`
	AvailableAt       *time.Time `json:"available_at"`
	RequestCountToday int        `json:"request_count_today"`
	LastUsed          *time.Time `json:"last_used"`
}

type Root struct {
	ActiveProvider string                    `json:"active_provider"`
	Providers      map[string]*ProviderEntry `json:"providers"`
	UpdatedAt      time.Time                 `json:"updated_at"`
}

type Store struct {
	path string
	mu   sync.Mutex
}

func NewStore(path string) *Store {
	if path == "" {
		path = paths.StatePath()
	}
	return &Store{path: path}
}

func (s *Store) Load() (*Root, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadLocked()
}

func (s *Store) loadLocked() (*Root, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return emptyRoot(), nil
		}
		return nil, err
	}
	var r Root
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	if r.Providers == nil {
		r.Providers = map[string]*ProviderEntry{}
	}
	return &r, nil
}

func emptyRoot() *Root {
	return &Root{
		Providers: map[string]*ProviderEntry{},
		UpdatedAt: time.Now().UTC(),
	}
}

func (s *Store) Save(r *Root) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r.UpdatedAt = time.Now().UTC()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// MarkLimited records a rate-limit cooldown for provider. If resetHint is non-nil and is shortly after now,
// AvailableAt uses that time (e.g. parsed from agent text like "try again at 4:04 PM"); otherwise now+cooldown.
func (s *Store) MarkLimited(provider string, cooldown time.Duration, resetHint *time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.loadLocked()
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	if r.Providers[provider] == nil {
		r.Providers[provider] = &ProviderEntry{}
	}
	e := r.Providers[provider]
	e.Status = "limited"
	t := now
	e.LimitedAt = &t
	avail := now.Add(cooldown)
	if resetHint != nil {
		rh := resetHint.UTC()
		if rh.After(now) && rh.Sub(now) < 8*24*time.Hour {
			avail = rh
		}
	}
	availT := avail
	e.AvailableAt = &availT
	r.ActiveProvider = provider
	return s.saveLocked(r)
}

// Reset clears all cooldown bookkeeping (same as deleting state.json).
func (s *Store) Reset() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked(emptyRoot())
}

func (s *Store) saveLocked(r *Root) error {
	r.UpdatedAt = time.Now().UTC()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) ClearCooldown(provider string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.loadLocked()
	if err != nil {
		return err
	}
	if r.Providers[provider] == nil {
		r.Providers[provider] = &ProviderEntry{}
	}
	e := r.Providers[provider]
	e.Status = "active"
	e.LimitedAt = nil
	e.AvailableAt = nil
	return s.saveLocked(r)
}

func (s *Store) MarkActive(provider string, bumpRequests bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.loadLocked()
	if err != nil {
		return err
	}
	if r.Providers[provider] == nil {
		r.Providers[provider] = &ProviderEntry{}
	}
	e := r.Providers[provider]
	e.Status = "active"
	now := time.Now().UTC()
	e.LastUsed = &now
	if bumpRequests {
		e.RequestCountToday++
	}
	r.ActiveProvider = provider
	return s.saveLocked(r)
}

func (s *Store) IsAvailable(name string, cooldownMinutes int) (bool, *ProviderEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.loadLocked()
	if err != nil {
		return false, nil, err
	}
	ent := r.Providers[name]
	if ent == nil {
		return true, nil, nil
	}
	if ent.Status != "limited" {
		return true, ent, nil
	}
	if ent.AvailableAt != nil && time.Now().UTC().After(*ent.AvailableAt) {
		return true, ent, nil
	}
	return false, ent, nil
}

func ResetDailyCountsIfNeeded(r *Root) error {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	for _, e := range r.Providers {
		if e == nil || e.LastUsed == nil {
			continue
		}
		if e.LastUsed.UTC().Truncate(24 * time.Hour).Before(today) {
			e.RequestCountToday = 0
		}
	}
	return nil
}

var ErrWouldWait = errors.New("all providers rate limited")
