# Informe de apply — grupo 7 (Desinstalación y cierre del movimiento)

Rama `ui03-gui-capa-compartida-UI`, base del grupo: `c23f541` (cierre del grupo 6, checkpoint 6.5
aprobado). Alcance: tareas 7.1 a 7.6 de `tasks.md`.

## 7.1 — `app.Uninstall`

RED confirmado antes de implementar:

```
$ go test ./internal/app/...
internal\app\uninstall_test.go:102:46: undefined: UninstallRequest
...
FAIL	github.com/Group-Active-IA/active-stack/internal/app [build failed]
```

Implementado `internal/app/uninstall.go`: `UninstallRequest` (`HomeDir`, `Intent`, `DryRun`,
`RestoreManifest *backup.Manifest` opcional, `OverwriteEdited` opcional, `Lang`, `OnSuccess`),
`UninstallOutcomeKind` (`UninstallSucceeded`, `UninstallDryRun`, `UninstallPlanFailed`,
`UninstallExecutionFailed`, `UninstallOnSuccessFailed`), `UninstallOutcome` (`PlanErr`,
`PrepareSteps`/`ApplySteps` como `[]StepRef`, `ExecResult pipeline.ExecutionResult`,
`OnSuccessErr`) y `Uninstall(ctx, in, cat, reg, obs)`, movido literal desde
`cmd/active-stack/headless/uninstall_executor.go`'s `RunHeadlessUninstall` (armar plan, dry-run,
ejecutar con el orquestador y reversión, `OnSuccess` solo tras éxito).

9 pruebas nuevas en `internal/app/uninstall_test.go`, con fakes propios (`uninstallFakeAdapter`,
`uninstallFakeRegistry`, `uninstallFakeCatalog`), no reutilizables desde `headless_test` (paquete
distinto, no importable desde `app`): éxito con `OnSuccess` llamado una vez, dry-run sin ningún
paso ejecutado (snapshot no llamado, 0 eventos de progreso, `OnSuccess` no llamado), plan fallido
(sin adaptador registrado), reversión exitosa, reversión fallida, restore con manifiesto (plan se
construye), restore sin manifiesto (plan falla, igual que la ruta de Windows), `OnSuccess` solo
tras éxito y `OnSuccess` que falla.

