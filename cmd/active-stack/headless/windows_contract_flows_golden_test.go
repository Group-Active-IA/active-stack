// Package headless (internal test) — goldens de los FLUJOS de instalacion y
// desinstalacion (change gui-capa-compartida, GUI-03, grupo 2). Complementa a
// windows_contract_golden_test.go, cuyo encabezado documenta que se normaliza,
// que no, como se regeneran los goldens y por que "detect" se fija en tres
// piezas. Se escribio contra el codigo de produccion SIN tocar.
//
// Costuras usadas (solo las que existen hoy): install.SetSnapshotCreate,
// install.SetExternalInstallFnWithDownload, install.SetSkillInstallFn,
// install.SetRestoreFn, install.SetMCPWriteFn, uninstall.SetSnapshotCreate,
// uninstall.SetMarkerRemovalFn, uninstall.SetStalePurgeFn, uninstall.SetRestoreFn,
// SetDetectDepsForFn y NoSelfInstall (runtime.GOOS entra en el perfil y los
// pasos de autoinstalacion difieren por plataforma; los flujos los desactivan).
// No se agrego ninguna costura de reloj: el timestamp se enmascara.
package headless

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	extinstaller "github.com/Group-Active-IA/active-stack/internal/harness/external"
	skillinstaller "github.com/Group-Active-IA/active-stack/internal/harness/skill"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/system"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
)

// ── Escenarios de instalacion ────────────────────────────────────────────────

type contractInstallScenario struct {
	name string
	// catalogo y modo
	harnesses []model.Harness
	mode      model.InstallMode
	// registro: por defecto claude; noAdapter lo deja sin adaptadores.
	noAdapter bool
	dryRun    bool
	// guarda de dependencias
	missingDep bool
	// externos: id que falla; emite descargas si hay observador.
	failExternalID string
	// skills: todos los best-effort fallan (degradado); un skill NO best-effort que falle aborta.
	skillFails bool
	// reversion: error de restore (nil = reversion exitosa).
	restoreErr error
	// OnSuccess
	onSuccessErr error
}

type contractInstallRecord struct {
	externalCalls  []string
	snapshotCalls  int
	downloadNilFor map[string]bool // id del arnes -> el falso recibio downloadFn == nil
	onSuccessCalls int
}

func contractExternal(id string) model.Harness {
	return model.Harness{ID: id, Name: id, Type: model.HarnessExternal, External: &model.External{Method: "npm"},
		InstallModes: []model.InstallMode{model.ModeLite, model.ModeFull}}
}

func contractBestEffortSkill(id string) model.Harness {
	return model.Harness{ID: id, Name: id, Type: model.HarnessSkill, BestEffort: true,
		Source:       &model.Source{Repo: "owner/missing-repo", Method: "clone"},
		InstallModes: []model.InstallMode{model.ModeFull}}
}

// installContractSeams instala los falsos del escenario y devuelve el registro
// de llamadas. Restaura todo al terminar la prueba.
func installContractSeams(t *testing.T, sc contractInstallScenario) *contractInstallRecord {
	t.Helper()
	rec := &contractInstallRecord{downloadNilFor: map[string]bool{}}

	t.Cleanup(install.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		rec.snapshotCalls++
		return backup.Manifest{ID: "snap", RootDir: dir}, nil
	}))
	t.Cleanup(install.SetRestoreFn(func(backup.Manifest) error { return sc.restoreErr }))
	t.Cleanup(install.SetExternalInstallFnWithDownload(func(
		_ context.Context, h model.Harness, _ system.PlatformProfile, _ []extinstaller.AgentAdapter, _ string,
		downloadFn extinstaller.DownloadEventFunc,
	) (extinstaller.Result, error) {
		rec.externalCalls = append(rec.externalCalls, h.ID)
		rec.downloadNilFor[h.ID] = downloadFn == nil
		if downloadFn != nil {
			url := "https://example.invalid/" + h.ID + ".tar.gz"
			downloadFn(extinstaller.DownloadEvent{Type: extinstaller.DownloadStarted, URL: url, Message: "starting <download> & unpack"})
			downloadFn(extinstaller.DownloadEvent{Type: extinstaller.DownloadProgress, URL: url, Message: "50%"})
			downloadFn(extinstaller.DownloadEvent{Type: extinstaller.DownloadFinished, URL: url, Message: "done"})
		}
		if h.ID == sc.failExternalID {
			return extinstaller.Result{}, errors.New("install failed")
		}
		return extinstaller.Result{}, nil
	}))
	t.Cleanup(install.SetSkillInstallFn(func(
		_ interface{}, _ fs.FS, _ context.Context, h model.Harness, _ []skillinstaller.AgentAdapter, _, _ string,
	) ([]skillinstaller.Result, error) {
		if sc.skillFails {
			return nil, errors.New("source.path not found")
		}
		return nil, nil
	}))
	report := func(_ context.Context, deps []system.Dependency) system.DependencyReport {
		// Reporte FIJO, independiente del sistema operativo: la guarda decide
		// con MissingRequired, y el texto que se imprime sale de aca.
		fixed := []system.Dependency{
			{Name: "node", Required: true, Installed: !sc.missingDep, Version: "20.0.0", InstallHint: "Install Node.js from https://nodejs.org"},
			{Name: "npm", Required: true, Installed: !sc.missingDep, Version: "10.0.0", InstallHint: "npm ships with Node.js"},
		}
		r := system.DependencyReport{Dependencies: fixed, AllPresent: !sc.missingDep}
		if sc.missingDep {
			r.MissingRequired = []string{"node", "npm"}
		}
		return r
	}
	t.Cleanup(SetDetectDepsForFn(report))
	return rec
}

