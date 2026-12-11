package transcripts

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Fetch returns best-effort transcript text from local agent stores for handoff/compaction.
// source describes where data came from; err is only for unexpected I/O failures.
func Fetch(providerName string) (raw string, source string, err error) {
	name := strings.ToLower(strings.TrimSpace(providerName))
	switch name {
	case "codex":
		raw, source, err = fetchCodexExport()
	case "claude":
		raw, source, err = fetchClaudeExport()
	case "cursor-agent", "cursor", "gemini":
		return "", name + ":export-not-implemented-yet", nil
	default:
		return "", name + ":unsupported", nil
	}
	if err != nil {
		return "", "", err
	}
	raw = applyRawTranscriptFilter(name, raw)
	return raw, source, nil
}

// latestExportUnder picks newest *.json / *.jsonl under dir by modtime (same heuristic as Codex path).
func latestExportUnder(dir string, labelPrefix string) (raw string, source string, err error) {
	if fi, statErr := os.Stat(dir); statErr != nil || !fi.IsDir() {
		if os.IsNotExist(statErr) {
			return "", labelPrefix + ":no-json-under-" + dir, nil
		}
		if statErr != nil {
			return "", "", statErr
		}
		return "", labelPrefix + ":no-json-under-" + dir, nil
	}
	var latestPath string
	var latestMod time.Time
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return nil
		}
		lower := strings.ToLower(path)
		if !strings.HasSuffix(lower, ".jsonl") && !strings.HasSuffix(lower, ".json") {
			return nil
		}
		fi, e := d.Info()
		if e != nil {
			return nil
		}
		if fi.ModTime().After(latestMod) {
			latestMod = fi.ModTime()
			latestPath = path
		}
		return nil
	})
	if latestPath == "" {
		return "", labelPrefix + ":no-json-under-" + dir, nil
	}
	data, err := os.ReadFile(latestPath)
	if err != nil {
		return "", "", err
	}
	s := string(data)
	const maxBytes = 512 * 1024
	if len(s) > maxBytes {
		s = s[len(s)-maxBytes:]
	}
	return s, labelPrefix + ":" + latestPath, nil
}

func fetchCodexExport() (raw string, source string, err error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}
	root := filepath.Join(home, ".codex", "sessions")
	return latestExportUnder(root, "codex")
}

// fetchClaudeExport reads Claude Code local transcripts (~/.claude/projects/<project>/<session>.jsonl).
// Like Codex, we take newest-by-mtime across the tree (approximation when cwd/session mapping isn't wired).
func fetchClaudeExport() (raw string, source string, err error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}
	root := filepath.Join(home, ".claude", "projects")
	return latestExportUnder(root, "claude")
}
