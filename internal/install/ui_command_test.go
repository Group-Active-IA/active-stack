package install_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
)

func TestUICommandPlanManagesItsOwnBackupAndRollback(t *testing.T) {
	for _, scenario := range []string{"install", "rollback", "edited-before-rollback"} {
		t.Run(scenario, func(t *testing.T) { testUICommandPlan(t, scenario) })
	}
}

func testUICommandPlan(t *testing.T, scenario string) {
	home := t.TempDir()
	dir := filepath.Join(home, "commands")
	adapter := integrationCommandAdapter{agent: model.AgentClaude, variantKey: "claude", commandsDir: dir}
	expected := filepath.Join(dir, "active", "ui.md")
	previous := install.GetEmbeddedCommandsFS()
	t.Cleanup(func() { install.WithEmbeddedCommandsFS(previous) })
	install.WithEmbeddedCommandsFS(fstest.MapFS{
		"commands/claude/active/ui.md": {Data: []byte("active-stack gui --detach --json")},
	})
	var snapshot []string
	defer install.SetSnapshotCreateWithHints(func(_ string, paths []string, _ map[string]bool) (backup.Manifest, error) {
		snapshot = paths
		return backup.Manifest{}, nil
	})()

	h := commandHarness()
	h.ID = "ui-command"
	h.Agents = []model.Agent{model.AgentClaude}
	var fail func() error
	if scenario != "install" {
		fail = func() error {
			if scenario == "edited-before-rollback" {
				if err := os.WriteFile(expected, []byte("personal edit"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			return errors.New("verify failed")
		}
	}
	plan, err := install.BuildPlan(
		&fakeCatalog{harnesses: []model.Harness{h}},
		install.Intent{Agents: []model.Agent{model.AgentClaude}, Mode: model.ModeLite},
		install.Options{HomeDir: home, ProjectRoot: home, Target: model.Project,
			VerifyHook: fail,
			Registry:   &fakeRegistry{adapters: map[model.Agent]install.AgentAdapter{model.AgentClaude: adapter}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	result := pipeline.NewOrchestrator(pipeline.DefaultRollbackPolicy()).Execute(plan.StagePlan)
	if (result.Err != nil) != (fail != nil) {
		t.Fatalf("unexpected execution result: %v", result.Err)
	}
	if slices.Contains(snapshot, expected) || slices.Contains(snapshot, dir) {
		t.Fatalf("shared snapshot paths include UI command: %v", snapshot)
	}
	if !slices.Contains(plan.Targets, expected) {
		t.Fatalf("review targets omit UI command: %v", plan.Targets)
	}
	content, err := os.ReadFile(expected)
	switch scenario {
	case "install":
		if err != nil || !strings.Contains(string(content), "active-stack gui --detach --json") {
			t.Fatalf("installed UI command = %q, %v", content, err)
		}
	case "rollback":
		if !os.IsNotExist(err) {
			t.Fatalf("new command remained after rollback: %q, %v", content, err)
		}
	case "edited-before-rollback":
		if err != nil || string(content) != "personal edit" {
			t.Fatalf("rollback changed edited command: %q, %v", content, err)
		}
	}
}
