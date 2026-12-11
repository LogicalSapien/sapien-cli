//go:build windows

package pty

import (
	"context"
)

// Run is not supported on Windows builds (PTY multiplexing targets Unix terminals).
func Run(ctx context.Context, opt Options) (*Result, error) {
	_ = ctx
	_ = opt
	return nil, ErrInteractiveUnsupported
}
