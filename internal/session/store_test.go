package session_test

import (
	"path/filepath"
	"testing"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/session"
)

func TestStoreRoundtrip(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Root{
		Session: config.Session{SessionsDir: dir},
	}
	st := session.NewStore(cfg)
	s := session.NewSession("/project")
	s.Append(session.RoleUser, "hi", "claude")
	s.Append(session.RoleAssistant, "yo", "claude")
	if err := st.Save(s); err != nil {
		t.Fatal(err)
	}
	matches, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("glob: %v matches=%v", err, matches)
	}
	loaded, err := session.LoadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Exchanges) != 2 || loaded.Exchanges[1].Content != "yo" {
		t.Fatalf("unexpected payload: %+v", loaded.Exchanges)
	}
}
