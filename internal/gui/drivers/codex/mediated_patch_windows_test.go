package codex

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMediatedPatchHoldsDirectoriesAgainstConcurrentMoves(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	release, err := pinMediatedParent(root, "child")
	if err != nil {
		t.Fatal(err)
	}
	displaced := filepath.Join(root, "displaced")
	moveErr := os.Rename(child, displaced)
	release()
	if moveErr == nil {
		t.Fatal("a worktree subdirectory moved while its handle was pinned")
	}
	if err := os.Rename(child, displaced); err != nil {
		t.Fatalf("move after releasing the handles failed: %v", err)
	}
}