func (sc contractInstallScenario) params(home string) ParsedFlags {
	return ParsedFlags{
		Yes:           true,
		DryRun:        sc.dryRun,
		HomeDir:       home,
		NoSelfInstall: true,
		Lang:          i18n.LangEN,
		Intent:        install.Intent{Agents: []model.Agent{model.AgentClaude}, Mode: sc.mode},
	}
}

func (sc contractInstallScenario) registry() install.Registry {
	if sc.noAdapter {
		return contractRegistryFor()
	}
	return contractRegistryFor(model.AgentClaude)
}

var contractInstallScenarios = []contractInstallScenario{
	{
		name:      "success_download_degraded",
		harnesses: []model.Harness{contractExternal("ext-ok"), contractBestEffortSkill("best-effort-h")},
		mode:      model.ModeFull, skillFails: true,
	},
	{
		name:      "success_clean",
		harnesses: []model.Harness{contractExternal("ext-ok")},
		mode:      model.ModeLite,
	},
	{
		name:      "dry_run",
		harnesses: []model.Harness{contractExternal("ext-ok"), contractBestEffortSkill("best-effort-h")},
		mode:      model.ModeFull, dryRun: true,
	},
	{
		name:      "guard_aborts",
		harnesses: []model.Harness{contractExternal("ext-ok")},
		mode:      model.ModeLite, missingDep: true,
	},
	{
		name:      "step_failure_rollback_ok",
		harnesses: []model.Harness{contractExternal("ext-a-ok"), contractExternal("ext-z-fail")},
		mode:      model.ModeLite, failExternalID: "ext-z-fail",
	},
	{
		name:      "step_failure_rollback_failed",
		harnesses: []model.Harness{contractExternal("ext-a-ok"), contractExternal("ext-z-fail")},
		mode:      model.ModeLite, failExternalID: "ext-z-fail", restoreErr: errors.New("restore broke"),
	},
	{
		name:      "plan_fails_without_adapter",
		harnesses: []model.Harness{contractExternal("ext-ok")},
		mode:      model.ModeLite, noAdapter: true,
	},
	{
		name:      "on_success_fails",
		harnesses: []model.Harness{contractExternal("ext-ok")},
		mode:      model.ModeLite, onSuccessErr: errors.New("cannot save selection"),
	},
}

func TestContractWindowsInstallFlow(t *testing.T) {
	for _, sc := range contractInstallScenarios {
		langs := []i18n.Lang{i18n.LangEN}
		if sc.name == "success_download_degraded" || sc.name == "step_failure_rollback_ok" {
			langs = append(langs, i18n.LangES)
		}
		for _, lang := range langs {
			t.Run(sc.name+"_"+string(lang), func(t *testing.T) {
				rec := installContractSeams(t, sc)
				home := t.TempDir()
				params := sc.params(home)
				params.Lang = lang
				if sc.onSuccessErr != nil {
					params.OnSuccess = func(install.Intent) error { rec.onSuccessCalls++; return sc.onSuccessErr }
				} else {
					params.OnSuccess = func(install.Intent) error { rec.onSuccessCalls++; return nil }
				}
				var out bytes.Buffer
				code := RunWindowsInstall(params, &contractCatalog{harnesses: sc.harnesses}, sc.registry(), &out)
				wantCode := 0
				switch sc.name {
				case "guard_aborts", "step_failure_rollback_ok", "step_failure_rollback_failed", "plan_fails_without_adapter", "on_success_fails":
					wantCode = 1
				}
				if code != wantCode {
					t.Fatalf("exit = %d, want %d; out:\n%s", code, wantCode, out.String())
				}
				checkContractOnSuccess(t, sc, rec)
				assertContractGolden(t, "install_windows_"+sc.name+"_"+string(lang), contractPaths{home: home}.normalize(out.String()))
			})
		}
	}
}

