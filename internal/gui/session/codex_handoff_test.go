package session

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestHandoffKeepsOriginalsAndRecoversConcurrentFiles(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	write := func(path, contents string) {
		t.Helper()
		if err := root.WriteFile(path, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(path, want string) {
		t.Helper()
		data, err := root.ReadFile(path)
		if err != nil || string(data) != want {
			t.Fatalf("%s = %q, %v", path, data, err)
		}
	}
	write("tracked.txt", "before")
	info, err := root.Stat("tracked.txt")
	if err != nil {
		t.Fatal(err)
	}
	mode := info.Mode().Perm()
	finish, previous, err := applyHandoffFiles(root, []handoffFile{
		{path: "tracked.txt", before: []byte("before"), after: []byte("changed"), exists: true, mode: mode},
		{path: "new.txt", after: []byte("added"), mode: mode},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := finish(true); err != nil {
		t.Fatal(err)
	}
	path, err := filepath.Rel(root.Name(), filepath.Join(previous, "tracked.txt"))
	if err != nil {
		t.Fatal(err)
	}
	check(path, "before")
	check("tracked.txt", "changed")
	check("new.txt", "added")

	finish, _, err = applyHandoffFiles(root, []handoffFile{
		{path: "second.txt", after: []byte("copied"), mode: mode},
		{path: "tracked.txt", before: []byte("changed"), after: []byte("another"), exists: true, mode: mode},
	})
	if err != nil {
		t.Fatal(err)
	}
	write("tracked.txt", "concurrent write")
	var recovery *handoffRecovery
	if err := finish(false); !errors.As(err, &recovery) {
		t.Fatalf("expected recovery directory: %v", err)
	}
	check("tracked.txt", "concurrent write")
	if _, err := root.Lstat("second.txt"); !os.IsNotExist(err) {
		t.Fatalf("rollback left created file: %v", err)
	}
}

func TestHandoffRejectsHiddenTargetChangesAndDoesNotRunFilters(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		if out, err := workspaceGitCommand(t.Context(), dir, args...).CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v %s", args[0], err, out)
		}
	}
	git("init")
	if err := os.WriteFile(filepath.Join(dir, "file.txt"), []byte("committed"), 0644); err != nil {
		t.Fatal(err)
	}
	git("add", "file.txt")
	git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "-qm", "fixture")
	file := handoffFile{path: "file.txt", before: []byte("committed"), mode: 0644}
	if !handoffBaseline(t.Context(), dir, file) {
		t.Fatal("baseline rejected")
	}
	git("update-index", "--assume-unchanged", "file.txt")
	if handoffBaseline(t.Context(), dir, file) {
		t.Fatal("hidden target state accepted")
	}
	git("update-index", "--no-assume-unchanged", "file.txt")
	git("config", "filter.local.clean", "echo executed > filter-triggered")
	git("config", "filter.local.required", "true")
	if err := os.WriteFile(filepath.Join(dir, ".gitattributes"), []byte("file.txt filter=local\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "file.txt"), []byte("new content"), 0644); err != nil {
		t.Fatal(err)
	}
	head, err := workspaceGit(t.Context(), dir, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	status, err := readHandoffStatus(t.Context(), dir, strings.TrimSpace(head))
	if err != nil || !strings.Contains(status, " M file.txt") {
		t.Fatalf("status: %q, %v", status, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "filter-triggered")); !os.IsNotExist(err) {
		t.Fatal("configured filter ran")
	}

	for _, path := range []string{"../outside", ".git", ".env", "nested/file.txt", ".active-stack-handoff-fixture", "aa:b"} {
		if handoffSafePath(path) {
			t.Fatalf("unexpected file accepted: %s", path)
		}
	}
}

func TestHandoffOmissionAndRecoveryAreOutsideNormalStaging(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		out, err := workspaceGit(t.Context(), dir, args...)
		if err != nil {
			t.Fatalf("git %s: %v", args[0], err)
		}
		return out
	}
	git("init")
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := root.WriteFile("tracked.txt", []byte("before"), 0644); err != nil {
		t.Fatal(err)
	}
	git("add", "tracked.txt")
	git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "-qm", "fixture")
	if _, reason := readHandoffFile(t.Context(), root, root, dir, ChatChange{Path: "docs/example.txt", Status: "untracked"}); reason != "nested" {
		t.Fatalf("nested omission reason: %s", reason)
	}
	info, err := root.Stat("tracked.txt")
	if err != nil {
		t.Fatal(err)
	}
	finish, previous, err := applyHandoffFiles(root, []handoffFile{{
		path: "tracked.txt", before: []byte("before"), after: []byte("after"), exists: true, mode: info.Mode().Perm(),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := finish(true); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(previous, "tracked.txt"))
	if err != nil || string(data) != "before" {
		t.Fatalf("recovery contents: %q, %v", data, err)
	}
	if status := git("status", "--porcelain", "--untracked-files=all"); strings.Contains(status, ".active-stack-handoff-") {
		t.Fatalf("recovery files exposed by Git: %s", status)
	}
	git("add", "-A")
	if files := strings.TrimSpace(git("diff", "--cached", "--name-only")); files != "tracked.txt" {
		t.Fatalf("unexpected staged files: %s", files)
	}
}
