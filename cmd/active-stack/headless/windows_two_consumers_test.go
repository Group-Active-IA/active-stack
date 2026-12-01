// Package headless — "Dos consumidores obtienen el mismo resultado"
// (design.md D11, tasks.md 4.4): app.InstallOptions / app.UninstallOptions
// and headless.RunWindowsOptions / RunWindowsUninstallOptions must agree for
// the same input, since 4.4 made the latter two thin DTO mappers over the
// former. This guards against the mapping in windows.go /
// windows_uninstall_options.go silently dropping or reordering a field.
package headless_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/Group-Active-IA/active-stack/cmd/active-stack/headless"
	"github.com/Group-Active-IA/active-stack/internal/app"
	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

type wireModeOption struct {
	ID              string `json:"id"`
	Label           string `json:"label"`
	Description     string `json:"description"`
	LongDescription string `json:"long_description,omitempty"`
}

type wireComponentOption struct {
	ID              string `json:"id"`
	Label           string `json:"label"`
	Description     string `json:"description"`
	Recommended     bool   `json:"recommended,omitempty"`
	LongDescription string `json:"long_description,omitempty"`
}

type wirePermissionTier struct {
	ID              string `json:"id"`
	Label           string `json:"label"`
	Description     string `json:"description"`
	Default         bool   `json:"default"`
	Warning         string `json:"warning,omitempty"`
	LongDescription string `json:"long_description,omitempty"`
}

func assertModeOptionsMatch(t *testing.T, got []wireModeOption, want []app.ModeOption) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("modes len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].ID != string(want[i].ID) || got[i].Label != want[i].Label ||
			got[i].Description != want[i].Description || got[i].LongDescription != want[i].LongDescription {
			t.Errorf("modes[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func assertComponentOptionsMatch(t *testing.T, label string, got []wireComponentOption, want []app.ComponentOption) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s len = %d, want %d", label, len(got), len(want))
	}
	for i := range want {
		if got[i].ID != want[i].ID || got[i].Label != want[i].Label ||
			got[i].Description != want[i].Description || got[i].Recommended != want[i].Recommended ||
			got[i].LongDescription != want[i].LongDescription {
			t.Errorf("%s[%d] = %+v, want %+v", label, i, got[i], want[i])
		}
	}
}

// TestInstallOptions_AppAndHeadlessAgree asserts app.InstallOptions and
// RunWindowsOptions's JSON report the same modes, forced/custom components,
// tier metadata and permission tiers for the real embedded catalog and the
// same (agents, lang) input.
func TestInstallOptions_AppAndHeadlessAgree(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatalf("catalog.Load() error = %v", err)
	}
	agents := []model.Agent{model.AgentClaude, model.AgentCodex}
	lang := i18n.LangEN

	want := app.InstallOptions(cat, agents, lang)

	var out bytes.Buffer
	if err := headless.RunWindowsOptions(cat, agents, lang, &out); err != nil {
		t.Fatalf("RunWindowsOptions() error = %v", err)
	}
	var resp struct {
		Modes             []wireModeOption      `json:"modes"`
		ForcedComponents  []wireComponentOption `json:"forced_components"`
		CustomComponents  []wireComponentOption `json:"custom_components"`
		TierCapable       bool                  `json:"tier_capable"`
		TierCapableAgents []string              `json:"tier_capable_agents"`
		PermissionTiers   []wirePermissionTier  `json:"permission_tiers"`
	}
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal options json: %v\nbody=%s", err, out.String())
	}

	assertModeOptionsMatch(t, resp.Modes, want.Modes)
	assertComponentOptionsMatch(t, "ForcedComponents", resp.ForcedComponents, want.ForcedComponents)
	assertComponentOptionsMatch(t, "CustomComponents", resp.CustomComponents, want.CustomComponents)

	if resp.TierCapable != want.TierCapable {
		t.Errorf("TierCapable = %v, want %v", resp.TierCapable, want.TierCapable)
	}
	if len(resp.TierCapableAgents) != len(want.TierCapableAgents) {
		t.Fatalf("TierCapableAgents len = %d, want %d", len(resp.TierCapableAgents), len(want.TierCapableAgents))
	}
	for i := range want.TierCapableAgents {
		if resp.TierCapableAgents[i] != string(want.TierCapableAgents[i]) {
			t.Errorf("TierCapableAgents[%d] = %q, want %q", i, resp.TierCapableAgents[i], want.TierCapableAgents[i])
		}
	}
	if len(resp.PermissionTiers) != len(want.PermissionTiers) {
		t.Fatalf("PermissionTiers len = %d, want %d", len(resp.PermissionTiers), len(want.PermissionTiers))
	}
	for i := range want.PermissionTiers {
		g, w := resp.PermissionTiers[i], want.PermissionTiers[i]
		if g.ID != string(w.ID) || g.Label != w.Label || g.Description != w.Description ||
			g.Default != w.Default || g.Warning != w.Warning || g.LongDescription != w.LongDescription {
			t.Errorf("PermissionTiers[%d] = %+v, want %+v", i, g, w)
		}
	}
}

// TestUninstallOptions_AppAndHeadlessAgree asserts app.UninstallOptions and
// RunWindowsUninstallOptions's JSON report the same detected agents, modes
// and strategies for the same (homeDir, reg, lang) input.
func TestUninstallOptions_AppAndHeadlessAgree(t *testing.T) {
	home := t.TempDir()
	lang := i18n.LangES

	want := app.UninstallOptions(home, nil, lang)

	var out bytes.Buffer
	if err := headless.RunWindowsUninstallOptions(home, nil, lang, &out); err != nil {
		t.Fatalf("RunWindowsUninstallOptions() error = %v", err)
	}
	var resp struct {
		DetectedAgents []string         `json:"detected_agents"`
		Modes          []wireModeOption `json:"modes"`
		Strategies     []struct {
			ID               string `json:"id"`
			Label            string `json:"label"`
			Description      string `json:"description"`
			Default          bool   `json:"default"`
			RequiresManifest bool   `json:"requires_manifest"`
			LongDescription  string `json:"long_description,omitempty"`
		} `json:"strategies"`
	}
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal uninstall-options json: %v\nbody=%s", err, out.String())
	}

	if len(resp.DetectedAgents) != len(want.DetectedAgents) {
		t.Fatalf("DetectedAgents len = %d, want %d", len(resp.DetectedAgents), len(want.DetectedAgents))
	}
	for i := range want.DetectedAgents {
		if resp.DetectedAgents[i] != string(want.DetectedAgents[i]) {
			t.Errorf("DetectedAgents[%d] = %q, want %q", i, resp.DetectedAgents[i], want.DetectedAgents[i])
		}
	}

	assertModeOptionsMatch(t, resp.Modes, want.Modes)

	if len(resp.Strategies) != len(want.Strategies) {
		t.Fatalf("Strategies len = %d, want %d", len(resp.Strategies), len(want.Strategies))
	}
	for i := range want.Strategies {
		g, w := resp.Strategies[i], want.Strategies[i]
		if g.ID != w.ID || g.Label != w.Label || g.Description != w.Description ||
			g.Default != w.Default || g.RequiresManifest != w.RequiresManifest || g.LongDescription != w.LongDescription {
			t.Errorf("Strategies[%d] = %+v, want %+v", i, g, w)
		}
	}
}
