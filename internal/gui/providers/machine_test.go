package providers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

func TestInspectMachineProjectsOnlyReadOnlyMetadata(t *testing.T) {
	home := t.TempDir()
	config := filepath.Join(home, ".claude")
	if err := os.Mkdir(config, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "credentials.json"), []byte("fixture-secret"), 0600); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(home, ".active-stack", "backups", "install", backup.ManifestFilename)
	if err := backup.WriteManifest(manifest, backup.Manifest{
		ID: "existing", RootDir: filepath.Dir(manifest), CreatedAt: time.Date(2026, 12, 1, 1, 0, 0, 0, time.UTC),
		FileCount: 2, Description: "fixture-secret", Entries: []backup.ManifestEntry{{OriginalPath: "fixture-secret"}},
	}); err != nil {
		t.Fatal(err)
	}
	c := &catalog.Catalog{Harnesses: []model.Harness{{Agents: []model.Agent{model.AgentClaude, model.AgentCodex}}}}
	before, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	machine := inspectMachine(c, home, func(program string) bool { return program == "codex" || program == "git" })
	if !reflect.DeepEqual(machine.Agents, []MachineAgent{
		{ID: model.AgentClaude, Name: "Claude Code", Installed: false},
		{ID: model.AgentCodex, Name: "Codex", Installed: true},
	}) {
		t.Fatalf("agents = %+v", machine.Agents)
	}
	if len(machine.Dependencies) == 0 || machine.Dependencies[0].Name != "git" || !machine.Dependencies[0].Detected {
		t.Fatalf("dependencies = %+v", machine.Dependencies)
	}
	if len(machine.Backups) != 1 || machine.Backups[0].ID != "existing" || !machine.BackupsAvailable {
		t.Fatalf("backups = %+v", machine)
	}
	payload, err := json.Marshal(machine)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(payload), "fixture-secret") || strings.Contains(string(payload), home) {
		t.Fatalf("leaked host-private metadata: %s", payload)
	}
	after, err := os.ReadFile(manifest)
	if err != nil || string(before) != string(after) {
		t.Fatalf("manifest changed: %v", err)
	}
}

func TestInspectMachineEmptyHomeCreatesNothing(t *testing.T) {
	home := t.TempDir()
	machine := inspectMachine(&catalog.Catalog{}, home, func(string) bool { return false })
	dir, err := os.ReadDir(home)
	if err != nil || len(dir) != 0 || !machine.BackupsAvailable || len(machine.Backups) != 0 {
		t.Fatalf("home=%v snapshot=%+v error=%v", dir, machine, err)
	}
}
