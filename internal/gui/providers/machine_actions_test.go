package providers

import (
	"bytes"
	"context"
	"encoding/hex"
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
	created := applyGUIPlan(t, m, create)
	if created.Status != "applied" || created.BackupID == "" {
		t.Fatalf("backup = %+v", created)
	}
	items, err := backup.NewOperations(m.home).List()
	if err != nil || len(items) != 1 || items[0].ID != created.BackupID {
		t.Fatalf("backups = %+v, %v", items, err)
	}
	const changed = "{\"edited\":true}\n"
	if err := os.WriteFile(settings, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	restore := prepareGUIPlan(t, m, actionRequest{Action: "restore", BackupID: items[0].ID})
	restored := applyGUIPlan(t, m, restore)
	if restored.Status != "applied" || restored.BackupID != created.BackupID || restored.RecoveryID == "" || restored.Rollback != "" {
		t.Fatalf("restore = %+v", restored)
	}
	items, err = backup.NewOperations(m.home).List()
	if err != nil || len(items) != 2 || items[0].ID != restored.RecoveryID || items[0].Source != backup.BackupSourcePreRestore {
		t.Fatalf("recovery copy missing: %+v, %v", items, err)
	}
	current, err := os.ReadFile(settings)
	if err != nil || !strings.Contains(string(current), "fixture") {
		t.Fatalf("settings not restored: %q, %v", current, err)
	}
}

func TestMachineBackupRenameAndCorrelatedResult(t *testing.T) {
	m, _ := actionFixture(t, t.TempDir())
	create := prepareGUIPlan(t, m, actionRequest{Action: "backup", Agent: model.AgentClaude})
	if got := applyGUIPlan(t, m, create); got.Status != "applied" {
		t.Fatalf("backup = %+v", got)
	}
	store := backup.NewOperations(m.home)
	items, err := store.List()
	if err != nil || len(items) != 1 {
		t.Fatalf("backups = %+v, %v", items, err)
	}
	item := items[0]
	preview := func(name string) *httptest.ResponseRecorder {
		return actionPost(m, "/preview", map[string]string{"action": "rename", "backupId": item.ID, "name": name})
	}
	if reply := preview("\tchanged"); reply.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid rename accepted: %d", reply.Code)
	}
	reply := preview("  Antes del cambio  ")
	var plan actionPlan
	if reply.Code != http.StatusOK || json.Unmarshal(reply.Body.Bytes(), &plan) != nil || plan.ID == "" {
		t.Fatalf("rename preview: %d, %s", reply.Code, reply.Body)
	}
	items, err = store.List()
	if err != nil || len(items) != 1 || items[0].Description != item.Description {
		t.Fatalf("preview changed copy: %+v, %v", items, err)
	}
	if got := applyGUIPlan(t, m, plan); got.Status != "applied" {
		t.Fatalf("rename = %+v", got)
	}
	items, err = store.List()
	if err != nil || len(items) != 1 || items[0].Description != "Antes del cambio" || items[0].ID != item.ID || !items[0].CreatedAt.Equal(item.CreatedAt) || items[0].FileCount != item.FileCount || items[0].Checksum != item.Checksum {
		t.Fatalf("rename changed wrong fields: %+v, %v", items, err)
	}
	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, machineActionsRoute+"/result?id="+plan.ID, nil))
	var result map[string]string
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil || result["status"] != "applied" || result["backupId"] != item.ID {
		t.Fatalf("correlated result: %d, %s", rec.Code, rec.Body)
	}
	stale := prepareGUIPlan(t, m, actionRequest{Action: "rename", BackupID: item.ID, Name: "Revisión vieja"})
	manifest := filepath.Join(item.RootDir, backup.ManifestFilename)
	if err := backup.RenameBackup(items[0], "Nombre actualizado externamente"); err != nil {
		t.Fatal(err)
	}
	if got := applyGUIPlan(t, m, stale); got.Status != "stale" {
		t.Fatalf("stale rename = %+v", got)
	}
	updated, err := backup.ReadManifest(manifest)
	if err != nil || updated.Description != "Nombre actualizado externamente" {
		t.Fatalf("stale rename changed backup: %+v, %v", updated, err)
	}
}

