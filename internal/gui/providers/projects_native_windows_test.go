package providers

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsNativeGitAnchorBlocksRenamingDestinationAndAncestors(t *testing.T) {
	base := t.TempDir()
	native := filepath.Join(base, "selected")
	parentPath := filepath.Join(native, "parent")
	path := filepath.Join(parentPath, "target")
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	parent, err := os.OpenRoot(parentPath)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	info, err := parent.Stat("target")
	if err != nil {
		t.Fatal(err)
	}
	_, release, err := anchorNativeGit(parent, "target", info)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	for _, path := range []string{native, path} {
		if err := os.Rename(path, path+"-replacement"); err == nil {
			t.Fatalf("anchored directory could be renamed: %s", path)
		}
	}
}
