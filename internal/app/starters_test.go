// Tests for StarterCatalog, ListStarters y ResolveStarterInstall
// (tasks.md 4.5), escritas en RED antes de mover la lógica real desde
// cmd/active-stack/headless/windows_starters.go (RunWindowsStartersList) y
// starter_params.go (BuildStarterInstallParams).
package app

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

// fakeStarterCatalog implements StarterCatalog, independent of the real
// embedded catalog, for these tests.
type fakeStarterCatalog struct {
	starters      []model.Starter
	harnessesByID map[string][]model.Harness
	mcpsByID      map[string][]model.MCP
	resolveErr    map[string]error // id -> error from ResolveStarter
	mcpErr        map[string]error // id -> error from ResolveStarterMCPs
}

func (f *fakeStarterCatalog) StarterByID(id string) (model.Starter, bool) {
	for _, s := range f.starters {
		if s.ID == id {
			return s, true
		}
	}
	return model.Starter{}, false
}

func (f *fakeStarterCatalog) AllStarters() []model.Starter { return f.starters }

func (f *fakeStarterCatalog) ResolveStarter(id string) ([]model.Harness, error) {
	if err, ok := f.resolveErr[id]; ok {
		return nil, err
	}
	h, ok := f.harnessesByID[id]
	if !ok {
		return nil, fmt.Errorf("fake catalog: starter %q not found", id)
	}
	return h, nil
}

func (f *fakeStarterCatalog) ResolveStarterMCPs(id string) ([]model.MCP, error) {
	if err, ok := f.mcpErr[id]; ok {
		return nil, err
	}
	m, ok := f.mcpsByID[id]
	if !ok {
		if _, starterOK := f.harnessesByID[id]; starterOK {
			return nil, nil
		}
		return nil, fmt.Errorf("fake catalog: starter %q not found", id)
	}
	return m, nil
}

func twoStarterCatalog() *fakeStarterCatalog {
	harnessA := model.Harness{ID: "harness-a", Name: "Harness A"}
	harnessB := model.Harness{ID: "harness-b", Name: "Harness B"}
	return &fakeStarterCatalog{
		starters: []model.Starter{
			{
				ID:              "alpha",
				Name:            "Alpha",
				Description:     model.LocalizedText{"es": "Primer starter", "en": "First starter"},
				LongDescription: model.LocalizedText{"es": "Descripción larga.", "en": "Long description."},
				Includes:        []string{"beta"},
			},
			{
				ID:              "beta",
				Name:            "Beta",
				Description:     model.LocalizedText{"es": "Segundo starter", "en": "Second starter"},
				LongDescription: model.LocalizedText{"es": "Otra descripción larga.", "en": "Another long description."},
			},
		},
		harnessesByID: map[string][]model.Harness{
			"alpha": {harnessA, harnessB},
			"beta":  {harnessB},
		},
		mcpsByID: map[string][]model.MCP{
			"alpha": {{Name: "mcp-1", Command: "cmd1"}, {Name: "mcp-2", Command: "cmd2"}},
			"beta":  {{Name: "mcp-1", Command: "cmd1"}},
		},
	}
}

