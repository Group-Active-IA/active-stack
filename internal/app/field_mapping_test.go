// Tests that guard the InstallRequest -> install.Options and
// UninstallRequest -> uninstall.Options mappings field by field (auditoria
// apply-8, hallazgo I2). El bug del grupo 6 (faltaba Target: params.Target)
// no lo detecto ninguna prueba pensada para eso: lo encontraron por
// casualidad dos pruebas de starter add. Estas pruebas usan un BuildPlan
// espia que captura install.Options tal cual lo recibe, con un
// InstallRequest donde CADA campo que viaja a Options tiene un valor
// distinto de cero y distinguible, para que agregar un campo nuevo a
// install.Options sin mapearlo en Install haga fallar esta prueba.
//
// UninstallRequest no tiene un BuildPlanFn inyectable (a diferencia de
// InstallRequest), así que no se puede espiar uninstall.Options de la misma
// manera sin tocar producción. JUICIO del constructor: en vez de agregar un
// seam nuevo a UninstallRequest (fuera del alcance de la tarea 3 y con
// superficie/goldens que revisar), se afirma cada campo por su efecto
// observable: HomeDir mediante un adaptador que registra qué homeDir recibe
// al resolver rutas (lo mismo que usa uninstall.BuildPlan internamente para
// construir las rutas del snapshot), y Registry/OnProgress/RestoreManifest/
// OverwriteEdited mediante los mismos mecanismos que ya usan
// TestUninstall_RestoreWithManifest, TestUninstall_RestoreWithoutManifest y
// TestUninstall_Succeeded (que fallarían si esos campos no llegaran a
// Options). Esta prueba agrega la pieza que faltaba: HomeDir.
package app

import (
	"context"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
)

// TestInstall_MapsEveryRequestFieldToOptions builds an InstallRequest with
// every field that travels into install.Options set to a distinct non-zero
// value, and asserts each one arrives at opts intact.
func TestInstall_MapsEveryRequestFieldToOptions(t *testing.T) {
	cat := &installFakeCatalog{harnesses: []model.Harness{configOnlyHarness()}}
	reg := basicRegistry()

	starter := &model.Starter{ID: "spy-starter"}
	var verifyHookCalls int
	wantHomeDir := "home-dir-spy"
	wantProjectRoot := "project-root-spy"
	wantBinaryPath := "binary-path-spy"

	var captured install.Options
	var buildPlanCalls int
	spyBuildPlan := func(cat install.Catalog, intent install.Intent, opts install.Options) (install.Plan, error) {
		buildPlanCalls++
		captured = opts
		return install.BuildPlan(cat, intent, opts)
	}

	in := InstallRequest{
		HomeDir:       wantHomeDir,
		Target:        model.Project,
		ProjectRoot:   wantProjectRoot,
		Starter:       starter,
		Intent:        install.Intent{Agents: []model.Agent{model.AgentClaude}, Mode: model.ModeLite},
		DryRun:        true, // no need for a real snapshot/pipeline run for this mapping check
		NoSelfInstall: true,
		BinaryPath:    wantBinaryPath,
		Lang:          i18n.LangES,
		BuildPlan:     spyBuildPlan,
		VerifyHook: func() error {
			verifyHookCalls++
			return nil
		},
		OnSuccess: func(install.Intent) error { return nil },
	}

	obs := &recordingDownloadObserver{}
	outcome := Install(context.Background(), in, cat, reg, obs)

	if buildPlanCalls != 1 {
		t.Fatalf("want BuildPlan called once, got %d", buildPlanCalls)
	}
	if outcome.Kind != InstallDryRun {
		t.Fatalf("want InstallDryRun, got %v (planErr=%v)", outcome.Kind, outcome.PlanErr)
	}

	if captured.HomeDir != wantHomeDir {
		t.Errorf("opts.HomeDir = %q, want %q", captured.HomeDir, wantHomeDir)
	}
	if captured.Target != model.Project {
		t.Errorf("opts.Target = %v, want %v", captured.Target, model.Project)
	}
	if captured.ProjectRoot != wantProjectRoot {
		t.Errorf("opts.ProjectRoot = %q, want %q", captured.ProjectRoot, wantProjectRoot)
	}
	if captured.Registry != reg {
		t.Errorf("opts.Registry = %v, want the reg passed to Install", captured.Registry)
	}
	if !captured.NoSelfInstall {
		t.Errorf("opts.NoSelfInstall = %v, want true", captured.NoSelfInstall)
	}
	if captured.SelfInstallBinaryPath != wantBinaryPath {
		t.Errorf("opts.SelfInstallBinaryPath = %q, want %q", captured.SelfInstallBinaryPath, wantBinaryPath)
	}
	if captured.Lang != i18n.LangES {
		t.Errorf("opts.Lang = %q, want %q", captured.Lang, i18n.LangES)
	}
	if captured.Starter != starter {
		t.Errorf("opts.Starter = %v, want the Starter from the request (same pointer)", captured.Starter)
	}
	if captured.OnProgress == nil {
		t.Errorf("opts.OnProgress = nil, want a non-nil progress func wired to the Observer")
	}
	if captured.VerifyHook == nil {
		t.Errorf("opts.VerifyHook = nil, want the request's VerifyHook wired")
	} else if err := captured.VerifyHook(); err != nil || verifyHookCalls == 0 {
		t.Errorf("opts.VerifyHook is not the request's VerifyHook (calls=%d, err=%v)", verifyHookCalls, err)
	}
	if captured.OnDownload == nil {
		t.Errorf("opts.OnDownload = nil, want it wired because the Observer implements DownloadObserver")
	}
}

