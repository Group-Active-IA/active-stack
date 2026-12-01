// Tests for app.Install (tasks.md 6.1), escritas en RED antes de mover la
// lógica real desde cmd/active-stack/headless/executor.go (RunHeadless).
// Catálogo, registro y detector falsos, independientes de los fakes de
// headless_test (ese paquete no es importable desde aquí), para afirmar cada
// Kind de InstallOutcome, que --dry-run no ejecuta ningún paso y que
// opts.OnDownload solo se asigna cuando el Observer implementa
// DownloadObserver (design.md D3 "Descargas").
package app

import (
	"context"
	"errors"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	extinstaller "github.com/Group-Active-IA/active-stack/internal/harness/external"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
	"github.com/Group-Active-IA/active-stack/internal/system"
)

// installFakeCatalog is a minimal install.Catalog fake, independent of
// optionsFakeCatalog (that one has no External/config-only mix needed here).
type installFakeCatalog struct {
	harnesses []model.Harness
}

func (c *installFakeCatalog) ByID(id string) (model.Harness, bool) {
	for _, h := range c.harnesses {
		if h.ID == id {
			return h, true
		}
	}
	return model.Harness{}, false
}

func (c *installFakeCatalog) ForMode(m model.InstallMode) []model.Harness {
	var out []model.Harness
	for _, h := range c.harnesses {
		if h.InMode(m) {
			out = append(out, h)
		}
	}
	return out
}

func (c *installFakeCatalog) ForAgent(a model.Agent) []model.Harness {
	var out []model.Harness
	for _, h := range c.harnesses {
		if h.SupportsAgent(a) {
			out = append(out, h)
		}
	}
	return out
}

func (c *installFakeCatalog) AllHarnesses() []model.Harness { return c.harnesses }

type installFakeAdapter struct {
	agent model.Agent
}

func (a installFakeAdapter) Agent() model.Agent                    { return a.agent }
func (a installFakeAdapter) InstructionsPath(homeDir string) string { return "" }
func (a installFakeAdapter) SkillsDir(homeDir string) string        { return "" }
func (a installFakeAdapter) CommandsDir(homeDir string) string      { return "" }
func (a installFakeAdapter) SettingsPath(homeDir string) string     { return "" }
func (a installFakeAdapter) MCPConfigPath(homeDir, serverName string) string { return "" }
func (a installFakeAdapter) MCPStrategy() extinstaller.MCPStrategy  { return extinstaller.StrategySeparateFile }
func (a installFakeAdapter) VariantKey() string                     { return string(a.agent) }
func (a installFakeAdapter) PathsFor(base string, t model.InstallTarget) model.AgentPaths {
	return model.AgentPaths{}
}
func (a installFakeAdapter) ConfigDelivery() model.ConfigDelivery { return model.ConfigDeliveryInstructions }

type installFakeRegistry struct {
	adapters map[model.Agent]install.AgentAdapter
}

func (r *installFakeRegistry) Get(a model.Agent) (install.AgentAdapter, bool) {
	ad, ok := r.adapters[a]
	return ad, ok
}

// recordingObserver only implements Observer (no download capability) — the
// terminal/text-renderer shape where DownloadEventFn == nil (design.md D3).
type recordingObserver struct {
	events []pipeline.ProgressEvent
}

func (o *recordingObserver) OnProgress(e pipeline.ProgressEvent) {
	o.events = append(o.events, e)
}

// recordingDownloadObserver additionally implements DownloadObserver — the
// Windows-contract shape where DownloadEventFn != nil.
type recordingDownloadObserver struct {
	recordingObserver
	downloads []install.DownloadEvent
}

func (o *recordingDownloadObserver) OnDownload(e install.DownloadEvent) {
	o.downloads = append(o.downloads, e)
}

func configOnlyHarness() model.Harness {
	return model.Harness{
		ID:           "cfg-h",
		Type:         model.HarnessConfig,
		InstallModes: []model.InstallMode{model.ModeLite, model.ModeFull},
		Agents:       []model.Agent{model.AgentClaude},
	}
}

func externalNpmHarness() model.Harness {
	return model.Harness{
		ID:           "ext-npm",
		Type:         model.HarnessExternal,
		External:     &model.External{Method: "npm"},
		InstallModes: []model.InstallMode{model.ModeLite, model.ModeFull},
		Agents:       []model.Agent{model.AgentClaude},
	}
}

func basicRegistry() *installFakeRegistry {
	return &installFakeRegistry{adapters: map[model.Agent]install.AgentAdapter{
		model.AgentClaude: installFakeAdapter{agent: model.AgentClaude},
	}}
}

