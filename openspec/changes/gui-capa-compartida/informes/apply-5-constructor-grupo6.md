# Apply 5 — constructor, grupo 6 (Instalación)

Alcance de esta tanda: tasks.md 6.1 a 6.4. La tarea 6.5 (commit final + checkpoint de Emiliano) queda
fuera, a cargo del responsable. Rama `ui03-gui-capa-compartida-UI`, base de los grupos 0-5 en
`863d3cd` (cierre del grupo 5).

## 6.1 — `app.Install`

- Nuevo `internal/app/install.go`: `InstallRequest` (sin campos de transporte; `DetectDeps`
  inyectable por solicitud, sin variable global — design.md D7), `InstallOutcomeKind`
  (`InstallSucceeded`, `InstallDryRun`, `InstallPlanFailed`, `InstallGuardAborted`,
  `InstallExecutionFailed`, `InstallOnSuccessFailed`), `InstallOutcome` (sin texto: `PlanErr`,
  `PrepareSteps`/`ApplySteps` como `[]app.StepRef`, `GuardReport`, `ExecResult`
  (`pipeline.ExecutionResult`), `Degraded`, `OnSuccessErr`) y `Install(ctx, in, cat, reg, obs)`.
- Movido literal desde `cmd/active-stack/headless/executor.go`: construcción de `install.Options`
  (con `Profile{OS: runtime.GOOS}`), `--dry-run` sin ejecutar, la guarda de dependencias con
  `selectHarnessesForGate`/`filterByAgents` (movidas como privadas de `app`), ejecución vía
  `pipeline.NewOrchestrator`+`Execute` con reversión, y `OnSuccess` llamado SOLO tras `Execute`
  exitoso.
- **Descargas (design.md D3):** `opts.OnDownload` se asigna únicamente cuando `obs` implementa
  `app.DownloadObserver` (`if do, ok := obs.(DownloadObserver); ok { opts.OnDownload = do.OnDownload }`).
  Un `Observer` plano nunca recibe un `OnDownload` no nulo.

### RED (registrado antes de implementar)

`internal/app/install_test.go` (nuevo, catálogo/registro/adaptador falsos propios del paquete,
independientes de los fakes de `headless_test`):

- `TestInstall_Succeeded`, `TestInstall_PlanFailed`, `TestInstall_DryRunDoesNotExecuteAnyStep`,
  `TestInstall_GuardAbortsBeforeWriting`, `TestInstall_ExecutionFailedDoesNotCallOnSuccess`,
  `TestInstall_OnSuccessFailed`, `TestInstall_OnDownloadOnlyWiredForDownloadObserver` — cada una
  afirma el `Kind` correspondiente.
- Salida RED real (antes de crear `install.go`): `go vet ./internal/app/...` →
  `vet.exe: internal\app\install_test.go:146:8: undefined: InstallRequest` (tras corregir dos
  errores de compilación previos del propio archivo de prueba: `invalid composite literal type
  external.MCPStrategy` en el adaptador falso — `MCPStrategy` es un `int`, no un struct — corregidos
  antes de llegar al RED real sobre el tipo bajo prueba).
- `TestInstall_DryRunDoesNotExecuteAnyStep` afirma que, ante `--dry-run`, no se crea snapshot, no se
  emite ningún evento al observador y no se llama `OnSuccess` (los tres contadores en cero).
- `TestInstall_OnDownloadOnlyWiredForDownloadObserver` corre el mismo `InstallRequest` dos veces:
  con un `Observer` plano (sin evento de descarga grabado) y con uno que implementa
  `DownloadObserver` (evento de descarga grabado), demostrando la regla.

### GREEN

```
go test ./internal/app/... -run TestInstall -v -count=1
```
→ las 7 pruebas nuevas en `PASS`. `go vet ./internal/app/...` sin salida.

## 6.2 — `headless.SetDetectDepsForFn`

No se tocó `gate_seam.go`: `detectDepsForFn` sigue siendo la variable de paquete de `headless` y
`SetDetectDepsForFn` sigue reemplazándola igual que antes. `RunHeadless` la inyecta en cada llamada
con `DetectDeps: detectDepsForFn` dentro de `app.InstallRequest` (una lectura de la variable en cada
invocación, no una copia fija en el arranque). `gate_test.go` no se editó y pasa:

```
go test ./cmd/active-stack/headless/... -run TestGate -v -count=1
```
→ las 4 pruebas (`TestGate_MissingDep_AbortsBeforePipeline`,
`TestGate_AllDepsPresent_ProceedsNormally`, `TestGate_ConfigOnlyHarness_NoDepsRequired`,
`TestGate_DryRun_DoesNotRunGate`) en `PASS`.

