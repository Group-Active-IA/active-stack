package session

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCodexProjectRootRejectsAReplacedDirectory(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	original := filepath.Join(base, "project")
	if err := os.Mkdir(original, 0700); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(original)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if got, err := canonicalCodexProject(root); got != original || err != nil {
		t.Fatalf("valid project: %q %v", got, err)
	}
	if err := os.Rename(original, original+"-moved"); err != nil {
		t.Skipf("cannot rename an opened directory on this system: %v", err)
	}
	if err := os.Mkdir(original, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := canonicalCodexProject(root); !errors.Is(err, ErrNotFound) {
		t.Fatalf("replacement directory accepted: %v", err)
	}
}
