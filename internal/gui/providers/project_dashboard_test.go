package providers

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/session"
)

type dashboardSessionsFixture map[string][]session.DashboardSession

func (fixture dashboardSessionsFixture) DashboardSessions() map[string][]session.DashboardSession {
	return fixture
}

func TestProjectDashboardReadsRegisteredStateAndKeepsMissingProjects(t *testing.T) {
	registry, project, c := summaryFixture(t)
	fixtureFile(t, filepath.Join(project.Path, ".git", "HEAD"), "ref: refs/heads/feature/demo\n")
	fixtureFile(t, filepath.Join(project.Path, ".active-orchestrator-state.json"), `{"version":5,"step":"done"}`)
	fixtureFile(t, filepath.Join(project.Path, ".active-stack", "team.json"), `{"size":2,"tracking":"local"}`)
	moved := filepath.Join(registry.home, "moved")
	if err := os.Mkdir(moved, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Add(context.Background(), ProjectRequest{Action: "open", Path: moved}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(moved); err != nil {
		t.Fatal(err)
	}

	registry.UseDashboardSessions(dashboardSessionsFixture{
		project.ID: {{ID: "chat123", Agent: "claude", AgentName: "Claude Code", Kind: "chat", NeedsReview: true}},
	})
	dashboard, err := registry.dashboard(c, func(program string) bool { return program == "codex" || program == "code" })
	if err != nil || len(dashboard.Projects) != 2 {
		t.Fatalf("dashboard = %+v, %v", dashboard, err)
	}
	active := dashboard.Projects[0]
	if active.ID != project.ID || !active.Available || !active.Team || active.Git.Branch != "feature/demo" ||
		!active.Foundation.Complete || len(active.Sessions) != 1 || !active.Sessions[0].NeedsReview {
		t.Fatalf("active project = %+v", active)
	}
	if unavailable := dashboard.Projects[1]; unavailable.Available || unavailable.Name != "moved" || unavailable.Sessions == nil {
		t.Fatalf("unavailable project = %+v", unavailable)
	}
	if dashboard.InstalledAgents != 2 {
		t.Fatalf("installed agents = %v", dashboard.InstalledAgents)
	}
}

func TestProjectInspectionAndSummaryDistinguishMissingMarkersFromReadErrors(t *testing.T) {
	registry, project, c := summaryFixture(t)
	fixtureFile(t, filepath.Join(project.Path, ".git", "HEAD"), "ref: refs/heads/main\n")
	fixtureFile(t, filepath.Join(project.Path, ".active-orchestrator-state.json"), "invalid state")
	fixtureFile(t, filepath.Join(project.Path, "openspec"), "expected directory")
	fixtureFile(t, filepath.Join(project.Path, "AGENTS.md"), "instructions")
	inspection, err := registry.inspect(project.Name)
	if err != nil || inspection.GitInfo.Branch != "main" {
		t.Fatalf("inspection = %+v, %v", inspection, err)
	}
	got := map[string]string{}
	for _, check := range inspection.Checks {
		got[check.ID] = check.Status
		if check.Source == "" {
			t.Fatalf("missing source: %+v", check)
		}
	}
	for id, want := range map[string]string{
		"git": "present", "foundation": "unreadable", "roadmap": "missing",
		"design": "missing", "openSpec": "unreadable", "agentRules": "present",
	} {
		if got[id] != want {
			t.Errorf("%s state = %s, want %s", id, got[id], want)
		}
	}
	summary, err := registry.Summary(project.ID, c)
	if err != nil || summary.FileStates["openSpec"] != "unreadable" || summary.FileStates["roadmap"] != "missing" {
		t.Fatalf("summary file states = %+v, %v", summary.FileStates, err)
	}
}

func TestInstalledHarnessVersionComesFromItsOwnSkillFile(t *testing.T) {
	registry, project, c := summaryFixture(t)
	fixtureFile(t, filepath.Join(project.Path, ".agents", "skills", "active-delivery", "SKILL.md"),
		"---\nname: active-delivery\nmetadata:\n  version: 3.4.5\n---\n# Instructions")
	fixtureFile(t, filepath.Join(registry.home, ".active-stack", "installation.json"),
		`{"version":1,"agents":{"codex":{"mode":"custom","custom":["active-orchestrator","engram"]}}}`)
	fixtureFile(t, filepath.Join(registry.home, ".agents", "skills", "active-orchestrator", "SKILL.md"),
		"---\nname: active-orchestrator\nversion: 2.1.0\n---\n# Instructions")
	summary, err := registry.Summary(project.ID, c)
	if err != nil {
		t.Fatal(err)
	}
	versions := map[string]string{}
	for _, list := range [][]ProjectHarness{summary.Harnesses.Own, summary.Harnesses.Inherited} {
		for _, harness := range list {
			versions[harness.ID] = harness.InstalledVersion
		}
	}
	if versions["active-delivery"] != "3.4.5" || versions["active-orchestrator"] != "2.1.0" || versions["engram"] != "" {
		t.Fatalf("versions = %v", versions)
	}
}
