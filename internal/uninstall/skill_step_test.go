package uninstall_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
)

// ─────────────────────────────────────────────────────────────────
// skillRemovalStep tests
// ─────────────────────────────────────────────────────────────────

// TestSkillRemovalStepRemovesDirectory verifies that the step removes the
// skill directory under the adapter's SkillsDir.
func TestSkillRemovalStepRemovesDirectory(t *testing.T) {
	homeDir := t.TempDir()
	adapter := fakeAdapter{agent: model.AgentClaude, homeDir: homeDir}

	// Create the skill directory with some files.
	skillDir := filepath.Join(adapter.SkillsDir(homeDir), "my-skill")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("skill content"), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	restoreSnap := uninstall.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		return backup.Manifest{}, nil
	})
	defer restoreSnap()

	h := model.Harness{
		ID:           "my-skill",
		Type:         model.HarnessSkill,
		Source:       &model.Source{Repo: "owner/my-skill", Method: "clone"},
		InstallModes: []model.InstallMode{model.ModeLite, model.ModeFull},
	}

	plan, err := uninstall.BuildPlan(
		&fakeCatalog{harnesses: []model.Harness{h}},
		uninstall.Intent{
			Agents:   []model.Agent{model.AgentClaude},
			Mode:     model.ModeLite,
			Strategy: uninstall.StrategyTargeted,
		},
		uninstall.Options{
			HomeDir:       homeDir,
			ManagedSkills: map[model.Agent][]string{model.AgentClaude: {skillDir}},
			Registry:      &fakeRegistry{adapters: map[model.Agent]uninstall.AgentAdapter{model.AgentClaude: adapter}},
		},
	)
	if err != nil {
		t.Fatalf("BuildPlan() error = %v", err)
	}

	for _, step := range plan.Apply {
		if err := step.Run(); err != nil {
			t.Fatalf("step.Run() error = %v", err)
		}
	}

	if _, err := os.Stat(skillDir); !os.IsNotExist(err) {
		t.Errorf("skill directory still exists after removal: %s", skillDir)
	}
}

// TestSkillRemovalStepMissingDirIsNoop verifies that when the skill directory
// does not exist the step completes without error.
func TestSkillRemovalStepMissingDirIsNoop(t *testing.T) {
	homeDir := t.TempDir()
	adapter := fakeAdapter{agent: model.AgentClaude, homeDir: homeDir}

	// Do NOT create the skills directory — it should be absent.
	restoreSnap := uninstall.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		return backup.Manifest{}, nil
	})
	defer restoreSnap()

	h := model.Harness{
		ID:           "missing-skill",
		Type:         model.HarnessSkill,
		Source:       &model.Source{Repo: "owner/missing-skill", Method: "clone"},
		InstallModes: []model.InstallMode{model.ModeLite, model.ModeFull},
	}

	plan, err := uninstall.BuildPlan(
		&fakeCatalog{harnesses: []model.Harness{h}},
		uninstall.Intent{
			Agents:   []model.Agent{model.AgentClaude},
			Mode:     model.ModeLite,
			Strategy: uninstall.StrategyTargeted,
		},
		uninstall.Options{
			HomeDir:  homeDir,
			Registry: &fakeRegistry{adapters: map[model.Agent]uninstall.AgentAdapter{model.AgentClaude: adapter}},
		},
	)
	if err != nil {
		t.Fatalf("BuildPlan() error = %v", err)
	}

	for _, step := range plan.Apply {
		if err := step.Run(); err != nil {
			t.Errorf("step.Run() on missing dir returned error = %v", err)
		}
	}
}

// TestSkillRemovalStepPathResolvedViaAdapter verifies that the skill directory
// path comes from the adapter, not from a hardcoded literal.
func TestSkillRemovalStepPathResolvedViaAdapter(t *testing.T) {
	homeDir := t.TempDir()
	customSkillsDir := filepath.Join(homeDir, "custom-agent-skills")
	adapter := fakeAdapterCustomPath{
		agent:     model.AgentClaude,
		skillsDir: customSkillsDir,
	}

	// Create the skill directory at the custom path.
	skillDir := filepath.Join(customSkillsDir, "my-skill")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}

	restoreSnap := uninstall.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		return backup.Manifest{}, nil
	})
	defer restoreSnap()

	h := model.Harness{
		ID:           "my-skill",
		Type:         model.HarnessSkill,
		Source:       &model.Source{Repo: "owner/my-skill", Method: "clone"},
		InstallModes: []model.InstallMode{model.ModeLite, model.ModeFull},
	}

	plan, err := uninstall.BuildPlan(
		&fakeCatalog{harnesses: []model.Harness{h}},
		uninstall.Intent{
			Agents:   []model.Agent{model.AgentClaude},
			Mode:     model.ModeLite,
			Strategy: uninstall.StrategyTargeted,
		},
		uninstall.Options{
			HomeDir:       homeDir,
			ManagedSkills: map[model.Agent][]string{model.AgentClaude: {skillDir}},
			Registry:      &fakeRegistryCustom{adapters: map[model.Agent]uninstall.AgentAdapter{model.AgentClaude: adapter}},
		},
	)
	if err != nil {
		t.Fatalf("BuildPlan() error = %v", err)
	}

	for _, step := range plan.Apply {
		if err := step.Run(); err != nil {
			t.Fatalf("step.Run() error = %v", err)
		}
	}

	if _, err := os.Stat(skillDir); !os.IsNotExist(err) {
		t.Errorf("skill dir still exists; adapter path was not used: %s", skillDir)
	}
}

