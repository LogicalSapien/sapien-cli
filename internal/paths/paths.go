package paths

import (
	"os"
	"path/filepath"
	"strings"
)

func DataDir() string {
	if v := strings.TrimSpace(os.Getenv("SAPIEN_DATA_DIR")); v != "" {
		return ExpandHome(v)
	}
	if v := os.Getenv("XDG_DATA_HOME"); v != "" {
		return filepath.Join(v, "sapien")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".sapien"
	}
	return filepath.Join(home, ".sapien")
}

func ConfigPath() string {
	if v := os.Getenv("SAPIEN_CONFIG"); v != "" {
		return v
	}
	return filepath.Join(DataDir(), "config.yaml")
}

func StatePath() string {
	return filepath.Join(DataDir(), "state.json")
}

func SessionsDir() string {
	if v := os.Getenv("SAPIEN_SESSION_DIR"); v != "" {
		return ExpandHome(v)
	}
	return filepath.Join(DataDir(), "sessions")
}

func ExpandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return p
		}
		return filepath.Join(home, strings.TrimPrefix(p, "~/"))
	}
	return p
}