// TestInstall_Succeeded affirms Kind == InstallSucceeded on a clean run with
// a config-only harness (no external deps to gate on), and that OnSuccess is
// invoked exactly once with the request's Intent.
func TestInstall_Succeeded(t *testing.T) {
	cat := &installFakeCatalog{harnesses: []model.Harness{configOnlyHarness()}}
	reg := basicRegistry()
	homeDir := t.TempDir()

	restoreSnap := install.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		return backup.Manifest{}, nil
	})
	defer restoreSnap()

	var onSuccessCalls int
	in := InstallRequest{
		HomeDir: homeDir,
		Intent: install.Intent{
			Agents: []model.Agent{model.AgentClaude},
			Mode:   model.ModeLite,
		},
		OnSuccess: func(intent install.Intent) error {
			onSuccessCalls++
			return nil
		},
	}

	obs := &recordingObserver{}
	outcome := Install(context.Background(), in, cat, reg, obs)

	if outcome.Kind != InstallSucceeded {
		t.Fatalf("want InstallSucceeded, got %v (err=%v)", outcome.Kind, outcome.ExecResult.Err)
	}
	if onSuccessCalls != 1 {
		t.Fatalf("want OnSuccess called exactly once, got %d", onSuccessCalls)
	}
}

// TestInstall_PlanFailed affirms Kind == InstallPlanFailed when BuildPlan
// returns an error (unresolvable intent: unknown custom harness and no
// fallback mode harnesses).
func TestInstall_PlanFailed(t *testing.T) {
	cat := &installFakeCatalog{harnesses: nil}
	reg := basicRegistry()

	in := InstallRequest{
		HomeDir: t.TempDir(),
		Intent: install.Intent{
			Agents: []model.Agent{model.AgentClaude},
			Mode:   model.ModeCustom,
			Custom: []string{"does-not-exist"},
		},
	}

	obs := &recordingObserver{}
	outcome := Install(context.Background(), in, cat, reg, obs)

	if outcome.Kind != InstallPlanFailed {
		t.Fatalf("want InstallPlanFailed, got %v", outcome.Kind)
	}
	if outcome.PlanErr == nil {
		t.Fatalf("want a non-nil PlanErr")
	}
}

// TestInstall_DryRunDoesNotExecuteAnyStep affirms Kind == InstallDryRun and
// that NO step runs: no snapshot is created, no observer progress event
// fires, and OnSuccess is never called.
func TestInstall_DryRunDoesNotExecuteAnyStep(t *testing.T) {
	cat := &installFakeCatalog{harnesses: []model.Harness{configOnlyHarness()}}
	reg := basicRegistry()

	snapshotCalled := false
	restoreSnap := install.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		snapshotCalled = true
		return backup.Manifest{}, nil
	})
	defer restoreSnap()

	onSuccessCalled := false
	in := InstallRequest{
		HomeDir: t.TempDir(),
		DryRun:  true,
		Intent: install.Intent{
			Agents: []model.Agent{model.AgentClaude},
			Mode:   model.ModeLite,
		},
		OnSuccess: func(install.Intent) error {
			onSuccessCalled = true
			return nil
		},
	}

	obs := &recordingObserver{}
	outcome := Install(context.Background(), in, cat, reg, obs)

	if outcome.Kind != InstallDryRun {
		t.Fatalf("want InstallDryRun, got %v", outcome.Kind)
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

// TestInstall_GuardAbortsBeforeWriting affirms Kind == InstallGuardAborted
// when a required dependency is missing, and that no step executes (no
// snapshot taken, no OnSuccess call) — mirrors headless's
// TestGate_MissingDep_AbortsBeforePipeline.
func TestInstall_GuardAbortsBeforeWriting(t *testing.T) {
	cat := &installFakeCatalog{harnesses: []model.Harness{externalNpmHarness()}}
	reg := basicRegistry()

	snapshotCalled := false
	restoreSnap := install.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		snapshotCalled = true
		return backup.Manifest{}, nil
	})
	defer restoreSnap()

	onSuccessCalled := false
	in := InstallRequest{
		HomeDir: t.TempDir(),
		Intent: install.Intent{
			Agents: []model.Agent{model.AgentClaude},
			Mode:   model.ModeLite,
		},
		DetectDeps: func(_ context.Context, deps []system.Dependency) system.DependencyReport {
			return system.DependencyReport{
				Dependencies:    deps,
				AllPresent:      false,
				MissingRequired: []string{"npm"},
			}
		},
		OnSuccess: func(install.Intent) error {
			onSuccessCalled = true
			return nil
		},
	}

	obs := &recordingObserver{}
	outcome := Install(context.Background(), in, cat, reg, obs)

	if outcome.Kind != InstallGuardAborted {
		t.Fatalf("want InstallGuardAborted, got %v", outcome.Kind)
	}
	if snapshotCalled {
		t.Fatalf("guard must abort before any step executes")
	}
	if onSuccessCalled {
		t.Fatalf("guard must abort before OnSuccess")
	}
	if len(outcome.GuardReport.MissingRequired) == 0 {
		t.Fatalf("want GuardReport.MissingRequired populated")
	}
}