// TestListStarters_CatalogOrderAndFields asserts ListStarters emits one
// StarterInfo per catalog starter, in catalog order, with the resolved
// harness ids, MCP count and localized description/long description
// (mirrors TestRunWindowsStartersList_CatalogOrder).
func TestListStarters_CatalogOrderAndFields(t *testing.T) {
	cat := twoStarterCatalog()

	got, err := ListStarters(cat, i18n.LangEN)
	if err != nil {
		t.Fatalf("ListStarters() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("ListStarters() len = %d, want 2", len(got))
	}
	if got[0].ID != "alpha" || got[1].ID != "beta" {
		t.Fatalf("order = %+v, want [alpha, beta]", got)
	}
	if got[0].Name != "Alpha" || got[0].Description != "First starter" {
		t.Errorf("got[0] = %+v, want Name=Alpha Description='First starter'", got[0])
	}
	if len(got[0].Includes) != 1 || got[0].Includes[0] != "beta" {
		t.Errorf("got[0].Includes = %v, want [beta]", got[0].Includes)
	}
	if len(got[0].HarnessIDs) != 2 {
		t.Errorf("got[0].HarnessIDs = %v, want 2 entries", got[0].HarnessIDs)
	}
	if got[0].MCPCount != 2 {
		t.Errorf("got[0].MCPCount = %d, want 2", got[0].MCPCount)
	}
	if got[0].LongDescription == "" {
		t.Error("got[0].LongDescription is empty, want populated")
	}
}

// TestListStarters_EmptyCatalogYieldsEmptySliceNotNil mirrors
// TestRunWindowsStartersList_EmptyCatalog's {"starters":[]} contract: an
// empty catalog yields a non-nil empty slice.
func TestListStarters_EmptyCatalogYieldsEmptySliceNotNil(t *testing.T) {
	cat := &fakeStarterCatalog{}

	got, err := ListStarters(cat, i18n.LangEN)
	if err != nil {
		t.Fatalf("ListStarters() error = %v", err)
	}
	if got == nil {
		t.Error("ListStarters() = nil, want non-nil empty slice")
	}
	if len(got) != 0 {
		t.Errorf("ListStarters() len = %d, want 0", len(got))
	}
}

// TestListStarters_LocalizesDescriptionButNotName mirrors
// TestRunWindowsStartersList_LocalizedDescriptionAndLongDescription.
func TestListStarters_LocalizesDescriptionButNotName(t *testing.T) {
	cat := twoStarterCatalog()

	for _, tc := range []struct {
		lang i18n.Lang
		want string
	}{
		{i18n.LangEN, "First starter"},
		{i18n.LangES, "Primer starter"},
	} {
		got, err := ListStarters(cat, tc.lang)
		if err != nil {
			t.Fatalf("[%s] ListStarters() error = %v", tc.lang, err)
		}
		if got[0].Name != "Alpha" {
			t.Errorf("[%s] Name = %q, want unlocalized Alpha", tc.lang, got[0].Name)
		}
		if got[0].Description != tc.want {
			t.Errorf("[%s] Description = %q, want %q", tc.lang, got[0].Description, tc.want)
		}
	}
}

// ── ResolveStarterInstall ────────────────────────────────────────────────

// TestResolveStarterInstall_KnownID asserts a known starter id resolves into
// a StarterInstall with Intent.Mode=Custom, the resolved harness ids in
// Intent.Custom, the requested agents, and an effective Starter carrying the
// aggregated MCP list (mirrors TestBuildStarterInstallParams_KnownID).
func TestResolveStarterInstall_KnownID(t *testing.T) {
	cat := twoStarterCatalog()
	agents := []model.Agent{model.AgentClaude, model.AgentOpenCode}

	got, err := ResolveStarterInstall(cat, "alpha", agents)
	if err != nil {
		t.Fatalf("ResolveStarterInstall() error = %v", err)
	}

	if got.Intent.Mode != model.ModeCustom {
		t.Errorf("Intent.Mode = %v, want model.ModeCustom", got.Intent.Mode)
	}
	if len(got.Intent.Custom) != 2 {
		t.Fatalf("Intent.Custom = %v, want 2 harness ids", got.Intent.Custom)
	}
	if len(got.Intent.Agents) != len(agents) {
		t.Fatalf("Intent.Agents = %v, want %v", got.Intent.Agents, agents)
	}
	if got.EffectiveStarter == nil {
		t.Fatal("EffectiveStarter is nil, want non-nil")
	}
	if got.EffectiveStarter.ID != "alpha" {
		t.Errorf("EffectiveStarter.ID = %q, want alpha", got.EffectiveStarter.ID)
	}
	if len(got.EffectiveStarter.MCPs) != 2 {
		t.Fatalf("EffectiveStarter.MCPs = %v, want 2 entries", got.EffectiveStarter.MCPs)
	}
}

// TestResolveStarterInstall_UnknownID asserts the exact error text
// "unknown starter %q. Available starters: ..." (tasks.md 4.5, verbatim
// from starter_params.go's BuildStarterInstallParams).
func TestResolveStarterInstall_UnknownID(t *testing.T) {
	cat := twoStarterCatalog()

	_, err := ResolveStarterInstall(cat, "does-not-exist", []model.Agent{model.AgentClaude})
	if err == nil {
		t.Fatal("expected error for unknown starter id, got nil")
	}
	want := `unknown starter "does-not-exist". Available starters: alpha, beta`
	if err.Error() != want {
		t.Errorf("error = %q, want %q", err.Error(), want)
	}
}

// TestResolveStarterInstall_WrapsResolveStarterError asserts the
// "resolve starter %q: %w" wrapping is errors.Is-detectable against the
// underlying catalog error (tasks.md 4.5).
func TestResolveStarterInstall_WrapsResolveStarterError(t *testing.T) {
	sentinel := errors.New("boom: harness resolution failed")
	cat := twoStarterCatalog()
	cat.resolveErr = map[string]error{"alpha": sentinel}

	_, err := ResolveStarterInstall(cat, "alpha", []model.Agent{model.AgentClaude})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, sentinel) {
		t.Errorf("errors.Is(err, sentinel) = false, want true (err = %v)", err)
	}
	wantPrefix := `resolve starter "alpha": `
	if !strings.HasPrefix(err.Error(), wantPrefix) {
		t.Errorf("error = %q, want prefix %q", err.Error(), wantPrefix)
	}
}

// TestResolveStarterInstall_WrapsResolveStarterMCPsError asserts the
// "resolve starter MCPs for %q: %w" wrapping is errors.Is-detectable.
func TestResolveStarterInstall_WrapsResolveStarterMCPsError(t *testing.T) {
	sentinel := errors.New("boom: mcp resolution failed")
	cat := twoStarterCatalog()
	cat.mcpErr = map[string]error{"alpha": sentinel}

	_, err := ResolveStarterInstall(cat, "alpha", []model.Agent{model.AgentClaude})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, sentinel) {
		t.Errorf("errors.Is(err, sentinel) = false, want true (err = %v)", err)
	}
	wantPrefix := `resolve starter MCPs for "alpha": `
	if !strings.HasPrefix(err.Error(), wantPrefix) {
		t.Errorf("error = %q, want prefix %q", err.Error(), wantPrefix)
	}
}

// TestFakeStarterCatalogSatisfiesStarterCatalog is a compile-time sanity
// check that StarterCatalog still has exactly the four signatures of
// starter_params.go:15 (StarterByID, AllStarters, ResolveStarter,
// ResolveStarterMCPs); guards against accidental signature drift.
func TestFakeStarterCatalogSatisfiesStarterCatalog(t *testing.T) {
	var _ StarterCatalog = (*fakeStarterCatalog)(nil)
}
