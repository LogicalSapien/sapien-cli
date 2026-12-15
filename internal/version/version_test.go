package version_test

import (
	"testing"

	"github.com/logicalsapien/sapien-cli/internal/version"
)

func TestResolve_releaseLdflags(t *testing.T) {
	v, c := version.Resolve("1.2.3", "abc123")
	if v != "1.2.3" || c != "abc123" {
		t.Fatalf("got %q %q", v, c)
	}
}

func TestResolve_devFallback(t *testing.T) {
	v, c := version.Resolve("dev", "none")
	if v == "" {
		t.Fatal("expected non-empty version")
	}
	// In normal test binaries BuildInfo often has (devel); commit may be populated from VCS or stay 'none'.
	t.Log(v, c)
}
