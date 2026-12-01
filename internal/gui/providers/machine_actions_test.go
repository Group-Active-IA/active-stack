package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/agents"
	"github.com/Group-Active-IA/active-stack/internal/app"
	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/catalog"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
	"github.com/Group-Active-IA/active-stack/internal/update"
)

func actionFixture(t *testing.T, home string) (*machineActions, string) {
	t.Helper()
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	reg, err := agents.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	adapter, ok := reg.Get(model.AgentClaude)
	if !ok {
		t.Fatal("missing Claude adapter")
	}
	settings := adapter.SettingsPath(home)
	if err := os.MkdirAll(filepath.Dir(settings), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings, []byte("{\"fixture\":true}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return &machineActions{home: home, cat: cat, agents: reg, buildInstall: install.BuildPlan}, settings
}

func actionPost(m *machineActions, route string, payload any) *httptest.ResponseRecorder {
	data, _ := json.Marshal(payload)
	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, machineActionsRoute+route, bytes.NewReader(data)))
	return rec
}

func permissionsRequest() actionRequest {
	return actionRequest{Agent: model.AgentClaude, Action: "permissions", Tier: model.TierEstricto}
}

func prepareGUIPlan(t *testing.T, m *machineActions, req actionRequest) actionPlan {
	t.Helper()
	rec := actionPost(m, "/preview", req)
	var plan actionPlan
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &plan) != nil || plan.ID == "" {
		t.Fatalf("preview: HTTP %d, %s", rec.Code, rec.Body)
	}
	return plan
}

func applyGUIPlan(t *testing.T, m *machineActions, plan actionPlan) actionResult {
	t.Helper()
	rec := actionPost(m, "/apply", map[string]string{"id": plan.ID})
	var result actionResult
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil {
		t.Fatalf("apply: HTTP %d, %s", rec.Code, rec.Body)
	}
	return result
}

func TestMachineOperationPreviewAndCancelDoNotWrite(t *testing.T) {
	m, settings := actionFixture(t, t.TempDir())
	plan := prepareGUIPlan(t, m, permissionsRequest())
	if !slices.Contains(plan.Targets, settings) || !slices.Contains(plan.Targets, update.StatePath(m.home)) {
		t.Fatalf("missing targets: %v", plan.Targets)
	}
	if rec := actionPost(m, "/cancel", map[string]string{"id": plan.ID}); rec.Code != http.StatusNoContent {
		t.Fatalf("cancel: HTTP %d", rec.Code)
	}
	if rec := actionPost(m, "/apply", map[string]string{"id": plan.ID}); rec.Code != http.StatusConflict {
		t.Fatalf("cancelled operation applied: HTTP %d", rec.Code)
	}
	if _, err := os.Stat(filepath.Join(m.home, ".active-stack")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("preview or cancellation created data: %v", err)
	}
}

func TestMachineOperationRollsBackAfterRealPermissionWrite(t *testing.T) {
	m, settings := actionFixture(t, t.TempDir())
	before, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	m.buildInstall = func(c install.Catalog, in install.Intent, opts install.Options) (install.Plan, error) {
		plan, err := install.BuildPlan(c, in, opts)
		if err != nil {
			return plan, err
		}
		n := len(plan.Apply)
		plan.Apply = slices.Insert(plan.Apply, n-1, pipeline.Step(machineStep{"fixture:fail", func() error {
			raw, err := os.ReadFile(settings)
			if err != nil || bytes.Equal(before, raw) {
				t.Errorf("engine had not applied the permissions before the injected failure: %v", err)
			}
			return errors.New("injected failure before final verification")
		}}))
		return plan, nil
	}
	plan := prepareGUIPlan(t, m, permissionsRequest())
	if got := applyGUIPlan(t, m, plan); got != (actionResult{Status: "failed", Rollback: "restored"}) {
		t.Fatalf("result = %+v", got)
	}
	after, err := os.ReadFile(settings)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("contents after rollback = %q (%v)", after, err)
	}
	if _, err := os.Stat(update.StatePath(m.home)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed installation created a receipt: %v", err)
	}
}

func TestMachineOperationUsesSameReceiptAsTUI(t *testing.T) {
	m, _ := actionFixture(t, t.TempDir())
	plan := prepareGUIPlan(t, m, permissionsRequest())
	if got := applyGUIPlan(t, m, plan); got.Status != "applied" {
		t.Fatalf("apply = %+v", got)
	}
	other, _ := actionFixture(t, t.TempDir())
	in := install.Intent{
		Agents: []model.Agent{model.AgentClaude}, Mode: model.ModeCustom,
		Custom: []string{install.SecurityFirstHarnessID}, Tier: model.TierEstricto,
	}
	// The TUI invokes the same BuildPlan and SaveIntent used by its OnInstallComplete wiring.
	out := app.Install(context.Background(), app.InstallRequest{
		HomeDir: other.home, Intent: in, NoSelfInstall: true,
		OnSuccess: func(in install.Intent) error { return update.SaveIntent(other.home, in) },
	}, other.cat, guiInstallRegistry{other.agents}, nil)
	if out.Kind != app.InstallSucceeded {
		t.Fatalf("TUI equivalent = %+v", out)
	}
	gui, err := os.ReadFile(update.StatePath(m.home))
	if err != nil {
		t.Fatal(err)
	}
	tui, err := os.ReadFile(update.StatePath(other.home))
	if err != nil || !bytes.Equal(gui, tui) {
		t.Fatalf("GUI receipt %s differs from TUI receipt %s: %v", gui, tui, err)
	}
	manifests, err := backup.NewOperations(m.home).List()
	if err != nil || len(manifests) != 1 {
		t.Fatalf("backup manifests = %+v, error %v", manifests, err)
	}
	if !slices.ContainsFunc(manifests[0].Entries, func(entry backup.ManifestEntry) bool {
		return entry.OriginalPath == update.StatePath(m.home)
	}) {
		t.Fatalf("backup did not cover receipt: %+v", manifests[0].Entries)
	}
}

