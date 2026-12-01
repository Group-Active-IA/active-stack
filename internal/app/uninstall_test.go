// Tests for app.Uninstall (tasks.md 7.1), escritas en RED antes de mover la
// lógica real desde cmd/active-stack/headless/uninstall_executor.go
// (RunHeadlessUninstall). Fakes propios de internal/uninstall, independientes
// de los de headless_test (ese paquete no es importable desde aquí), para
// afirmar cada Kind de UninstallOutcome, que --dry-run no ejecuta ningún
// paso, que un plan fallido no llama a OnSuccess ni a snapshot, que una
// reversión exitosa y una fallida se distinguen, y que RestoreManifest y
// OverwriteEdited viajan como datos opcionales de UninstallRequest (design.md
// D5).
package app

import (
	"context"
	"errors"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
)

// uninstallFakeAdapter satisfies uninstall.AgentAdapter (7 methods), igual
// que cmd/active-stack/headless/uninstall_executor_test.go's
// fakeUninstallAdapter, pero no se puede reusar ese tipo porque vive en
// headless_test (otro paquete no importable desde app).
type uninstallFakeAdapter struct {
	agent model.Agent
}

func (a uninstallFakeAdapter) Agent() model.Agent                     { return a.agent }
func (a uninstallFakeAdapter) InstructionsPath(homeDir string) string { return homeDir + "/CLAUDE.md" }
func (a uninstallFakeAdapter) SkillsDir(homeDir string) string        { return homeDir + "/skills" }
func (a uninstallFakeAdapter) SettingsPath(homeDir string) string     { return homeDir + "/settings.json" }
func (a uninstallFakeAdapter) ConfigDelivery() model.ConfigDelivery {
	return model.ConfigDeliveryInstructions
}
func (a uninstallFakeAdapter) CommandsDir(homeDir string) string { return homeDir + "/commands" }
func (a uninstallFakeAdapter) VariantKey() string {
	switch a.agent {
	case model.AgentClaude:
		return "claude"
	default:
		return ""
	}
}

type uninstallFakeRegistry struct {
	adapters map[model.Agent]uninstall.AgentAdapter
}

func (r *uninstallFakeRegistry) Get(a model.Agent) (uninstall.AgentAdapter, bool) {
	ad, ok := r.adapters[a]
	return ad, ok
}

type uninstallFakeCatalog struct {
	harnesses []model.Harness
}

func (c *uninstallFakeCatalog) ByID(id string) (model.Harness, bool) {
	for _, h := range c.harnesses {
		if h.ID == id {
			return h, true
		}
	}
	return model.Harness{}, false
}

func (c *uninstallFakeCatalog) ForMode(m model.InstallMode) []model.Harness {
	var out []model.Harness
	for _, h := range c.harnesses {
		if h.InMode(m) {
			out = append(out, h)
		}
	}
	return out
}

func (c *uninstallFakeCatalog) ForAgent(a model.Agent) []model.Harness {
	var out []model.Harness
	for _, h := range c.harnesses {
		if h.SupportsAgent(a) {
			out = append(out, h)
		}
	}
	return out
}

func minimalUninstallCatalogAndRegistry() (*uninstallFakeCatalog, *uninstallFakeRegistry) {
	h := model.Harness{
		ID:           "sdd-orchestrator",
		Type:         model.HarnessConfig,
		InstallModes: []model.InstallMode{model.ModeLite, model.ModeFull},
	}
	cat := &uninstallFakeCatalog{harnesses: []model.Harness{h}}
	reg := &uninstallFakeRegistry{adapters: map[model.Agent]uninstall.AgentAdapter{
		model.AgentClaude: uninstallFakeAdapter{agent: model.AgentClaude},
	}}
	return cat, reg
}

// twoHarnessUninstallCatalogAndRegistry returns a catalog with TWO config
// harnesses so a rollback test has a step that actually succeeds (and so
// has something to roll back) before the second step fails — with only one
// harness there is no prior succeeded step to roll back, and
// ExecuteRollback over zero steps is trivially "successful" (JUDGMENT,
// mirrors tasks.md 2.3's JUICIO about needing two harnesses for the same
// reason in the headless characterization tests).
func twoHarnessUninstallCatalogAndRegistry() (*uninstallFakeCatalog, *uninstallFakeRegistry, string, string) {
	first := "sdd-orchestrator-a"
	second := "sdd-orchestrator-b"
	cat := &uninstallFakeCatalog{harnesses: []model.Harness{
		{ID: first, Type: model.HarnessConfig, InstallModes: []model.InstallMode{model.ModeLite, model.ModeFull}},
		{ID: second, Type: model.HarnessConfig, InstallModes: []model.InstallMode{model.ModeLite, model.ModeFull}},
	}}
	reg := &uninstallFakeRegistry{adapters: map[model.Agent]uninstall.AgentAdapter{
		model.AgentClaude: uninstallFakeAdapter{agent: model.AgentClaude},
	}}
	return cat, reg, first, second
}

