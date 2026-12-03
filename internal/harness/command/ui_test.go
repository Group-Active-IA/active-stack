package command_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Group-Active-IA/active-stack/internal/harness/command"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

func TestInstallUICommandUsesItsOwnManagedFile(t *testing.T) {
	for _, tc := range []struct {
		variant string
		agent   model.Agent
		rel     string
	}{
		{"claude", model.AgentClaude, "active/ui.md"},
		{"opencode", model.AgentOpenCode, "active-ui.md"},
	} {
		t.Run(tc.variant, func(t *testing.T) {
			dir := t.TempDir()
			fs := makeCommandsFS()
			fs["commands/"+tc.variant+"/"+tc.rel] = &fstest.MapFile{Data: []byte("active-stack gui --detach --json")}
			adapter := fakeAdapter{agent: tc.agent, commandsDir: dir, variantKey: tc.variant}
			ins := command.NewInstaller(fs)
			if _, err := ins.Install([]command.AgentAdapter{adapter}, dir, t.TempDir()); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, filepath.FromSlash(tc.rel))
			results, err := ins.InstallForHarness("ui-command", []command.AgentAdapter{adapter}, dir, t.TempDir())
			if err != nil || len(results) != 1 || results[0].CommandPath != path || results[0].AlreadyInstalled {
				t.Fatalf("first GUI install = %v, %v", results, err)
			}
			content, err := os.ReadFile(path)
			if err != nil || !strings.Contains(string(content), "active-stack gui --detach --json") {
				t.Fatalf("GUI command = %q, %v", content, err)
			}
			results, err = ins.InstallForHarness("ui-command", []command.AgentAdapter{adapter}, dir, t.TempDir())
			if err != nil || len(results) != 1 || !results[0].AlreadyInstalled {
				t.Fatalf("second GUI install = %v, %v", results, err)
			}
			if err := command.RemoveManaged("ui-command", dir, filepath.FromSlash(tc.rel)); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatalf("GUI command not removed: %v", err)
			}
			if _, err := os.Stat(filepath.Join(dir, command.RelPathForVariant(tc.variant))); err != nil {
				t.Fatalf("starter command changed: %v", err)
			}
		})
	}
}

func TestUICommandKeepsUnmanagedCollision(t *testing.T) {
	dir := t.TempDir()
	adapter := fakeAdapter{agent: model.AgentOpenCode, commandsDir: dir, variantKey: "opencode"}
	fs := makeCommandsFS()
	fs["commands/opencode/active-ui.md"] = &fstest.MapFile{Data: []byte("bundled command")}
	ins := command.NewInstaller(fs)
	path := filepath.Join(dir, "active-ui.md")
	if err := os.WriteFile(path, []byte("personal command"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := ins.InstallForHarness("ui-command", []command.AgentAdapter{adapter}, dir, t.TempDir()); err == nil {
		t.Fatal("installation accepted a user-owned command at the same path")
	}
	if err := command.RemoveManaged("ui-command", dir, "active-ui.md"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "personal command" {
		t.Fatalf("personal command changed: %q, %v", got, err)
	}
}

func TestUICommandInstallRollsBackIfAnotherAdapterConflicts(t *testing.T) {
	claudeDir := t.TempDir()
	opencodeDir := t.TempDir()
	conflict := filepath.Join(opencodeDir, "active-ui.md")
	if err := os.WriteFile(conflict, []byte("personal command"), 0644); err != nil {
		t.Fatal(err)
	}
	fs := fstest.MapFS{
		"commands/claude/active/ui.md":   {Data: []byte("claude UI command")},
		"commands/opencode/active-ui.md": {Data: []byte("opencode UI command")},
	}
	adapters := []command.AgentAdapter{
		fakeAdapter{agent: model.AgentClaude, commandsDir: claudeDir, variantKey: "claude"},
		fakeAdapter{agent: model.AgentOpenCode, commandsDir: opencodeDir, variantKey: "opencode"},
	}
	if _, err := command.NewInstaller(fs).InstallForHarness("ui-command", adapters, t.TempDir(), t.TempDir()); err == nil {
		t.Fatal("expected collision")
	}
	if _, err := os.Stat(filepath.Join(claudeDir, "active", "ui.md")); !os.IsNotExist(err) {
		t.Fatalf("first command was not rolled back: %v", err)
	}
	if data, err := os.ReadFile(conflict); err != nil || string(data) != "personal command" {
		t.Fatalf("collision changed: %q, %v", data, err)
	}
}
