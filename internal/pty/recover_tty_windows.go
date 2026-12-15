//go:build windows

package pty

import "io"

func RecoverTTY(w io.Writer) { _ = w }

func RecoverTerminal() {}
