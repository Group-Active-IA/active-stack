package codex

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestSummarizeGitDiagnosticOnlyReturnsCounts(t *testing.T) {
	result, err := summarizeGitDiagnostic("M\x00private file\x00R100\x00secret old\x00secret new\x00U\x00conflict\x00")
	if err != nil || result != (GitDiagnostic{Ordinary: 1, Renamed: 1, Unmerged: 1}) {
		t.Fatalf("unexpected summary: %+v %v", result, err)
	}
	for _, invalid := range []string{"M\x00file", "R100\x00odd\x00", "M\x00\x00", "?\x00file\x00"} {
		if _, err := summarizeGitDiagnostic(invalid); err == nil {
			t.Fatalf("accepted malformed result %q", invalid)
		}
	}
}

func TestGitDiagnosticNative(t *testing.T) {
	if runtime.GOOS != "darwin" || os.Getenv("ACTIVE_STACK_TEST_CODEX_LIVE") != "1" {
		t.Skip("requires the macOS Codex App Server")
	}
	repo, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git fixture: %v: %s", err, out)
		}
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(repo, "fixture.txt"), []byte("base"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "fixture.txt")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	got, err := New("codex").RunGitDiagnostic(ctx, repo, filepath.Join(repo, ".git"), func() bool { return true })
	if err != nil || got != (GitDiagnostic{Ordinary: 1}) {
		t.Fatalf("native summary: %+v %v", got, err)
	}
}
