package command_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Group-Active-IA/active-stack/internal/backup"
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
	home := t.TempDir()
	claudeDir := filepath.Join(home, "claude")
	opencodeDir := filepath.Join(home, "opencode")
	if err := os.Mkdir(opencodeDir, 0700); err != nil {
		t.Fatal(err)
	}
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
	if _, err := command.NewInstaller(fs).InstallForHarness("ui-command", adapters, home, t.TempDir()); err == nil {
		t.Fatal("expected collision")
	}
	if _, err := os.Stat(filepath.Join(claudeDir, "active", "ui.md")); !os.IsNotExist(err) {
		t.Fatalf("first command was not rolled back: %v", err)
	}
	if data, err := os.ReadFile(conflict); err != nil || string(data) != "personal command" {
		t.Fatalf("collision changed: %q, %v", data, err)
	}
}

func TestUICommandBackupIsVisibleAndRestorable(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "commands")
	path := filepath.Join(dir, "active-ui.md")
	adapters := []command.AgentAdapter{fakeAdapter{agent: model.AgentOpenCode, commandsDir: dir, variantKey: "opencode"}}
	for _, version := range []string{"first command", "second command"} {
		ins := command.NewInstaller(fstest.MapFS{"commands/opencode/active-ui.md": {Data: []byte(version)}})
		if _, err := ins.InstallManagedWithRollback(adapters, home, home); err != nil {
			t.Fatal(err)
		}
	}
	ops := backup.NewOperations(home)
	manifests, err := ops.List()
	if err != nil || len(manifests) != 2 || manifests[0].FileCount != 1 {
		t.Fatalf("restore points = %v, %v", manifests, err)
	}
	if _, err := ops.Restore(manifests[0].ID); err != nil {
		t.Fatal(err)
	}
	if content, err := os.ReadFile(path); err != nil || !strings.HasPrefix(string(content), "first command") {
		t.Fatalf("restored command = %q, %v", content, err)
	}
}

func TestUICommandDoesNotReadLinksInCommandPath(t *testing.T) {
	for _, linkedPart := range []string{"ui.md", "active", "commands"} {
		t.Run(linkedPart, func(t *testing.T) {
			home := t.TempDir()
			outside := t.TempDir()
			dir := filepath.Join(home, "commands")
			parent := filepath.Join(dir, "active")
			dest := filepath.Join(parent, "ui.md")
			var link, target, externalFile string
			switch linkedPart {
			case "ui.md":
				link, target = dest, filepath.Join(outside, "external")
				externalFile = target
			case "active":
				link, target = parent, outside
				externalFile = filepath.Join(target, "ui.md")
			case "commands":
				link, target = dir, outside
				externalFile = filepath.Join(target, "active", "ui.md")
			}
			if err := os.MkdirAll(filepath.Dir(link), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(externalFile), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(externalFile, []byte("external file"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, link); err != nil {
				t.Skipf("symlink unavailable: %v", err)
			}
			adapters := []command.AgentAdapter{fakeAdapter{agent: model.AgentClaude, commandsDir: dir, variantKey: "claude"}}
			backupDir := t.TempDir()
			ins := command.NewInstaller(fstest.MapFS{"commands/claude/active/ui.md": {Data: []byte("bundled command")}})
			if _, err := ins.InstallForHarness(command.GUICommand, adapters, home, backupDir); err == nil {
				t.Fatal("install accepted a link in command path")
			}
			if _, err := command.RemoveManagedWithRollback(home, adapters); err != nil {
				t.Fatal(err)
			}
			if snapshots, err := os.ReadDir(backupDir); err != nil || len(snapshots) != 0 {
				t.Fatalf("unexpected snapshots for a linked command: %v, %v", snapshots, err)
			}
			if snapshots, err := backup.NewOperations(home).List(); err != nil || len(snapshots) != 0 {
				t.Fatalf("unexpected uninstall snapshots for a linked command: %v, %v", snapshots, err)
			}
			if content, err := os.ReadFile(externalFile); err != nil || string(content) != "external file" {
				t.Fatalf("linked destination changed: %q, %v", content, err)
			}
		})
	}
}

func TestUICommandDoesNotWriteThroughLinkedBackupDirectory(t *testing.T) {
	home := t.TempDir()
	outside := t.TempDir()
	dir := filepath.Join(home, "commands")
	if err := os.MkdirAll(filepath.Join(home, ".active-stack"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(home, ".active-stack", "backups")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	adapters := []command.AgentAdapter{fakeAdapter{agent: model.AgentOpenCode, commandsDir: dir, variantKey: "opencode"}}
	ins := command.NewInstaller(fstest.MapFS{"commands/opencode/active-ui.md": {Data: []byte("bundled command")}})
	if _, err := ins.InstallManagedWithRollback(adapters, home, home); err == nil {
		t.Fatal("managed install accepted linked backup directory")
	}
	if _, err := os.Stat(filepath.Join(dir, "active-ui.md")); !os.IsNotExist(err) {
		t.Fatalf("command installed without backup: %v", err)
	}
	if files, err := os.ReadDir(outside); err != nil || len(files) != 0 {
		t.Fatalf("backup escaped trusted root: %v, %v", files, err)
	}
}
