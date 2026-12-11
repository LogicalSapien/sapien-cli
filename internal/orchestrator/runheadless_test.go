package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/providers"
	"github.com/logicalsapien/sapien-cli/internal/session"
	"github.com/logicalsapien/sapien-cli/internal/state"
)

type stubProv struct {
	name        string
	prio        int
	call        int
	limitOnce   bool
	limitAlways bool
	execFail    bool
	out         string
}

func (s *stubProv) Name() string                                       { return s.name }
func (s *stubProv) Enabled() bool                                      { return true }
func (s *stubProv) Priority() int                                      { return s.prio }
func (s *stubProv) CooldownMinutes() int                               { return 1 }
func (s *stubProv) RateLimitPatterns() []string                        { return nil }
func (s *stubProv) Available() bool                                    { return true }
func (s *stubProv) BuildHandoffPrompt(*session.Session, string) string { return "HANDOFF" }
func (s *stubProv) SupportsInteractive() bool                          { return true }
func (s *stubProv) RunInteractive(context.Context, *session.Session) (*providers.SwitchResult, error) {
	return &providers.SwitchResult{}, nil
}

func (s *stubProv) RunHeadless(context.Context, string, *session.Session) (string, *providers.SwitchResult, error) {
	s.call++
	if s.execFail {
		return "", nil, fmt.Errorf("fail")
	}
	if s.limitAlways {
		return "", &providers.SwitchResult{RateLimitDetected: true}, nil
	}
	if s.limitOnce && s.call == 1 {
		return "partial", &providers.SwitchResult{RateLimitDetected: true}, nil
	}
	if s.out != "" {
		return s.out, &providers.SwitchResult{}, nil
	}
	return "ok", &providers.SwitchResult{}, nil
}

func TestRunHeadless_rotatesOnRateLimit(t *testing.T) {
	dir := t.TempDir()
	st := state.NewStore(filepath.Join(dir, "state.json"))
	cfg := &config.Root{
		DefaultProvider: "p1",
		Session: config.Session{
			AutoSave:            false,
			MaxHistoryExchanges: 10,
			MaxHandoffTokens:    3000,
			SessionsDir:         filepath.Join(dir, "sessions"),
		},
	}
	if err := config.EnsureDirs(cfg); err != nil {
		t.Fatal(err)
	}
	sessStore := session.NewStore(cfg)

	p1 := &stubProv{name: "p1", prio: 1, limitOnce: true}
	p2 := &stubProv{name: "p2", prio: 2, out: "from-p2"}

	opt := Options{
		Logger:        slog.Default(),
		ProviderChain: []providers.Provider{p1, p2},
	}

	sess, err := RunHeadless(context.Background(), cfg, "hello", nil, st, sessStore, opt)
	if err != nil {
		t.Fatal(err)
	}
	if sess == nil || len(sess.Exchanges) == 0 {
		t.Fatalf("expected session exchanges")
	}
	last := sess.Exchanges[len(sess.Exchanges)-1]
	if last.Role != session.RoleAssistant || last.Content != "from-p2" {
		t.Fatalf("unexpected tail: %+v", last)
	}
	if len(sess.ProviderSwitches) != 1 || sess.ProviderSwitches[0].Reason != "rate_limit" {
		t.Fatalf("expected switch metadata: %+v", sess.ProviderSwitches)
	}
}

func TestRunHeadless_allProvidersLimited(t *testing.T) {
	dir := t.TempDir()
	st := state.NewStore(filepath.Join(dir, "state.json"))
	cfg := &config.Root{
		DefaultProvider: "p1",
		Session: config.Session{
			AutoSave:            false,
			SessionsDir:         filepath.Join(dir, "sessions"),
			MaxHistoryExchanges: 10,
			MaxHandoffTokens:    3000,
		},
	}
	if err := config.EnsureDirs(cfg); err != nil {
		t.Fatal(err)
	}
	sessStore := session.NewStore(cfg)
	a := &stubProv{name: "p1", prio: 1, limitAlways: true}
	b := &stubProv{name: "p2", prio: 2, limitAlways: true}
	opt := Options{
		Logger:        slog.Default(),
		ProviderChain: []providers.Provider{a, b},
	}
	_, err := RunHeadless(context.Background(), cfg, "hello", nil, st, sessStore, opt)
	if !errors.Is(err, state.ErrWouldWait) {
		t.Fatalf("want ErrWouldWait, got %v", err)
	}
}

func TestRunHeadless_execErrorRotates(t *testing.T) {
	dir := t.TempDir()
	st := state.NewStore(filepath.Join(dir, "state.json"))
	cfg := &config.Root{
		DefaultProvider: "p1",
		Session: config.Session{
			AutoSave:            false,
			SessionsDir:         filepath.Join(dir, "sessions"),
			MaxHistoryExchanges: 10,
			MaxHandoffTokens:    3000,
		},
	}
	if err := config.EnsureDirs(cfg); err != nil {
		t.Fatal(err)
	}
	sessStore := session.NewStore(cfg)
	p1 := &stubProv{name: "p1", prio: 1, execFail: true}
	p2 := &stubProv{name: "p2", prio: 2, out: "recovered"}
	opt := Options{Logger: slog.Default(), ProviderChain: []providers.Provider{p1, p2}}
	sess, err := RunHeadless(context.Background(), cfg, "hello", nil, st, sessStore, opt)
	if err != nil {
		t.Fatal(err)
	}
	last := sess.Exchanges[len(sess.Exchanges)-1]
	if last.Content != "recovered" {
		t.Fatalf("want recovered, got %q", last.Content)
	}
}