// checkContractOnSuccess afirma cuando se llama OnSuccess: solo tras un exito
// de la ejecucion (nunca ante fallo, guarda, plan fallido ni --dry-run).
func checkContractOnSuccess(t *testing.T, sc contractInstallScenario, rec *contractInstallRecord) {
	t.Helper()
	want := 0
	switch sc.name {
	case "success_download_degraded", "success_clean", "on_success_fails":
		want = 1
	}
	if rec.onSuccessCalls != want {
		t.Errorf("OnSuccess calls = %d, want %d", rec.onSuccessCalls, want)
	}
}

func TestContractHeadlessInstallText(t *testing.T) {
	for _, sc := range contractInstallScenarios {
		t.Run(sc.name, func(t *testing.T) {
			rec := installContractSeams(t, sc)
			home := t.TempDir()
			params := sc.params(home)
			params.OnSuccess = func(install.Intent) error {
				rec.onSuccessCalls++
				return sc.onSuccessErr
			}
			var out bytes.Buffer
			code := RunHeadless(params, &contractCatalog{harnesses: sc.harnesses}, sc.registry(), &out)
			wantCode := 0
			switch sc.name {
			case "guard_aborts", "step_failure_rollback_ok", "step_failure_rollback_failed", "plan_fails_without_adapter", "on_success_fails":
				wantCode = 1
			}
			if code != wantCode {
				t.Fatalf("exit = %d, want %d; out:\n%s", code, wantCode, out.String())
			}
			checkContractOnSuccess(t, sc, rec)
			// En la terminal DownloadEventFn es nil: el falso debe recibir un downloadFn nulo.
			for id, wasNil := range rec.downloadNilFor {
				if !wasNil {
					t.Errorf("external %q received a non-nil download callback although DownloadEventFn == nil", id)
				}
			}
			assertContractGolden(t, "install_text_"+sc.name, contractPaths{home: home}.normalize(out.String()))
		})
	}
}

// TestContractHeadlessInstallDownloadCallbackIsNilWithoutObserver fija el caso
// del plan 2.2: un arnes externo cuyo falso invoca la devolucion de descarga
// con DownloadEventFn == nil no debe fallar. El falso recibe una devolucion
// NULA (el motor solo la entrega cuando hay observador) y la invoca solo si no
// lo es; si la invocara a ciegas, la instalacion paniquearia.
func TestContractHeadlessInstallDownloadCallbackIsNilWithoutObserver(t *testing.T) {
	sc := contractInstallScenario{name: "download_nil", harnesses: []model.Harness{contractExternal("ext-ok")}, mode: model.ModeLite}
	rec := installContractSeams(t, sc)
	params := sc.params(t.TempDir())
	if params.DownloadEventFn != nil {
		t.Fatal("precondition: DownloadEventFn must be nil")
	}
	var out bytes.Buffer
	if code := RunHeadless(params, &contractCatalog{harnesses: sc.harnesses}, sc.registry(), &out); code != 0 {
		t.Fatalf("exit = %d; out:\n%s", code, out.String())
	}
	if wasNil, ok := rec.downloadNilFor["ext-ok"]; !ok || !wasNil {
		t.Errorf("download callback nil = %v (called=%v), want nil", wasNil, ok)
	}
	// Con observador (contrato de Windows) la devolucion NO es nula.
	rec2 := installContractSeams(t, sc)
	p2 := sc.params(t.TempDir())
	p2.DownloadEventFn = func(install.DownloadEvent) {}
	out.Reset()
	if code := RunHeadless(p2, &contractCatalog{harnesses: sc.harnesses}, sc.registry(), &out); code != 0 {
		t.Fatalf("exit = %d; out:\n%s", code, out.String())
	}
	if rec2.downloadNilFor["ext-ok"] {
		t.Error("with DownloadEventFn set the external installer must receive a non-nil download callback")
	}
}

// TestContractHeadlessOnSuccessSeesVerifyAndDegradedBlocks fija el orden de
// OnSuccess (design D4): corre DESPUES de imprimir el reporte de verify y el
// resumen de degradados, y ve ese texto ya escrito en el buffer.
func TestContractHeadlessOnSuccessSeesVerifyAndDegradedBlocks(t *testing.T) {
	sc := contractInstallScenarios[0] // success_download_degraded
	installContractSeams(t, sc)
	home := t.TempDir()
	params := sc.params(home)
	var out bytes.Buffer
	var seen string
	params.OnSuccess = func(install.Intent) error {
		seen = out.String()
		return nil
	}
	if code := RunHeadless(params, &contractCatalog{harnesses: sc.harnesses}, sc.registry(), &out); code != 0 {
		t.Fatalf("exit = %d; out:\n%s", code, out.String())
	}
	if !strings.Contains(seen, "Degraded (best-effort) harnesses:") {
		t.Errorf("OnSuccess must see the degraded summary already written; saw:\n%s", seen)
	}
	assertContractGolden(t, "install_text_on_success_sees_buffer", contractPaths{home: home}.normalize(seen))
	if seen != out.String() {
		t.Errorf("nothing may be printed after OnSuccess on a successful run (OnSuccess saw %d bytes, final output %d)", len(seen), out.Len())
	}
}