func TestMachineOperationCreatesAndRestoresReviewedBackups(t *testing.T) {
	m, settings := actionFixture(t, t.TempDir())
	create := prepareGUIPlan(t, m, actionRequest{Action: "backup", Agent: model.AgentClaude})
	if got := applyGUIPlan(t, m, create); got.Status != "applied" {
		t.Fatalf("backup = %+v", got)
	}
	items, err := backup.NewOperations(m.home).List()
	if err != nil || len(items) != 1 {
		t.Fatalf("backups = %+v, %v", items, err)
	}
	const changed = "{\"edited\":true}\n"
	if err := os.WriteFile(settings, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	restore := prepareGUIPlan(t, m, actionRequest{Action: "restore", BackupID: items[0].ID})
	if got := applyGUIPlan(t, m, restore); got.Status != "applied" {
		t.Fatalf("restore = %+v", got)
	}
	items, err = backup.NewOperations(m.home).List()
	if err != nil || len(items) != 2 || items[0].Source != backup.BackupSourcePreRestore {
		t.Fatalf("recovery copy missing: %+v, %v", items, err)
	}
	current, err := os.ReadFile(settings)
	if err != nil || !strings.Contains(string(current), "fixture") {
		t.Fatalf("settings not restored: %q, %v", current, err)
	}
}

func TestMachineOperationRequiresFreshRestorePreviewAfterSourceChanges(t *testing.T) {
	m, settings := actionFixture(t, t.TempDir())
	create := prepareGUIPlan(t, m, actionRequest{Action: "backup", Agent: model.AgentClaude})
	if got := applyGUIPlan(t, m, create); got.Status != "applied" {
		t.Fatalf("backup = %+v", got)
	}
	store := backup.NewOperations(m.home)
	items, err := store.List()
	if err != nil || len(items) != 1 {
		t.Fatalf("backups = %+v, %v", items, err)
	}
	plan := prepareGUIPlan(t, m, actionRequest{Action: "restore", BackupID: items[0].ID})
	sources, err := store.ReviewedSourcePaths(items[0])
	if err != nil || len(sources) < 2 {
		t.Fatalf("sources = %v, %v", sources, err)
	}
	original, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sources[1], []byte("updated snapshot"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := applyGUIPlan(t, m, plan); got.Status == "applied" {
		t.Fatalf("restore applied a changed source: %+v", got)
	}
	current, err := os.ReadFile(settings)
	if err != nil || !bytes.Equal(current, original) {
		t.Fatalf("destination changed: %q, %v", current, err)
	}
}

func TestMachineOperationRejectsExpiredAndRepeatedConfirmation(t *testing.T) {
	m, _ := actionFixture(t, t.TempDir())
	expired := prepareGUIPlan(t, m, permissionsRequest())
	m.pending.plan.ExpiresAt = time.Now().Add(-time.Second)
	if rec := actionPost(m, "/apply", map[string]string{"id": expired.ID}); rec.Code != http.StatusConflict {
		t.Fatalf("expired confirmation: %d", rec.Code)
	}
	if _, err := os.Stat(update.StatePath(m.home)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expired operation left a receipt: %v", err)
	}
	plan := prepareGUIPlan(t, m, permissionsRequest())
	if result := applyGUIPlan(t, m, plan); result.Status != "applied" {
		t.Fatalf("valid confirmation: %+v", result)
	}
	if rec := actionPost(m, "/apply", map[string]string{"id": plan.ID}); rec.Code != http.StatusConflict {
		t.Fatalf("repeated confirmation: %d", rec.Code)
	}
}

func TestMachineOperationReinstallIncludesSavedPresetAndExtras(t *testing.T) {
	m, _ := actionFixture(t, t.TempDir())
	agents := []model.Agent{model.AgentClaude}
	const extra = "design-mockups" // Full only, so absent from the Lite preset.
	preset := install.Intent{Agents: agents, Mode: model.ModeLite, Tier: model.TierEstricto}
	if err := update.SaveIntent(m.home, preset); err != nil {
		t.Fatal(err)
	}
	if err := update.SaveIntent(m.home, install.Intent{
		Agents: agents, Mode: model.ModeCustom, Custom: []string{extra}, Tier: preset.Tier,
	}); err != nil {
		t.Fatal(err)
	}
	m.buildInstall = func(c install.Catalog, selection install.Intent, opts install.Options) (install.Plan, error) {
		presetHarnesses, err := install.SelectHarnesses(c, preset)
		if err != nil {
			t.Fatal(err)
		}
		reinstallHarnesses, err := install.SelectHarnesses(c, selection)
		if err != nil {
			t.Fatal(err)
		}
		for _, harness := range append(presetHarnesses, model.Harness{ID: extra}) {
			if !slices.ContainsFunc(reinstallHarnesses, func(selected model.Harness) bool { return selected.ID == harness.ID }) {
				t.Errorf("reinstall omits saved harness %q", harness.ID)
			}
		}
		if selection.Tier != preset.Tier {
			t.Errorf("reinstall tier = %q, want %q", selection.Tier, preset.Tier)
		}
		return install.BuildPlan(c, selection, opts)
	}
	plan := prepareGUIPlan(t, m, actionRequest{Agent: model.AgentClaude, Action: "reinstall"})
	if rec := actionPost(m, "/cancel", map[string]string{"id": plan.ID}); rec.Code != http.StatusNoContent {
		t.Fatalf("cancel: HTTP %d", rec.Code)
	}
}
