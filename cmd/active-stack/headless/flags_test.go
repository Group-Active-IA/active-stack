// Package headless implements the non-interactive install mode for active-stack.
// This file contains table-driven tests for the flag parser (task 4.0a).
package headless_test

import (
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/cmd/active-stack/headless"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

// TestParseInstallFlags covers all cases from D4: flag parsing correctness,
// implicit headless activation, validation errors, and TUI fallback.
func TestParseInstallFlags(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantTUI     bool   // true means headless=false (launch TUI)
		wantErr     bool
		wantMode    model.InstallMode
		wantAgents  []model.Agent
		wantCustom  []string
		wantDryRun  bool
		wantYes     bool
		wantHomeDir string // empty = uses os.UserHomeDir() (we can't test that value)
		wantTier    model.PermissionTier
		checkTier   bool // when true, assert Intent.Tier == wantTier even if wantTier == ""
	}{
		// ── No flags → TUI mode ────────────────────────────────────────────
		{
			name:    "no flags → TUI",
			args:    []string{},
			wantTUI: true,
		},
		// ── Explicit --headless ────────────────────────────────────────────
		{
			name:     "explicit headless with mode lite",
			args:     []string{"--headless", "--mode", "lite"},
			wantTUI:  false,
			wantMode: model.ModeLite,
		},
		{
			name:     "explicit headless with mode full",
			args:     []string{"--headless", "--mode", "full"},
			wantTUI:  false,
			wantMode: model.ModeFull,
		},
		// ── --mode implies headless ────────────────────────────────────────
		{
			name:     "mode flag implies headless",
			args:     []string{"--mode", "lite"},
			wantTUI:  false,
			wantMode: model.ModeLite,
		},
		{
			name:     "mode full implies headless",
			args:     []string{"--mode", "full"},
			wantTUI:  false,
			wantMode: model.ModeFull,
		},
		// ── --agent implies headless ───────────────────────────────────────
		{
			name:       "agent flag implies headless",
			args:       []string{"--agent", "claude"},
			wantTUI:    false,
			wantAgents: []model.Agent{model.AgentClaude},
		},
		{
			name:       "multiple agents csv",
			args:       []string{"--agent", "claude,opencode"},
			wantTUI:    false,
			wantAgents: []model.Agent{model.AgentClaude, model.AgentOpenCode},
		},
		// ── mode + agent together ──────────────────────────────────────────
		{
			name:       "mode + agent",
			args:       []string{"--mode", "lite", "--agent", "claude"},
			wantTUI:    false,
			wantMode:   model.ModeLite,
			wantAgents: []model.Agent{model.AgentClaude},
		},
		// ── --mode custom + --custom ───────────────────────────────────────
		{
			name:       "custom mode with custom harnesses",
			args:       []string{"--mode", "custom", "--custom", "engram,openspec"},
			wantTUI:    false,
			wantMode:   model.ModeCustom,
			wantCustom: []string{"engram", "openspec"},
		},
		// ── --dry-run ──────────────────────────────────────────────────────
		{
			name:       "dry-run with mode",
			args:       []string{"--mode", "lite", "--dry-run"},
			wantTUI:    false,
			wantMode:   model.ModeLite,
			wantDryRun: true,
		},
		// ── --yes / -y ─────────────────────────────────────────────────────
		{
			name:    "--yes flag",
			args:    []string{"--mode", "lite", "--yes"},
			wantTUI: false,
			wantMode: model.ModeLite,
			wantYes: true,
		},
		{
			name:    "-y short flag",
			args:    []string{"--mode", "lite", "-y"},
			wantTUI: false,
			wantMode: model.ModeLite,
			wantYes: true,
		},
		// ── --home override ────────────────────────────────────────────────
		{
			name:        "--home override",
			args:        []string{"--mode", "lite", "--home", "/tmp/sandbox"},
			wantTUI:     false,
			wantMode:    model.ModeLite,
			wantHomeDir: "/tmp/sandbox",
		},
		// ── Validation errors ──────────────────────────────────────────────
		{
			name:    "invalid mode value",
			args:    []string{"--mode", "mega"},
			wantErr: true,
		},
		{
			name:    "--custom without --mode custom",
			args:    []string{"--mode", "lite", "--custom", "engram"},
			wantErr: true,
		},
		{
			name:    "--custom without any --mode",
			args:    []string{"--custom", "engram"},
			wantErr: true,
		},
		// ── --tier flag (task 3) ────────────────────────────────────────────
		{
			name:      "--tier estricto",
			args:      []string{"--tier", "estricto"},
			wantTUI:   false,
			wantTier:  model.TierEstricto,
			checkTier: true,
		},
		{
			name:      "--tier balanceado alone implies headless",
			args:      []string{"--tier", "balanceado"},
			wantTUI:   false,
			wantTier:  model.TierBalanceado,
			checkTier: true,
		},
		{
			name:    "--tier loose is invalid",
			args:    []string{"--tier", "loose"},
			wantErr: true,
		},
		{
			name:      "no --tier leaves Intent.Tier at zero value",
			args:      []string{"--mode", "lite"},
			wantTUI:   false,
			wantMode:  model.ModeLite,
			wantTier:  "",
			checkTier: true,
		},
		{
			name:      "--tier bypass",
			args:      []string{"--tier", "bypass"},
			wantTUI:   false,
			wantTier:  model.TierBypass,
			checkTier: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := headless.ParseInstallFlags(tt.args)

			if tt.wantErr {
				if err == nil {
					t.Error("ParseInstallFlags() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseInstallFlags() unexpected error: %v", err)
			}

			// TUI mode check.
			if result.TUI != tt.wantTUI {
				t.Errorf("TUI = %v, want %v", result.TUI, tt.wantTUI)
			}

			// If TUI mode, stop here — intent fields are irrelevant.
			if tt.wantTUI {
				return
			}

			// Intent.Mode
			if tt.wantMode != "" && result.Intent.Mode != tt.wantMode {
				t.Errorf("Mode = %q, want %q", result.Intent.Mode, tt.wantMode)
			}

			// Intent.Agents
			if len(tt.wantAgents) > 0 {
				if len(result.Intent.Agents) != len(tt.wantAgents) {
					t.Errorf("Agents = %v, want %v", result.Intent.Agents, tt.wantAgents)
				} else {
					for i, a := range tt.wantAgents {
						if result.Intent.Agents[i] != a {
							t.Errorf("Agents[%d] = %q, want %q", i, result.Intent.Agents[i], a)
						}
					}
				}
			}

			// Intent.Custom
			if len(tt.wantCustom) > 0 {
				if len(result.Intent.Custom) != len(tt.wantCustom) {
					t.Errorf("Custom = %v, want %v", result.Intent.Custom, tt.wantCustom)
				} else {
					for i, id := range tt.wantCustom {
						if result.Intent.Custom[i] != id {
							t.Errorf("Custom[%d] = %q, want %q", i, result.Intent.Custom[i], id)
						}
					}
				}
			}

			// DryRun
			if result.DryRun != tt.wantDryRun {
				t.Errorf("DryRun = %v, want %v", result.DryRun, tt.wantDryRun)
			}

			// Yes
			if result.Yes != tt.wantYes {
				t.Errorf("Yes = %v, want %v", result.Yes, tt.wantYes)
			}

			// HomeDir (only test when explicitly expected)
			if tt.wantHomeDir != "" && result.HomeDir != tt.wantHomeDir {
				t.Errorf("HomeDir = %q, want %q", result.HomeDir, tt.wantHomeDir)
			}

			// Intent.Tier
			if tt.checkTier && result.Intent.Tier != tt.wantTier {
				t.Errorf("Intent.Tier = %q, want %q", result.Intent.Tier, tt.wantTier)
			}
		})
	}
}

