package uninstall_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/harness/command"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
)

func TestUICommandUninstallKeepsStarterAndEditedCommand(t *testing.T) {
	for _, edited := range []bool{false, true} {
		name := "managed"
		if edited {
			name = "user-edit"
		}
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			adapter := fakeAdapter{agent: model.AgentClaude, homeDir: home, variantKey: "claude"}
			dir := adapter.CommandsDir(home)
			uiPath := filepath.Join(dir, "active", "ui.md")
			starter := filepath.Join(dir, "active", "starter-add.md")
			ins := command.NewInstaller(fstest.MapFS{
				"commands/claude/active/ui.md": {Data: []byte("active-stack gui --detach --json")},
			})
			if _, err := ins.InstallForHarness("ui-command", []command.AgentAdapter{adapter}, home, t.TempDir()); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(starter, []byte("starter"), 0644); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(uiPath)
			if err != nil {
				t.Fatal(err)
			}
			if edited {
				before = append([]byte("Personal note\n"), before...)
				if err := os.WriteFile(uiPath, before, 0644); err != nil {
					t.Fatal(err)
				}
			}

			var snapshot []string
			defer uninstall.SetSnapshotCreate(func(_ string, paths []string) (backup.Manifest, error) {
				snapshot = paths
				return backup.Manifest{}, nil
			})()
			h := model.Harness{ID: "ui-command", Type: model.HarnessCommand, Agents: []model.Agent{model.AgentClaude}, InstallModes: []model.InstallMode{model.ModeLite}}
			plan, err := uninstall.BuildPlan(&fakeCatalog{harnesses: []model.Harness{h}},
				uninstall.Intent{Agents: []model.Agent{model.AgentClaude}, Mode: model.ModeLite, Strategy: uninstall.StrategyTargeted},
				uninstall.Options{HomeDir: home, Registry: &fakeRegistry{adapters: map[model.Agent]uninstall.AgentAdapter{model.AgentClaude: adapter}}})
			if err != nil {
				t.Fatal(err)
			}
			for _, step := range plan.Prepare {
				if err := step.Run(); err != nil {
					t.Fatal(err)
				}
			}
			for _, step := range plan.Apply {
				if err := step.Run(); err != nil {
					t.Fatal(err)
				}
			}
			if slices.Contains(snapshot, uiPath) || slices.Contains(snapshot, starter) {
				t.Fatalf("shared snapshot includes command file: %v", snapshot)
			}
			if !slices.Contains(plan.Targets, uiPath) {
				t.Fatalf("review targets omit UI command: %v", plan.Targets)
			}
			if contents, err := os.ReadFile(starter); err != nil || string(contents) != "starter" {
				t.Fatalf("starter changed: %q, %v", contents, err)
			}
			after, err := os.ReadFile(uiPath)
			if edited {
				if err != nil || string(after) != string(before) {
					t.Fatalf("edited command changed: %q, %v", after, err)
				}
			} else if !os.IsNotExist(err) {
				t.Fatalf("managed command remains: %q, %v", after, err)
			}

			if err := os.WriteFile(uiPath, []byte("created after removal"), 0644); err != nil {
				t.Fatal(err)
			}
			for _, step := range plan.Apply {
				rollback, ok := step.(interface{ Rollback() error })
				if !ok {
					t.Fatal("command removal cannot roll back")
				}
				if err := rollback.Rollback(); (err != nil) == edited {
					t.Fatalf("changed command rollback error = %v (edited before uninstall: %v)", err, edited)
				}
			}
			after, err = os.ReadFile(uiPath)
			if err != nil || string(after) != "created after removal" {
				t.Fatalf("rollback changed recreated command: %q, %v", after, err)
			}
		})
	}
}
