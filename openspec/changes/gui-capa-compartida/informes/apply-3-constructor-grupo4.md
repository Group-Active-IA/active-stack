# Informe de apply — grupo 4 (tareas 4.1 a 4.6), constructor

Rama `ui03-gui-capa-compartida-UI`. Punto de partida de esta tanda: commit del grupo 3
`2b4567dba0d7b7d57a092fd4669f4d3515a65df8` (`2b4567d`). Commit de cierre de esta tanda:
`2a6b1cfbdb4214ed30a72f4b6957ae3aed202f91` (`2a6b1cf`), un solo commit para todo el grupo 4
(criterio explícitamente permitido por el encargo).

## 4.1 — `app.DetectAgents`, `SupportedAgents`, `DetectMachine`

RED: se escribió `internal/app/detect_test.go` contra el paquete `app` sin implementación.

```
$ go test ./internal/app/...
# github.com/Group-Active-IA/active-stack/internal/app [...]
internal\app\detect_test.go:44:9: undefined: DetectAgents
internal\app\detect_test.go:73:9: undefined: SupportedAgents
internal\app\detect_test.go:89:9: undefined: SupportedAgents
internal\app\detect_test.go:113:10: undefined: MachineDeps
internal\app\detect_test.go:119:9: undefined: DetectMachine
...
FAIL	github.com/Group-Active-IA/active-stack/internal/app [build failed]
FAIL
```

GREEN tras implementar `internal/app/detect.go` (movido desde
`cmd/active-stack/headless/windows.go`: `detectAgents`, `detectSupportedAgents`,
`configStateAgent`, y la llamada a `system.Detect` con el error tragado de `RunWindowsDetect`):

```
$ go test ./internal/app/... -v -run TestDetect
=== RUN   TestDetectAgents_NoFilter
--- PASS: TestDetectAgents_NoFilter (0.01s)
=== RUN   TestDetectMachine_UsesInjectedDetector
--- PASS: TestDetectMachine_UsesInjectedDetector (0.00s)
=== RUN   TestDetectMachine_SwallowsDetectorError
--- PASS: TestDetectMachine_SwallowsDetectorError (0.00s)
=== RUN   TestDetectMachine_NilDepsDefaultsToSystemDetect
--- PASS: TestDetectMachine_NilDepsDefaultsToSystemDetect (1.09s)
PASS
ok  	github.com/Group-Active-IA/active-stack/internal/app	2.297s
```

**JUICIO:** design.md D3 (borrador) proponía `DetectAgents(homeDir string, reg
install.Registry) []model.Agent` — con `reg` como parámetro aunque la función es "sin
filtrar". Se implementó sin ese parámetro no usado
(`DetectAgents(homeDir string) []model.Agent`), espejando exactamente la firma real de
`headless.detectAgents(homeDir)` que se movió. El borrador dice explícitamente que "los
nombres definitivos salen de la fase RED sin cambiar los requisitos" (D3), así que se
tomó como el criterio de cierre. `SupportedAgents(homeDir, reg)` y `DetectMachine(ctx,
homeDir, reg, deps)` sí siguen el borrador.

## 4.2 — `RunWindowsDetect` delega en `app.DetectMachine`

`headless.RunWindowsDetect` ahora llama a `app.DetectMachine(context.Background(), homeDir,
reg, app.MachineDeps{})` y mapea `Machine.Agents`/`Machine.Detection` a la respuesta JSON.
`detectAgents(homeDir) []string` y `detectSupportedAgents(homeDir, reg) []string` se
conservan con la MISMA firma (design.md D2) como envoltorios que llaman a
`app.DetectAgents`/`app.SupportedAgents` y convierten `[]model.Agent` a `[]string`
(`agentsToStrings`). `toWindowsDependenciesResponse` no se tocó (sigue en `headless`, ya
pasaba sin tocar transporte, design.md fila "Unir comandos de instalación..."). Se eliminó
`headless.configStateAgent` (quedó sin uso tras mover su única llamada a `app`; no estaba
referenciada por ningún test).

```
$ go test -skip 'TestAddToUserPath' ./cmd/active-stack/... ./internal/tui/... ./internal/install/... ./internal/uninstall/... ./internal/app/...
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack	60.213s
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack/headless	62.111s
ok  	github.com/Group-Active-IA/active-stack/internal/tui	(cached)
ok  	github.com/Group-Active-IA/active-stack/internal/install	(cached)
ok  	github.com/Group-Active-IA/active-stack/internal/uninstall	(cached)
ok  	github.com/Group-Active-IA/active-stack/internal/app	19.897s
```