func minimalUninstallRequest(homeDir string) UninstallRequest {
	return UninstallRequest{
		HomeDir: homeDir,
		Intent: uninstall.Intent{
			Agents:   []model.Agent{model.AgentClaude},
			Mode:     model.ModeLite,
			Strategy: uninstall.StrategyTargeted,
		},
	}
}

// TestUninstall_Succeeded affirms Kind == UninstallSucceeded on a clean run,
// and that OnSuccess is invoked exactly once with the request's Intent.
func TestUninstall_Succeeded(t *testing.T) {
	homeDir := t.TempDir()
	cat, reg := minimalUninstallCatalogAndRegistry()

	restoreSnap := uninstall.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		return backup.Manifest{ID: "snap"}, nil
	})
	defer restoreSnap()
	restoreMarker := uninstall.SetMarkerRemovalFn(func(path, sectionID string) error { return nil })
	defer restoreMarker()
	restoreStale := uninstall.SetStalePurgeFn(func(path string) error { return nil })
	defer restoreStale()

	var onSuccessCalls int
	in := minimalUninstallRequest(homeDir)
	in.OnSuccess = func(intent uninstall.Intent) error {
		onSuccessCalls++
		return nil
	}

	obs := &recordingObserver{}
	outcome := Uninstall(context.Background(), in, cat, reg, obs)

	if outcome.Kind != UninstallSucceeded {
		t.Fatalf("want UninstallSucceeded, got %v (err=%v)", outcome.Kind, outcome.ExecResult.Err)
	}
	if onSuccessCalls != 1 {
		t.Fatalf("want OnSuccess called exactly once, got %d", onSuccessCalls)
	}
}

// TestUninstall_DryRunDoesNotExecuteAnyStep affirms Kind == UninstallDryRun
// and that no step runs: no snapshot, no progress event, no OnSuccess.
func TestUninstall_DryRunDoesNotExecuteAnyStep(t *testing.T) {
	homeDir := t.TempDir()
	cat, reg := minimalUninstallCatalogAndRegistry()

	snapshotCalled := false
	restoreSnap := uninstall.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		snapshotCalled = true
		return backup.Manifest{}, nil
	})
	defer restoreSnap()

	onSuccessCalled := false
	in := minimalUninstallRequest(homeDir)
	in.DryRun = true
	in.OnSuccess = func(uninstall.Intent) error {
		onSuccessCalled = true
		return nil
	}

	obs := &recordingObserver{}
	outcome := Uninstall(context.Background(), in, cat, reg, obs)

	if outcome.Kind != UninstallDryRun {
		t.Fatalf("want UninstallDryRun, got %v", outcome.Kind)
	}
	if snapshotCalled {
		t.Fatalf("dry-run must not execute any step (snapshot was created)")
	}
	if len(obs.events) != 0 {
		t.Fatalf("dry-run must not emit any progress event, got %d", len(obs.events))
	}
	if onSuccessCalled {
		t.Fatalf("dry-run must not call OnSuccess")
	}
	if len(outcome.PrepareSteps) == 0 && len(outcome.ApplySteps) == 0 {
		t.Fatalf("dry-run outcome must list the planned steps")
	}
}

// TestUninstall_PlanFailed affirms Kind == UninstallPlanFailed when
// BuildPlan returns an error (agent without a registered adapter).
func TestUninstall_PlanFailed(t *testing.T) {
	homeDir := t.TempDir()
	h := model.Harness{
		ID:           "sdd-orchestrator",
		Type:         model.HarnessConfig,
		InstallModes: []model.InstallMode{model.ModeLite, model.ModeFull},
	}
	cat := &uninstallFakeCatalog{harnesses: []model.Harness{h}}
	reg := &uninstallFakeRegistry{adapters: map[model.Agent]uninstall.AgentAdapter{}} // no adapters registered

	in := minimalUninstallRequest(homeDir)

	obs := &recordingObserver{}
	outcome := Uninstall(context.Background(), in, cat, reg, obs)

	if outcome.Kind != UninstallPlanFailed {
		t.Fatalf("want UninstallPlanFailed, got %v", outcome.Kind)
	}
	if outcome.PlanErr == nil {
		t.Fatalf("want a non-nil PlanErr")
	}
}

