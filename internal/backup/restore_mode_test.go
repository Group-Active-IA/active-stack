//go:build !windows

package backup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRestoreBringsBackTheRecordedPermissions(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "private.json")
	if err := os.WriteFile(path, []byte("before"), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := NewSnapshotter().Create(filepath.Join(root, "backup"), []string{path})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("after"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := (RestoreService{}).Restore(m); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, %v; want 600", info.Mode(), err)
	}
}