## 6.3 — `RunHeadless` como renderizador de texto

Reescrito `cmd/active-stack/headless/executor.go` completo (168 líneas borradas, 128 líneas de
renderizador nuevo; `selectHarnessesForGate`/`filterByAgents` se fueron a `app`, no se duplicaron).

- **Dos tipos de observador (design.md D3):** `headlessObserver` (implementa solo `app.Observer`:
  reenvía a `params.ProgressEventFn`, escribe el glifo `→ ✓ ✗ ⚠ ↩`, acumula degradados) y
  `headlessDownloadObserver` (lo envuelve y además implementa `app.DownloadObserver`, reenviando a
  `params.DownloadEventFn`). `RunHeadless` elige el segundo solo si `params.DownloadEventFn != nil`,
  igual que antes (hoy la ruta de terminal lo deja nulo y `runWindowsPipeline` siempre lo fija).
- **`OnSuccess` envoltorio (design.md D4, "Orden de OnSuccess"):** SIEMPRE no nulo — así
  `app.Install` llega al punto de impresión del reporte de verify (`verify.BuildReport(nil)` +
  `verify.RenderReport`) y del resumen de degradados incluso cuando `params.OnSuccess` es nulo,
  antes de invocar (si existe) el `OnSuccess` original.
- El resto del render (`error: build plan: ...`, bloque de dry-run `[prepare]`/`[apply]`, bloque de
  guarda con `system.RenderDependencyReport` + hints + "Installation aborted: ...", bloque de fallo
  con `Rollback: succeeded|failed (...)`, `error: save installation selection: ...`) se arma desde
  los campos del `InstallOutcome` después de que `app.Install` vuelve, byte a byte igual al texto
  anterior.

### GREEN (goldens de 2.2 y suites existentes, sin editar ninguna)

```
go test ./cmd/active-stack/headless/... -run 'TestContractHeadlessInstallText|TestContractHeadlessOnSuccessSeesVerifyAndDegradedBlocks|TestContractHeadlessInstallDownloadCallbackIsNilWithoutObserver' -v -count=1
```
→ las 8 variantes de `TestContractHeadlessInstallText` (incluida `on_success_fails`), más
`TestContractHeadlessInstallDownloadCallbackIsNilWithoutObserver` y
`TestContractHeadlessOnSuccessSeesVerifyAndDegradedBlocks`, todas `PASS`.

`executor_test.go`, `degraded_executor_test.go`, `self_install_executor_test.go`,
`starter_executor_test.go`, `gate_test.go`: cubiertas por la corrida completa de
`./cmd/active-stack/headless/...` (ver sección de cierre). Ninguno de esos cinco archivos se editó
(`git diff --stat` contra la base del grupo 5 lo confirma).

## 6.4 — `runWindowsPipeline`

No se tocó `cmd/active-stack/headless/windows.go` en absoluto: `git diff --stat` contra `863d3cd` no
lo lista. `runWindowsPipeline` sigue llamando a `RunHeadless(params, cat, reg, &plain)` con un
`bytes.Buffer`, reenviando cada línea como `step_output` después de que `RunHeadless` vuelve, y
emitiendo el evento final — orden intacto porque `RunHeadless` conserva exactamente su contrato de
entrada/salida (mismos parámetros, mismo texto). `windows_pipeline_test.go` tampoco se tocó.

```
go test ./cmd/active-stack/headless/... -run 'TestContractWindowsInstallFlow|TestContractWindowsStartersInstallFlow' -v -count=1
```
→ las 10 variantes de `TestContractWindowsInstallFlow` (incluidas `success_download_degraded_en/es`,
`dry_run_en`, `guard_aborts_en`, `step_failure_rollback_ok_en/es`, `step_failure_rollback_failed_en`,
`plan_fails_without_adapter_en`, `on_success_fails_en`) y las 3 de
`TestContractWindowsStartersInstallFlow` (`success`, `dry_run`, `unknown_starter`), todas `PASS`.

## Cierre del grupo 6 (bloque de verificación completo)

```
go test -skip 'TestAddToUserPath' ./cmd/active-stack/... ./internal/tui/... ./internal/install/... ./internal/uninstall/... ./internal/app/... -count=1
```
→
```
ok  github.com/Group-Active-IA/active-stack/cmd/active-stack            42.740s
ok  github.com/Group-Active-IA/active-stack/cmd/active-stack/headless   45.272s
ok  github.com/Group-Active-IA/active-stack/internal/tui                 5.215s
ok  github.com/Group-Active-IA/active-stack/internal/install             20.523s
ok  github.com/Group-Active-IA/active-stack/internal/uninstall           17.065s
ok  github.com/Group-Active-IA/active-stack/internal/app                  8.334s
```

