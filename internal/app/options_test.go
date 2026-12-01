// Tests for InstallOptions y UninstallOptions (tasks.md 4.3), escritas en
// RED antes de mover la lógica real desde
// cmd/active-stack/headless/windows.go (RunWindowsOptions y sus ayudantes) y
// windows_uninstall_options.go (RunWindowsUninstallOptions).
package app

import (
	"os"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

// optionsFakeCatalog is a minimal install.Catalog fake, independent of the
// real embedded catalog, so these tests control the exact harness set.
type optionsFakeCatalog struct {
	harnesses []model.Harness
}

func (c *optionsFakeCatalog) ByID(id string) (model.Harness, bool) {
	for _, h := range c.harnesses {
		if h.ID == id {
			return h, true
		}
	}
	return model.Harness{}, false
}

func (c *optionsFakeCatalog) ForMode(m model.InstallMode) []model.Harness {
	var out []model.Harness
	for _, h := range c.harnesses {
		if h.InMode(m) {
			out = append(out, h)
		}
	}
	return out
}

func (c *optionsFakeCatalog) ForAgent(a model.Agent) []model.Harness {
	var out []model.Harness
	for _, h := range c.harnesses {
		if h.SupportsAgent(a) {
			out = append(out, h)
		}
	}
	return out
}

func (c *optionsFakeCatalog) AllHarnesses() []model.Harness { return c.harnesses }

func optionsCatalog() *optionsFakeCatalog {
	return &optionsFakeCatalog{harnesses: []model.Harness{
		{
			ID:           install.SecurityFirstHarnessID,
			Name:         "Permissions",
			Type:         model.HarnessConfig,
			InstallModes: []model.InstallMode{model.ModeLite, model.ModeFull, model.ModeCustom},
			Agents:       []model.Agent{model.AgentClaude, model.AgentCodex, model.AgentOpenCode},
		},
		{
			ID:           "skill-a",
			Name:         "Skill A",
			Type:         model.HarnessSkill,
			InstallModes: []model.InstallMode{model.ModeLite, model.ModeFull, model.ModeCustom},
			Agents:       []model.Agent{model.AgentClaude},
		},
		{
			ID:           "skill-b",
			Name:         "Skill B",
			Type:         model.HarnessSkill,
			InstallModes: []model.InstallMode{model.ModeFull, model.ModeCustom},
			Agents:       []model.Agent{model.AgentCodex},
		},
	}}
}

// TestInstallOptions_ForcedComponentIsSeparatedFromCustom asserts the
// security-first harness (install.SecurityFirstHarnessID) lands in
// ForcedComponents, never in CustomComponents (design.md D3, mirrors
// RunWindowsOptions).
func TestInstallOptions_ForcedComponentIsSeparatedFromCustom(t *testing.T) {
	cat := optionsCatalog()
	opts := InstallOptions(cat, []model.Agent{model.AgentClaude}, i18n.LangEN)

	if len(opts.ForcedComponents) != 1 || opts.ForcedComponents[0].ID != install.SecurityFirstHarnessID {
		t.Fatalf("ForcedComponents = %+v, want exactly [%s]", opts.ForcedComponents, install.SecurityFirstHarnessID)
	}
	for _, c := range opts.CustomComponents {
		if c.ID == install.SecurityFirstHarnessID {
			t.Fatalf("CustomComponents contains the forced harness %q, want it excluded", c.ID)
		}
	}
}

// TestInstallOptions_MultiAgentUnionDeduped asserts that requesting multiple
// agents unions their harnesses without duplicates (mirrors
// TestRunWindowsOptions_MultiAgentUnionDeduped / CustomComponentsUnionDeduped).
func TestInstallOptions_MultiAgentUnionDeduped(t *testing.T) {
	cat := optionsCatalog()
	opts := InstallOptions(cat, []model.Agent{model.AgentClaude, model.AgentCodex}, i18n.LangEN)

	seen := map[string]int{}
	for _, c := range opts.CustomComponents {
		seen[c.ID]++
	}
	for id, n := range seen {
		if n != 1 {
			t.Errorf("CustomComponents contains %q %d times, want exactly once", id, n)
		}
	}
	if _, ok := seen["skill-a"]; !ok {
		t.Error("CustomComponents missing skill-a (claude's harness)")
	}
	if _, ok := seen["skill-b"]; !ok {
		t.Error("CustomComponents missing skill-b (codex's harness)")
	}
}

// TestInstallOptions_TierCapableAgents asserts TierCapable and
// TierCapableAgents reflect model.TierCapable per the requested agent set
// (mirrors TestRunWindowsOptions_TierMetadata).
func TestInstallOptions_TierCapableAgents(t *testing.T) {
	cat := optionsCatalog()
	agents := []model.Agent{model.AgentClaude, model.AgentCodex}
	opts := InstallOptions(cat, agents, i18n.LangEN)

	if opts.TierCapable != model.TierCapable(agents) {
		t.Errorf("TierCapable = %v, want %v", opts.TierCapable, model.TierCapable(agents))
	}
	if len(opts.PermissionTiers) != 3 {
		t.Fatalf("PermissionTiers len = %d, want 3", len(opts.PermissionTiers))
	}
}

// TestInstallOptions_SpanishLocalizesLabels asserts --lang es localizes mode
// and component labels (mirrors TestRunWindowsOptions_SpanishLocalizesLabels).
func TestInstallOptions_SpanishLocalizesLabels(t *testing.T) {
	cat := optionsCatalog()
	opts := InstallOptions(cat, []model.Agent{model.AgentClaude}, i18n.LangES)

	var liteLabel string
	for _, m := range opts.Modes {
		if m.ID == model.ModeLite {
			liteLabel = m.Label
		}
	}
	if liteLabel != "Rápido" {
		t.Errorf("lite mode label (es) = %q, want %q", liteLabel, "Rápido")
	}
}

// TestInstallOptions_EmptyForcedComponentsIsEmptySliceNotNil asserts
// ForcedComponents/CustomComponents are never nil, matching
// RunWindowsOptions' json []-not-null contract (windows.go: `make([]...,
// 0, ...)`), even though InstallOptions itself carries no JSON tags.
func TestInstallOptions_EmptyForcedComponentsIsEmptySliceNotNil(t *testing.T) {
	cat := &optionsFakeCatalog{}
	opts := InstallOptions(cat, []model.Agent{model.AgentClaude}, i18n.LangEN)

	if opts.ForcedComponents == nil {
		t.Error("ForcedComponents is nil, want non-nil empty slice")
	}
	if opts.CustomComponents == nil {
		t.Error("CustomComponents is nil, want non-nil empty slice")
	}
}

// ── UninstallOptions ────────────────────────────────────────────────────────

func TestUninstallOptions_DetectedAgentsFiltersUnsupported(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(home+"/.claude", 0o755); err != nil {
		t.Fatalf("mkdir .claude: %v", err)
	}
	if err := os.MkdirAll(home+"/.gemini", 0o755); err != nil {
		t.Fatalf("mkdir .gemini: %v", err)
	}
	reg := &detectStubRegistry{supported: map[model.Agent]bool{model.AgentClaude: true}}

	opts := UninstallOptions(home, reg, i18n.LangEN)

	if len(opts.DetectedAgents) != 1 || opts.DetectedAgents[0] != model.AgentClaude {
		t.Fatalf("DetectedAgents = %v, want [claude] (gemini has no registered adapter)", opts.DetectedAgents)
	}
}

// TestUninstallOptions_ThreeTiersOfStrategiesAndModes asserts the three
// install-mode options and the two uninstall strategies (targeted default,
// restore requires-manifest) are present, in en and es (mirrors
// TestRunWindowsUninstallOptions_CarriesDetectedAgentsModesAndStrategies /
// LongDescriptions / SpanishLocalizesLabels).
func TestUninstallOptions_ThreeTiersOfStrategiesAndModes(t *testing.T) {
	for _, lang := range []i18n.Lang{i18n.LangEN, i18n.LangES} {
		opts := UninstallOptions(t.TempDir(), nil, lang)

		if len(opts.Modes) != 3 {
			t.Fatalf("[%s] Modes len = %d, want 3", lang, len(opts.Modes))
		}
		for _, m := range opts.Modes {
			if m.LongDescription == "" {
				t.Errorf("[%s] mode %q long_description is empty, want populated", lang, m.ID)
			}
		}

		var targeted, restore *UninstallStrategyOption
		for i := range opts.Strategies {
			s := &opts.Strategies[i]
			switch s.ID {
			case "targeted":
				targeted = s
			case "restore":
				restore = s
			}
			if s.LongDescription == "" {
				t.Errorf("[%s] strategy %q long_description is empty, want populated", lang, s.ID)
			}
		}
		if targeted == nil || !targeted.Default || targeted.RequiresManifest {
			t.Errorf("[%s] targeted strategy = %+v, want default=true requires_manifest=false", lang, targeted)
		}
		if restore == nil || !restore.RequiresManifest {
			t.Errorf("[%s] restore strategy = %+v, want requires_manifest=true", lang, restore)
		}
	}
}

func TestUninstallOptions_SpanishLocalizesStrategyLabels(t *testing.T) {
	opts := UninstallOptions(t.TempDir(), nil, i18n.LangES)

	for _, s := range opts.Strategies {
		switch s.ID {
		case "targeted":
			if s.Label != "Dirigida" {
				t.Errorf("targeted label (es) = %q, want Dirigida", s.Label)
			}
		case "restore":
			if s.Label != "Restaurar desde backup" {
				t.Errorf("restore label (es) = %q, want %q", s.Label, "Restaurar desde backup")
			}
		}
	}
}