**JUICIO:** para las dos pruebas de reversión (exitosa y fallida) usé **dos arneses**, no uno,
porque con un solo arnés no hay ningún paso previo exitoso que revertir y
`pipeline.ExecuteRollback` sobre una lista vacía de pasos es trivialmente "exitoso" — la primera
versión de `TestUninstall_ExecutionFailedRollbackFailed` fallaba con "want rollback to have
failed" porque no había nada que revertir. Esto es el mismo JUICIO que ya registró el grupo 2 en
tasks.md 2.3 ("el catálogo de desinstalación tiene DOS arneses y la segunda remoción falla, porque
con uno solo no hay paso previo que revertir"); lo repliqué con
`twoHarnessUninstallCatalogAndRegistry()` en `internal/app`.

Todas las pruebas de `internal/app` en verde:

```
$ go test ./internal/app/... -v -run TestUninstall
--- PASS: TestUninstall_Succeeded
--- PASS: TestUninstall_DryRunDoesNotExecuteAnyStep
--- PASS: TestUninstall_PlanFailed
--- PASS: TestUninstall_ExecutionFailedRollbackSucceeded
--- PASS: TestUninstall_ExecutionFailedRollbackFailed
--- PASS: TestUninstall_RestoreWithManifest
--- PASS: TestUninstall_RestoreWithoutManifest
--- PASS: TestUninstall_OnSuccessOnlyAfterSuccess
--- PASS: TestUninstall_OnSuccessFailed
PASS
```

## 7.2 — `RunHeadlessUninstall` sobre `app.Uninstall`

Reescrito `cmd/active-stack/headless/uninstall_executor.go` como renderizador de texto puro:
lee el manifiesto de restore del disco exactamente como antes (mismo mensaje
`error: read manifest: %v`), arma `app.UninstallRequest`, llama `app.Uninstall` y renderiza el
`UninstallOutcome` con los mismos mensajes y glifos (`→ ✓ ✗ ⚠ ↩`, `error: build plan: %v`,
`Dry-run: plan steps (not executed):`, `Uninstall failed: %v` + `Rollback: succeeded|failed (%v)`,
`error: update installation state: %v`). `headlessUninstallObserver` reemplaza el `progressFn`
inline previo con el mismo switch de glifos.

Verificado sin editar ningún archivo de prueba preexistente:

```
$ go test -skip 'TestAddToUserPath' ./cmd/active-stack/headless/... -run 'Uninstall' -v
... (todas PASS, incluidas TestRunHeadlessUninstallSuccess, TestRunHeadlessUninstallApplyFailure,
     TestHeadlessUninstall_YesDoesNotSkipTheHashGuard, TestRunWindowsUninstall_*)
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack/headless	3.383s

$ go test -skip 'TestAddToUserPath' ./cmd/active-stack/headless/... -run 'TestContract'
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack/headless	6.188s
```

`uninstall_executor_test.go` y `uninstall_overwrite_edited_test.go` corrieron sin editarse y
pasan; los goldens de 2.3 (`uninstall_text_*`) pasan sin regenerarse.

## 7.3 — `RunWindowsUninstall` sobre `app.Uninstall`, sin manifiesto ni `OverwriteEdited`

Reescrito `cmd/active-stack/headless/windows.go`'s `RunWindowsUninstall`: arma
`app.UninstallRequest` **sin** `RestoreManifest` ni `OverwriteEdited` (quedan en su valor cero),
conservando:

- la estrategia por defecto (`params2.Intent.Strategy == "" → uninstall.StrategyTargeted`);
- el bloque con el buffer `plain` sin uso (`windows.go:418-429` antes del move) — documentado en
  un comentario nuevo que explica por qué se conserva tal cual (design.md D5: el defecto va a un
  change propio en `main`, que actualizará los goldens 2.4/2.5 en la sincronización);
- los mensajes de evento exactos (`windows.uninstall.plan_failed`, `windows.dryrun.planned`,
  `windows.dryrun.listed`, `windows.uninstall.finished_ok`, `windows.uninstall.finished_fail`).

Agregado un adaptador local `windowsProgressObserver` (implementa `app.Observer` delegando en el
`progressFn` existente) porque `app` no expone un helper `ObserverFunc`; se evaluó agregar uno a
`internal/app` pero no lo pidió ninguna tarea del grupo 7 y habría sido alcance fuera de lo
autorizado — **JUICIO**: se resolvió con un tipo adaptador de 3 líneas en `headless`, sin tocar
`app`.

Verificado:

```
$ go vet ./cmd/active-stack/...
(sin salida)

$ go test -skip 'TestAddToUserPath' ./cmd/active-stack/... ./internal/app/... -count=1
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack	32.992s
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack/headless	33.759s
ok  	github.com/Group-Active-IA/active-stack/internal/app	8.014s
```

Goldens de 2.4 (`uninstall_windows_{success,dry_run,plan_fails_without_adapter,
step_failure_rollback_ok,step_failure_rollback_failed,on_success_fails,empty_strategy_es}`) y 2.5
(`uninstall_windows_restore_{with_valid_manifest_ignored,without_manifest}`) pasan sin
regenerarse — confirmado en la corrida de arriba (`TestContractWindowsUninstallFlow` y
`TestContractWindowsUninstallRestoreStrategyFails` están dentro de
`./cmd/active-stack/headless/...`).

## 7.4 — Pruebas del cliente del instalador de Windows

`dotnet --version` → `10.0.401` (disponible).

```
$ cd installer/windows/ui && dotnet test ActiveStack.Bootstrapper.Core.Tests
Correctas! - Con error: 0, Superado: 52, Omitido: 0, Total: 52

$ dotnet test ActiveStack.Bootstrapper.Host.Tests
Correctas! - Con error: 0, Superado: 193, Omitido: 0, Total: 193
```

Lectura de `ActiveStack.Bootstrapper.Host.Tests/ProcessInstallerEngineClientTests.cs`:
**simulan el proceso, no ejecutan el binario de Go real.** Casi todas las pruebas inyectan
`client.JsonCommandRunnerOverride = (args, _) => Task.FromResult(fakeJson)` — un falso que
devuelve JSON fabricado en memoria sin invocar ningún proceso. La única excepción es
`CreateProcess_ConfiguresUtf8StandardOutputAndErrorEncoding`, que llama `client.CreateProcess(...)`
y afirma la configuración de `ProcessStartInfo` (codificación UTF-8 de stdout/stderr), pero
tampoco ejecuta el proceso (no llama `.Start()`). **Conclusión:** los goldens de Go
(`cmd/active-stack/headless/testdata/contract/`) siguen siendo la única prueba byte a byte del
contrato real entre el binario y el cliente .NET; las pruebas de .NET verifican la lógica del
cliente (parseo de JSON, construcción de argumentos, codificación de proceso) de forma aislada,
nunca la integración end-to-end con el binario compilado.

## 7.5 — `internal/app` no serializa, no lee flags/entorno, no escribe a la salida

```
$ git grep -nE 'encoding/json|json:"|fmt\.Fprint|os\.Stdout|os\.Getenv|os\.Args|"flag"' -- internal/app ':!*_test.go'
internal/app/doc.go:5:// os.Stdout/os.Stdin. La consumen hoy, o la consumirán, los transportes:
```

Única coincidencia: una línea de **comentario** en `doc.go` (el `doc.go` del paquete, package
comment) que dice en prosa "sin JSON, sin flags de línea de comandos y sin os.Stdout/os.Stdin"
como parte de la descripción de la regla de dependencia — no es código, no ejecuta nada. Confirmado
con `grep -n "os.Stdout" internal/app/doc.go` → solo esa línea de comentario, dentro del bloque
`// Package app es la capa...`. No hay coincidencias de producción real. El grep queda limpio.

## 7.6 — Suites en verde y commit

```
$ go test -skip 'TestAddToUserPath' ./cmd/active-stack/... ./internal/tui/... ./internal/install/... ./internal/uninstall/... ./internal/app/... -count=1
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack	50.192s
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack/headless	49.435s
ok  	github.com/Group-Active-IA/active-stack/internal/tui	6.811s
ok  	github.com/Group-Active-IA/active-stack/internal/install	25.575s
ok  	github.com/Group-Active-IA/active-stack/internal/uninstall	16.878s
ok  	github.com/Group-Active-IA/active-stack/internal/app	8.067s

$ go vet ./...
(sin salida)
```

**Commit local del grupo 7:** `7c32257` (`feat(app): mover desinstalacion a internal/app (GUI-03,
grupo 7)`), sobre la base `c23f541` (cierre del grupo 6), **sin push**. Sin ninguna línea de
coautoría ni mención a Claude/IA, por instrucción explícita del responsable en esta sesión.

Archivos del commit:

```
A  internal/app/uninstall.go
A  internal/app/uninstall_test.go
M  cmd/active-stack/headless/uninstall_executor.go
M  cmd/active-stack/headless/windows.go
```

## Confirmación: ningún golden ni prueba preexistente se editó

```
$ git diff --stat c23f541 -- cmd internal ':!*_test.go' ':!*/testdata/*'
 cmd/active-stack/headless/uninstall_executor.go | 116 +++++++++++++-----------
 cmd/active-stack/headless/windows.go            |  96 ++++++++++++--------
 2 files changed, 120 insertions(+), 92 deletions(-)

$ git diff --stat c23f541 -- '*_test.go'
(vacío — internal/app/uninstall_test.go es un archivo NUEVO, no una edición; los archivos
 untracked no aparecen en git diff contra un commit anterior)

$ git diff --stat c23f541 -- cmd/active-stack/headless/testdata/contract
(vacío)
```

Solo dos archivos de producción se modificaron (`uninstall_executor.go`, reescrito completo como
renderizador, y `windows.go`, con el bloque de `RunWindowsUninstall` reescrito); ningún archivo
`*golden*_test.go` ni ningún `.golden` se tocó; `uninstall_executor_test.go` y
`uninstall_overwrite_edited_test.go` corrieron tal cual, sin una sola línea editada, y pasan.

## JUICIOs y SUPUESTOs de esta tanda

1. **JUICIO** (documentado en 7.1): dos arneses, no uno, para fijar reversión exitosa y fallida en
   `internal/app`, replicando el mismo JUICIO que tasks.md 2.3 ya registró para las pruebas de
   caracterización de `headless`.
2. **JUICIO** (documentado en 7.3): se agregó un adaptador local `windowsProgressObserver` en
   `headless` en vez de pedirle a `app` un helper `ObserverFunc`, porque ninguna tarea del grupo 7
   pidió tocar la superficie de `app` más allá de `Uninstall`/`UninstallRequest`/`UninstallOutcome`.
3. **SUPUESTO**: la lectura de `ProcessInstallerEngineClientTests.cs` (7.4) se basó en inspección
   del archivo citado por la tarea; no se revisó el resto de los archivos de prueba de
   `ActiveStack.Bootstrapper.Host.Tests` ni `.Core.Tests` uno por uno — la tarea solo pedía
   confirmar con ese archivo si simulan el proceso o ejecutan el binario real.
4. **SUPUESTO**: no se ejecutó ninguna prueba de `internal/app` ni `headless` en Linux o WSL en
   esta tanda (eso es la tarea 8.1, fuera de este alcance 7.1–7.6).

## Pendiente / a decidir por el responsable

Nada bloqueante quedó pendiente de esta tanda. Las tareas 8.1 a 8.5 (verificación final y gates)
quedan para la próxima tanda, fuera del alcance autorizado de esta sesión.
