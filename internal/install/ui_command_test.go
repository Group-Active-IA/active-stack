package install_test

import (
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

func TestUICommandPlanInstallsAndSnapshotsOnlyItsCommand(t *testing.T) {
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
	plan, err := install.BuildPlan(
		&fakeCatalog{harnesses: []model.Harness{h}},
		install.Intent{Agents: []model.Agent{model.AgentClaude}, Mode: model.ModeLite},
		install.Options{HomeDir: home, ProjectRoot: home, Target: model.Project,
			Registry: &fakeRegistry{adapters: map[model.Agent]install.AgentAdapter{model.AgentClaude: adapter}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if result := pipeline.NewOrchestrator(pipeline.DefaultRollbackPolicy()).Execute(plan.StagePlan); result.Err != nil {
		t.Fatal(result.Err)
	}
	if !slices.Contains(snapshot, expected) || slices.Contains(snapshot, dir) {
		t.Fatalf("snapshot paths = %v, want UI path without whole directory", snapshot)
	}
	content, err := os.ReadFile(expected)
	if err != nil || !strings.Contains(string(content), "active-stack gui --detach --json") {
		t.Fatalf("installed UI command = %q, %v", content, err)
	}
}
