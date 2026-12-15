package pty

import (
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/acarl005/stripansi"
)

// ansiStripRing buffers ANSI-stripped PTY stdout for heuristic last-prompt extraction (bounded).
type ansiStripRing struct {
	mu  sync.Mutex
	buf []byte
	max int
}

func newAnsiStripRing(max int) *ansiStripRing {
	if max < 1024 {
		max = 16384
	}
	return &ansiStripRing{max: max}
}

func captureTailBytes() int {
	const def = 16384
	s := strings.TrimSpace(os.Getenv("SAPIEN_CAPTURE_TAIL_BYTES"))
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1024 {
		return def
	}
	const hardMax = 262144
	if n > hardMax {
		return hardMax
	}
	return n
}

func (r *ansiStripRing) Write(p []byte) (int, error) {
	clean := stripansi.Strip(string(p))
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf = append(r.buf, []byte(clean)...)
	if len(r.buf) > r.max {
		r.buf = r.buf[len(r.buf)-r.max:]
	}
	return len(p), nil
}

func (r *ansiStripRing) String() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return string(r.buf)
}
