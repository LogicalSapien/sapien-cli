package ratelimit

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/acarl005/stripansi"
)

// Scanner buffers stripped output and detects rate-limit patterns (PRD §9).
type Scanner struct {
	patterns []*regexp.Regexp
	mu       sync.Mutex
	buf      []byte
	OnDetect func()
}

func CompilePatterns(raw []string) ([]*regexp.Regexp, error) {
	out := make([]*regexp.Regexp, 0, len(raw))
	for _, s := range raw {
		if s == "" {
			continue
		}
		re, err := regexp.Compile("(?i)" + regexp.QuoteMeta(s))
		if err != nil {
			return nil, err
		}
		out = append(out, re)
	}
	return out, nil
}

// defaultScannerTailBytes is larger than the historic 4096-byte window so nested TUIs
// (Ink/blessed etc.) can redraw heavily after a quota line without scrolling the phrase
// out of the retained tail before we pattern-match.
const defaultScannerTailBytes = 65536

func scannerTailBytes() int {
	const hardMin = 4096
	const hardMax = 262144
	s := strings.TrimSpace(os.Getenv("SAPIEN_RATELIMIT_TAIL_BYTES"))
	if s == "" {
		return defaultScannerTailBytes
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < hardMin {
		return defaultScannerTailBytes
	}
	if n > hardMax {
		return hardMax
	}
	return n
}

func (s *Scanner) Feed(data []byte) bool {
	clean := stripansi.Strip(string(data))
	s.mu.Lock()
	defer s.mu.Unlock()
	s.buf = append(s.buf, []byte(clean)...)
	max := scannerTailBytes()
	if len(s.buf) > max {
		s.buf = s.buf[len(s.buf)-max:]
	}
	for _, pat := range s.patterns {
		if pat.Match(s.buf) {
			if s.OnDetect != nil {
				s.OnDetect()
			}
			return true
		}
	}
	return false
}

func NewScanner(patterns []*regexp.Regexp, onDetect func()) *Scanner {
	return &Scanner{patterns: patterns, OnDetect: onDetect}
}