// A skill the stack did not install stays, with a notice, even when its name
// matches a catalog harness.
func TestSkillRemovalKeepsASkillThatIsNotRecorded(t *testing.T) {
	homeDir := t.TempDir()
	adapter := fakeAdapter{agent: model.AgentClaude, homeDir: homeDir}
	mine := filepath.Join(adapter.SkillsDir(homeDir), "my-skill", "SKILL.md")
	writeSkill(t, mine, "mine")

	var notices []string
	plan := buildSkillPlan(t, homeDir, adapter, nil, func(e pipeline.ProgressEvent) {
		if e.Status == pipeline.StepStatusDegraded {
			notices = append(notices, e.Err.Error())
		}
	})
	if result := pipeline.NewOrchestrator(pipeline.DefaultRollbackPolicy()).Execute(plan.StagePlan); result.Err != nil {
		t.Fatal(result.Err)
	}
	if raw, err := os.ReadFile(mine); err != nil || string(raw) != "mine" {
		t.Fatalf("the user's skill changed: %q, %v", raw, err)
	}
	if len(notices) != 1 || !strings.Contains(notices[0], filepath.Dir(mine)) {
		t.Errorf("notices = %q", notices)
	}
}

// The backup taken before removing a skill holds its files, so restoring it
// recovers edits and extra files.
func TestSkillRemovalCanBeRestoredFromItsBackup(t *testing.T) {
	homeDir := t.TempDir()
	adapter := fakeAdapter{agent: model.AgentClaude, homeDir: homeDir}
	dir := filepath.Join(adapter.SkillsDir(homeDir), "my-skill")
	files := map[string]string{filepath.Join(dir, "SKILL.md"): "edited", filepath.Join(dir, "notes", "mine.md"): "notes"}
	for path, content := range files {
		writeSkill(t, path, content)
	}
	plan := buildSkillPlan(t, homeDir, adapter, []string{dir}, nil)
	if result := pipeline.NewOrchestrator(pipeline.DefaultRollbackPolicy()).Execute(plan.StagePlan); result.Err != nil {
		t.Fatal(result.Err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("the recorded skill must go: %v", err)
	}
	m, err := backup.ReadManifest(filepath.Join(homeDir, ".active-stack", "backups", "uninstall", backup.ManifestFilename))
	if err != nil {
		t.Fatal(err)
	}
	if err := (backup.RestoreService{}).Restore(m); err != nil {
		t.Fatal(err)
	}
	for path, want := range files {
		if raw, err := os.ReadFile(path); err != nil || string(raw) != want {
			t.Errorf("%s = %q, %v", path, raw, err)
		}
	}
}

func writeSkill(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func buildSkillPlan(t *testing.T, homeDir string, adapter uninstall.AgentAdapter, managed []string, onProgress pipeline.ProgressFunc) uninstall.Plan {
	t.Helper()
	plan, err := uninstall.BuildPlan(
		&fakeCatalog{harnesses: []model.Harness{{ID: "my-skill", Type: model.HarnessSkill, InstallModes: []model.InstallMode{model.ModeLite}}}},
		uninstall.Intent{Agents: []model.Agent{model.AgentClaude}, Mode: model.ModeLite, Strategy: uninstall.StrategyTargeted},
		uninstall.Options{
			HomeDir:       homeDir,
			Registry:      &fakeRegistry{adapters: map[model.Agent]uninstall.AgentAdapter{model.AgentClaude: adapter}},
			OnProgress:    onProgress,
			ManagedSkills: map[model.Agent][]string{model.AgentClaude: managed},
		})
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestSkillRemovalAcceptsARelativeHome(t *testing.T) {
	homeDir := t.TempDir()
	t.Chdir(filepath.Dir(homeDir))
	relative := filepath.Base(homeDir)
	adapter := fakeAdapter{agent: model.AgentClaude, homeDir: relative}
	dir := filepath.Join(adapter.SkillsDir(homeDir), "my-skill")
	writeSkill(t, filepath.Join(dir, "SKILL.md"), "installed")
	plan := buildSkillPlan(t, relative, adapter, []string{dir}, nil)
	if result := pipeline.NewOrchestrator(pipeline.DefaultRollbackPolicy()).Execute(plan.StagePlan); result.Err != nil {
		t.Fatal(result.Err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("the recorded skill must go: %v", err)
	}
}