```
go vet ./...
```
→ sin salida (exit 0).

**Confirmación de inmutabilidad (gate 8.3 anticipado para este grupo):**

```
git diff --stat 863d3cd -- '*_test.go'
```
→ `internal/app/install_test.go | 432 +++...` (un único archivo NUEVO, 432 inserciones, 0
eliminaciones). Ningún archivo de prueba preexistente aparece en el diff.

```
git diff --stat 863d3cd -- cmd/active-stack/headless/testdata/contract
```
→ vacío: ningún golden cambió.

```
git diff --stat 863d3cd -- cmd internal ':!*_test.go' ':!*/testdata/*'
```
→ `cmd/active-stack/headless/executor.go | 296 +++++++++++++++-------------------` (único archivo
de producción modificado, 128 inserciones / 168 eliminaciones — la lógica se fue, el renderizador
quedó), más `internal/app/install.go` como archivo nuevo (no aparece en este diff porque ya estaba
agregado sin marca de modificación de un archivo existente — confirmado igualmente con
`git show --stat` del commit, ver abajo).

## Commit local

**SHA del grupo 6: `c23f54135...` → corto `c23f541`** (`git log --oneline -1` tras el commit),
rama `ui03-gui-capa-compartida-UI`, sobre la base `863d3cd` (cierre del grupo 5). Sin push.

```
git show --stat c23f541
```
→ 3 archivos: `cmd/active-stack/headless/executor.go` (modificado), `internal/app/install.go`
(nuevo), `internal/app/install_test.go` (nuevo). 825 inserciones, 168 eliminaciones.

Mensaje del commit (conventional commit, español, sin atribución de coautoría a la IA):

```
feat(app): mover instalacion a internal/app con Observer/DownloadObserver (GUI-03, grupo 6)
```

## JUICIOS y SUPUESTOS

- **JUICIO (nombres de tipos):** `InstallOutcomeKind` y sus seis constantes
  (`InstallSucceeded`/`InstallDryRun`/`InstallPlanFailed`/`InstallGuardAborted`/
  `InstallExecutionFailed`/`InstallOnSuccessFailed`) no estaban en el borrador D3 (que solo dice
  "un `Kind` (éxito, dry-run, plan fallido, guarda bloqueada, ejecución fallida, fallo al
  registrar)"); se eligieron en la fase RED, como D3 permite explícitamente para los nombres
  definitivos.
- **JUICIO:** `InstallOutcome.ExecResult pipeline.ExecutionResult` se expone completo (en vez de
  solo un resumen) porque ya lleva `Rollback.Stage/Success/Err` tal cual los necesita el
  renderizador de `headless`, y D3 no pedía ocultarlo; es el mismo tipo que ya devolvía
  `orch.Execute` en el código viejo.
- **JUICIO:** `stepRefs` (privada de `app`) es una función nueva, no listada en D3; existe solo para
  convertir `[]pipeline.Step` a `[]app.StepRef` sin texto, tal como D3 pide para
  `PrepareSteps`/`ApplySteps`.
- **SUPUESTO confirmado por los goldens:** la ruta de Windows (`runWindowsPipeline`) siempre deja
  `params.DownloadEventFn != nil` (se fija incondicionalmente antes de llamar a `RunHeadless`), así
  que esa ruta usa siempre `headlessDownloadObserver`; la ruta de terminal pura (tests de
  `executor_test.go`, `degraded_executor_test.go`, etc.) la deja nula y usa `headlessObserver` — el
  escenario que cubre `TestContractHeadlessInstallDownloadCallbackIsNilWithoutObserver`. Esto se
  confirmó corriendo ambas familias de golden sin ninguna regresión.
- No se requirió ningún falso (`fakeExec*`) nuevo en `headless`: los existentes en
  `executor_test.go` siguen siendo suficientes porque la firma pública de `RunHeadless` no cambió.
- No se tocó `cmd/active-stack/headless/windows.go` en ningún momento de este grupo (confirmado con
  `git diff --stat` contra `863d3cd`), cumpliendo 6.4 sin cambios.

## Pendiente (fuera de esta tanda, a cargo del responsable)

- Tarea 6.5: commit final (ya cubierto arriba, el SHA `c23f541` ES el commit de las tareas 6.1-6.4) y
  el **checkpoint de revisión de Emiliano Caceres** sobre la instalación — NO se pidió en esta
  tanda, por instrucción explícita del encargo.
