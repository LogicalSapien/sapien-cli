package session

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Meta summarizes a stored session file for listing.
type Meta struct {
	ID        string
	Path      string
	StartedAt time.Time
	UpdatedAt time.Time
	Size      int64
}

// List scans sessions dir for JSON files (newest updated_at first).
func (st *Store) List() ([]Meta, error) {
	matches, err := filepath.Glob(filepath.Join(st.dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var metas []Meta
	for _, path := range matches {
		s, err := LoadFile(path)
		if err != nil {
			continue
		}
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		metas = append(metas, Meta{
			ID:        s.ID,
			Path:      path,
			StartedAt: s.StartedAt,
			UpdatedAt: s.UpdatedAt,
			Size:      info.Size(),
		})
	}
	sort.Slice(metas, func(i, j int) bool {
		return metas[i].UpdatedAt.After(metas[j].UpdatedAt)
	})
	return metas, nil
}

// FindByID resolves the session file path for a short session id.
func (st *Store) FindByID(id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return "", os.ErrNotExist
	}
	list, err := st.List()
	if err != nil {
		return "", err
	}
	for _, m := range list {
		if m.ID == id {
			return m.Path, nil
		}
	}
	pattern := filepath.Join(st.dir, "*_"+id+".json")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return "", err
	}
	if len(matches) == 0 {
		return "", os.ErrNotExist
	}
	sort.Strings(matches)
	return matches[len(matches)-1], nil
}
