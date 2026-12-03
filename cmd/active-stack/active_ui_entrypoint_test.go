package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/Group-Active-IA/active-stack/assets"
	"github.com/Group-Active-IA/active-stack/internal/agents"
	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/harness/skill"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
	"github.com/Group-Active-IA/active-stack/internal/update"
)

func TestActiveUIManagedLifecycle(t *testing.T) {
	home := t.TempDir()
	reg, err := agents.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	claude, _ := reg.Get(model.AgentClaude)
	codex, _ := reg.Get(model.AgentCodex)
	managed := filepath.Join(claude.SkillsDir(home), skill.ActiveUI, "SKILL.md")
	personal := filepath.Join(codex.SkillsDir(home), skill.ActiveUI, "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(personal), 0755); err != nil {
		t.Fatal(err)
	}
	write := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) string {
		t.Helper()
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(content)
	}
	write(personal, "# personal")
	selected := []model.Agent{model.AgentClaude, model.AgentCodex}
	installPlan := func(selected []model.Agent) pipeline.StageResult {
		t.Helper()
		intent := install.Intent{Agents: selected, Mode: model.ModeCustom, Custom: []string{skill.ActiveUI}}
		opts := install.Options{HomeDir: home, Registry: agentRegistryAdapter{r: reg}, NoSelfInstall: true}
		plan, err := install.BuildPlan(cat, intent, install.WithEmbeddedSkillsFS(opts, assets.SkillsFS))
		if err != nil {
			t.Fatal(err)
		}
		wantTargets := []string{managed}
		if slices.Contains(selected, model.AgentCodex) {
			wantTargets = append(wantTargets, personal)
		}
		for _, target := range wantTargets {
			if !slices.Contains(plan.Targets, target) {
				t.Fatalf("install preview omits %s: %v", target, plan.Targets)
			}
		}
		return pipeline.NewOrchestrator(pipeline.DefaultRollbackPolicy()).Execute(plan.StagePlan).Apply
	}
	if applied := installPlan(selected); applied.Err == nil {
		t.Fatal("install succeeded despite the second client's collision")
	}
	if _, err := os.Stat(managed); !os.IsNotExist(err) {
		t.Fatalf("first client's partial install remains: %v", err)
	}
	if read(personal) != "# personal" {
		t.Fatal("install changed personal skill")
	}

	if applied := installPlan(selected[:1]); applied.Err != nil {
		t.Fatal(applied.Err)
	}
	backups := backup.NewOperations(home)
	points, err := backups.List()
	if err != nil {
		t.Fatal(err)
	}
	idx := slices.IndexFunc(points, func(m backup.Manifest) bool {
		return m.Source == backup.BackupSourceInstall && len(m.Entries) == 1 &&
			m.Entries[0].OriginalPath == managed && !m.Entries[0].Existed
	})
	if idx < 0 {
		t.Fatal("fresh install did not create a restore point for the skill")
	}
	if _, err := backups.Restore(points[idx].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(managed); !os.IsNotExist(err) {
		t.Fatalf("first install restore left the skill in place: %v", err)
	}
	if applied := installPlan(selected[:1]); applied.Err != nil {
		t.Fatal(applied.Err)
	}
	note := filepath.Join(filepath.Dir(managed), "personal.md")
	write(note, "# notes")
	targets, err := update.ScanInstalledSkills(cat, reg, home)
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 1 || targets[0].Harness.ID != skill.ActiveUI || targets[0].Agent != model.AgentClaude {
		t.Fatalf("update targets = %+v", targets)
	}
	bundle := fstest.MapFS{"skills/active-ui/SKILL.md": {Data: []byte("# updated skill")}}
	backupDir := filepath.Join(home, "skills-backup")
	refresh := func() update.SkillOutcome {
		t.Helper()
		outcomes := update.RefreshInstalledSkills(context.Background(), targets, reg, home, backupDir, nil, bundle)
		if len(outcomes) != 1 {
			t.Fatalf("refresh outcomes = %+v", outcomes)
		}
		return outcomes[0]
	}
	original := read(managed)
	if outcome := refresh(); outcome.Err != nil || outcome.Result.AlreadyInstalled {
		t.Fatalf("owned skill refresh = %+v", outcome)
	}
	updated := read(managed)
	if updated == original || read(note) != "# notes" {
		t.Fatal("refresh failed to update skill and preserve personal notes")
	}
	write(managed, updated+"\nmy edit")
	if outcome := refresh(); outcome.Err == nil {
		t.Fatal("refresh accepted an edited skill using an earlier scan")
	}
	if read(managed) != updated+"\nmy edit" {
		t.Fatal("refresh changed edited skill")
	}

	remove := func() {
		t.Helper()
		intent := uninstall.Intent{Agents: selected, Mode: model.ModeCustom, Custom: []string{skill.ActiveUI}, Strategy: uninstall.StrategyTargeted}
		opts := uninstall.Options{HomeDir: home, Registry: uninstallRegistryAdapter{r: reg}}
		plan, err := uninstall.BuildPlan(cat, intent, opts)
		if err != nil {
			t.Fatal(err)
		}
		for _, target := range []string{managed, personal} {
			if !slices.Contains(plan.Targets, target) {
				t.Fatalf("uninstall preview omits %s: %v", target, plan.Targets)
			}
		}
		if result := pipeline.NewOrchestrator(pipeline.DefaultRollbackPolicy()).Execute(plan.StagePlan); result.Err != nil {
			t.Fatal(result.Err)
		}
	}
	remove()
	if read(managed) != updated+"\nmy edit" || read(personal) != "# personal" {
		t.Fatal("uninstall changed an edited or personal skill")
	}
	write(managed, updated)
	remove()
	if _, err := os.Stat(managed); !os.IsNotExist(err) {
		t.Fatalf("owned skill remains: %v", err)
	}
	if read(note) != "# notes" || read(personal) != "# personal" {
		t.Fatal("uninstall changed personal files")
	}
	targets, err = update.ScanInstalledSkills(cat, reg, home)
	if err != nil || slices.ContainsFunc(targets, func(target update.SkillTarget) bool {
		return target.Harness.ID == skill.ActiveUI
	}) {
		t.Fatalf("active-ui was discovered after uninstall: %+v, %v", targets, err)
	}
}
