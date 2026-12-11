package codex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestSummarizeGitDiagnosticOnlyReturnsCounts(t *testing.T) {
	result, err := summarizeGitDiagnostic("M\x00private file\x00R100\x00secret old\x00secret new\x00U\x00conflict\x00")
	if err != nil || result != (GitDiagnostic{Ordinary: 1, Renamed: 1, Unmerged: 1}) {
		t.Fatalf("unexpected summary: %+v %v", result, err)
	}
	if _, err := summarizeGitDiagnostic(strings.Repeat("x", diagnosticOutputLimit)); !errors.Is(err, ErrGitDiagnosticOutputLimit) {
		t.Fatalf("expected output limit, got %v", err)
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
	run := func(binary string) (GitDiagnostic, error) {
		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		defer cancel()
		return New(binary).RunGitDiagnostic(ctx, repo, filepath.Join(repo, ".git"), func() bool { return true })
	}
	summary, err := run("codex")
	if err != nil || summary != (GitDiagnostic{Ordinary: 1}) {
		t.Fatalf("native summary: %+v %v", summary, err)
	}
	t.Run("npm launcher", func(t *testing.T) {
		codex, err := exec.LookPath("codex")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := exec.LookPath("node"); err != nil {
			t.Skip("requires Node for the npm launcher fixture")
		}
		binary, err := json.Marshal(codex)
		if err != nil {
			t.Fatal(err)
		}
		launcher := filepath.Join(t.TempDir(), "codex-npm")
		script := "#!/usr/bin/env node\n" +
			"const result = require('node:child_process').spawnSync(" + string(binary) +
			", process.argv.slice(2), {stdio: 'inherit'});\nprocess.exit(result.status ?? 1);\n"
		if err := os.WriteFile(launcher, []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
		summary, err := run(launcher)
		if err != nil || summary != (GitDiagnostic{Ordinary: 1}) {
			t.Fatalf("npm launcher summary: %+v %v", summary, err)
		}
	})
	for n := range 80 {
		name := fmt.Sprintf("fixture-%02d-%s.txt", n, strings.Repeat("x", 60))
		if err := os.WriteFile(filepath.Join(repo, name), []byte("staged fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	git("add", ".")
	if summary, err := run("codex"); !errors.Is(err, ErrGitDiagnosticOutputLimit) || summary != (GitDiagnostic{}) {
		t.Fatalf("expected output limit without counts, got %+v %v", summary, err)
	}
}