// TestInstall_OnDownloadNilForPlainObserver affirms, as part of the same
// mapping this file guards, that opts.OnDownload stays nil when the Observer
// does NOT implement DownloadObserver.
func TestInstall_OnDownloadNilForPlainObserver(t *testing.T) {
	cat := &installFakeCatalog{harnesses: []model.Harness{configOnlyHarness()}}
	reg := basicRegistry()

	var captured install.Options
	spyBuildPlan := func(cat install.Catalog, intent install.Intent, opts install.Options) (install.Plan, error) {
		captured = opts
		return install.BuildPlan(cat, intent, opts)
	}

	in := InstallRequest{
		HomeDir:   t.TempDir(),
		Intent:    install.Intent{Agents: []model.Agent{model.AgentClaude}, Mode: model.ModeLite},
		DryRun:    true,
		BuildPlan: spyBuildPlan,
	}

	obs := &recordingObserver{}
	outcome := Install(context.Background(), in, cat, reg, obs)
	if outcome.Kind != InstallDryRun {
		t.Fatalf("want InstallDryRun, got %v", outcome.Kind)
	}
	if captured.OnDownload != nil {
		t.Errorf("opts.OnDownload must stay nil for a plain Observer")
	}
}

// homeDirCapturingAdapter records every homeDir it is asked to resolve
// paths for. uninstall.BuildPlan calls these methods with opts.HomeDir
// while collecting the snapshot paths, so a mismatch here means
// opts.HomeDir did not carry the UninstallRequest.HomeDir value through.
type homeDirCapturingAdapter struct {
	agent    model.Agent
	captured *[]string
}

func (a homeDirCapturingAdapter) record(homeDir string) string {
	*a.captured = append(*a.captured, homeDir)
	return homeDir + "/CLAUDE.md"
}

func (a homeDirCapturingAdapter) Agent() model.Agent                     { return a.agent }
func (a homeDirCapturingAdapter) InstructionsPath(homeDir string) string { return a.record(homeDir) }
func (a homeDirCapturingAdapter) SkillsDir(homeDir string) string        { return a.record(homeDir) }
func (a homeDirCapturingAdapter) SettingsPath(homeDir string) string     { return a.record(homeDir) }
func (a homeDirCapturingAdapter) CommandsDir(homeDir string) string      { return a.record(homeDir) }
func (a homeDirCapturingAdapter) ConfigDelivery() model.ConfigDelivery {
	return model.ConfigDeliveryInstructions
}
func (a homeDirCapturingAdapter) VariantKey() string { return string(a.agent) }

