package codex

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestMediatedPatchWritesOnlyApprovedBytes(t *testing.T) {
	root := t.TempDir()
	create := testChange("draft.txt", "add", "first\nunique\nlast\n")
	approve := func(change fileChange) drivers.Approval {
		t.Helper()
		preview, ok := reviewableChange(root, change, "test")
		if !ok {
			t.Fatalf("missing preview for %s", change.Path)
		}
		return preview
	}
	creation := approve(create)
	if err := applyMediatedPatch(root, create, creation); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, create.Path)
	assertMediatedContent(t, path, create.Diff)
	if err := applyMediatedPatch(root, create, creation); err == nil {
		t.Fatal("creation replaced an existing file")
	}

	// A linked target must be replaced rather than modified through its inode.
	alias := filepath.Join(t.TempDir(), "same-inode.txt")
	if err := os.Link(path, alias); err != nil {
		t.Fatal(err)
	}
	edit := testChange("draft.txt", "update", "@@ -2 +2 @@\n-unique\n+reviewed\n")
	approval := approve(edit)
	if runtime.GOOS != "windows" {
		if err := applyMediatedPatch(root, edit, approval); err == nil {
			t.Fatal("editing requires a predecessor transaction")
		}
		assertMediatedContent(t, path, create.Diff)
		return
	}
	if err := applyMediatedPatch(root, edit, approval); err != nil {
		t.Fatal(err)
	}
	assertMediatedContent(t, path, "first\nreviewed\nlast\n")
	assertMediatedContent(t, alias, create.Diff)
	if err := applyMediatedPatch(root, edit, approval); err == nil {
		t.Fatal("accepted stale preimage")
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 {
		t.Fatalf("left temporary files in project: %v, %v", entries, err)
	}
}

func TestMediatedPatchRejectsApprovalSubstitutionAndDirectoryRedirection(t *testing.T) {
	root, external := t.TempDir(), t.TempDir()
	child := filepath.Join(root, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	change := testChange(filepath.Join("child", "draft.txt"), "add", "reviewed\n")
	approval, ok := reviewableChange(root, change, "test")
	if !ok {
		t.Fatal("missing preview")
	}
	altered := change
	altered.Diff = "different\n"
	if err := applyMediatedPatch(root, altered, approval); err == nil {
		t.Fatal("applied content different from the approval")
	}
	if err := os.Remove(child); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		if out, err := exec.Command("cmd", "/d", "/c", "mklink", "/J", child, external).CombinedOutput(); err != nil {
			t.Fatalf("could not make test junction: %v: %s", err, out)
		}
	} else if err := os.Symlink(external, child); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(child)
	if err := applyMediatedPatch(root, change, approval); err == nil {
		t.Fatal("applied through a substituted directory")
	}
	if _, err := os.Stat(filepath.Join(external, "draft.txt")); !os.IsNotExist(err) {
		t.Fatalf("external path should remain absent, got %v", err)
	}
}

func assertMediatedContent(t *testing.T, path, want string) {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil || string(content) != want {
		t.Fatalf("content = %q, err = %v, want %q", content, err, want)
	}
}
