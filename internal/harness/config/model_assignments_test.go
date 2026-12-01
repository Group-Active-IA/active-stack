package config_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/agents/claude"
	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/harness/config"
)

func TestModelAssignmentsSurviveClaudeReinstall(t *testing.T) {
	for _, row := range []struct {
		name    string
		state   claude.VersionState
		version string
	}{
		{"layered", claude.VersionCompatible, "2.1.318"},
		{"legacy", claude.VersionInsufficient, "2.0.0"},
	} {
		t.Run(row.name, func(t *testing.T) {
			e := newManagedEnv(t)
			e.write(t, e.md, userBefore)
			module := filepath.Join(e.skills, "sdd-orchestrator", "modules", "model-assignments.md")
			if row.name == "legacy" {
				module = e.md
			}
			opts := e.opts(version(row.state, row.version))
			e.install(t, opts)
			if initial := readText(t, module); !strings.Contains(initial, "| explore | sonnet |") {
				t.Fatalf("initial default missing")
			}
			if _, err := config.SaveModelAssignments(e.home, map[string]string{"explore": "haiku", "verify": "opus"}); err != nil {
				t.Fatal(err)
			}
			e.install(t, opts)
			got := readText(t, module)
			if !strings.Contains(got, "| explore | haiku |") || !strings.Contains(got, "| verify | opus |") {
				t.Fatalf("saved preferences missing after reinstall:\n%s", got)
			}
			if !strings.Contains(readText(t, e.md), userBefore) {
				t.Fatal("unrelated user instructions were lost")
			}
			res := e.install(t, opts)
			if !res.AllAlready || readText(t, module) != got {
				t.Fatal("identical reinstallation changed the model module")
			}
		})
	}
}

func TestModelAssignmentsValidateAndSnapshotPreference(t *testing.T) {
	home := t.TempDir()
	first := map[string]string{"explore": "haiku"}
	if _, err := config.SaveModelAssignments(home, first); err != nil {
		t.Fatal(err)
	}
	if _, err := config.SaveModelAssignments(home, map[string]string{"verify": "anything\n| unsupported"}); !errors.Is(err, config.ErrModelAssignment) {
		t.Fatalf("invalid choice = %v", err)
	}
	save, err := config.SaveModelAssignments(home, map[string]string{"propose": "sonnet"})
	if err != nil || save.BackupID == "" {
		t.Fatalf("save = %+v, %v", save, err)
	}
	if _, err := backup.NewOperations(home).Restore(save.BackupID); err != nil {
		t.Fatal(err)
	}
	prior, err := config.LoadModelAssignments(home)
	if err != nil || len(prior) != 1 || prior["explore"] != "haiku" {
		t.Fatalf("restored choices = %v, %v", prior, err)
	}
}

func TestModelAssignmentsPersistWhenRoutingDisabled(t *testing.T) {
	e := newManagedEnv(t)
	if _, err := config.SaveModelAssignments(e.home, map[string]string{"explore": "haiku"}); err != nil {
		t.Fatal(err)
	}
	harness := orchHarness
	harness.Toggles = []string{"delegation"}
	opts := e.opts(version(claude.VersionCompatible, "2.1.318"))
	if _, err := config.InstallWith(harness, []config.AgentAdapter{e.adapter}, e.home, opts); err != nil {
		t.Fatal(err)
	}
	module := filepath.Join(e.skills, "sdd-orchestrator", "modules", "model-assignments.md")
	if _, err := os.Stat(module); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("model routing module present with toggle disabled: %v", err)
	}
	e.install(t, opts)
	if got := readText(t, module); !strings.Contains(got, "| explore | haiku |") {
		t.Fatal("reenabling model routing did not reapply saved preference")
	}
}
