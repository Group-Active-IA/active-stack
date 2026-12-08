package session

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitFixture(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	run("init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("uno\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run("add", "a.txt")
	run("commit", "-q", "-m", "init")
	return dir
}

func TestChatReviewShowsTheDiffAgainstHead(t *testing.T) {
	dir := gitFixture(t)
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("dos\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := (&chat{directory: dir}).review(context.Background())
	if !got.Available || got.Truncated || !strings.Contains(got.Diff, "-uno") || !strings.Contains(got.Diff, "+dos") {
		t.Fatalf("diff: %+v", got)
	}
}

func TestChatReviewWithoutRepositoryIsUnavailable(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	if got := (&chat{directory: t.TempDir()}).review(context.Background()); got.Available || got.Diff != "" {
		t.Fatalf("no repository, nothing to review: %+v", got)
	}
}

func TestChatReviewCutsAHugeDiff(t *testing.T) {
	dir := gitFixture(t)
	big := strings.Repeat("linea larga de prueba\n", maxReviewBytes/10)
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte(big), 0o600); err != nil {
		t.Fatal(err)
	}
	got := (&chat{directory: dir}).review(context.Background())
	if !got.Available || !got.Truncated || len(got.Diff) > maxReviewBytes {
		t.Fatalf("huge diff must be cut: available=%v truncated=%v len=%d", got.Available, got.Truncated, len(got.Diff))
	}
}
