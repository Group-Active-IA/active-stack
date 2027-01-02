package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/cmd/active-stack/headless"
	"github.com/Group-Active-IA/active-stack/internal/agents"
	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
	"github.com/Group-Active-IA/active-stack/internal/update"
)

const managedBlock = "mine\n<!-- active-stack:universal-rules -->\nx\n<!-- /active-stack:universal-rules -->\n"

// installedHome is a temporary home with a recorded Claude and Codex install.
func installedHome(t *testing.T) (home, instructions string) {
	t.Helper()
	home = t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA"} {
		t.Setenv(key, home)
	}
	instructions = filepath.Join(home, ".claude", "CLAUDE.md")
	writeTarget(t, instructions, managedBlock)
	if err := update.SaveIntent(home, install.Intent{Mode: model.ModeFull, Agents: []model.Agent{model.AgentClaude, model.AgentCodex}}); err != nil {
		t.Fatal(err)
	}
	return home, instructions
}

func writeTarget(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTarget(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func realCatalogAndRegistry(t *testing.T) (*catalog.Catalog, *agents.Registry) {
	t.Helper()
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg, err := agents.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return cat, reg
}

func TestUninstallWithoutATargetFailsAndKeepsTheRecord(t *testing.T) {
	cat, reg := realCatalogAndRegistry(t)
	for _, tt := range []struct{ args, missing string }{
		{"", "--agent"},
		{"--mode full", "--agent"},
		{"--agent claude", "--mode"},
		{"--agent claude --mode custom", "--custom"},
	} {
		t.Run(tt.args, func(t *testing.T) {
			home, instructions := installedHome(t)
			state := filepath.Join(home, ".active-stack", "installation.json")
			before := readTarget(t, state)
			args := strings.Fields(tt.args)
			var out, windows bytes.Buffer
			if code := runUninstallDispatch(args, cat, uninstallRegistryAdapter{reg}, &out); code == 0 {
				t.Error("uninstall must fail")
			}
			if code := runWindowsDispatch(append([]string{"uninstall"}, args...), cat, agentRegistryAdapter{reg}, &windows); code == 0 {
				t.Error("windows uninstall must fail")
			}
			for _, got := range []string{out.String(), windows.String()} {
				if !strings.Contains(strings.SplitN(got, "\n", 2)[0], tt.missing) {
					t.Errorf("the error must name %s: %s", tt.missing, got)
				}
			}
			if readTarget(t, state) != before || readTarget(t, instructions) != managedBlock {
				t.Error("files changed")
			}
		})
	}
}

func TestInstallWithoutATargetNamesWhatIsMissing(t *testing.T) {
	cat, reg := realCatalogAndRegistry(t)
	for _, tt := range []struct{ args, missing string }{
		{"--dry-run", "--agent"},
		{"--yes", "--mode"},
		{"--headless", "--agent"},
		{"--no-self-install", "--agent"},
		{"--dry-run --mode full", "--agent"},
		{"--dry-run --agent claude", "--mode"},
		{"--agent claude --mode custom", "--custom"},
	} {
		t.Run(tt.args, func(t *testing.T) {
			home, _ := installedHome(t)
			state := filepath.Join(home, ".active-stack", "installation.json")
			before := readTarget(t, state)
			args := strings.Fields(tt.args)
			// Assert first: with the TUI chosen, runInstall would open the real installer.
			if parsed, err := headless.ParseInstallFlags(args); err != nil || parsed.TUI {
				t.Fatalf("TUI=%v err=%v", parsed.TUI, err)
			}
			if err := runInstall(args); err == nil || !strings.Contains(err.Error(), tt.missing) {
				t.Errorf("err = %v, want one naming %s", err, tt.missing)
			}
			var out bytes.Buffer
			if code := runWindowsDispatch(append([]string{"install"}, args...), cat, agentRegistryAdapter{reg}, &out); code == 0 || !strings.Contains(out.String(), tt.missing) {
				t.Errorf("windows install = %d: %s", code, out.String())
			}
			if readTarget(t, state) != before {
				t.Error("the record changed")
			}
		})
	}
}

func TestUninstallCallbackWithoutHomeUsesTheUserHome(t *testing.T) {
	cat, reg := realCatalogAndRegistry(t)
	_, instructions := installedHome(t)
	t.Chdir(t.TempDir())
	writeTarget(t, filepath.Join(".claude", "CLAUDE.md"), managedBlock)

	var out bytes.Buffer
	code := buildRunUninstallCallback(cat, uninstallRegistryAdapter{reg})(headless.ParsedUninstallFlags{
		Intent: uninstall.Intent{Mode: model.ModeFull, Agents: []model.Agent{model.AgentClaude}, Strategy: uninstall.StrategyTargeted},
	}, &out)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	if got := readTarget(t, instructions); strings.Contains(got, "active-stack:universal-rules") {
		t.Errorf("the home was not uninstalled:\n%s", got)
	}
	if got := readTarget(t, filepath.Join(".claude", "CLAUDE.md")); got != managedBlock {
		t.Errorf("the current directory changed:\n%s", got)
	}
}

func TestWindowsRestoreReplaysTheChosenBackup(t *testing.T) {
	cat, reg := realCatalogAndRegistry(t)
	home, instructions := installedHome(t)
	dir := filepath.Join(home, ".active-stack", "backups", "chosen")
	if _, err := backup.NewSnapshotter().Create(dir, []string{instructions}); err != nil {
		t.Fatal(err)
	}
	writeTarget(t, instructions, "changed later")

	var out bytes.Buffer
	args := []string{"uninstall", "--agent", "claude", "--mode", "full", "--strategy", "restore",
		"--restore-manifest", filepath.Join(dir, backup.ManifestFilename)}
	if code := runWindowsDispatch(args, cat, agentRegistryAdapter{reg}, &out); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	if got := readTarget(t, instructions); got != managedBlock {
		t.Errorf("CLAUDE.md = %q", got)
	}
}

// The command line documents that a restore needs no mode.
func TestRestoreWithoutModeSavesTheCurrentFilesAndForgetsEveryAgentRestored(t *testing.T) {
	cat, reg := realCatalogAndRegistry(t)
	home, instructions := installedHome(t)
	created := filepath.Join(home, ".codex", "AGENTS.md")
	dir := filepath.Join(home, ".active-stack", "backups", "chosen")
	if _, err := backup.NewSnapshotter().Create(dir, []string{instructions, created}); err != nil {
		t.Fatal(err)
	}
	writeTarget(t, instructions, "changed later")
	writeTarget(t, created, "installed, with my notes")

	var out bytes.Buffer
	args := []string{"--agent", "claude", "--strategy", "restore", "--restore-manifest", filepath.Join(dir, backup.ManifestFilename)}
	if code := runUninstallDispatch(args, cat, uninstallRegistryAdapter{reg}, &out); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	if got := readTarget(t, instructions); got != managedBlock {
		t.Errorf("CLAUDE.md = %q", got)
	}
	if _, err := os.Stat(created); !os.IsNotExist(err) {
		t.Errorf("AGENTS.md did not exist in the backup: %v", err)
	}
	state, err := update.LoadState(home)
	if err != nil || len(state.Agents) != 0 {
		t.Errorf("agents still recorded: %v, %v", state.Agents, err)
	}

	saved, err := backup.ReadManifest(filepath.Join(home, ".active-stack", "backups", backup.BeforeRestoreSlot, backup.ManifestFilename))
	if err != nil {
		t.Fatal(err)
	}
	if err := (backup.RestoreService{}).Restore(saved); err != nil {
		t.Fatal(err)
	}
	if readTarget(t, instructions) != "changed later" || readTarget(t, created) != "installed, with my notes" {
		t.Error("the files from before the restore were not saved")
	}
}

// A skill that the user had before the install is theirs again after a restore.
// One that an earlier install wrote is still ours, also when it is in the backup.
func TestRestoreGivesTheUsersSkillsBack(t *testing.T) {
	cat, reg := realCatalogAndRegistry(t)
	home, instructions := installedHome(t)
	adapter, _ := reg.Get(model.AgentClaude)
	mine := filepath.Join(adapter.SkillsDir(home), "skill-creator")
	ours := filepath.Join(adapter.SkillsDir(home), "kb-creator")
	backups := filepath.Join(home, ".active-stack", "backups")
	writeTarget(t, filepath.Join(mine, "SKILL.md"), "mine")
	if _, err := backup.NewSnapshotter().Create(filepath.Join(backups, backup.OriginalSlot), []string{mine, filepath.Join(mine, "SKILL.md"), ours}); err != nil {
		t.Fatal(err)
	}
	writeTarget(t, filepath.Join(ours, "SKILL.md"), "installed")
	chosen := filepath.Join(backups, "chosen")
	if _, err := backup.NewSnapshotter().Create(chosen, []string{instructions, filepath.Join(mine, "SKILL.md"), filepath.Join(ours, "SKILL.md")}); err != nil {
		t.Fatal(err)
	}
	writeTarget(t, filepath.Join(mine, "SKILL.md"), "installed")
	if err := update.SaveIntent(home, install.Intent{Mode: model.ModeFull, Agents: []model.Agent{model.AgentClaude}}); err != nil {
		t.Fatal(err)
	}
	if state, err := update.LoadState(home); err != nil || len(state.ManagedSkills[model.AgentClaude]) != 2 {
		t.Fatalf("recorded skills = %v, %v", state.ManagedSkills, err)
	}

	var out bytes.Buffer
	args := []string{"--agent", "claude", "--strategy", "restore", "--restore-manifest", filepath.Join(chosen, backup.ManifestFilename)}
	if code := runUninstallDispatch(args, cat, uninstallRegistryAdapter{reg}, &out); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	if got := readTarget(t, filepath.Join(mine, "SKILL.md")); got != "mine" {
		t.Errorf("skill = %q", got)
	}
	state, err := update.LoadState(home)
	if err != nil {
		t.Fatal(err)
	}
	if got := state.ManagedSkills[model.AgentClaude]; len(got) != 1 || got[0] != ours {
		t.Errorf("recorded skills = %v, want only %s", got, ours)
	}
}
