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
