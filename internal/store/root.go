package store

import (
	"os"
	"path/filepath"
	"strings"
)

// Root anchors every Substation data file under one directory.
type Root struct {
	base string
}

// NewRoot returns a store rooted at base.
func NewRoot(base string) *Root {
	return &Root{base: filepath.Clean(base)}
}

// Base returns the absolute base directory of the store.
func (r *Root) Base() string {
	return r.base
}

// Join resolves elems under the root and rejects path traversal.
func (r *Root) Join(elems ...string) string {
	joined := filepath.Join(append([]string{r.base}, elems...)...)
	rel, err := filepath.Rel(r.base, joined)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return filepath.Join(r.base, "invalid")
	}
	return joined
}

// Dir creates the directory for elems and returns its absolute path.
func (r *Root) Dir(elems ...string) (string, error) {
	dir := r.Join(elems...)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}
