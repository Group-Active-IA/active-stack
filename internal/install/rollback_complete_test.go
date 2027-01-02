package install_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/harness/skill"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
)

// A failed full install leaves every file of the user as it was, including the
// ones that several steps write (AGENTS.md) and the skills it replaces.
func TestAFailedInstallPutsTheUserFilesBack(t *testing.T) {
	home := t.TempDir()
	stubNetwork(t)
	t.Cleanup(install.SetSkillInstallFn(func(_ interface{}, _ fs.FS, _ context.Context, h model.Harness, adapters []skill.AgentAdapter, home, _ string) ([]skill.Result, error) {
		for _, a := range adapters {
			dir := filepath.Join(a.SkillsDir(home), h.ID)
			if err := os.RemoveAll(dir); err != nil {
				return nil, err
			}
			mustWrite(t, filepath.Join(dir, "SKILL.md"), "installed")
			mustWrite(t, filepath.Join(dir, "added", "new.md"), "installed")
		}
		return nil, nil
	}))
	mine := map[string]string{
		filepath.Join(home, ".codex", "AGENTS.md"):                         "my instructions\n",
		filepath.Join(home, ".claude", "CLAUDE.md"):                        "my instructions\n",
		filepath.Join(home, ".claude", "settings.json"):                    `{"theme":"dark"}`,
		filepath.Join(home, ".claude", "skills", "find-skill", "SKILL.md"): "mine",
	}
	for path, content := range mine {
		mustWrite(t, path, content)
	}

	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	plan, err := install.BuildPlan(cat, install.Intent{Agents: []model.Agent{model.AgentClaude, model.AgentCodex}, Mode: model.ModeFull}, install.Options{
		HomeDir: home, Registry: newRealRegistry(t), NoSelfInstall: true,
		VerifyHook: func() error { return errors.New("late failure") },
	})
	if err != nil {
		t.Fatal(err)
	}
	result := pipeline.NewOrchestrator(pipeline.DefaultRollbackPolicy()).Execute(plan.StagePlan)
	if result.Err == nil || !result.Rollback.Success {
		t.Fatalf("err = %v, rollback = %v", result.Err, result.Rollback.Err)
	}
	for path, want := range mine {
		if got := mustRead(t, path); got != want {
			t.Errorf("%s was not put back: %d bytes", path, len(got))
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "skills", "find-skill", "added")); !os.IsNotExist(err) {
		t.Errorf("a folder of the install is left inside the user's skill: %v", err)
	}
}
