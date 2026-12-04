package codex

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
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

func TestMediatedTransactionHoldsExactPredecessorAfterClosingHandle(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.txt")
	competing := filepath.Join(dir, "competing.txt")
	for _, file := range []string{target, competing} {
		if err := os.WriteFile(file, []byte("original\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	tx, err := beginMediatedTransaction()
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(tx)
	lock, err := openMediatedTransacted(tx, target, windows.OPEN_EXISTING)
	if err != nil {
		t.Fatal(err)
	}
	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}
	src, err := windows.UTF16PtrFromString(competing)
	if err != nil {
		t.Fatal(err)
	}
	dest, err := windows.UTF16PtrFromString(target)
	if err != nil {
		t.Fatal(err)
	}
	if err := windows.MoveFileEx(src, dest, windows.MOVEFILE_REPLACE_EXISTING); err == nil {
		t.Fatal("replaced predecessor after closing the transactional writer")
	}
	if err := os.Remove(target); err == nil {
		t.Fatal("removed predecessor after closing the transactional writer")
	}
	if handle, err := os.OpenFile(target, os.O_WRONLY, 0); err == nil {
		handle.Close()
		t.Fatal("opened predecessor for nontransactional write")
	}
}

func TestMediatedTransactionRejectsReplacedPredecessorWithSameBytes(t *testing.T) {
	dir := t.TempDir()
	const name = "target.txt"
	target := filepath.Join(dir, name)
	if err := os.WriteFile(target, []byte("original\n"), 0600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	original, identity, err := readMediatedFile(root, name)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(target, filepath.Join(dir, "displaced.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := replaceMediatedFile(dir, name, identity, original, []byte("reviewed\n")); err == nil {
		t.Fatal("replaced a different predecessor with identical contents")
	}
	assertMediatedContent(t, target, "original\n")
}

func TestMediatedTransactionRejectsChangedFullPreimage(t *testing.T) {
	dir := t.TempDir()
	const name = "target.txt"
	target := filepath.Join(dir, name)
	if err := os.WriteFile(target, []byte("original\n"), 0600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	original, identity, err := readMediatedFile(root, name)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("new bytes\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := replaceMediatedFile(dir, name, identity, original, []byte("reviewed\n")); err == nil {
		t.Fatal("replaced a changed predecessor")
	}
	assertMediatedContent(t, target, "new bytes\n")
}
