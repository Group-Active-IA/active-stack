package providers

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/session"
)

func phaseByID(t *testing.T, view FoundationView, id string) FoundationPhase {
	t.Helper()
	for _, phase := range view.Phases {
		if phase.ID == id {
			return phase
		}
	}
	t.Fatalf("phase %s missing", id)
	return FoundationPhase{}
}

func writeProjectFile(t *testing.T, state, name, content string) {
	t.Helper()
	full := filepath.Join(filepath.Dir(state), filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestFoundationHardDependenciesAreAcyclic(t *testing.T) {
	if !foundationGraphIsAcyclic() {
		t.Fatal("hard dependency table has a cycle")
	}
}

func TestFoundationDisplayCrossesStateWithDisk(t *testing.T) {
	const raw = `{"version":5,"step":"roadmap","foundation":{"version":1,"order":["kb","roadmap","task-management"],"phases":{` +
		`"kb":{"status":"done"},"roadmap":{"status":"done"},"task-management":{"status":"pending"},"discovery":{"status":"skipped"}}}}`
	service, id, state, _ := foundationFixture(t, raw)
	writeProjectFile(t, state, "CHANGES.md", "# changes")
	writeProjectFile(t, state, ".atl/skill-registry.md", "x")
	for i := 1; i <= 7; i++ {
		writeProjectFile(t, state, "knowledge-base/0"+string(rune('0'+i))+"-x.md", "x")
	}
	view, err := service.View(id)
	if err != nil {
		t.Fatal(err)
	}
	if kb := phaseByID(t, view, "kb"); kb.Display != "missing" || !kb.Drift || kb.Artifacts[0].Detail != "7/10" {
		t.Fatalf("kb should show drift 7/10: %+v", kb)
	}
	if roadmap := phaseByID(t, view, "roadmap"); roadmap.Display != "present" || len(roadmap.BlockedBy) != 1 {
		t.Fatalf("roadmap is present but its dependency kb is incomplete: %+v", roadmap)
	}
	if tm := phaseByID(t, view, "task-management"); tm.Display != "missing" || !tm.Requestable {
		t.Fatalf("task-management only needs roadmap, which is present: %+v", tm)
	}
	if agents := phaseByID(t, view, "agents"); agents.Display != "blocked" || agents.Requestable || len(agents.BlockedBy) != 2 {
		t.Fatalf("agents needs kb and task-management: %+v", agents)
	}
	if registry := phaseByID(t, view, "registry"); registry.Display != "missing" || !registry.Unrecorded || !registry.Requestable {
		t.Fatalf("registry has files but no record: %+v", registry)
	}
	if discovery := phaseByID(t, view, "discovery"); discovery.Display != "skipped" || !discovery.Requestable {
		t.Fatalf("skipped optional phase can be requested anyway: %+v", discovery)
	}
	if view.Route != "foundation" || view.Progress.RequiredTotal != 4 || view.Progress.RequiredPresent != 1 {
		t.Fatalf("route/progress: %+v %+v", view.Route, view.Progress)
	}
}

func TestFoundationPresentWhenEvidenceComplete(t *testing.T) {
	service, id, state, _ := foundationFixture(t, `{"version":5,"foundation":{"version":1,"order":["kb"],"phases":{"kb":{"status":"done"}}}}`)
	for _, n := range []string{"01", "02", "03", "04", "05", "06", "07", "08", "09", "10"} {
		writeProjectFile(t, state, "knowledge-base/"+n+"-x.md", "x")
	}
	view, _ := service.View(id)
	if kb := phaseByID(t, view, "kb"); kb.Display != "present" || kb.Requestable || kb.Drift {
		t.Fatalf("kb: %+v", kb)
	}
	if roadmap := phaseByID(t, view, "roadmap"); roadmap.Display != "missing" || !roadmap.Requestable {
		// roadmap has no action in the catalog: not requestable on its own.
		if roadmap.Action != nil {
			t.Fatalf("roadmap: %+v", roadmap)
		}
	}
}

func TestFoundationIgnoresHostileRecordedOutputs(t *testing.T) {
	const raw = `{"version":5,"foundation":{"version":1,"order":["registry"],"phases":{"registry":{"status":"done",` +
		`"outputs":["../secret","/etc/passwd","C:\x","a/../../b"]}}}}`
	service, id, _, _ := foundationFixture(t, raw)
	view, _ := service.View(id)
	registry := phaseByID(t, view, "registry")
	if len(registry.Artifacts) != 1 || registry.Artifacts[0].Path != ".atl/skill-registry.md" {
		t.Fatalf("hostile outputs must be dropped and fall back to the default detector: %+v", registry.Artifacts)
	}
}

func TestFoundationRequestRejectsBlockedAndAllowsInit(t *testing.T) {
	service, id, _, terminals := foundationFixture(t, `{"version":5,"foundation":{"version":1,"order":["task-management"],"phases":{"task-management":{"status":"pending"}}}}`)
	_, err := service.Request(id, FoundationRequest{Phase: "task-management", Agent: "claude", Confirmed: true, Size: session.Size{Columns: 80, Rows: 24}})
	if !errors.Is(err, ErrProjectBlocked) || len(terminals.started) != 0 {
		t.Fatalf("blocked request must not start: %v %v", err, terminals.started)
	}
	launch, err := service.Request(id, FoundationRequest{Phase: "init", Agent: "claude"})
	if err != nil || launch.Command != "/active-orchestrator init" {
		t.Fatalf("init: %+v %v", launch, err)
	}
	launch, err = service.Request(id, FoundationRequest{Phase: "kb", Agent: "claude"})
	if err != nil || launch.Command != "/active-orchestrator kb" {
		t.Fatalf("kb is requestable: %+v %v", launch, err)
	}
}

func TestFoundationWithoutStateIsRouteNone(t *testing.T) {
	service, id, state, _ := foundationFixture(t, `{}`)
	if err := os.Remove(state); err != nil {
		t.Fatal(err)
	}
	view, _ := service.View(id)
	if view.Route != "none" {
		t.Fatalf("route = %s status = %s", view.Route, view.Status)
	}
	for _, phase := range view.Phases {
		if phase.Requestable {
			t.Fatalf("no phase is requestable without a registered foundation: %s", phase.ID)
		}
	}
}

func TestRegistryRemoveDeletesOnlyTheRecord(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "keep.txt"), []byte("mío"), 0o600); err != nil {
		t.Fatal(err)
	}
	registry := NewProjectRegistry(t.TempDir())
	project, err := registry.Add(t.Context(), ProjectRequest{Action: "open", Path: directory})
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Remove("not-an-id"); !errors.Is(err, ErrProjectInput) {
		t.Fatalf("invalid id: %v", err)
	}
	if err := registry.Remove(project.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.OpenProject(project.ID); err == nil {
		t.Fatal("project still registered")
	}
	if data, err := os.ReadFile(filepath.Join(directory, "keep.txt")); err != nil || string(data) != "mío" {
		t.Fatalf("the project folder must not be touched: %v", err)
	}
	if err := registry.Remove(project.ID); !errors.Is(err, ErrProjectUnavailable) {
		t.Fatalf("second removal: %v", err)
	}
}

func TestFoundationSeparatesReusedDeferredAndPlanned(t *testing.T) {
	service, id, state, _ := foundationFixture(t, `{"version":5,"foundation":{"version":1,"order":["discovery","memory-policy"],"phases":{`+
		`"discovery":{"status":"reused"},"memory-policy":{"status":"deferred"}}}}`)
	writeProjectFile(t, state, "discovery/discovery.md", "x")
	view, err := service.View(id)
	if err != nil {
		t.Fatal(err)
	}
	if d := phaseByID(t, view, "discovery"); d.Display != "reused" || !d.Planned {
		t.Fatalf("reused phase keeps its own display: %+v", d)
	}
	if m := phaseByID(t, view, "memory-policy"); m.Display != "deferred" || !m.Planned {
		t.Fatalf("deferred phase keeps its own display: %+v", m)
	}
	if f := phaseByID(t, view, "find-skill"); f.Planned || f.Required {
		t.Fatalf("optional phase outside the plan is not planned: %+v", f)
	}
	if kb := phaseByID(t, view, "kb"); !kb.Planned {
		t.Fatalf("required phases are always planned: %+v", kb)
	}
}

func TestFoundationWithoutAPlanLeavesNothingOutsideIt(t *testing.T) {
	service, id, _, _ := foundationFixture(t, `{"version":5}`)
	view, err := service.View(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, phase := range view.Phases {
		if !phase.Planned {
			t.Fatalf("no plan recorded, yet %s is marked outside it", phase.ID)
		}
	}
}

func TestFoundationCountsKnowledgeBaseFilesNamedWithAnUnderscore(t *testing.T) {
	service, id, state, _ := foundationFixture(t, `{"version":5,"foundation":{"version":1,"order":["kb"],"phases":{"kb":{"status":"done"}}}}`)
	for _, n := range []string{"01", "02", "03", "04", "05", "06", "07", "08", "09", "10"} {
		writeProjectFile(t, state, "knowledge-base/"+n+"_vision_y_objetivos.md", "x")
	}
	view, _ := service.View(id)
	if kb := phaseByID(t, view, "kb"); kb.Display != "present" || kb.Drift {
		t.Fatalf("kb files named like kb-creator writes them must count: %+v", kb)
	}
}

func TestFoundationLocalMemoryPolicyNeedsNoEngramFile(t *testing.T) {
	for _, tc := range []struct{ variant, display string }{{"local", "present"}, {"cloud-branch", "missing"}} {
		service, id, _, _ := foundationFixture(t, `{"version":5,"foundation":{"version":1,"order":["memory-policy"],"phases":{`+
			`"memory-policy":{"status":"done","variant":"`+tc.variant+`","outputs":[]}}}}`)
		view, err := service.View(id)
		if err != nil {
			t.Fatal(err)
		}
		if got := phaseByID(t, view, "memory-policy"); got.Display != tc.display {
			t.Errorf("%s display = %q, want %q", tc.variant, got.Display, tc.display)
		}
	}
}