// ── Starters ─────────────────────────────────────────────────────────────────

func TestContractWindowsStartersInstallFlow(t *testing.T) {
	cases := []struct {
		name     string
		starter  string
		dryRun   bool
		wantCode int
	}{
		{"success", "alpha", false, 0},
		{"dry_run", "alpha", true, 0},
		{"unknown_starter", "does-not-exist", false, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc := contractInstallScenario{name: "starter", mode: model.ModeLite}
			installContractSeams(t, sc)
			t.Cleanup(install.SetMCPWriteFn(func(model.MCP, string, model.MCPStrategy) error { return nil }))
			// BuildStarterInstallParams no fija NoSelfInstall: el plan incluye el paso self-install.
			// Se lo hace determinista y sin efectos (no depende del nombre del binario de prueba
			// ni copia nada al PATH real): la ruta del ejecutable no se puede resolver.
			t.Cleanup(install.SetExecPathFn(func() (string, error) { return "", errors.New("exec path unavailable") }))
			project := t.TempDir()
			flags := ParsedStarterAddFlags{
				StarterID: tc.starter, ProjectPath: project, DryRun: tc.dryRun, Yes: true,
				Agents: []model.Agent{model.AgentClaude}, Lang: i18n.LangEN,
			}
			var out bytes.Buffer
			code := RunWindowsStartersInstall(flags, contractStarters(), contractRegistryFor(model.AgentClaude), nil, &out)
			if code != tc.wantCode {
				t.Fatalf("exit = %d, want %d; out:\n%s", code, tc.wantCode, out.String())
			}
			assertContractGolden(t, "starters_install_"+tc.name, contractPaths{project: project}.normalize(out.String()))
		})
	}
}

// ── Desinstalacion ───────────────────────────────────────────────────────────

type contractUninstallAdapter struct{ agent model.Agent }

func (a contractUninstallAdapter) Agent() model.Agent { return a.agent }
func (a contractUninstallAdapter) InstructionsPath(homeDir string) string {
	return homeDir + "/CLAUDE.md"
}
func (a contractUninstallAdapter) SkillsDir(homeDir string) string { return homeDir + "/skills" }
func (a contractUninstallAdapter) SettingsPath(homeDir string) string {
	return homeDir + "/settings.json"
}
func (a contractUninstallAdapter) ConfigDelivery() model.ConfigDelivery {
	return model.ConfigDeliveryInstructions
}
func (a contractUninstallAdapter) CommandsDir(homeDir string) string { return homeDir + "/commands" }
func (a contractUninstallAdapter) VariantKey() string                { return string(a.agent) }

type contractUninstallRegistry struct {
	adapters map[model.Agent]uninstall.AgentAdapter
}

func (r *contractUninstallRegistry) Get(agent model.Agent) (uninstall.AgentAdapter, bool) {
	a, ok := r.adapters[agent]
	return a, ok
}

func contractUninstallRegistryFor(agents ...model.Agent) *contractUninstallRegistry {
	r := &contractUninstallRegistry{adapters: map[model.Agent]uninstall.AgentAdapter{}}
	for _, a := range agents {
		r.adapters[a] = contractUninstallAdapter{agent: a}
	}
	return r
}

func contractUninstallCatalog() *contractCatalog {
	modes := []model.InstallMode{model.ModeLite, model.ModeFull}
	// Dos arneses: si el segundo falla, el primero (ya removido) se revierte.
	return &contractCatalog{harnesses: []model.Harness{
		{ID: "sdd-orchestrator", Type: model.HarnessConfig, InstallModes: modes},
		{ID: "engram", Type: model.HarnessConfig, InstallModes: modes},
	}}
}

type contractUninstallScenario struct {
	name string
	// dry-run
	dryRun bool
	// agente sin adaptador -> el plan falla
	noAdapter bool
	// el paso de remocion falla durante la ejecucion
	stepFails bool
	// reversion
	restoreErr error
	// OnSuccess
	onSuccessErr error
	strategy     uninstall.Strategy
}

type contractUninstallRecord struct {
	snapshotCalls  int
	markerCalls    int
	onSuccessCalls int
}