// TestInstall_ExecutionFailedDoesNotCallOnSuccess affirms Kind ==
// InstallExecutionFailed when the orchestrator fails, that the ExecResult
// carries the error, and that OnSuccess is never invoked after a failure.
func TestInstall_ExecutionFailedDoesNotCallOnSuccess(t *testing.T) {
	cat := &installFakeCatalog{harnesses: []model.Harness{externalNpmHarness()}}
	reg := basicRegistry()

	restoreSnap := install.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		return backup.Manifest{}, nil
	})
	defer restoreSnap()

	wantErr := errors.New("boom")
	restoreExt := install.SetExternalInstallFn(func(
		_ context.Context, _ model.Harness, _ system.PlatformProfile,
		_ []extinstaller.AgentAdapter, _ string,
	) (extinstaller.Result, error) {
		return extinstaller.Result{}, wantErr
	})
	defer restoreExt()

	onSuccessCalled := false
	in := InstallRequest{
		HomeDir: t.TempDir(),
		Intent: install.Intent{
			Agents: []model.Agent{model.AgentClaude},
			Mode:   model.ModeLite,
		},
		DetectDeps: func(_ context.Context, deps []system.Dependency) system.DependencyReport {
			return system.DependencyReport{Dependencies: deps, AllPresent: true}
		},
		OnSuccess: func(install.Intent) error {
			onSuccessCalled = true
			return nil
		},
	}

	obs := &recordingObserver{}
	outcome := Install(context.Background(), in, cat, reg, obs)

	if outcome.Kind != InstallExecutionFailed {
		t.Fatalf("want InstallExecutionFailed, got %v", outcome.Kind)
	}
	if outcome.ExecResult.Err == nil {
		t.Fatalf("want ExecResult.Err populated")
	}
	if onSuccessCalled {
		t.Fatalf("OnSuccess must not be called after an execution failure")
	}
}

// TestInstall_OnSuccessFailed affirms Kind == InstallOnSuccessFailed when
// OnSuccess itself returns an error, and that OnSuccessErr carries it.
func TestInstall_OnSuccessFailed(t *testing.T) {
	cat := &installFakeCatalog{harnesses: []model.Harness{configOnlyHarness()}}
	reg := basicRegistry()

	restoreSnap := install.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		return backup.Manifest{}, nil
	})
	defer restoreSnap()

	wantErr := errors.New("save failed")
	in := InstallRequest{
		HomeDir: t.TempDir(),
		Intent: install.Intent{
			Agents: []model.Agent{model.AgentClaude},
			Mode:   model.ModeLite,
		},
		OnSuccess: func(install.Intent) error {
			return wantErr
		},
	}

	obs := &recordingObserver{}
	outcome := Install(context.Background(), in, cat, reg, obs)

	if outcome.Kind != InstallOnSuccessFailed {
		t.Fatalf("want InstallOnSuccessFailed, got %v", outcome.Kind)
	}
	if !errors.Is(outcome.OnSuccessErr, wantErr) {
		t.Fatalf("want OnSuccessErr to wrap/equal wantErr, got %v", outcome.OnSuccessErr)
	}
}

// TestInstall_OnDownloadOnlyWiredForDownloadObserver affirms the design.md D3
// "Descargas" rule: opts.OnDownload (and therefore whether the external
// installer's download callback fires) depends ONLY on whether the Observer
// implements DownloadObserver, not on any other field.
func TestInstall_OnDownloadOnlyWiredForDownloadObserver(t *testing.T) {
	cat := &installFakeCatalog{harnesses: []model.Harness{externalNpmHarness()}}
	reg := basicRegistry()

	restoreSnap := install.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		return backup.Manifest{}, nil
	})
	defer restoreSnap()

	restoreExt := install.SetExternalInstallFnWithDownload(func(
		_ context.Context, _ model.Harness, _ system.PlatformProfile,
		_ []extinstaller.AgentAdapter, _ string, onDownload extinstaller.DownloadEventFunc,
	) (extinstaller.Result, error) {
		if onDownload != nil {
			onDownload(extinstaller.DownloadEvent{Type: extinstaller.DownloadStarted})
		}
		return extinstaller.Result{}, nil
	})
	defer restoreExt()

	in := InstallRequest{
		HomeDir: t.TempDir(),
		Intent: install.Intent{
			Agents: []model.Agent{model.AgentClaude},
			Mode:   model.ModeLite,
		},
		DetectDeps: func(_ context.Context, deps []system.Dependency) system.DependencyReport {
			return system.DependencyReport{Dependencies: deps, AllPresent: true}
		},
	}

	// Plain observer: no DownloadObserver → no download event recorded.
	plain := &recordingObserver{}
	outcome := Install(context.Background(), in, cat, reg, plain)
	if outcome.Kind != InstallSucceeded {
		t.Fatalf("plain observer run: want InstallSucceeded, got %v (err=%v)", outcome.Kind, outcome.ExecResult.Err)
	}

	// Download observer: implements DownloadObserver → download event recorded.
	withDownload := &recordingDownloadObserver{}
	outcome2 := Install(context.Background(), in, cat, reg, withDownload)
	if outcome2.Kind != InstallSucceeded {
		t.Fatalf("download observer run: want InstallSucceeded, got %v (err=%v)", outcome2.Kind, outcome2.ExecResult.Err)
	}
	if len(withDownload.downloads) == 0 {
		t.Fatalf("want at least one download event recorded when Observer implements DownloadObserver")
	}
}
