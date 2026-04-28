package providers

import (
	"context"
	"errors"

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
}

type Provider interface {
	Name() string
	Available() bool
	RunInteractive(ctx context.Context, sess *session.Session) (*SwitchResult, error)
	RunHeadless(ctx context.Context, prompt string, sess *session.Session) (string, *SwitchResult, error)
	BuildHandoffPrompt(sess *session.Session, newPrompt string) string
	RateLimitPatterns() []string
	CooldownMinutes() int
	Priority() int
	Enabled() bool
}

var ErrInteractiveNotPhase1 = errors.New("interactive mode is not available in phase 1 (use headless prompt)")
