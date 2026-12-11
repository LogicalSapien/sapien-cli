//go:build !windows

package pty

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	creackpty "github.com/creack/pty"
	"golang.org/x/term"

	"github.com/logicalsapien/sapien-cli/internal/capture"
	"github.com/logicalsapien/sapien-cli/internal/ratelimit"
)

func drawTTYFooter(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	f, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if err != nil {
		return
	}
	defer f.Close()
	w, h, err := term.GetSize(int(f.Fd()))
	if err != nil || w <= 2 || h <= 1 {
		return
	}
	padded := padOrTruncateBar(line, w)
	// tmux-style: full-width inverse-video strip on the last row (may conflict with alternate-screen TUIs).
	seq := fmt.Sprintf("\x1b[s\x1b[%d;1H\x1b[2K\x1b[7m%s\x1b[0m\x1b[u", h, padded)
	_, _ = f.WriteString(seq)
}

func padOrTruncateBar(line string, width int) string {
	line = strings.TrimSpace(line)
	if width <= 0 {
		return ""
	}
	r := []rune(line)
	if len(r) > width {
		if width <= 1 {
			return string(r[:width])
		}
		return string(r[:width-1]) + "…"
	}
	return line + strings.Repeat(" ", width-len(r))
}

// Run starts path under a pseudo-terminal, copying stdin/stdout through the terminal while scanning output for rate limits.
// Stdin is switched to raw mode and SIGWINCH is forwarded so nested TUIs (e.g. Claude Code) render escape sequences correctly.
func Run(ctx context.Context, opt Options) (*Result, error) {
	if opt.Path == "" {
		return nil, errors.New("pty: empty path")
	}
	cmd := exec.CommandContext(ctx, opt.Path, opt.Args...)
	if opt.Dir != "" {
		cmd.Dir = opt.Dir
	}
	if len(opt.Env) > 0 {
		cmd.Env = opt.Env
	} else {
		cmd.Env = os.Environ()
	}

	ptmx, err := creackpty.Start(cmd)
	if err != nil {
		return nil, err
	}

	menu := opt.SwitchMenu
	if len(menu.Targets) > 0 && menu.Hotkey == 0 {
		menu.Hotkey = switchHotkeyFromEnv()
	}

	stdinFd := int(os.Stdin.Fd())
	var oldTerm *term.State
	if term.IsTerminal(stdinFd) {
		oldTerm, err = term.MakeRaw(stdinFd)
		if err != nil {
			oldTerm = nil
		}
	}
	if oldTerm != nil {
		defer func() {
			_ = term.Restore(stdinFd, oldTerm)
			RecoverTerminal()
		}()
	}
	defer func() { _ = ptmx.Close() }()

	resize := func() {
		w, h, err := term.GetSize(int(os.Stdout.Fd()))
		if err != nil {
			w, h, err = term.GetSize(int(os.Stderr.Fd()))
		}
		if err != nil {
			w, h, err = term.GetSize(stdinFd)
		}
		if err != nil || w <= 0 || h <= 0 {
			return
		}
		_ = creackpty.Setsize(ptmx, &creackpty.Winsize{
			Rows: uint16(h),
			Cols: uint16(w),
		})
	}
	resize()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGWINCH)
	defer signal.Stop(sigCh)
	go func() {
		for range sigCh {
			resize()
		}
	}()

	ring := newAnsiStripRing(captureTailBytes())
	baseOut := io.MultiWriter(os.Stdout, ring)

	var detected bool
	outWriter := io.Writer(baseOut)
	if len(opt.Patterns) > 0 {
		reList, err := ratelimit.CompilePatterns(opt.Patterns)
		if err != nil {
			return nil, err
		}
		sc := ratelimit.NewScanner(reList, func() {
			detected = true
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
			}
		})
		outWriter = &TeeWriter{W: baseOut, S: sc}
	}

	switchCh := make(chan string, 1)
	stdinInterrupt := make(chan struct{})
	var fwdWG sync.WaitGroup
	fwdWG.Add(1)
	go func() {
		defer fwdWG.Done()
		err := forwardStdin(ptmx, menu, func(name string) {
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
			}
			switchCh <- name
		}, stdinInterrupt)
		if err != nil && cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	}()

	copyDone := make(chan struct{})
	go func() {
		_, _ = io.Copy(outWriter, ptmx)
		close(copyDone)
	}()

	doneFooter := make(chan struct{})
	var footerWG sync.WaitGroup
	if strings.TrimSpace(opt.StatusTTYLine) != "" {
		line := opt.StatusTTYLine
		footerWG.Add(1)
		go func() {
			defer footerWG.Done()
			drawTTYFooter(line)
			t := time.NewTicker(3 * time.Second)
			defer t.Stop()
			for {
				select {
				case <-doneFooter:
					return
				case <-t.C:
					drawTTYFooter(line)
				}
			}
		}()
	}

	<-copyDone
	close(doneFooter)
	footerWG.Wait()

	waitErr := cmd.Wait()
	close(stdinInterrupt)
	fwdWG.Wait()

	exit := 0
	var ee *exec.ExitError
	if errors.As(waitErr, &ee) {
		exit = ee.ExitCode()
	}

	guess := capture.ExtractLastLikelyPrompt(ring.String())

	select {
	case sw := <-switchCh:
		return &Result{
			SwitchToProvider:      sw,
			ExitCode:              exit,
			RateLimitDetected:     false,
			CapturedQuestionGuess: guess,
		}, nil
	default:
	}

	limit := detected || exitIndicates(opt.RateExitCodes, exit)
	res := &Result{
		RateLimitDetected:     limit,
		ExitCode:              exit,
		CapturedQuestionGuess: guess,
	}
	if limit {
		res.StrippedTail = ring.String()
	}
	return res, nil
}

func exitIndicates(codes []int, exit int) bool {
	for _, c := range codes {
		if c == exit {
			return true
		}
	}
	return false
}
