package pty

import (
	"io"

	"github.com/logicalsapien/sapien-cli/internal/ratelimit"
)

// TeeWriter writes to W and feeds p through the rate-limit scanner (PRD §9 stream scan).
type TeeWriter struct {
	W io.Writer
	S *ratelimit.Scanner
}

func (t *TeeWriter) Write(p []byte) (int, error) {
	t.S.Feed(p)
	return t.W.Write(p)
}