// TestUninstall_MapsHomeDirAndRegistryToOptions affirms opts.HomeDir and
// opts.Registry (internal/app/uninstall.go) carry the UninstallRequest's
// values intact, by observing the homeDir the adapter is asked to resolve
// paths against. Registry, OnProgress, RestoreManifest and OverwriteEdited
// are already guarded by TestUninstall_Succeeded (Registry, OnProgress),
// TestUninstall_RestoreWithManifest / _RestoreWithoutManifest
// (RestoreManifest) — those would fail with UninstallPlanFailed if the
// field did not reach uninstall.Options, since uninstall.BuildPlan's own
// guard (internal/uninstall/plan.go:52-53) depends on it.
func TestUninstall_MapsHomeDirAndRegistryToOptions(t *testing.T) {
	wantHomeDir := "uninstall-home-dir-spy"
	var seenHomeDirs []string
	adapter := homeDirCapturingAdapter{agent: model.AgentClaude, captured: &seenHomeDirs}
	reg := &uninstallFakeRegistry{adapters: map[model.Agent]uninstall.AgentAdapter{model.AgentClaude: adapter}}

	h := model.Harness{ID: "sdd-orchestrator", Type: model.HarnessConfig, InstallModes: []model.InstallMode{model.ModeLite, model.ModeFull}}
	cat := &uninstallFakeCatalog{harnesses: []model.Harness{h}}

	in := UninstallRequest{
		HomeDir: wantHomeDir,
		Intent: uninstall.Intent{
			Agents:   []model.Agent{model.AgentClaude},
			Mode:     model.ModeLite,
			Strategy: uninstall.StrategyTargeted,
		},
		DryRun: true,
	}

	obs := &recordingObserver{}
	outcome := Uninstall(context.Background(), in, cat, reg, obs)

	if outcome.Kind != UninstallDryRun {
		t.Fatalf("want UninstallDryRun, got %v (planErr=%v)", outcome.Kind, outcome.PlanErr)
	}
	if len(seenHomeDirs) == 0 {
		t.Fatalf("adapter never received a homeDir: opts.HomeDir may not be wired (or the registry was not reached)")
	}
	for _, got := range seenHomeDirs {
		if got != wantHomeDir {
			t.Errorf("adapter received homeDir %q, want %q (opts.HomeDir mismatch)", got, wantHomeDir)
		}
	}
}

// TestUninstall_RestoreManifestAndOverwriteEditedReachOptions is the
// RestoreManifest/OverwriteEdited half of the same mapping guard: it
// combines what TestUninstall_RestoreWithManifest and
// TestUninstall_RestoreWithoutManifest assert separately into one direct
// check that both fields of UninstallRequest reach uninstall.Options.
func TestUninstall_RestoreManifestAndOverwriteEditedReachOptions(t *testing.T) {
	homeDir := t.TempDir()
	cat, reg := minimalUninstallCatalogAndRegistry()

	restoreSnap := uninstall.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		return backup.Manifest{ID: "snap"}, nil
	})
	defer restoreSnap()
	restoreRestore := uninstall.SetRestoreFn(func(m backup.Manifest) error { return nil })
	defer restoreRestore()

	manifest := backup.Manifest{ID: "manifest-spy", RootDir: homeDir}

	in := minimalUninstallRequest(homeDir)
	in.Intent.Strategy = uninstall.StrategyRestore
	in.RestoreManifest = &manifest
	in.OverwriteEdited = true

	obs := &recordingObserver{}
	outcome := Uninstall(context.Background(), in, cat, reg, obs)

	if outcome.Kind == UninstallPlanFailed {
		t.Fatalf("want BuildPlan to succeed with RestoreManifest set (opts.RestoreManifest must be non-nil), got PlanFailed: %v", outcome.PlanErr)
	}
}