// TestParseInstallFlagsIntent verifies that the produced install.Intent has the
// right shape when mapped from flags (not TUI).
func TestParseInstallFlagsIntent(t *testing.T) {
	result, err := headless.ParseInstallFlags([]string{
		"--mode", "custom",
		"--agent", "claude,opencode",
		"--custom", "engram,openspec",
		"--yes",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := install.Intent{
		Mode:   model.ModeCustom,
		Agents: []model.Agent{model.AgentClaude, model.AgentOpenCode},
		Custom: []string{"engram", "openspec"},
	}

	if result.Intent.Mode != want.Mode {
		t.Errorf("Mode = %q, want %q", result.Intent.Mode, want.Mode)
	}
	if len(result.Intent.Agents) != len(want.Agents) {
		t.Errorf("Agents len = %d, want %d", len(result.Intent.Agents), len(want.Agents))
	}
	if len(result.Intent.Custom) != len(want.Custom) {
		t.Errorf("Custom len = %d, want %d", len(result.Intent.Custom), len(want.Custom))
	}
	if !result.Yes {
		t.Error("Yes must be true")
	}
}

// TestParseInstallFlags_Lang covers task 3.1: --lang es sets ParsedFlags.Lang,
// omitting --lang leaves Lang at the zero value (treated as i18n.Default by
// callers), and --lang xx is rejected with an error naming the value.
func TestParseInstallFlags_Lang(t *testing.T) {
	t.Run("--lang es sets Lang", func(t *testing.T) {
		result, err := headless.ParseInstallFlags([]string{"--mode", "lite", "--lang", "es"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Lang != i18n.LangES {
			t.Errorf("Lang = %q, want %q", result.Lang, i18n.LangES)
		}
	})

	t.Run("no --lang leaves Lang at zero value", func(t *testing.T) {
		result, err := headless.ParseInstallFlags([]string{"--mode", "lite"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		var zero i18n.Lang
		if result.Lang != zero {
			t.Errorf("Lang = %q, want zero value", result.Lang)
		}
	})

	t.Run("--lang xx is rejected", func(t *testing.T) {
		_, err := headless.ParseInstallFlags([]string{"--mode", "lite", "--lang", "xx"})
		if err == nil {
			t.Fatal("ParseInstallFlags() expected error for --lang xx, got nil")
		}
		if !strings.Contains(err.Error(), "xx") {
			t.Errorf("error = %q, want it to name the invalid value %q", err.Error(), "xx")
		}
	})
}

// Parsing stops at a loose argument, so a --dry-run after it would be ignored.
func TestALooseArgumentIsAnError(t *testing.T) {
	args := []string{"--mode", "full", "--agent", "claude,", "codex", "--dry-run"}
	if _, err := headless.ParseInstallFlags(args); err == nil || !strings.Contains(err.Error(), `"codex"`) {
		t.Errorf("install: err = %v", err)
	}
	if _, err := headless.ParseUninstallFlags(args); err == nil || !strings.Contains(err.Error(), `"codex"`) {
		t.Errorf("uninstall: err = %v", err)
	}
}

func TestAnEmptyValueDoesNotOpenTheTUI(t *testing.T) {
	for _, name := range []string{"--mode", "--agent", "--custom", "--tier", "--home"} {
		if parsed, err := headless.ParseInstallFlags([]string{name, ""}); err == nil && parsed.TUI {
			t.Errorf("%s with an empty value opened the TUI", name)
		}
	}
}