func installContractUninstallSeams(t *testing.T, sc contractUninstallScenario) *contractUninstallRecord {
	t.Helper()
	rec := &contractUninstallRecord{}
	t.Cleanup(uninstall.SetSnapshotCreate(func(dir string, paths []string) (backup.Manifest, error) {
		rec.snapshotCalls++
		return backup.Manifest{ID: "snap", RootDir: dir}, nil
	}))
	t.Cleanup(uninstall.SetMarkerRemovalFn(func(path, sectionID string) error {
		rec.markerCalls++
		if sc.stepFails && rec.markerCalls == 2 { // falla la segunda remocion
			return errors.New("simulated marker removal failure")
		}
		return nil
	}))
	t.Cleanup(uninstall.SetStalePurgeFn(func(string) error { return nil }))
	t.Cleanup(uninstall.SetRestoreFn(func(backup.Manifest) error { return sc.restoreErr }))
	return rec
}

func (sc contractUninstallScenario) registry() uninstall.Registry {
	if sc.noAdapter {
		return contractUninstallRegistryFor()
	}
	return contractUninstallRegistryFor(model.AgentClaude)
}

func (sc contractUninstallScenario) intent() uninstall.Intent {
	strategy := sc.strategy
	if strategy == "" {
		strategy = uninstall.StrategyTargeted
	}
	return uninstall.Intent{Agents: []model.Agent{model.AgentClaude}, Mode: model.ModeLite, Strategy: strategy}
}

func (sc contractUninstallScenario) wantCode() int {
	if sc.noAdapter || sc.stepFails || sc.onSuccessErr != nil {
		return 1
	}
	return 0
}

var contractUninstallScenarios = []contractUninstallScenario{
	{name: "success"},
	{name: "dry_run", dryRun: true},
	{name: "plan_fails_without_adapter", noAdapter: true},
	{name: "step_failure_rollback_ok", stepFails: true},
	{name: "step_failure_rollback_failed", stepFails: true, restoreErr: errors.New("restore broke")},
	{name: "on_success_fails", onSuccessErr: errors.New("cannot update state")},
}

func (sc contractUninstallScenario) checkOnSuccess(t *testing.T, rec *contractUninstallRecord) {
	t.Helper()
	want := 0
	if sc.name == "success" || sc.name == "on_success_fails" {
		want = 1
	}
	if rec.onSuccessCalls != want {
		t.Errorf("OnSuccess calls = %d, want %d", rec.onSuccessCalls, want)
	}
}

func TestContractHeadlessUninstallText(t *testing.T) {
	for _, sc := range contractUninstallScenarios {
		t.Run(sc.name, func(t *testing.T) {
			rec := installContractUninstallSeams(t, sc)
			home := t.TempDir()
			params := ParsedUninstallFlags{
				Yes: true, DryRun: sc.dryRun, HomeDir: home, Lang: i18n.LangEN, Intent: sc.intent(),
				OnSuccess: func(uninstall.Intent) error { rec.onSuccessCalls++; return sc.onSuccessErr },
			}
			var out bytes.Buffer
			code := RunHeadlessUninstall(params, contractUninstallCatalog(), sc.registry(), &out)
			if code != sc.wantCode() {
				t.Fatalf("exit = %d, want %d; out:\n%s", code, sc.wantCode(), out.String())
			}
			sc.checkOnSuccess(t, rec)
			assertContractGolden(t, "uninstall_text_"+sc.name, contractPaths{home: home}.normalize(out.String()))
		})
	}
}

func TestContractWindowsUninstallFlow(t *testing.T) {
	for _, sc := range contractUninstallScenarios {
		t.Run(sc.name, func(t *testing.T) {
			rec := installContractUninstallSeams(t, sc)
			home := t.TempDir()
			params := ParsedUninstallFlags{
				Yes: true, DryRun: sc.dryRun, HomeDir: home, Lang: i18n.LangEN, Intent: sc.intent(),
				OnSuccess: func(uninstall.Intent) error { rec.onSuccessCalls++; return sc.onSuccessErr },
			}
			var out bytes.Buffer
			code := RunWindowsUninstall(params, contractUninstallCatalog(), sc.registry(), &out)
			if code != sc.wantCode() {
				t.Fatalf("exit = %d, want %d; out:\n%s", code, sc.wantCode(), out.String())
			}
			sc.checkOnSuccess(t, rec)
			assertContractGolden(t, "uninstall_windows_"+sc.name, contractPaths{home: home}.normalize(out.String()))
		})
	}
	t.Run("empty_strategy_defaults_to_targeted_es", func(t *testing.T) {
		rec := installContractUninstallSeams(t, contractUninstallScenario{})
		home := t.TempDir()
		params := ParsedUninstallFlags{
			Yes: true, HomeDir: home, Lang: i18n.LangES,
			Intent: uninstall.Intent{Agents: []model.Agent{model.AgentClaude}, Mode: model.ModeLite},
		}
		var out bytes.Buffer
		if code := RunWindowsUninstall(params, contractUninstallCatalog(), contractUninstallRegistryFor(model.AgentClaude), &out); code != 0 {
			t.Fatalf("exit = %d; out:\n%s", code, out.String())
		}
		if rec.markerCalls == 0 {
			t.Error("the default (targeted) strategy must reach the removal step")
		}
		assertContractGolden(t, "uninstall_windows_empty_strategy_es", contractPaths{home: home}.normalize(out.String()))
	})
}