func TestRunInteractive_smoke(t *testing.T) {
	dir := t.TempDir()
	st := state.NewStore(filepath.Join(dir, "state.json"))
	cfg := &config.Root{
		DefaultProvider: "p1",
		Session: config.Session{
			AutoSave:            false,
			SessionsDir:         filepath.Join(dir, "sessions"),
			MaxHistoryExchanges: 10,
			MaxHandoffTokens:    3000,
		},
	}
	if err := config.EnsureDirs(cfg); err != nil {
		t.Fatal(err)
	}
	sessStore := session.NewStore(cfg)
	p := &stubProv{name: "p1", prio: 1}
	opt := Options{ProviderChain: []providers.Provider{p}}
	sess, err := RunInteractive(context.Background(), cfg, "", nil, st, sessStore, opt)
	if err != nil {
		t.Fatal(err)
	}
	if sess == nil {
		t.Fatal("nil session")
	}
}

func TestRunHeadless_explicitUnknownProvider_errors(t *testing.T) {
	dir := t.TempDir()
	st := state.NewStore(filepath.Join(dir, "state.json"))
	cfg := &config.Root{
		DefaultProvider: "p1",
		Session: config.Session{
			AutoSave:            false,
			SessionsDir:         filepath.Join(dir, "sessions"),
			MaxHistoryExchanges: 10,
			MaxHandoffTokens:    3000,
		},
	}
	if err := config.EnsureDirs(cfg); err != nil {
		t.Fatal(err)
	}
	sessStore := session.NewStore(cfg)
	p1 := &stubProv{name: "p1", prio: 1}
	opt := Options{
		Logger:           slog.Default(),
		ProviderChain:    []providers.Provider{p1},
		StartName:        "not-a-provider",
		ExplicitProvider: true,
	}
	_, err := RunHeadless(context.Background(), cfg, "hello", nil, st, sessStore, opt)
	if err == nil {
		t.Fatal("expected error for unknown explicit provider")
	}
}

func TestRunHeadless_compactionRunBypassesSavedCooldown(t *testing.T) {
	dir := t.TempDir()
	st := state.NewStore(filepath.Join(dir, "state.json"))
	if err := st.MarkLimited("p1", time.Hour, nil); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Root{
		DefaultProvider: "p1",
		Session: config.Session{
			AutoSave:            false,
			SessionsDir:         filepath.Join(dir, "sessions"),
			MaxHistoryExchanges: 10,
			MaxHandoffTokens:    3000,
		},
	}
	if err := config.EnsureDirs(cfg); err != nil {
		t.Fatal(err)
	}
	sessStore := session.NewStore(cfg)
	p1 := &stubProv{name: "p1", prio: 1, out: "compact-ok"}
	opt := Options{
		Logger:           slog.Default(),
		ProviderChain:    []providers.Provider{p1},
		StartName:        "p1",
		ExplicitProvider: true,
		CompactionRun:    true,
	}
	sess, err := RunHeadless(context.Background(), cfg, "hello", nil, st, sessStore, opt)
	if err != nil {
		t.Fatal(err)
	}
	if sess == nil {
		t.Fatal("nil session")
	}
	last := sess.Exchanges[len(sess.Exchanges)-1]
	if last.Role != session.RoleAssistant || last.Content != "compact-ok" {
		t.Fatalf("unexpected tail %+v", last)
	}
}

func TestRunHeadless_compactionErrIncludesDistillDebug(t *testing.T) {
	dir := t.TempDir()
	st := state.NewStore(filepath.Join(dir, "state.json"))
	cfg := &config.Root{
		DefaultProvider: "p1",
		Session: config.Session{
			AutoSave:            false,
			SessionsDir:         filepath.Join(dir, "sessions"),
			MaxHistoryExchanges: 10,
			MaxHandoffTokens:    3000,
		},
	}
	if err := config.EnsureDirs(cfg); err != nil {
		t.Fatal(err)
	}
	sessStore := session.NewStore(cfg)
	p1 := &stubProv{name: "p1", prio: 1, limitAlways: true}
	opt := Options{
		Logger:           slog.Default(),
		ProviderChain:    []providers.Provider{p1},
		StartName:        "p1",
		ExplicitProvider: true,
		CompactionRun:    true,
	}
	_, err := RunHeadless(context.Background(), cfg, "hello", nil, st, sessStore, opt)
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, state.ErrWouldWait) {
		t.Fatalf("want wrapped ErrWouldWait, got %v", err)
	}
	if !strings.Contains(err.Error(), "distill_debug") {
		t.Fatalf("expected distill_debug in: %v", err)
	}
	if !strings.Contains(err.Error(), "classified_as_quota") {
		t.Fatalf("expected rate-limit classification note: %v", err)
	}
}
