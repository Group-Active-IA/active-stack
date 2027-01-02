//go:build !windows

package filemerge

import (
	"os"
	"path/filepath"
	"testing"
)

func permOf(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

func TestWriteFileAtomicKeepsPrivatePermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte("before"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteFileAtomic(path, []byte("after"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := permOf(t, path); got != 0o600 {
		t.Errorf("file mode = %o, want 600", got)
	}
	if got := permOf(t, dir); got != 0o700 {
		t.Errorf("directory mode = %o, want 700", got)
	}
}

func TestWriteFileAtomicOnlyAddsOwnerAccessToAReadOnlyDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "readonly")
	if err := os.Mkdir(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteFileAtomic(filepath.Join(dir, "new.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := permOf(t, dir); got != 0o700 {
		t.Errorf("directory mode = %o, want 700", got)
	}
	if got := permOf(t, filepath.Join(dir, "new.md")); got != 0o644 {
		t.Errorf("file mode = %o, want 644", got)
	}
}
