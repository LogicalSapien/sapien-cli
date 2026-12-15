package version

import (
	"runtime/debug"
	"strings"
)

// Resolve returns display version and commit for CLI output.
// When ldflags leave version as "dev", module version and vcs revision from BuildInfo are used when present.
func Resolve(ldVersion, ldCommit string) (ver, commit string) {
	ver, commit = ldVersion, ldCommit
	if ver != "dev" && ver != "" {
		return trim(ver), trim(commit)
	}
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return coalesce(ver, "dev"), coalesce(commit, "none")
	}
	if bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		ver = bi.Main.Version
	}
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			if commit == "" || commit == "none" {
				commit = trimCommit(s.Value)
			}
		case "vcs.modified":
			if s.Value == "true" && !strings.Contains(ver, "dirty") {
				ver += "-dirty"
			}
		}
	}
	return coalesce(ver, "dev"), coalesce(commit, "none")
}

func trim(s string) string { return strings.TrimSpace(s) }

func trimCommit(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 12 {
		return s[:12]
	}
	return s
}

func coalesce(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
