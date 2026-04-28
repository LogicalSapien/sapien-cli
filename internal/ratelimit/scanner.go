package ratelimit

import (
	"regexp"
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

func (s *Scanner) Feed(data []byte) bool {
	clean := stripansi.Strip(string(data))
	s.mu.Lock()
	defer s.mu.Unlock()
	s.buf = append(s.buf, []byte(clean)...)
	if len(s.buf) > 4096 {
		s.buf = s.buf[len(s.buf)-4096:]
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