// ── 2.5 restore por Windows ──────────────────────────────────────────────────

// TestContractWindowsUninstallRestoreStrategyFails fija el comportamiento ACTUAL
// de `windows uninstall --strategy restore`: la ruta de Windows NO lee
// --restore-manifest (windows.go:351-355), el plan falla en
// internal/uninstall/plan.go:52-53 ("StrategyRestore requires RestoreManifest")
// y el flujo termina con step_failed (fase uninstall) y uninstall_finished
// success:false. Es un defecto conocido que se deriva a un change propio en
// `main` (decision del responsable, 2026-11-30); ese change actualizara este
// golden. Esta prueba falla si alguien cablea el manifiesto en la ruta de Windows.
func TestContractWindowsUninstallRestoreStrategyFails(t *testing.T) {
	validManifest := func(t *testing.T, home string) string {
		m := backup.Manifest{ID: "install", RootDir: filepath.Join(home, ".active-stack", "backups", "install"), Source: backup.BackupSourceInstall}
		path := filepath.Join(m.RootDir, backup.ManifestFilename)
		if err := backup.WriteManifest(path, m); err != nil {
			t.Fatal(err)
		}
		return path
	}
	for _, withManifest := range []bool{true, false} {
		name := "without_manifest"
		if withManifest {
			name = "with_valid_manifest_ignored"
		}
		t.Run(name, func(t *testing.T) {
			rec := installContractUninstallSeams(t, contractUninstallScenario{})
			home := t.TempDir()
			args := []string{"--yes", "--home", home, "--agent", "claude", "--mode", "lite", "--strategy", "restore"}
			if withManifest {
				args = append(args, "--restore-manifest", validManifest(t, home))
			}
			params, err := ParseUninstallFlags(args)
			if err != nil {
				t.Fatalf("ParseUninstallFlags: %v", err)
			}
			if withManifest && params.RestoreManifestPath == "" {
				t.Fatal("precondition: the parser must keep the manifest path")
			}
			params.OnSuccess = func(uninstall.Intent) error { rec.onSuccessCalls++; return nil }
			var out bytes.Buffer
			code := RunWindowsUninstall(params, contractUninstallCatalog(), contractUninstallRegistryFor(model.AgentClaude), &out)
			if code != 1 {
				t.Fatalf("exit = %d, want 1; out:\n%s", code, out.String())
			}
			if rec.onSuccessCalls != 0 || rec.snapshotCalls != 0 {
				t.Errorf("the plan must fail before any step: onSuccess=%d snapshot=%d", rec.onSuccessCalls, rec.snapshotCalls)
			}
			got := contractPaths{home: home}.normalize(out.String())
			if !strings.Contains(got, `"type":"step_failed","phase":"uninstall"`) || !strings.Contains(got, `"type":"uninstall_finished","phase":"uninstall"`) || strings.Contains(got, `"success":true`) {
				t.Errorf("expected step_failed + uninstall_finished(success:false):\n%s", got)
			}
			assertContractGolden(t, "uninstall_windows_restore_"+name, got)
		})
	}
}

