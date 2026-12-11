package orchestrator

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/state"
)

func TestAllLimitedMessageFormats(t *testing.T) {
	dir := t.TempDir()
	st := state.NewStore(filepath.Join(dir, "state.json"))
	if err := st.MarkLimited("alpha", 30*time.Minute, nil); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Root{
		Providers: []config.Provider{{Name: "alpha", Enabled: true}},
	}
	msg := allLimitedMessage(st, cfg, false)
	if !strings.Contains(msg, "All configured") || !strings.Contains(msg, "alpha") {
		t.Fatalf("unexpected message: %s", msg)
	}
}
