package config

import "testing"

func TestMigrateLegacyCursorAgent(t *testing.T) {
	t.Parallel()
	root := &Root{
		Providers: []Provider{
			{Name: "cursor-agent", Command: "agent", Mode: "headless", HeadlessFlag: "--message"},
		},
	}
	migrateLegacyCursorAgent(root)
	p := root.Providers[0]
	if p.Mode != "pty" {
		t.Fatalf("mode: got %q want pty", p.Mode)
	}
	if p.HeadlessFlag != "--print" {
		t.Fatalf("headless_flag: got %q want --print", p.HeadlessFlag)
	}
}

func TestMigrateLegacyCodexExec(t *testing.T) {
	t.Parallel()
	root := &Root{
		Providers: []Provider{
			{Name: "codex", Command: "codex", Mode: "pty", HeadlessFlag: "--print"},
		},
	}
	migrateLegacyCodexExec(root)
	p := root.Providers[0]
	if p.HeadlessFlag != "exec" {
		t.Fatalf("headless_flag: got %q want exec", p.HeadlessFlag)
	}
}