// TestContractHeadlessUninstallRestore cubre la ruta de terminal: lee el
// manifiesto y lo pasa al plan (dry-run, sin ejecutar), con manifiesto
// ilegible ("error: read manifest") y sin ruta (el plan falla).
func TestContractHeadlessUninstallRestore(t *testing.T) {
	restoreParams := func(home, manifestPath string, dry bool) ParsedUninstallFlags {
		return ParsedUninstallFlags{
			Yes: true, DryRun: dry, HomeDir: home, RestoreManifestPath: manifestPath, Lang: i18n.LangEN,
			Intent: uninstall.Intent{Agents: []model.Agent{model.AgentClaude}, Mode: model.ModeLite, Strategy: uninstall.StrategyRestore},
		}
	}
	t.Run("valid_manifest_dry_run", func(t *testing.T) {
		rec := installContractUninstallSeams(t, contractUninstallScenario{})
		home := t.TempDir()
		m := backup.Manifest{ID: "install", RootDir: filepath.Join(home, ".active-stack", "backups", "install"), Source: backup.BackupSourceInstall}
		path := filepath.Join(m.RootDir, backup.ManifestFilename)
		if err := backup.WriteManifest(path, m); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if code := RunHeadlessUninstall(restoreParams(home, path, true), contractUninstallCatalog(), contractUninstallRegistryFor(model.AgentClaude), &out); code != 0 {
			t.Fatalf("exit = %d; out:\n%s", code, out.String())
		}
		if rec.snapshotCalls != 0 {
			t.Error("dry-run must not execute any step")
		}
		assertContractGolden(t, "uninstall_text_restore_valid_manifest_dry_run", contractPaths{home: home}.normalize(out.String()))
	})
	t.Run("valid_manifest_executes", func(t *testing.T) {
		rec := installContractUninstallSeams(t, contractUninstallScenario{})
		home := t.TempDir()
		m := backup.Manifest{ID: "install", RootDir: filepath.Join(home, ".active-stack", "backups", "install"), Source: backup.BackupSourceInstall}
		path := filepath.Join(m.RootDir, backup.ManifestFilename)
		if err := backup.WriteManifest(path, m); err != nil {
			t.Fatal(err)
		}
		params := restoreParams(home, path, false)
		params.OnSuccess = func(uninstall.Intent) error { rec.onSuccessCalls++; return nil }
		var out bytes.Buffer
		if code := RunHeadlessUninstall(params, contractUninstallCatalog(), contractUninstallRegistryFor(model.AgentClaude), &out); code != 0 {
			t.Fatalf("exit = %d; out:\n%s", code, out.String())
		}
		if rec.onSuccessCalls != 1 {
			t.Errorf("OnSuccess calls = %d, want 1", rec.onSuccessCalls)
		}
		assertContractGolden(t, "uninstall_text_restore_valid_manifest_executes", contractPaths{home: home}.normalize(out.String()))
	})
	t.Run("unreadable_manifest", func(t *testing.T) {
		installContractUninstallSeams(t, contractUninstallScenario{})
		home := t.TempDir()
		path := filepath.Join(home, "bad-manifest.json")
		mustWrite(t, path, "{")
		var out bytes.Buffer
		if code := RunHeadlessUninstall(restoreParams(home, path, false), contractUninstallCatalog(), contractUninstallRegistryFor(model.AgentClaude), &out); code != 1 {
			t.Fatalf("exit = %d, want 1; out:\n%s", code, out.String())
		}
		assertContractGolden(t, "uninstall_text_restore_unreadable_manifest", contractPaths{home: home}.normalize(out.String()))
	})
	t.Run("missing_manifest_path", func(t *testing.T) {
		installContractUninstallSeams(t, contractUninstallScenario{})
		home := t.TempDir()
		var out bytes.Buffer
		if code := RunHeadlessUninstall(restoreParams(home, "", false), contractUninstallCatalog(), contractUninstallRegistryFor(model.AgentClaude), &out); code != 1 {
			t.Fatalf("exit = %d, want 1; out:\n%s", code, out.String())
		}
		assertContractGolden(t, "uninstall_text_restore_missing_manifest_path", contractPaths{home: home}.normalize(out.String()))
	})
}

// ── 2.6 seguridad ALTO-adyacente ─────────────────────────────────────────────

// contractTree devuelve una huella ordenada del arbol de archivos (ruta
// relativa, tamano y sha256) para comparar antes y despues.
func contractTree(t *testing.T, root string) []string {
	t.Helper()
	var lines []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			lines = append(lines, "d "+filepath.ToSlash(rel))
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		h := sha256.New()
		n, err := io.Copy(h, f)
		if err != nil {
			return err
		}
		lines = append(lines, fmt.Sprintf("f %s %d %x", filepath.ToSlash(rel), n, h.Sum(nil)))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(lines)
	return lines
}

func seedContractHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	mustWrite(t, filepath.Join(home, ".claude", "settings.json"), `{"keep":true}`)
	mustWrite(t, filepath.Join(home, "CLAUDE.md"), "# user instructions\n")
	return home
}

