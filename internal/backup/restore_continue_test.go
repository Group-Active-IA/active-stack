package backup

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// One file that cannot be restored must not leave the others as installed.
func TestRestoreGoesOnAfterAFileThatCannotBeRestored(t *testing.T) {
	dir := t.TempDir()
	path := func(name string) string { return filepath.Join(dir, name) }
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(path(name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"a", "b", "c"} {
		write(name, "mine")
	}
	m, err := NewSnapshotter().Create(t.TempDir(), []string{path("a"), path("b"), path("c")})
	if err != nil {
		t.Fatal(err)
	}
	write("a", "installed")
	write("c", "installed")
	m.GuardRollback(path("a"), sha256.Sum256([]byte("installed")))
	if os.Remove(path("b")) != nil || os.MkdirAll(filepath.Join(path("b"), "full"), 0o755) != nil {
		t.Fatal("replace b")
	}

	for i := 0; i < 2; i++ { // every rollback step restores the same snapshot
		err := RestoreService{}.Restore(m)
		if err == nil || !strings.Contains(err.Error(), filepath.Base(path("b"))) || strings.Contains(err.Error(), "changed after installation") {
			t.Errorf("restore %d: %v", i, err)
		}
	}
	for _, name := range []string{"a", "c"} {
		if got, _ := os.ReadFile(path(name)); string(got) != "mine" {
			t.Errorf("%s = %q", name, got)
		}
	}
}
