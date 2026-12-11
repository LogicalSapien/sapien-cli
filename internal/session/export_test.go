package session_test

import (
	"strings"
	"testing"

	"github.com/logicalsapien/sapien-cli/internal/config"
	"github.com/logicalsapien/sapien-cli/internal/session"
)

func TestExportMarkdown_containsIDs(t *testing.T) {
	s := session.NewSession("/proj/sapien")
	s.Append(session.RoleUser, "hello", "claude")
	s.Append(session.RoleAssistant, "world", "claude")
	out := session.ExportMarkdown(s)
	if !strings.Contains(out, s.ID) || !strings.Contains(out, "hello") || !strings.Contains(out, "world") {
		t.Fatalf("unexpected markdown:\n%s", out)
	}
}

func TestStoreListAndFind(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Root{Session: config.Session{SessionsDir: dir}}
	st := session.NewStore(cfg)
	a := session.NewSession("/w")
	a.Append(session.RoleUser, "a", "p")
	if err := st.Save(a); err != nil {
		t.Fatal(err)
	}
	b := session.NewSession("/w")
	b.Append(session.RoleUser, "b", "p")
	if err := st.Save(b); err != nil {
		t.Fatal(err)
	}
	list, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("want 2 meta entries, got %d", len(list))
	}
	path, err := st.FindByID(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := session.LoadFile(path)
	if err != nil || loaded.ID != a.ID {
		t.Fatalf("find/load: err=%v id=%v", err, loaded)
	}
}
