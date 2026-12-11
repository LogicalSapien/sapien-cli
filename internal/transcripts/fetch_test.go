package transcripts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFetch_codex_emptyDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	_ = os.MkdirAll(filepath.Join(dir, ".codex", "sessions", "s1"), 0o700)
	raw, src, err := fetchCodexExport()
	if err != nil {
		t.Fatal(err)
	}
	if raw != "" {
		t.Fatalf("expected empty, got len %d", len(raw))
	}
	if !strings.Contains(src, "no-json-under") {
		t.Fatalf("unexpected src %q", src)
	}
}

func TestFetch_codex_readsLatestJsonl(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	sess := filepath.Join(dir, ".codex", "sessions", "a")
	if err := os.MkdirAll(sess, 0o700); err != nil {
		t.Fatal(err)
	}
	oldFile := filepath.Join(sess, "old.jsonl")
	newFile := filepath.Join(sess, "new.jsonl")
	if err := os.WriteFile(oldFile, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(15 * time.Millisecond)
	if err := os.WriteFile(newFile, []byte(`{"role":"user","msg":"hello"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, src, err := fetchCodexExport()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(raw, "hello") {
		t.Fatalf("got %q", raw)
	}
	if !strings.Contains(src, "new.jsonl") {
		t.Fatalf("src %q", src)
	}
}

func TestFetch_codex_prefersNewestJsonOrJsonl(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	sess := filepath.Join(dir, ".codex", "sessions", "day")
	if err := os.MkdirAll(sess, 0o700); err != nil {
		t.Fatal(err)
	}
	jsonlPath := filepath.Join(sess, "older.jsonl")
	jsonPath := filepath.Join(sess, "rollout-newer.json")
	if err := os.WriteFile(jsonlPath, []byte("jsonl-old"), 0o600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(15 * time.Millisecond)
	if err := os.WriteFile(jsonPath, []byte(`{"msg":"from-json"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, src, err := fetchCodexExport()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(raw, "from-json") {
		t.Fatalf("got %q", raw)
	}
	if !strings.Contains(src, "rollout-newer.json") {
		t.Fatalf("src %q", src)
	}
}

func TestFetch_claude_emptyProjects(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	_ = os.MkdirAll(filepath.Join(dir, ".claude", "projects", "p1"), 0o700)
	raw, src, err := Fetch("claude")
	if err != nil {
		t.Fatal(err)
	}
	if raw != "" {
		t.Fatalf("expected empty, got len %d", len(raw))
	}
	if !strings.Contains(src, "no-json-under") {
		t.Fatalf("unexpected src %q", src)
	}
}

func TestFetch_claude_readsLatestJsonl(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	proj := filepath.Join(dir, ".claude", "projects", "-Users-me-app")
	if err := os.MkdirAll(proj, 0o700); err != nil {
		t.Fatal(err)
	}
	oldFile := filepath.Join(proj, "old.jsonl")
	newFile := filepath.Join(proj, "new.jsonl")
	if err := os.WriteFile(oldFile, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(15 * time.Millisecond)
	if err := os.WriteFile(newFile, []byte(`{"role":"user","msg":"claude-line"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, src, err := Fetch("claude")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(raw, "claude-line") {
		t.Fatalf("got %q", raw)
	}
	if !strings.Contains(src, "new.jsonl") {
		t.Fatalf("src %q", src)
	}
}
