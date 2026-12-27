package testkit

import (
	"os"
	"path/filepath"
	"testing"
)

// SourceRoot locates the checkout for tests that exercise the real skill catalog.
func SourceRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("cannot locate repository go.mod")
		}
		dir = parent
	}
}
