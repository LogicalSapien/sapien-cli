package providers

import (
	"context"
	"errors"
	"time"

	"github.com/logicalsapien/sapien-cli/internal/session"
)

type Status string

const (
	StatusActive   Status = "active"
	StatusLimited  Status = "limited"
	StatusUnknown  Status = "unknown"
	StatusDisabled Status = "disabled"
)

type SwitchResult struct {
	RateLimitDetected bool
	ExitCode          int
	Stderr            string
	// SwitchToProvider is set when the user chose another CLI via the in-session hotkey menu (interactive PTY).
	SwitchToProvider string
	// ResetHint is set when rate-limit output included a parseable reset time (e.g. "try again at 4:04 PM").
	ResetHint *time.Time
}

type Provider interface {
	Name() string
	Available() bool
	SupportsInteractive() bool
	RunInteractive(ctx context.Context, sess *session.Session) (*SwitchResult, error)
	RunHeadless(ctx context.Context, prompt string, sess *session.Session) (string, *SwitchResult, error)
	BuildHandoffPrompt(sess *session.Session, newPrompt string) string
	RateLimitPatterns() []string
	CooldownMinutes() int
	Priority() int
	Enabled() bool
}

// ErrInteractiveSkip means this provider cannot host an interactive PTY session (e.g. headless-only config).
var ErrInteractiveSkip = errors.New("provider skipped for interactive mode")
