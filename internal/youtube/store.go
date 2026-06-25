package youtube

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Store persists per-target History as JSON under a base directory, one file
// per target. It is the mechanism that turns the API's snapshot-only data into
// a growth time series: each run loads the prior History, the caller appends a
// fresh snapshot, and the result is saved back.
type Store struct {
	dir string
}

// NewStore returns a Store rooted at dir. The directory is created lazily on
// the first Save, so constructing a Store never touches the filesystem.
func NewStore(dir string) *Store {
	return &Store{dir: dir}
}

// DefaultDir is the conventional location for accumulated histories:
// <user-config-dir>/ytgrowth (e.g. ~/.config/ytgrowth on Linux,
// ~/Library/Application Support/ytgrowth on macOS).
func DefaultDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "ytgrowth"), nil
}

// Dir reports the base directory the store reads and writes.
func (s *Store) Dir() string { return s.dir }

// Load returns the stored History for a target, or an empty History (with the
// target preserved) when nothing has been recorded yet. A missing file is not
// an error — it just means "no history yet".
func (s *Store) Load(t Target) (History, error) {
	path := s.path(t)
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return History{Target: t}, nil
	}
	if err != nil {
		return History{}, fmt.Errorf("read history %s: %w", path, err)
	}
	var h History
	if err := json.Unmarshal(b, &h); err != nil {
		return History{}, fmt.Errorf("parse history %s: %w", path, err)
	}
	h.sort()
	return h, nil
}

// Save writes the History atomically (temp file + rename) so a crash mid-write
// can never leave a half-written, unparseable history behind.
func (s *Store) Save(h History) error {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return fmt.Errorf("create store dir %s: %w", s.dir, err)
	}
	b, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return fmt.Errorf("encode history: %w", err)
	}

	path := s.path(h.Target)
	tmp, err := os.CreateTemp(s.dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op once the rename succeeds

	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("commit history %s: %w", path, err)
	}
	return nil
}

// path maps a target to its on-disk filename, e.g. "channel-UC123.json". IDs
// are sanitised so an unexpected character can never escape the store dir.
func (s *Store) path(t Target) string {
	id := t.ID
	if id == "" {
		id = t.Handle
	}
	name := fmt.Sprintf("%s-%s.json", t.Kind, sanitize(id))
	return filepath.Join(s.dir, name)
}

// sanitize keeps a stable, filesystem-safe slug for a target id.
func sanitize(s string) string {
	s = strings.TrimPrefix(s, "@")
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	if b.Len() == 0 {
		return "unknown"
	}
	return b.String()
}