func TestMachineResultSurvivesDisconnectedApply(t *testing.T) {
	m, _ := actionFixture(t, t.TempDir())
	id := strings.Repeat("d", hex.EncodedLen(operationIDBytes))
	start, proceed, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	want := actionResult{Status: "applied", BackupID: "created"}
	m.pending = &pendingAction{
		plan: actionPlan{ID: id, ExpiresAt: time.Now().Add(time.Minute)},
		apply: func(ctx context.Context) actionResult {
			close(start)
			<-proceed
			if err := ctx.Err(); err != nil {
				t.Errorf("browser termination cancelled the operation: %v", err)
			}
			return want
		},
	}
	ctx, disconnect := context.WithCancel(context.Background())
	defer disconnect()
	defer func() {
		close(proceed)
		<-done
	}()
	body, _ := json.Marshal(map[string]string{"id": id})
	go func() {
		defer close(done)
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, machineActionsRoute+"/apply", bytes.NewReader(body))
		m.ServeHTTP(httptest.NewRecorder(), req)
	}()
	<-start
	disconnect()
	readResult := func(id string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		m.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, machineActionsRoute+"/result?id="+id, nil))
		return rec
	}
	if rec := readResult(id); rec.Code != http.StatusAccepted {
		t.Errorf("running result: %d", rec.Code)
	}
	if rec := readResult(strings.Repeat("a", len(id))); rec.Code != http.StatusNotFound {
		t.Errorf("unrelated result: %d", rec.Code)
	}
	if rec := actionPost(m, "/apply", map[string]string{"id": id}); rec.Code != http.StatusConflict {
		t.Errorf("duplicate apply: %d", rec.Code)
	}
	proceed <- struct{}{}
	<-done
	rec := readResult(id)
	var result actionResult
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil || result != want {
		t.Fatalf("finished result: %d, %s", rec.Code, rec.Body)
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

func TestMachineUninstallUsesForcedComponentFromSavedEmptyCustom(t *testing.T) {
	m, _ := actionFixture(t, t.TempDir())
	install := prepareGUIPlan(t, m, actionRequest{Agent: model.AgentCodex, Action: "install", Mode: model.ModeCustom})
	if got := applyGUIPlan(t, m, install); got.Status != "applied" {
		t.Fatalf("installation = %+v", got)
	}
	state, err := update.LoadState(m.home)
	if err != nil || state.Agents[model.AgentCodex].Mode != model.ModeCustom || len(state.Agents[model.AgentCodex].Custom) != 0 {
		t.Fatalf("expected saved custom receipt without optional components: %+v, %v", state, err)
	}
	plan := prepareGUIPlan(t, m, actionRequest{Agent: model.AgentCodex, Action: "uninstall"})
	if !slices.ContainsFunc(plan.Steps, func(step pipeline.PlannedStep) bool { return step.ID == "permissions-removal:permissions" }) {
		t.Fatalf("forced component omitted from uninstall: %+v", plan)
	}
	if got := applyGUIPlan(t, m, plan); got.Status != "applied" {
		t.Fatalf("uninstallation = %+v", got)
	}
	state, err = update.LoadState(m.home)
	if _, managed := state.Agents[model.AgentCodex]; managed || err != nil {
		t.Fatalf("expected receipt removal: %+v, %v", state, err)
	}
}

func TestMachineInstallationPlansRejectChangedReceipt(t *testing.T) {
	m, _ := actionFixture(t, t.TempDir())
	receipt := install.Intent{Agents: []model.Agent{model.AgentCodex}, Mode: model.ModeCustom, Tier: model.TierEstricto}
	if err := update.SaveIntent(m.home, receipt); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"reinstall", "uninstall"} {
		plan := prepareGUIPlan(t, m, actionRequest{Agent: model.AgentCodex, Action: action})
		receiptPath := update.StatePath(m.home)
		raw, err := os.ReadFile(receiptPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(receiptPath, append(raw, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
		if got := applyGUIPlan(t, m, plan); got.Status != "stale" {
			t.Fatalf("%s ignored receipt change: %+v", action, got)
		}
	}
}
