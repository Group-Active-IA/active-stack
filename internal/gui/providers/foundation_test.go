package providers

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/gui/session"
)

type foundationTestTerminals struct {
	started []string
	size    session.Size
}

func (*foundationTestTerminals) Programs() []session.Program {
	return []session.Program{{ID: "claude"}, {ID: "codex"}, {ID: "opencode"}}
}

func (t *foundationTestTerminals) StartWithPrompt(id, agent, prompt string, size session.Size) (session.Session, error) {
	t.started = []string{id, agent, prompt}
	t.size = size
	return session.Session{ID: "session", ProjectID: id, Agent: agent, Mode: session.ModeFoundation, Running: true}, nil
}

func TestFoundationUsesPinnedCatalogAndRecordedStatuses(t *testing.T) {
	const raw = `{"version":5,"step":"team-mode","foundation":{"version":1,"order":["team-mode","kb"],"phases":{"team-mode":{"status":"in_progress"},"kb":{"status":"done"},"memory-policy":{"status":"deferred"}}}}`
	view, id, state, terminals := foundationFixture(t, raw)
	data, err := view.View(id)
	if err != nil || len(data.Phases) != 10 || data.Phases[0].ID != "team-mode" || data.Phases[0].Status != "in_progress" ||
		data.Phases[1].ID != "kb" || data.Phases[1].Status != "done" || data.Step != "team-mode" {
		t.Fatalf("foundation state: %+v %v", data, err)
	}
	var memory bool
	for _, phase := range data.Phases {
		memory = memory || (phase.ID == "memory-policy" && phase.Status == "deferred")
	}
	if !memory {
		t.Fatal("memory decision is missing")
	}
	if actual, err := os.ReadFile(state); err != nil || string(actual) != raw {
		t.Fatalf("project state changed: %v", err)
	}
	if len(terminals.started) != 0 {
		t.Fatal("reading state launched an agent")
	}
	if digest := fmt.Sprintf("%x", sha256.Sum256(phaseCatalogJSON)); digest != "a73710b8418ef535135283426c80fde9fdb4567ed1b2a973864cd7b7dd909241" {
		t.Fatalf("catalog differs from pinned upstream: %s", digest)
	}
}

func TestFoundationPreviewLaunchAndCompatibility(t *testing.T) {
	service, id, _, terminals := foundationFixture(t, `{"version":3,"step":"kb","kb":{"source":"existing"},"roadmap":{"status":"done"}}`)
	view, err := service.View(id)
	if err != nil || view.Status != "available" || view.Step != "kb" {
		t.Fatalf("legacy state %+v %v", view, err)
	}
	for _, phase := range view.Phases {
		if phase.ID == "kb" && phase.Status != "recorded" {
			t.Fatalf("legacy KB hint was lost: %+v", phase)
		}
	}
	for _, tc := range []struct {
		agent, prompt string
		launchable    bool
	}{
		{"claude", "/active-orchestrator memory", true},
		{"codex", "$active-orchestrator memory", true},
		{"opencode", "/active-orchestrator:memory", true},
		{"antigravity", "/active-orchestrator:memory", false},
	} {
		got, err := service.Request(id, FoundationRequest{Phase: "memory-policy", Agent: tc.agent})
		if err != nil || got.Command != tc.prompt || got.Launchable != tc.launchable || len(terminals.started) != 0 {
			t.Fatalf("preview for %s: %+v %v", tc.agent, got, err)
		}
	}
	size := session.Size{Columns: 65, Rows: 21}
	start, err := service.Request(id, FoundationRequest{Phase: "memory-policy", Agent: "codex", Confirmed: true, Size: size})
	if err != nil || start.Session == nil || !reflect.DeepEqual(terminals.started, []string{id, "codex", "$active-orchestrator memory"}) || terminals.size != size {
		t.Fatalf("confirmed launch: %+v %v %v %+v", start, err, terminals.started, terminals.size)
	}
	if _, err := service.Request(id, FoundationRequest{Phase: "roadmap", Agent: "codex", Confirmed: true}); err == nil {
		t.Fatal("roadmap has no standalone command")
	}
	if _, err := service.Request(id, FoundationRequest{Phase: "memory-policy", Agent: "antigravity", Confirmed: true}); err == nil {
		t.Fatal("unsupported terminal launcher was accepted")
	}
}

func foundationFixture(t *testing.T, raw string) (*Foundation, string, string, *foundationTestTerminals) {
	t.Helper()
	directory := t.TempDir()
	path := filepath.Join(directory, ".active-orchestrator-state.json")
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	registry := NewProjectRegistry(t.TempDir())
	project, err := registry.Add(context.Background(), ProjectRequest{Action: "open", Path: directory})
	if err != nil {
		t.Fatal(err)
	}
	c, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	terminals := &foundationTestTerminals{}
	service, err := NewFoundation(registry, terminals, c)
	if err != nil {
		t.Fatal(err)
	}
	return service, project.ID, path, terminals
}