Esto cubre, sin editar: `windows_detect_agents_test.go`, `windows_dependencies_test.go` y los
tres goldens de `detect` de la tarea 1.6 (incluidos en la corrida de `cmd/active-stack/headless`).

## 4.3 — `app.InstallOptions` y `app.UninstallOptions`

RED: `internal/app/options_test.go` contra `app` sin implementación.

```
$ go test ./internal/app/...
internal\app\options_test.go:85:10: undefined: InstallOptions
internal\app\options_test.go:102:10: undefined: InstallOptions
internal\app\options_test.go:127:10: undefined: InstallOptions
internal\app\options_test.go:141:10: undefined: InstallOptions
internal\app\options_test.go:160:10: undefined: InstallOptions
internal\app\options_test.go:182:10: undefined: UninstallOptions
internal\app\options_test.go:196:11: undefined: UninstallOptions
internal\app\options_test.go:207:26: undefined: UninstallStrategyOption
internal\app\options_test.go:230:10: undefined: UninstallOptions
FAIL	github.com/Group-Active-IA/active-stack/internal/app [build failed]
FAIL
```

GREEN tras `internal/app/options.go` (movido desde `windows.go:186-226`, `:536-551`,
`:557-565`, `:575-607` y `windows_uninstall_options.go:37-73`):

```
$ go test ./internal/app/... -v -run 'TestInstallOptions|TestUninstallOptions'
=== RUN   TestInstallOptions_ForcedComponentIsSeparatedFromCustom
--- PASS (0.00s)
=== RUN   TestInstallOptions_MultiAgentUnionDeduped
--- PASS (0.00s)
=== RUN   TestInstallOptions_TierCapableAgents
--- PASS (0.00s)
=== RUN   TestInstallOptions_SpanishLocalizesLabels
--- PASS (0.00s)
=== RUN   TestInstallOptions_EmptyForcedComponentsIsEmptySliceNotNil
--- PASS (0.00s)
=== RUN   TestUninstallOptions_DetectedAgentsFiltersUnsupported
--- PASS (0.00s)
=== RUN   TestUninstallOptions_ThreeTiersOfStrategiesAndModes
--- PASS (0.00s)
=== RUN   TestUninstallOptions_SpanishLocalizesStrategyLabels
--- PASS (0.00s)
PASS
ok  	github.com/Group-Active-IA/active-stack/internal/app	1.353s
```

Cubre: unión deduplicada multi-agente, forzados (`install.SecurityFirstHarnessID`) separados
de custom, respaldo por tipo de harness (`componentDescription`), los tres tiers de permisos,
y `en`/`es`.

## 4.4 — `RunWindowsOptions`/`RunWindowsUninstallOptions` mapean desde `app` + prueba "Dos consumidores"

`RunWindowsOptions` y `RunWindowsUninstallOptions` llaman a `app.InstallOptions`/
`app.UninstallOptions` y mapean campo a campo a sus DTO (`toWindowsModeOptions`,
`toWindowsComponentOptions`, `toWindowsPermissionTiers`, `toWindowsUninstallStrategies`),
conservando orden de campos y nulidad (slices siempre no-nil vía `make(..., 0, ...)`, como
antes). Se eliminaron `windowsModeOptions`, `windowsComponentDescription`,
`tierCapableAgentIDs`, `windowsPermissionTiers` de `headless` (quedaron sin uso, sin
referencias en tests).

Se agregó `cmd/active-stack/headless/windows_two_consumers_test.go` (paquete
`headless_test`) con `TestInstallOptions_AppAndHeadlessAgree` y
`TestUninstallOptions_AppAndHeadlessAgree`: llaman a `app.InstallOptions`/`UninstallOptions`
y a `headless.RunWindowsOptions`/`RunWindowsUninstallOptions` con la MISMA entrada (catálogo
real vía `catalog.Load()`, mismos agentes, mismo lang) y comparan campo a campo.

```
$ go test -skip 'TestAddToUserPath' ./cmd/active-stack/... ./internal/tui/... ./internal/install/... ./internal/uninstall/... ./internal/app/...
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack	48.060s
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack/headless	47.409s
ok  	github.com/Group-Active-IA/active-stack/internal/tui	4.388s
ok  	github.com/Group-Active-IA/active-stack/internal/install	(cached)
ok  	github.com/Group-Active-IA/active-stack/internal/uninstall	(cached)
ok  	github.com/Group-Active-IA/active-stack/internal/app	10.190s
```

