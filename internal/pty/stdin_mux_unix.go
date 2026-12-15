//go:build !windows

package pty

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

var errStdinInterrupted = errors.New("stdin forwarding interrupted")

const stdinPoll = 80 * time.Millisecond

// forwardStdin copies stdin to ptmx. interrupt is closed when the PTY session is done so we stop
// stealing keystrokes before restoring cooked terminal mode.
func forwardStdin(ptmx io.Writer, menu SwitchMenuOptions, onPick func(name string), interrupt <-chan struct{}) error {
	defer func() { _ = os.Stdin.SetReadDeadline(time.Time{}) }()

	if menu.Hotkey == 0 || len(menu.Targets) == 0 {
		return copyStdinToPTY(ptmx, interrupt)
	}
	buf := make([]byte, 4096)
	for {
		n, err := readStdinChunk(buf, interrupt)
		if errors.Is(err, errStdinInterrupted) {
			return nil
		}
		if n > 0 {
			start := 0
			for i := 0; i < n; i++ {
				if buf[i] != menu.Hotkey {
					continue
				}
				if i > start {
					if _, werr := ptmx.Write(buf[start:i]); werr != nil {
						return werr
					}
				}
				choice := readSwitchChoiceCtx(menu.Targets, os.Stdin, os.Stderr, interrupt)
				if choice != "" {
					onPick(choice)
					return nil
				}
				start = i + 1
			}
			if start < n {
				if _, werr := ptmx.Write(buf[start:n]); werr != nil {
					return werr
				}
			}
		}
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

func readStdinChunk(buf []byte, interrupt <-chan struct{}) (int, error) {
	for {
		select {
		case <-interrupt:
			return 0, errStdinInterrupted
		default:
		}
		if err := os.Stdin.SetReadDeadline(time.Now().Add(stdinPoll)); err != nil {
			return os.Stdin.Read(buf)
		}
		n, err := os.Stdin.Read(buf)
		if err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) {
				continue
			}
			return n, err
		}
		return n, nil
	}
}

func copyStdinToPTY(ptmx io.Writer, interrupt <-chan struct{}) error {
	buf := make([]byte, 4096)
	for {
		n, err := readStdinChunk(buf, interrupt)
		if errors.Is(err, errStdinInterrupted) {
			return nil
		}
		if n > 0 {
			if _, werr := ptmx.Write(buf[:n]); werr != nil {
				return werr
			}
		}
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

// readSwitchChoice wraps readSwitchChoiceCtx for tests that do not need interrupt teardown.
func readSwitchChoice(targets []string, stdin io.Reader, stderr io.Writer) string {
	return readSwitchChoiceCtx(targets, stdin, stderr, nil)
}

func readSwitchChoiceCtx(targets []string, stdin io.Reader, stderr io.Writer, interrupt <-chan struct{}) string {
	if len(targets) == 0 {
		return ""
	}
	_, _ = fmt.Fprintf(stderr, "\x07\r\n\x1b[7m[sapien]\x1b[0m Switch CLI — digit to pick (q=cancel):\r\n")
	for i, t := range targets {
		_, _ = fmt.Fprintf(stderr, "  [%d] %s\r\n", i+1, t)
	}
	var b [1]byte

	if interrupt != nil {
		if f, ok := stdin.(*os.File); ok {
			type res struct {
				n   int
				err error
			}
			ch := make(chan res, 1)
			go func() {
				n, err := f.Read(b[:])
				ch <- res{n, err}
			}()
			select {
			case <-interrupt:
				_ = f.SetReadDeadline(time.Now())
				r := <-ch
				if r.err != nil && !errors.Is(r.err, os.ErrDeadlineExceeded) {
					return ""
				}
				return ""
			case r := <-ch:
				if r.err != nil || r.n == 0 {
					return ""
				}
				return pickSwitchDigit(b[0], targets)
			}
		}
	}

	n, err := stdin.Read(b[:])
	if err != nil || n == 0 {
		return ""
	}
	return pickSwitchDigit(b[0], targets)
}

func pickSwitchDigit(b byte, targets []string) string {
	switch {
	case b == 'q' || b == 'Q' || b == 0x1b:
		return ""
	case b >= '1' && b <= '9':
		idx := int(b - '1')
		if idx >= 0 && idx < len(targets) {
			return targets[idx]
		}
	}
	return ""
}
