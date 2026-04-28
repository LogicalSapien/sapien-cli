package providers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/handoff"
	"github.com/logicalsapien/sapien-cli/internal/ratelimit"
	"github.com/logicalsapien/sapien-cli/internal/session"
)

// Adapter is a config-driven headless provider (Phase 1).
type Adapter struct {
	def           config.Provider
	patterns      []string
	priority      int
	maxHistoryEx  int
	maxHandoffTok int
}

func NewAdapter(def config.Provider, mergedPatterns []string, maxHist, maxTok int) *Adapter {
	p := def.Priority
	if p == 0 {
		p = 99
	}
	if maxHist <= 0 {
		maxHist = 10
	}
	if maxTok <= 0 {
		maxTok = 3000
	}
	return &Adapter{def: def, patterns: mergedPatterns, priority: p, maxHistoryEx: maxHist, maxHandoffTok: maxTok}
}

func (a *Adapter) Name() string { return a.def.Name }

func (a *Adapter) Enabled() bool { return a.def.Enabled }

func (a *Adapter) Priority() int { return a.priority }

func (a *Adapter) CooldownMinutes() int {
	if a.def.CooldownMinutes <= 0 {
		return 60
	}
	return a.def.CooldownMinutes
}

func (a *Adapter) RateLimitPatterns() []string { return a.patterns }

func (a *Adapter) Available() bool {
	path, err := exec.LookPath(a.def.Command)
	return err == nil && path != ""
}

func (a *Adapter) RunInteractive(ctx context.Context, sess *session.Session) (*SwitchResult, error) {
	return nil, ErrInteractiveNotPhase1
}

func (a *Adapter) RunHeadless(ctx context.Context, prompt string, sess *session.Session) (string, *SwitchResult, error) {
	bin, err := exec.LookPath(a.def.Command)
	if err != nil {
		return "", nil, fmt.Errorf("provider %q: %w", a.def.Command, err)
	}

	args := headlessArgs(a.def, prompt)
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = wdFromSession(sess)
	cmd.Env = os.Environ()

	var stdoutBuf, stderrBuf bytes.Buffer
	var detected bool
	var detectMu sync.Mutex
	reList, err := ratelimit.CompilePatterns(a.patterns)
	if err != nil {
		return "", nil, err
	}
	sc := ratelimit.NewScanner(reList, func() {
		detectMu.Lock()
		detected = true
		detectMu.Unlock()
	})

	stdoutW := io.MultiWriter(&stdoutBuf, writerFunc(func(p []byte) (int, error) {
		sc.Feed(p)
		return len(p), nil
	}))
	stderrW := io.MultiWriter(&stderrBuf, writerFunc(func(p []byte) (int, error) {
		sc.Feed(p)
		return len(p), nil
	}))
	cmd.Stdout = stdoutW
	cmd.Stderr = stderrW

	runErr := cmd.Run()
	exit := 0
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		exit = exitErr.ExitCode()
	} else if runErr != nil {
		return "", nil, runErr
	}

	detectMu.Lock()
	limit := detected || exitIndicatesLimit(a.def.RateLimitExitCodes, exit)
	detectMu.Unlock()

	sw := &SwitchResult{
		RateLimitDetected: limit,
		ExitCode:          exit,
		Stderr:            stderrBuf.String(),
	}
	out := stdoutBuf.String()
	if limit {
		return out, sw, nil
	}
	if runErr != nil && !limit {
		return out, sw, runErr
	}
	return strings.TrimSpace(out), sw, nil
}

func exitIndicatesLimit(codes []int, exit int) bool {
	for _, c := range codes {
		if c == exit {
			return true
		}
	}
	return false
}

func wdFromSession(sess *session.Session) string {
	if sess != nil && sess.WorkingDir != "" {
		return sess.WorkingDir
	}
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}
	return wd
}

func headlessArgs(def config.Provider, prompt string) []string {
	flag := strings.TrimSpace(def.HeadlessFlag)
	if flag != "" {
		return []string{flag, prompt}
	}
	return []string{prompt}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func (a *Adapter) BuildHandoffPrompt(sess *session.Session, newPrompt string) string {
	return handoff.Build(sess, a.Name(), newPrompt, a.maxHistoryEx, a.maxHandoffTok)
}