func TestContractSafetyDryRunDoesNotChangeTheTree(t *testing.T) {
	t.Run("install_text", func(t *testing.T) {
		sc := contractInstallScenarios[2] // dry_run
		rec := installContractSeams(t, sc)
		home := seedContractHome(t)
		before := contractTree(t, home)
		params := sc.params(home)
		params.OnSuccess = func(install.Intent) error { rec.onSuccessCalls++; return nil }
		var out bytes.Buffer
		if code := RunHeadless(params, &contractCatalog{harnesses: sc.harnesses}, sc.registry(), &out); code != 0 {
			t.Fatalf("exit = %d; out:\n%s", code, out.String())
		}
		assertContractSafetyUnchanged(t, before, contractTree(t, home), rec)
	})
	t.Run("install_windows", func(t *testing.T) {
		sc := contractInstallScenarios[2]
		rec := installContractSeams(t, sc)
		home := seedContractHome(t)
		before := contractTree(t, home)
		params := sc.params(home)
		params.OnSuccess = func(install.Intent) error { rec.onSuccessCalls++; return nil }
		var out bytes.Buffer
		if code := RunWindowsInstall(params, &contractCatalog{harnesses: sc.harnesses}, sc.registry(), &out); code != 0 {
			t.Fatalf("exit = %d; out:\n%s", code, out.String())
		}
		assertContractSafetyUnchanged(t, before, contractTree(t, home), rec)
	})
	t.Run("uninstall_text_and_windows", func(t *testing.T) {
		sc := contractUninstallScenarios[1] // dry_run
		for _, windows := range []bool{false, true} {
			urec := installContractUninstallSeams(t, sc)
			home := seedContractHome(t)
			before := contractTree(t, home)
			params := ParsedUninstallFlags{
				Yes: true, DryRun: true, HomeDir: home, Lang: i18n.LangEN, Intent: sc.intent(),
				OnSuccess: func(uninstall.Intent) error { urec.onSuccessCalls++; return nil },
			}
			var out bytes.Buffer
			var code int
			if windows {
				code = RunWindowsUninstall(params, contractUninstallCatalog(), sc.registry(), &out)
			} else {
				code = RunHeadlessUninstall(params, contractUninstallCatalog(), sc.registry(), &out)
			}
			if code != 0 {
				t.Fatalf("windows=%v exit = %d; out:\n%s", windows, code, out.String())
			}
			if urec.snapshotCalls != 0 || urec.markerCalls != 0 || urec.onSuccessCalls != 0 {
				t.Errorf("windows=%v dry-run ran a step: snapshot=%d marker=%d onSuccess=%d", windows, urec.snapshotCalls, urec.markerCalls, urec.onSuccessCalls)
			}
			if got := contractTree(t, home); strings.Join(got, "\n") != strings.Join(before, "\n") {
				t.Errorf("windows=%v dry-run changed the file tree:\n before %v\n after  %v", windows, before, got)
			}
		}
	})
}

func assertContractSafetyUnchanged(t *testing.T, before, after []string, rec *contractInstallRecord) {
	t.Helper()
	if strings.Join(before, "\n") != strings.Join(after, "\n") {
		t.Errorf("dry-run changed the file tree:\n before %v\n after  %v", before, after)
	}
	if len(rec.externalCalls) != 0 || rec.snapshotCalls != 0 || rec.onSuccessCalls != 0 {
		t.Errorf("dry-run ran a step: externals=%v snapshot=%d onSuccess=%d", rec.externalCalls, rec.snapshotCalls, rec.onSuccessCalls)
	}
}

func TestContractSafetyGuardAbortsWithoutWriting(t *testing.T) {
	sc := contractInstallScenarios[3] // guard_aborts
	for _, windows := range []bool{false, true} {
		rec := installContractSeams(t, sc)
		home := seedContractHome(t)
		before := contractTree(t, home)
		params := sc.params(home)
		params.OnSuccess = func(install.Intent) error { rec.onSuccessCalls++; return nil }
		var out bytes.Buffer
		var code int
		if windows {
			code = RunWindowsInstall(params, &contractCatalog{harnesses: sc.harnesses}, sc.registry(), &out)
		} else {
			code = RunHeadless(params, &contractCatalog{harnesses: sc.harnesses}, sc.registry(), &out)
		}
		if code != 1 {
			t.Fatalf("windows=%v exit = %d, want 1; out:\n%s", windows, code, out.String())
		}
		assertContractSafetyUnchanged(t, before, contractTree(t, home), rec)
		if !strings.Contains(out.String(), "Installation aborted") {
			t.Errorf("windows=%v the guard must report the abort; out:\n%s", windows, out.String())
		}
	}
}

func TestContractSafetyOnSuccessOnlyAfterSuccess(t *testing.T) {
	// install: fallo con reversion (ok y fallida) y plan fallido -> 0 llamadas.
	for _, name := range []string{"step_failure_rollback_ok", "step_failure_rollback_failed", "plan_fails_without_adapter"} {
		for _, windows := range []bool{false, true} {
			var sc contractInstallScenario
			for _, s := range contractInstallScenarios {
				if s.name == name {
					sc = s
				}
			}
			rec := installContractSeams(t, sc)
			params := sc.params(t.TempDir())
			params.OnSuccess = func(install.Intent) error { rec.onSuccessCalls++; return nil }
			var out bytes.Buffer
			if windows {
				RunWindowsInstall(params, &contractCatalog{harnesses: sc.harnesses}, sc.registry(), &out)
			} else {
				RunHeadless(params, &contractCatalog{harnesses: sc.harnesses}, sc.registry(), &out)
			}
			if rec.onSuccessCalls != 0 {
				t.Errorf("%s windows=%v: OnSuccess called %d times after a failure", name, windows, rec.onSuccessCalls)
			}
		}
	}
}