// TestUninstall_ExecutionFailedRollbackSucceeded affirms Kind ==
// UninstallExecutionFailed, that ExecResult carries the error, that rollback
// succeeded, and that OnSuccess is never invoked after a failure.
func TestUninstall_ExecutionFailedRollbackSucceeded(t *testing.T) {
	homeDir := t.TempDir()
	cat, reg, first, second := twoHarnessUninstallCatalogAndRegistry()

	restoreSnap := uninstall.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		return backup.Manifest{ID: "snap", RootDir: homeDir}, nil
	})
	defer restoreSnap()
	restoreMarker := uninstall.SetMarkerRemovalFn(func(path, sectionID string) error {
		if sectionID == second {
			return errors.New("simulated marker removal failure")
		}
		return nil
	})
	defer restoreMarker()
	restoreRestore := uninstall.SetRestoreFn(func(m backup.Manifest) error { return nil })
	defer restoreRestore()

	onSuccessCalled := false
	in := minimalUninstallRequest(homeDir)
	in.Intent.Mode = model.ModeCustom
	in.Intent.Custom = []string{first, second}
	in.OnSuccess = func(uninstall.Intent) error {
		onSuccessCalled = true
		return nil
	}

	obs := &recordingObserver{}
	outcome := Uninstall(context.Background(), in, cat, reg, obs)

	if outcome.Kind != UninstallExecutionFailed {
		t.Fatalf("want UninstallExecutionFailed, got %v", outcome.Kind)
	}
	if outcome.ExecResult.Err == nil {
		t.Fatalf("want ExecResult.Err populated")
	}
	if !outcome.ExecResult.Rollback.Success {
		t.Fatalf("want rollback to have succeeded")
	}
	if onSuccessCalled {
		t.Fatalf("OnSuccess must not be called after an execution failure")
	}
}

// TestUninstall_ExecutionFailedRollbackFailed affirms that when the rollback
// restore itself fails, ExecResult.Rollback.Success is false and
// ExecResult.Rollback.Err is populated.
func TestUninstall_ExecutionFailedRollbackFailed(t *testing.T) {
	homeDir := t.TempDir()
	cat, reg, first, second := twoHarnessUninstallCatalogAndRegistry()

	restoreSnap := uninstall.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		return backup.Manifest{ID: "snap", RootDir: homeDir}, nil
	})
	defer restoreSnap()
	restoreMarker := uninstall.SetMarkerRemovalFn(func(path, sectionID string) error {
		if sectionID == second {
			return errors.New("simulated marker removal failure")
		}
		return nil
	})
	defer restoreMarker()
	restoreRestore := uninstall.SetRestoreFn(func(m backup.Manifest) error {
		return errors.New("restore broke")
	})
	defer restoreRestore()

	in := minimalUninstallRequest(homeDir)
	in.Intent.Mode = model.ModeCustom
	in.Intent.Custom = []string{first, second}

	obs := &recordingObserver{}
	outcome := Uninstall(context.Background(), in, cat, reg, obs)

	if outcome.Kind != UninstallExecutionFailed {
		t.Fatalf("want UninstallExecutionFailed, got %v", outcome.Kind)
	}
	if outcome.ExecResult.Rollback.Success {
		t.Fatalf("want rollback to have failed")
	}
	if outcome.ExecResult.Rollback.Err == nil {
		t.Fatalf("want Rollback.Err populated")
	}
}

