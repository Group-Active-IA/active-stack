package providers

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/catalog"
)

func summaryFixture(t *testing.T) (*ProjectRegistry, Project, *catalog.Catalog) {
	t.Helper()
	home := t.TempDir()
	projectDir := filepath.Join(home, "demo")
	if err := os.Mkdir(projectDir, 0o700); err != nil {
		t.Fatal(err)
	}
	registry := NewProjectRegistry(home)
	project, err := registry.Add(context.Background(), ProjectRequest{Action: "open", Path: projectDir})
	if err != nil {
		t.Fatal(err)
	}
	c, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	return registry, project, c
}

func fixtureFile(t *testing.T, name, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestProjectSummaryConfinementAndAttribution(t *testing.T) {
	registry, project, c := summaryFixture(t)
	stateName := filepath.Join(project.Path, ".active-orchestrator-state.json")
	const state = `{"version":5,"step":"kb","foundation":{"version":1,"order":["discovery","kb"],"phases":{"discovery":{"status":"done"},"kb":{"status":"in_progress"},"memory-policy":{"status":"pending","outputs":["secret fixture"]}}},"secret":"fixture-secret"}`
	fixtureFile(t, stateName, state)
	fixtureFile(t, filepath.Join(project.Path, "CHANGES.md"), "roadmap")
	fixtureFile(t, filepath.Join(project.Path, "openspec", "config.yaml"), "schema")
	fixtureFile(t, filepath.Join(registry.home, ".active-stack", "installation.json"),
		`{"version":1,"agents":{"codex":{"mode":"custom","custom":["openspec","engram","missing-harness"]}}}`)
	fixtureFile(t, filepath.Join(project.Path, ".git"), "gitdir: /outside")
	fixtureFile(t, filepath.Join(project.Path, ".engram", "config.json"), "fixture-secret")
	got, err := registry.Summary(project.ID, c)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != project.Name || got.Git.Available || !got.Files.OpenSpec || !got.Files.Roadmap || got.Files.Memory {
		t.Fatalf("summary = %+v", got)
	}
	wantPhases := []ProjectPhase{{"discovery", "done"}, {"kb", "in_progress"}, {"memory-policy", "pending"}}
	if got.Foundation.Status != "available" || !reflect.DeepEqual(got.Foundation.Phases, wantPhases) {
		t.Fatalf("foundation = %+v", got.Foundation)
	}
	if !got.Harnesses.InheritedAvailable || len(got.Harnesses.Inherited) != 1 || got.Harnesses.Inherited[0].ID != "engram" {
		t.Fatalf("inherited = %+v", got.Harnesses)
	}
	if !slices.ContainsFunc(got.Harnesses.Own, func(h ProjectHarness) bool { return h.ID == "openspec" && h.Source == "project" }) {
		t.Fatalf("own = %+v", got.Harnesses.Own)
	}
	serialized, _ := json.Marshal(got)
	if strings.Contains(string(serialized), "secret") || strings.Contains(string(serialized), registry.home) {
		t.Fatalf("leaked metadata: %s", serialized)
	}
	original, _ := os.ReadFile(stateName)
	if string(original) != state {
		t.Fatal("project state was modified")
	}
	if _, err := registry.Summary(strings.Repeat("0", 32), c); !errors.Is(err, ErrProjectUnavailable) {
		t.Fatalf("unknown identity = %v", err)
	}
}

func TestProjectSummaryFoundationVersions(t *testing.T) {
	registry, project, c := summaryFixture(t)
	summary, err := registry.Summary(project.ID, c)
	if err != nil || summary.Foundation.Status != "missing" || summary.Git.Status != "missing" {
		t.Fatalf("missing local state = %+v, %v", summary, err)
	}
	for _, test := range []struct{ raw, status string }{
		{`{"version":100,"secret":"abc"}`, "unsupported"},
		{`{"version":5,"foundation":{"version":2}}`, "unsupported"},
		{`{"version":2,"step":"done"}`, "available"},
		{`not JSON`, "unavailable"},
	} {
		fixtureFile(t, filepath.Join(project.Path, ".active-orchestrator-state.json"), test.raw)
		summary, err := registry.Summary(project.ID, c)
		if err != nil || summary.Foundation.Status != test.status {
			t.Fatalf("%s: foundation = %+v, err = %v", test.raw, summary.Foundation, err)
		}
	}
}

func TestProjectSummaryMatchesGitBranchAndWorktreeCount(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	registry, project, c := summaryFixture(t)
	run := func(args ...string) {
		t.Helper()
		if err := runProjectGit(context.Background(), project.Path, args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	run("init", "--initial-branch=fixture", "--template=", ".")
	run("-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "-m", "fixture")
	worktree := filepath.Join(registry.home, "other")
	run("worktree", "add", "-b", "other", worktree)
	gitOut := func(args ...string) string {
		t.Helper()
		argv := append([]string{"-C", project.Path}, args...)
		data, err := exec.Command("git", argv...).Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	branch := strings.TrimSpace(gitOut("branch", "--show-current"))
	worktrees := strings.Count(gitOut("worktree", "list", "--porcelain"), "worktree ")
	got, err := registry.Summary(project.ID, c)
	if err != nil || !got.Git.Available || got.Git.Branch != branch || got.Git.Worktrees == nil || *got.Git.Worktrees != worktrees {
		t.Fatalf("summary Git=%+v, branch=%q, count=%d, error=%v", got.Git, branch, worktrees, err)
	}
	linked, err := registry.Add(context.Background(), ProjectRequest{Action: "open", Path: worktree})
	if err != nil {
		t.Fatal(err)
	}
	got, err = registry.Summary(linked.ID, c)
	if err != nil || !got.Git.LinkedMetadata || got.Git.Available || got.Git.Worktrees != nil || got.Git.Branch != "" {
		t.Fatalf("linked metadata must be recognized without disclosing its contents: %+v, %v", got.Git, err)
	}
}

func TestProjectSummaryRejectsEscapingMarker(t *testing.T) {
	registry, project, c := summaryFixture(t)
	outside := filepath.Join(registry.home, "private.json")
	fixtureFile(t, outside, `{"version":5,"step":"done"}`)
	if err := os.Symlink(outside, filepath.Join(project.Path, ".active-orchestrator-state.json")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	got, err := registry.Summary(project.ID, c)
	if err != nil || got.Foundation.Status != "unavailable" {
		t.Fatalf("escaped root: %+v, %v", got.Foundation, err)
	}
}
