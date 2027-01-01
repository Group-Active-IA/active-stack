package memory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// breakGit leaves a repository that Git refuses to read.
func breakGit(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, ".git", "config"), []byte("[broken\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// "Git failed" is not "there is no team memory here".
func TestGitFailureIsAnErrorInATeamProject(t *testing.T) {
	isolateGit(t)
	dir := newRepo(t, true)
	sub := filepath.Join(dir, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	breakGit(t, dir)
	for _, d := range []string{dir, sub} {
		if res, err := Detect(d); err == nil || !strings.Contains(err.Error(), "config") {
			t.Errorf("Detect(%s) = %+v, %v; want the Git error", d, res, err)
		}
		if !TeamProject(d) {
			t.Errorf("TeamProject(%s) = false", d)
		}
	}
}

func TestGitFailureIsSilentWithoutTheMarker(t *testing.T) {
	isolateGit(t)
	dir := newRepo(t, false)
	breakGit(t, dir)
	res, err := Detect(dir)
	if err != nil {
		t.Fatal(err)
	}
	assertResult(t, res, ModeOff, false, "", "")
	if TeamProject(dir) {
		t.Error("TeamProject = true without a marker")
	}
}

func TestTeamProjectStopsAtTheRepository(t *testing.T) {
	isolateGit(t)
	outer := newRepo(t, true)
	inner := filepath.Join(outer, "vendor")
	if err := os.MkdirAll(filepath.Join(inner, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if TeamProject(inner) {
		t.Error("the marker of the outer repository was used")
	}
	if TeamProject(filepath.Join(outer, "missing")) {
		t.Error("a missing directory is a team project")
	}
}

// Each Git process takes its time on a loaded computer, and the hooks have a
// few seconds.
func TestSaveRunsFewGitCommands(t *testing.T) {
	for name, head := range map[string]string{"with origin/HEAD": "main", "without origin/HEAD": ""} {
		t.Run(name, func(t *testing.T) {
			isolateGit(t)
			dir := newRepo(t, true)
			addOrigin(t, dir, head)
			git(t, dir, "checkout", "-q", "-b", "feat/x")
			trace := filepath.Join(t.TempDir(), "trace")
			t.Setenv("GIT_TRACE", trace)
			out, changed, err := PrepareSave(dir, "mem_save", saveInput())
			t.Setenv("GIT_TRACE", "")
			if err != nil || !changed || !strings.HasPrefix(out["topic_key"].(string), "branch/feat-x-") {
				t.Fatalf("%v, %v, %v", out, changed, err)
			}
			raw, err := os.ReadFile(trace)
			if err != nil {
				t.Fatal(err)
			}
			if n := strings.Count(string(raw), "built-in: git "); n == 0 || n > 5 {
				t.Errorf("%d Git commands, want at most 5:\n%s", n, raw)
			}
		})
	}
}
