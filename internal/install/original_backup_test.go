package install_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/harness/skill"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"

	"context"
	"io/fs"
)

func stubSkillInstall(t *testing.T) {
	t.Helper()
	t.Cleanup(install.SetSkillInstallFn(func(_ interface{}, _ fs.FS, _ context.Context, h model.Harness, adapters []skill.AgentAdapter, home, _ string) ([]skill.Result, error) {
		for _, a := range adapters {
			dir := filepath.Join(a.SkillsDir(home), h.ID)
			if err := os.RemoveAll(dir); err != nil { // the real installer replaces it
				return nil, err
			}
			mustWrite(t, filepath.Join(dir, "SKILL.md"), "installed "+h.ID)
		}
		return nil, nil
	}))
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func restoreSlot(t *testing.T, home, slot string) {
	t.Helper()
	m, err := backup.ReadManifest(filepath.Join(home, ".active-stack", "backups", slot, backup.ManifestFilename))
	if err != nil {
		t.Fatal(err)
	}
	if err := (backup.RestoreService{}).Restore(m); err != nil {
		t.Fatal(err)
	}
}

func TestInstallTwiceKeepsTheOriginalConfiguration(t *testing.T) {
	home := t.TempDir()
	stubNetwork(t)
	stubSkillInstall(t)
	settings := filepath.Join(home, ".claude", "settings.json")
	original := `{"permissions":{"defaultMode":"plan"},"theme":"dark"}`
	mustWrite(t, settings, original)
	for i := 0; i < 2; i++ {
		if r := runRealInstall(t, home, install.Intent{Agents: []model.Agent{model.AgentClaude}, Mode: model.ModeFull}); r.Err != nil {
			t.Fatal(r.Err)
		}
	}
	if mustRead(t, settings) == original {
		t.Fatal("the install was expected to change settings.json")
	}
	restoreSlot(t, home, backup.OriginalSlot)
	if got := mustRead(t, settings); got != original {
		t.Errorf("settings.json = %s", got)
	}
}

func TestRestoringAnInstallKeepsLaterUserSkillsAndCommands(t *testing.T) {
	home := t.TempDir()
	stubNetwork(t)
	stubSkillInstall(t)
	if r := runRealInstall(t, home, install.Intent{Agents: []model.Agent{model.AgentClaude}, Mode: model.ModeFull}); r.Err != nil {
		t.Fatal(r.Err)
	}
	installed := filepath.Join(home, ".claude", "skills", "find-skill")
	mustRead(t, filepath.Join(installed, "SKILL.md"))
	mine := filepath.Join(home, ".claude", "skills", "my-skill", "SKILL.md")
	command := filepath.Join(home, ".claude", "commands", "mine.md")
	mustWrite(t, mine, "my skill")
	mustWrite(t, command, "my command")

	restoreSlot(t, home, "install")
	if mustRead(t, mine) != "my skill" || mustRead(t, command) != "my command" {
		t.Error("user files changed")
	}
	if _, err := os.Stat(installed); !os.IsNotExist(err) {
		t.Errorf("the installed skill must go: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "commands", "active")); !os.IsNotExist(err) {
		t.Errorf("the installed command directory must go: %v", err)
	}
}

func TestAUserSkillReplacedByTheInstallComesBack(t *testing.T) {
	home := t.TempDir()
	stubNetwork(t)
	stubSkillInstall(t)
	dir := filepath.Join(home, ".claude", "skills", "find-skill")
	mustWrite(t, filepath.Join(dir, "SKILL.md"), "mine")
	mustWrite(t, filepath.Join(dir, "notes", "mine.md"), "notes")
	for i := 0; i < 2; i++ {
		if r := runRealInstall(t, home, install.Intent{Agents: []model.Agent{model.AgentClaude}, Mode: model.ModeFull}); r.Err != nil {
			t.Fatal(r.Err)
		}
	}
	if got := mustRead(t, filepath.Join(dir, "SKILL.md")); got == "mine" {
		t.Fatal("the install was expected to replace the skill")
	}
	restoreSlot(t, home, backup.OriginalSlot)
	if mustRead(t, filepath.Join(dir, "SKILL.md")) != "mine" || mustRead(t, filepath.Join(dir, "notes", "mine.md")) != "notes" {
		t.Error("the user's skill did not come back")
	}
	// A skill that the first install created does not come back as the user's.
	if _, err := os.Stat(filepath.Join(home, ".claude", "skills", "kb-creator")); !os.IsNotExist(err) {
		t.Errorf("installed skill left behind: %v", err)
	}
}

// An update installs one agent at a time. The backup of a version without the
// original copy has to survive until the last agent has taken its files.
func TestUpgradingKeepsTheOriginalOfEveryAgent(t *testing.T) {
	home := t.TempDir()
	stubNetwork(t)
	stubSkillInstall(t)
	originals := map[string]string{
		filepath.Join(home, ".claude", "settings.json"): `{"theme":"dark"}`,
		filepath.Join(home, ".codex", "AGENTS.md"):      "my codex rules\n",
	}
	var paths []string
	for path, content := range originals {
		mustWrite(t, path, content)
		paths = append(paths, path)
	}
	if _, err := backup.NewSnapshotter().Create(filepath.Join(home, ".active-stack", "backups", "install"), paths); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		filepath.Join(home, ".claude", "settings.json"): `{"theme":"written by the old version"}`,
		filepath.Join(home, ".codex", "AGENTS.md"):      "written by the old version\n",
	} {
		mustWrite(t, path, content)
	}
	for _, agent := range []model.Agent{model.AgentClaude, model.AgentCodex} {
		if r := runRealInstall(t, home, install.Intent{Agents: []model.Agent{agent}, Mode: model.ModeFull}); r.Err != nil {
			t.Fatal(r.Err)
		}
	}
	restoreSlot(t, home, backup.OriginalSlot)
	for path, want := range originals {
		if got := mustRead(t, path); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
}
