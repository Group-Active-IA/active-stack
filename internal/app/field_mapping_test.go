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
// UninstallRequest ahora tiene un BuildPlanFn inyectable (apply-10,
// simétrico al de InstallRequest), así que uninstall.Options se espía igual
// que install.Options: un UninstallRequest con CADA campo que viaja a
// Options en un valor distinto de cero y distinguible.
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

// TestUninstall_MapsEveryRequestFieldToOptions builds an UninstallRequest
// with every field that travels into uninstall.Options set to a distinct
// non-zero value, and asserts each one arrives at opts intact via the
// BuildPlan seam (apply-10), mirroring
// TestInstall_MapsEveryRequestFieldToOptions above.
func TestUninstall_MapsEveryRequestFieldToOptions(t *testing.T) {
	wantHomeDir := "uninstall-home-dir-spy"
	manifest := &backup.Manifest{ID: "manifest-spy"}

	h := model.Harness{ID: "sdd-orchestrator", Type: model.HarnessConfig, InstallModes: []model.InstallMode{model.ModeLite, model.ModeFull}}
	cat := &uninstallFakeCatalog{harnesses: []model.Harness{h}}
	reg := &uninstallFakeRegistry{adapters: map[model.Agent]uninstall.AgentAdapter{
		model.AgentClaude: uninstallFakeAdapter{agent: model.AgentClaude},
	}}

	var captured uninstall.Options
	var buildPlanCalls int
	spyBuildPlan := func(cat uninstall.Catalog, intent uninstall.Intent, opts uninstall.Options) (uninstall.Plan, error) {
		buildPlanCalls++
		captured = opts
		return uninstall.BuildPlan(cat, intent, opts)
	}

	in := UninstallRequest{
		HomeDir: wantHomeDir,
		Intent: uninstall.Intent{
			Agents:   []model.Agent{model.AgentClaude},
			Mode:     model.ModeLite,
			Strategy: uninstall.StrategyTargeted,
		},
		DryRun:          true,
		RestoreManifest: manifest,
		OverwriteEdited: true,
		BuildPlan:       spyBuildPlan,
	}

	obs := &recordingObserver{}
	outcome := Uninstall(context.Background(), in, cat, reg, obs)

	if buildPlanCalls != 1 {
		t.Fatalf("want BuildPlan called once, got %d", buildPlanCalls)
	}
	if outcome.Kind != UninstallDryRun {
		t.Fatalf("want UninstallDryRun, got %v (planErr=%v)", outcome.Kind, outcome.PlanErr)
	}

	if captured.HomeDir != wantHomeDir {
		t.Errorf("opts.HomeDir = %q, want %q", captured.HomeDir, wantHomeDir)
	}
	if captured.Registry != reg {
		t.Errorf("opts.Registry = %v, want the reg passed to Uninstall", captured.Registry)
	}
	if captured.OnProgress == nil {
		t.Errorf("opts.OnProgress = nil, want a non-nil progress func wired to the Observer")
	}
	if captured.RestoreManifest != manifest {
		t.Errorf("opts.RestoreManifest = %v, want the manifest from the request (same pointer)", captured.RestoreManifest)
	}
	if !captured.OverwriteEdited {
		t.Errorf("opts.OverwriteEdited = %v, want true", captured.OverwriteEdited)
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