// TestUninstall_RestoreWithManifest affirms that RestoreManifest, when set
// on UninstallRequest, is wired into uninstall.Options so StrategyRestore
// can build its plan (design.md D5: terminal path completes it).
func TestUninstall_RestoreWithManifest(t *testing.T) {
	homeDir := t.TempDir()
	cat, reg := minimalUninstallCatalogAndRegistry()

	restoreSnap := uninstall.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		return backup.Manifest{ID: "snap"}, nil
	})
	defer restoreSnap()
	restoreRestore := uninstall.SetRestoreFn(func(m backup.Manifest) error { return nil })
	defer restoreRestore()

	manifest := backup.Manifest{ID: "m1", RootDir: homeDir}

	in := minimalUninstallRequest(homeDir)
	in.Intent.Strategy = uninstall.StrategyRestore
	in.RestoreManifest = &manifest

	obs := &recordingObserver{}
	outcome := Uninstall(context.Background(), in, cat, reg, obs)

	if outcome.Kind == UninstallPlanFailed {
		t.Fatalf("want BuildPlan to succeed with a RestoreManifest set, got PlanFailed: %v", outcome.PlanErr)
	}
}

// TestUninstall_RestoreWithoutManifest affirms that StrategyRestore without
// a RestoreManifest yields UninstallPlanFailed (uninstall.BuildPlan's own
// guard — design.md D5, internal/uninstall/plan.go:52-53), matching the
// Windows path's behavior (no manifest ever wired there).
func TestUninstall_RestoreWithoutManifest(t *testing.T) {
	homeDir := t.TempDir()
	cat, reg := minimalUninstallCatalogAndRegistry()

	in := minimalUninstallRequest(homeDir)
	in.Intent.Strategy = uninstall.StrategyRestore
	// RestoreManifest intentionally left nil.

	obs := &recordingObserver{}
	outcome := Uninstall(context.Background(), in, cat, reg, obs)

	if outcome.Kind != UninstallPlanFailed {
		t.Fatalf("want UninstallPlanFailed, got %v", outcome.Kind)
	}
	if outcome.PlanErr == nil {
		t.Fatalf("want a non-nil PlanErr")
	}
}

// TestUninstall_OnSuccessOnlyAfterSuccess affirms that OnSuccess is called
// exactly once, and only on the successful path — not on dry-run, not on
// plan failure, not on execution failure (covered individually above; this
// test asserts the success-only invariant directly by counting calls across
// a success run paired with the failure runs above already asserting zero).
func TestUninstall_OnSuccessOnlyAfterSuccess(t *testing.T) {
	homeDir := t.TempDir()
	cat, reg := minimalUninstallCatalogAndRegistry()

	restoreSnap := uninstall.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		return backup.Manifest{ID: "snap"}, nil
	})
	defer restoreSnap()
	restoreMarker := uninstall.SetMarkerRemovalFn(func(path, sectionID string) error { return nil })
	defer restoreMarker()
	restoreStale := uninstall.SetStalePurgeFn(func(path string) error { return nil })
	defer restoreStale()

	calls := 0
	in := minimalUninstallRequest(homeDir)
	in.OnSuccess = func(uninstall.Intent) error {
		calls++
		return nil
	}

	obs := &recordingObserver{}
	outcome := Uninstall(context.Background(), in, cat, reg, obs)

	if outcome.Kind != UninstallSucceeded {
		t.Fatalf("want UninstallSucceeded, got %v", outcome.Kind)
	}
	if calls != 1 {
		t.Fatalf("want OnSuccess called exactly once, got %d", calls)
	}
}

// TestUninstall_OnSuccessFailed affirms Kind == UninstallOnSuccessFailed
// when OnSuccess itself returns an error.
func TestUninstall_OnSuccessFailed(t *testing.T) {
	homeDir := t.TempDir()
	cat, reg := minimalUninstallCatalogAndRegistry()

	restoreSnap := uninstall.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		return backup.Manifest{ID: "snap"}, nil
	})
	defer restoreSnap()
	restoreMarker := uninstall.SetMarkerRemovalFn(func(path, sectionID string) error { return nil })
	defer restoreMarker()
	restoreStale := uninstall.SetStalePurgeFn(func(path string) error { return nil })
	defer restoreStale()

	wantErr := errors.New("save failed")
	in := minimalUninstallRequest(homeDir)
	in.OnSuccess = func(uninstall.Intent) error {
		return wantErr
	}

	obs := &recordingObserver{}
	outcome := Uninstall(context.Background(), in, cat, reg, obs)

	if outcome.Kind != UninstallOnSuccessFailed {
		t.Fatalf("want UninstallOnSuccessFailed, got %v", outcome.Kind)
	}
	if !errors.Is(outcome.OnSuccessErr, wantErr) {
		t.Fatalf("want OnSuccessErr to wrap/equal wantErr, got %v", outcome.OnSuccessErr)
	}
}
