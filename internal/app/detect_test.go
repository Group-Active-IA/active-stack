// Tests for DetectAgents, SupportedAgents y DetectMachine (tasks.md 4.1),
// escritas en RED antes de mover la lógica real desde
// cmd/active-stack/headless/windows.go (detectAgents, detectSupportedAgents,
// RunWindowsDetect's system.Detect call).
package app

import (
	"context"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/system"
)

// detectStubRegistry is a minimal install.Registry fake for these tests,
// independent of headless's own stubRegistry (headless is a forbidden import
// for internal/app; see deps_test.go).
type detectStubRegistry struct {
	supported map[model.Agent]bool
}

func (r *detectStubRegistry) Get(agent model.Agent) (install.AgentAdapter, bool) {
	if r.supported[agent] {
		return nil, true
	}
	return nil, false
}

// TestDetectAgents_NoFilter asserts DetectAgents scans homeDir for every
// agent config dir it recognizes, WITHOUT filtering by adapter registration
// (design.md D3, table row "Detectar carpetas ... filtrar por adaptador").
func TestDetectAgents_NoFilter(t *testing.T) {
	homeDir := t.TempDir()
	if err := os.MkdirAll(homeDir+"/.claude", 0o755); err != nil {
		t.Fatalf("mkdir .claude: %v", err)
	}
	if err := os.MkdirAll(homeDir+"/.codex", 0o755); err != nil {
		t.Fatalf("mkdir .codex: %v", err)
	}

	got := DetectAgents(homeDir)

	want := map[model.Agent]bool{model.AgentClaude: true, model.AgentCodex: true}
	if len(got) != len(want) {
		t.Fatalf("DetectAgents() = %v, want 2 entries matching %v", got, want)
	}
	for _, a := range got {
		if !want[a] {
			t.Errorf("DetectAgents() contains unexpected agent %v", a)
		}
	}
}

// TestSupportedAgents_FiltersAgentWithoutAdapter asserts SupportedAgents
// drops a detected agent that has no registered adapter (the production bug
// RunWindowsUninstallOptions used to have — see
// cmd/active-stack/headless/windows.go detectSupportedAgents doc comment).
func TestSupportedAgents_FiltersAgentWithoutAdapter(t *testing.T) {
	homeDir := t.TempDir()
	if err := os.MkdirAll(homeDir+"/.claude", 0o755); err != nil {
		t.Fatalf("mkdir .claude: %v", err)
	}
	if err := os.MkdirAll(homeDir+"/.gemini", 0o755); err != nil {
		t.Fatalf("mkdir .gemini: %v", err)
	}

	// Only claude has a registered adapter; gemini does not.
	reg := &detectStubRegistry{supported: map[model.Agent]bool{model.AgentClaude: true}}

	got := SupportedAgents(homeDir, reg)

	if len(got) != 1 || got[0] != model.AgentClaude {
		t.Fatalf("SupportedAgents() = %v, want [claude] (gemini has no registered adapter)", got)
	}
}

// TestSupportedAgents_NilRegistryReturnsUnfiltered mirrors the nil-registry
// behavior of today's detectSupportedAgents(homeDir, nil): no registry means
// no filtering.
func TestSupportedAgents_NilRegistryReturnsUnfiltered(t *testing.T) {
	homeDir := t.TempDir()
	if err := os.MkdirAll(homeDir+"/.claude", 0o755); err != nil {
		t.Fatalf("mkdir .claude: %v", err)
	}

	got := SupportedAgents(homeDir, nil)

	if len(got) != 1 || got[0] != model.AgentClaude {
		t.Fatalf("SupportedAgents(nil reg) = %v, want [claude]", got)
	}
}

// TestDetectMachine_UsesInjectedDetector asserts DetectMachine calls the
// detector from MachineDeps instead of the real system.Detect, and that the
// Machine.Agents field is the SupportedAgents (filtered) set, not the
// unfiltered DetectAgents set.
func TestDetectMachine_UsesInjectedDetector(t *testing.T) {
	homeDir := t.TempDir()
	if err := os.MkdirAll(homeDir+"/.claude", 0o755); err != nil {
		t.Fatalf("mkdir .claude: %v", err)
	}
	if err := os.MkdirAll(homeDir+"/.gemini", 0o755); err != nil {
		t.Fatalf("mkdir .gemini: %v", err)
	}
	reg := &detectStubRegistry{supported: map[model.Agent]bool{model.AgentClaude: true}}

	wantDetection := system.DetectionResult{
		Dependencies: system.DependencyReport{AllPresent: true},
	}
	deps := MachineDeps{
		Detect: func(ctx context.Context) (system.DetectionResult, error) {
			return wantDetection, nil
		},
	}

	got := DetectMachine(context.Background(), homeDir, reg, deps)

	if len(got.Agents) != 1 || got.Agents[0] != model.AgentClaude {
		t.Fatalf("DetectMachine().Agents = %v, want [claude] (filtered, not unfiltered DetectAgents)", got.Agents)
	}
	if !got.Detection.Dependencies.AllPresent {
		t.Fatalf("DetectMachine().Detection = %+v, want the injected detector's result", got.Detection)
	}
}

// TestDetectMachine_SwallowsDetectorError asserts that when the injected
// detector returns an error, DetectMachine replaces the detection with a
// zero-value system.DetectionResult instead of propagating the error —
// mirroring RunWindowsDetect's current `if err != nil { detection =
// system.DetectionResult{} }` (windows.go:128-131, design.md D7).
func TestDetectMachine_SwallowsDetectorError(t *testing.T) {
	homeDir := t.TempDir()
	deps := MachineDeps{
		Detect: func(ctx context.Context) (system.DetectionResult, error) {
			return system.DetectionResult{Dependencies: system.DependencyReport{AllPresent: true}}, errors.New("boom")
		},
	}

	got := DetectMachine(context.Background(), homeDir, nil, deps)

	want := system.DetectionResult{}
	if !reflect.DeepEqual(got.Detection, want) {
		t.Fatalf("DetectMachine().Detection = %+v, want zero-value system.DetectionResult on detector error", got.Detection)
	}
}

// TestDetectMachine_NilDepsDefaultsToSystemDetect asserts that a zero-value
// MachineDeps (Detect == nil) does not panic and falls back to the real
// system.Detect, as headless keeps calling it today (design.md D7: "no se
// agrega ninguna costura nueva a headless").
func TestDetectMachine_NilDepsDefaultsToSystemDetect(t *testing.T) {
	homeDir := t.TempDir()

	// Must not panic; the real system.Detect runs against the actual machine.
	got := DetectMachine(context.Background(), homeDir, nil, MachineDeps{})
	_ = got
}
