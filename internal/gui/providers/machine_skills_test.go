package providers

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/assets"
	"github.com/Group-Active-IA/active-stack/internal/harness/skill"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/update"
)

// installOwnedSkill installs one embedded catalog skill for Claude and records
// it as owned, as an earlier install would have.
func installOwnedSkill(t *testing.T, m *machineActions, id string) string {
	t.Helper()
	harness, ok := m.cat.ByID(id)
	if !ok {
		t.Fatalf("catalog has no %s", id)
	}
	adapter, _ := m.agents.Get(model.AgentClaude)
	backups := filepath.Join(m.home, ".active-stack", "backups")
	if _, err := skill.NewInstaller(commandRunner{}, assets.SkillsFS).Install(context.Background(), harness, []skill.AgentAdapter{adapter}, m.home, backups); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(adapter.SkillsDir(m.home), id)
	if err := update.RecordAdoptedSkills(m.home, []update.SkillTarget{{Harness: harness, Agent: model.AgentClaude, Path: path}}); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(path, "SKILL.md")
}

func TestMachineSkillsRefreshRestoresOwnedSkillOnlyAfterConfirmation(t *testing.T) {
	m, _ := actionFixture(t, t.TempDir())
	file := installOwnedSkill(t, m, "active-delivery")
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("desactualizada\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	plan := prepareGUIPlan(t, m, actionRequest{Action: skillsAction})
	if len(plan.Targets) != 1 || !strings.HasSuffix(filepath.ToSlash(plan.Targets[0]), "/active-delivery") {
		t.Fatalf("plan targets = %v", plan.Targets)
	}
	if got, _ := os.ReadFile(file); string(got) != "desactualizada\n" {
		t.Fatal("el plan escribió antes de confirmar")
	}
	if result := applyGUIPlan(t, m, plan); result.Status != "applied" {
		t.Fatalf("apply = %+v", result)
	}
	if got, _ := os.ReadFile(file); string(got) != string(want) {
		t.Fatalf("la skill no volvió a la versión del catálogo: %q", got)
	}
}

func TestMachineSkillsRefreshIgnoresSkillsWithoutOwnershipRecord(t *testing.T) {
	m, _ := actionFixture(t, t.TempDir())
	file := installOwnedSkill(t, m, "active-delivery")
	if err := os.Remove(update.StatePath(m.home)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("de otra persona\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rec := actionPost(m, "/preview", actionRequest{Action: skillsAction})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("preview sin registro de propiedad: HTTP %d", rec.Code)
	}
	if got, _ := os.ReadFile(file); string(got) != "de otra persona\n" {
		t.Fatal("se tocó una skill sin registro de propiedad")
	}
}

func TestMachineSkillsRefreshRejectsChangedTargets(t *testing.T) {
	m, _ := actionFixture(t, t.TempDir())
	file := installOwnedSkill(t, m, "active-delivery")
	plan := prepareGUIPlan(t, m, actionRequest{Action: skillsAction})
	if err := os.WriteFile(file, []byte("cambió después de revisar\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if result := applyGUIPlan(t, m, plan); result.Status != "stale" {
		t.Fatalf("apply = %+v, quería stale", result)
	}
	if got, _ := os.ReadFile(file); string(got) != "cambió después de revisar\n" {
		t.Fatal("se aplicó un plan desactualizado")
	}
}
