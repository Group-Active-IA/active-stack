package uninstall

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/backup"
)

func TestManagedRollbackRejectsSymlinkWithSameIdentity(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "skill")
	if err := os.Symlink(t.TempDir(), dir); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		t.Fatal(err)
	}

	// Record the link itself so the identity comparison succeeds without inode reuse.
	path := filepath.Join(dir, "SKILL.md")
	rollback := newManagedRollback()
	rollback.owned[path] = true
	rollback.changed[path] = true
	rollback.parents[dir] = info

	err = rollback.restore(backup.Manifest{
		RootDir: home,
		Entries: []backup.ManifestEntry{{OriginalPath: path}},
	})
	if err == nil || !strings.Contains(err.Error(), "rollback parent") {
		t.Fatalf("expected replaced-parent conflict, got %v", err)
	}
}
