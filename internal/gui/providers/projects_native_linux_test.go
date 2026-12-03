package providers

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestLinuxNativeGitStaysInSelectedObjectAfterReplacement(t *testing.T) {
	outside := t.TempDir()
	if !canAnchorNativeGit(outside) {
		t.Skip("procfs file descriptors not available")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not available")
	}
	parent, err := os.OpenRoot(outside)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	const target, moved = "target", "selected-object"
	if err := parent.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	info, err := parent.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	dir, release, err := anchorNativeGit(parent, target, info)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if err := parent.Rename(target, moved); err != nil {
		t.Fatal(err)
	}
	if err := parent.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	if err := runProjectGit(t.Context(), dir, "init", "--template=", "."); err != nil {
		t.Fatal(err)
	}
	for folder, wantExists := range map[string]bool{moved: true, target: false} {
		_, err := os.Stat(filepath.Join(outside, folder, ".git"))
		if wantExists && err != nil || !wantExists && !os.IsNotExist(err) {
			t.Errorf("unexpected Git initialization state at %s: %v", folder, err)
		}
	}
}