Cubre, sin editar: goldens de 1.3, `windows_test.go`, `windows_uninstall_options_test.go`
(todos dentro de la corrida de `cmd/active-stack/headless`).

## 4.5 — `app.StarterCatalog`, `ListStarters`, `ResolveStarterInstall`

RED: `internal/app/starters_test.go` contra `app` sin implementación.

```
$ go test ./internal/app/...
internal\app\starters_test.go:100:14: undefined: ListStarters
internal\app\starters_test.go:133:14: undefined: ListStarters
internal\app\starters_test.go:157:15: undefined: ListStarters
internal\app\starters_test.go:180:14: undefined: ResolveStarterInstall
internal\app\starters_test.go:211:12: undefined: ResolveStarterInstall
internal\app\starters_test.go:229:12: undefined: ResolveStarterInstall
internal\app\starters_test.go:249:12: undefined: ResolveStarterInstall
internal\app\starters_test.go:267:8: undefined: StarterCatalog
FAIL	github.com/Group-Active-IA/active-stack/internal/app [build failed]
FAIL
```

GREEN tras `internal/app/starters.go` (movido desde `starter_params.go:15-108` y
`windows_starters.go:32-68`):

```
$ go test ./internal/app/... -v -run 'TestListStarters|TestResolveStarterInstall|TestFakeStarterCatalogSatisfiesStarterCatalog'
=== RUN   TestListStarters_CatalogOrderAndFields
--- PASS (0.00s)
=== RUN   TestListStarters_EmptyCatalogYieldsEmptySliceNotNil
--- PASS (0.00s)
=== RUN   TestListStarters_LocalizesDescriptionButNotName
--- PASS (0.00s)
=== RUN   TestResolveStarterInstall_KnownID
--- PASS (0.00s)
=== RUN   TestResolveStarterInstall_UnknownID
--- PASS (0.00s)
=== RUN   TestResolveStarterInstall_WrapsResolveStarterError
--- PASS (0.00s)
=== RUN   TestResolveStarterInstall_WrapsResolveStarterMCPsError
--- PASS (0.00s)
=== RUN   TestFakeStarterCatalogSatisfiesStarterCatalog
--- PASS (0.00s)
PASS
ok  	github.com/Group-Active-IA/active-stack/internal/app	0.960s
```

Los textos exactos de error se verificaron literalmente:
`unknown starter "does-not-exist". Available starters: alpha, beta`,
`resolve starter "alpha": ...` y `resolve starter MCPs for "alpha": ...`, y `errors.Is`
contra el error original (sentinel) pasa en ambos casos de wrapping.

`headless.StarterCatalog` pasó a `type StarterCatalog = app.StarterCatalog` (alias de
tipo, no una interfaz nueva); `headless.BuildStarterInstallParams` delega en
`app.ResolveStarterInstall` y arma el `ParsedFlags` final; `headless.RunWindowsStartersList`
delega en `app.ListStarters` y mapea a `windowsStarterEntry`.

```
$ go vet ./cmd/...
(sin salida)
$ go vet ./...
(sin salida)
```

```
$ go test -skip 'TestAddToUserPath' ./cmd/active-stack/... ./internal/tui/... ./internal/install/... ./internal/uninstall/... ./internal/app/...
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack	50.566s
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack/headless	52.530s
ok  	github.com/Group-Active-IA/active-stack/internal/tui	(cached)
ok  	github.com/Group-Active-IA/active-stack/internal/install	(cached)
ok  	github.com/Group-Active-IA/active-stack/internal/uninstall	(cached)
ok  	github.com/Group-Active-IA/active-stack/internal/app	9.980s
```

Cubre, sin editar: `starter_params_test.go`, `windows_starters_test.go`, goldens de 1.4.

## 4.6 — Verificación final y commit del grupo

Corrida final completa (sin caché) antes de commitear:

```
$ go test -skip 'TestAddToUserPath' ./cmd/active-stack/... ./internal/tui/... ./internal/install/... ./internal/uninstall/... ./internal/app/... -count=1
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack	64.236s
ok  	github.com/Group-Active-IA/active-stack/cmd/active-stack/headless	65.869s
ok  	github.com/Group-Active-IA/active-stack/internal/tui	6.139s
ok  	github.com/Group-Active-IA/active-stack/internal/install	35.495s
ok  	github.com/Group-Active-IA/active-stack/internal/uninstall	24.909s
ok  	github.com/Group-Active-IA/active-stack/internal/app	15.316s

$ go vet ./...
(sin salida)
```

