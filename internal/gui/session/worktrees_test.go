package session

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func worktreeFixture(t *testing.T) (workspacePolicy, string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatal("Git fixture requires Git")
	}
	repo := t.TempDir()
	runFixtureGit(t, repo, "init", "-q")
	checked := filepath.Join(repo, "checked.txt")
	if err := os.WriteFile(checked, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	runFixtureGit(t, repo, "add", "checked.txt")
	runFixtureGit(t, repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "-m", "fixture")
	return workspacePolicy{home: t.TempDir()}, repo
}

func runFixtureGit(t *testing.T, repo string, args ...string) string {
	t.Helper()
	out, err := workspaceGit(context.Background(), repo, args...)
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return out
}

func TestWorktreePreviewLeavesHomeUntouched(t *testing.T) {
	policy, repo := worktreeFixture(t)
	workspace := policy.describe(repo)
	if !workspace.CreateAllowed || workspace.Branch == "" || workspace.Directory != repo {
		t.Fatalf("preview: %+v", workspace)
	}
	items, err := os.ReadDir(policy.home)
	if err != nil || len(items) != 0 {
		t.Fatalf("workspace preview wrote to HOME: %v %v", items, err)
	}
}

func TestWorktreeCleanupRetainsChangesAndUnknownFiles(t *testing.T) {
	for _, name := range []string{"checked.txt", "new.txt", "ignored.txt"} {
		t.Run(name, func(t *testing.T) {
			policy, repo := worktreeFixture(t)
			ignore := filepath.Join(repo, ".git", "info", "exclude")
			if err := os.WriteFile(ignore, []byte("ignored.txt\n"), 0600); err != nil {
				t.Fatal(err)
			}
			tree, err := policy.create(repo, strings.Repeat("a1", 16))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(tree.path, name)
			if err := os.WriteFile(path, []byte("preserve"), 0600); err != nil {
				t.Fatal(err)
			}
			if tree.removeClean() {
				t.Fatal("automatically removed worktree containing local changes")
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != "preserve" {
				t.Fatalf("missing file after attempted cleanup: %v", err)
			}
		})
	}
}

func TestWorktreeCleanupRemovesOnlyOwnedCleanDirectoryAndRetainsBranch(t *testing.T) {
	policy, repo := worktreeFixture(t)
	tree, err := policy.create(repo, strings.Repeat("b2", 16))
	if err != nil {
		t.Fatal(err)
	}
	if !tree.removeClean() {
		t.Fatal("clean owned worktree not removed")
	}
	if _, err := os.Stat(tree.path); !os.IsNotExist(err) {
		t.Fatalf("worktree still exists: %v", err)
	}
	runFixtureGit(t, repo, "show-ref", "--verify", "refs/heads/"+tree.branch)
	runFixtureGit(t, repo, "rev-parse", "--verify", "HEAD")
}

func TestWorktreeCreationRefusesNestedRegisteredPath(t *testing.T) {
	policy, repo := worktreeFixture(t)
	subdir := filepath.Join(repo, "nested")
	if err := os.Mkdir(subdir, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := policy.create(subdir, strings.Repeat("c3", 16)); err == nil {
		t.Fatal("worktree creation escaped the registered directory")
	}
}

func TestWorktreeCleanupRetainsChangesHiddenByIndexFlags(t *testing.T) {
	for _, flag := range []string{"--assume-unchanged", "--skip-worktree"} {
		t.Run(flag, func(t *testing.T) {
			policy, repo := worktreeFixture(t)
			tree, err := policy.create(repo, strings.Repeat("d4", 16))
			if err != nil {
				t.Fatal(err)
			}
			runFixtureGit(t, tree.path, "update-index", flag, "--", "checked.txt")
			modified := filepath.Join(tree.path, "checked.txt")
			if err := os.WriteFile(modified, []byte("hidden change"), 0600); err != nil {
				t.Fatal(err)
			}
			if tree.removeClean() {
				t.Fatal("cleanup removed a worktree with index-hidden changes")
			}
			if data, err := os.ReadFile(modified); err != nil || string(data) != "hidden change" {
				t.Fatalf("file altered during cleanup: %v", err)
			}
		})
	}
}