**Commit único del grupo 4** (criterio explícitamente permitido por el encargo: "un commit
por sub-tarea... o uno solo para todo el grupo, a tu criterio"):
`2a6b1cfbdb4214ed30a72f4b6957ae3aed202f91` (`2a6b1cf`), 11 archivos:

```
$ git show --stat 2a6b1cf
 cmd/active-stack/headless/starter_params.go             | ...
 cmd/active-stack/headless/windows.go                    | ...
 cmd/active-stack/headless/windows_starters.go           | ...
 cmd/active-stack/headless/windows_two_consumers_test.go | 179 +++
 cmd/active-stack/headless/windows_uninstall_options.go  | ...
 internal/app/detect.go                                  | 110 +++
 internal/app/detect_test.go                             | 161 +++
 internal/app/options.go                                 | 240 +++
 internal/app/options_test.go                            | 244 +++
 internal/app/starters.go                                | 149 +++
 internal/app/starters_test.go                           | 268 +++
 11 files changed, 1491 insertions(+), 294 deletions(-)
```

Sin push.

## Confirmación: ningún golden ni prueba preexistente cambió

```
$ git diff --stat 2b4567d -- '*_test.go'
 cmd/active-stack/headless/windows_two_consumers_test.go | 179 ++++++++++++++
 internal/app/detect_test.go                              | 161 +++++++++++++
 internal/app/options_test.go                             | 244 +++++++++++++++++++
 internal/app/starters_test.go                             | 268 +++++++++++++++++++++
 4 files changed, 852 insertions(+)

$ git diff --stat 2b4567d -- cmd/active-stack/headless/testdata/contract
(vacío)
```

Los cuatro archivos de test que aparecen son NUEVOS (creados en este grupo, no existían en
`2b4567d`): `windows_two_consumers_test.go` (headless_test, nueva prueba "Dos consumidores"
pedida por la tarea 4.4) y los tres `internal/app/*_test.go` (RED de 4.1/4.3/4.5, paquete
`app` que no existía antes del grupo 3). El diff es solo `insertions`, cero `deletions`:
ninguna línea de ninguna prueba existente se tocó. El golden directory (`testdata/contract`)
tiene diff vacío: ningún golden se creó, borró ni editó en este grupo.

`git status --porcelain` también confirma que los únicos archivos de producción
modificados fueron `starter_params.go`, `windows.go`, `windows_starters.go` y
`windows_uninstall_options.go` (todos en `cmd/active-stack/headless/`), y que tres archivos
no relacionados con esta tanda (`docs/research/gui-pwa-agentes-2026-11-30.md`,
`eval/baseline/clauderun/`, `revision-pr8-claude-native-opsx.md`, presentes como `??` desde
el inicio de la sesión) quedaron fuera del commit, sin tocar.

## JUICIOS y SUPUESTOS

1. **4.1 — firma de `DetectAgents`:** se omitió el parámetro `reg install.Registry` que
   design.md D3 (borrador) listaba en `DetectAgents(homeDir string, reg install.Registry)
   []model.Agent` aunque la función es "sin filtrar" (el parámetro no se usaría). Se
   priorizó espejar la firma real de `headless.detectAgents(homeDir)` (sin `reg`), que es
   lo que efectivamente se movió. `SupportedAgents` y `DetectMachine` sí siguen el borrador
   tal cual.
2. **`app.PermissionTierOption` vs. el nombre `windowsPermissionTier` del borrador en
   D3/D6:** se usó el nombre `PermissionTierOption` (y `ModeOption`, `ComponentOption`,
   `UninstallStrategyOption`) para los tipos de opciones en `app`, ya que D3 dice
   explícitamente que los nombres se cierran en la fase RED. No hay colisión con
   `model.PermissionTier` (paquetes distintos).
3. Se eliminó el código muerto `headless.configStateAgent`, `windowsModeOptions`,
   `windowsComponentDescription`, `tierCapableAgentIDs` y `windowsPermissionTiers` de
   `headless` tras moverlos a `app`, porque ya no tenían ningún punto de llamada ni
   referencia en ningún test (`grep` confirmado antes de borrar en cada caso). Esto no es
   un cambio de comportamiento observable, solo retiro de código inalcanzable.
4. No se usó `go build` en ningún punto de esta tanda (regla del proyecto); la
   verificación de compilación se hizo con `go vet ./...` y `go vet ./cmd/...` (pedido
   explícito de la tarea 4.5) y con las corridas de `go test`.

## Pendiente / no bloqueado

Nada quedó bloqueado. Las tareas 4.1 a 4.6 están completas y verificadas en verde. El
grupo 5 (backups) queda para la siguiente tanda del constructor.
