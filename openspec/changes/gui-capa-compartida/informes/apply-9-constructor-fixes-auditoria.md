# Informe: correcciones del constructor sobre la auditoría apply-8

Autor: constructor (apply, fase final). Change `gui-capa-compartida` (GUI-03). Rama
`ui03-gui-capa-compartida-UI`, HEAD previo `496e574`. Responde a `informes/apply-8-auditoria-opus.md`.
Tres commits, uno por tarea, todos en verde. Este informe no se commitea.

## Tarea 1 (bloqueante, B1) — `deps_test.go` ahora sí detecta imports prohibidos

Commit `5d39640`.

- Causa confirmada: `forbiddenImportPrefixes` usaba rutas cortas (`"internal/tui"`, ...) mientras
  `go list -deps -f '{{.ImportPath}}' .` siempre devuelve la ruta completa del módulo
  (`github.com/Group-Active-IA/active-stack/internal/tui`). La comparación nunca coincidía.
- Arreglo: constante `modulePath = "github.com/Group-Active-IA/active-stack/"` (mismo precedente
  que `internal/gui/server/imports_test.go`'s `internalPackages`), antepuesta a los 4 prefijos.
- Los dos fixtures de listas falsas (`TestForbiddenImports_DetectsFakeList`,
  `TestForbiddenImports_EmptyOnCleanFakeList`) se pasaron a rutas completas, conservando la trampa
  `internal/tuiextra` y agregando `example.com/x/internal/tui` (otro módulo, mismo sufijo, no debe
  matchear) en ambos.
- **Prueba de sensibilidad real** (pedida por el encargo): se creó temporalmente
  `internal/app/zz_sensitivity_mutation.go` con `import _ ".../internal/gui/server"`.
  - Antes del arreglo de prefijos esto no se probó porque el arreglo se hizo primero; la secuencia
    real corrida fue: con los prefijos YA corregidos, se agregó el archivo mutante y se corrió
    `go test ./internal/app/... -run TestAppPackageHasNoForbiddenImports -v`:
    ```
    --- FAIL: TestAppPackageHasNoForbiddenImports (0.43s)
        deps_test.go:137: internal/app importa paquetes prohibidos (regla de dependencia de un
        solo sentido, design.md D1): [github.com/Group-Active-IA/active-stack/internal/gui/server]
    ```
  - Se borró el archivo mutante y se volvió a correr la misma prueba: `--- PASS`.
  - Esto confirma que la prueba real SÍ puede fallar hoy (corrige exactamente el hallazgo B1: antes
    del arreglo de prefijos, esta misma mutación pasaba con PASS, según el auditor la verificó por
    su cuenta en un worktree descartable).
- Referencias del auditor (`tasks.md:64`, `doc.go:22-26`, `ARCHITECTURE.md:75` y `:270-271`):
  revisadas. **JUICIO:** no se tocó ninguna, porque su texto ("una prueba... falla si aparece
  alguno de los paquetes prohibidos, comparando por segmento completo de ruta") ya es verdadero una
  vez arreglada la prueba — la inexactitud que señalaba el auditor era que la prueba no cumplía lo
  que el texto describía, no que el texto describiera mal el diseño. No se tocó `tasks.md` por
  instrucción explícita del encargo (el responsable registra esa evidencia).

## Tarea 2 (importante, I1) — `TestMain` hermético para `internal/app`

Commit `514cc32`.

- Se agregó `internal/app/hermetic_main_test.go`, copia exacta del patrón de
  `cmd/active-stack/headless/hermetic_main_test.go` e `internal/install/hermetic_main_test.go`:
  fija `install.SetClaudeDetectFn` (versión de Claude compatible simulada) y
  `install.SetAddToUserPathFn` (no-op), para que ninguna prueba de `internal/app` dependa del
  binario `claude` real ni intente escribir el PATH de usuario en el registro de Windows.
- **JUICIO:** no se tocó ninguna prueba existente de `internal/app` para esta tarea — el auditor
  ofrecía `NoSelfInstall: true` como alternativa, pero agregar el `TestMain` es estrictamente menos
  invasivo (ningún archivo de prueba existente se edita) y deja a `internal/app` con la misma
  defensa de dos capas que ya tienen `headless` e `install`, en vez de una defensa de una sola capa
  dependiente del nombre del binario de prueba.

## Tarea 3 (importante, I2) — prueba espía del mapeo completo de campos

Commit `7ac26e6`.

- `TestInstall_MapsEveryRequestFieldToOptions` (`internal/app/field_mapping_test.go`): un
  `BuildPlan` espía captura `install.Options` tal cual lo recibe, con un `InstallRequest` cuyos 13
  campos relevantes tienen valores distintos de cero y distinguibles entre sí (incluido un
  `Target: model.Project`, el campo que faltaba en el bug del grupo 6). Se afirma campo por campo:
  `HomeDir`, `Target`, `ProjectRoot`, `Registry` (identidad del puntero), `NoSelfInstall`,
  `SelfInstallBinaryPath`, `Lang`, `Starter` (identidad del puntero), `OnProgress` (no nulo),
  `VerifyHook` (se invoca y se cuenta), y `OnDownload` (no nulo con un `DownloadObserver`).
- `TestInstall_OnDownloadNilForPlainObserver`: mismo espía, confirma que `OnDownload` queda nulo
  con un `Observer` simple (ya cubierto por otra prueba existente, repetido aquí porque es parte
  del mismo mapeo que esta prueba vigila).
- **Verificación de que la prueba detecta la clase de bug del grupo 6:** se comentó
  temporalmente `Target: in.Target,` en `internal/app/install.go` (la línea exacta que faltaba en
  el grupo 6) y se corrió `go test ./internal/app/... -run TestInstall_MapsEveryRequestFieldToOptions -v`:
  ```
  --- FAIL: TestInstall_MapsEveryRequestFieldToOptions (0.00s)
      field_mapping_test.go:89: opts.Target = machine, want project
  ```
  Se restauró la línea y la prueba volvió a `PASS`. `git diff --stat internal/app/install.go`
  confirma que `install.go` quedó exactamente como estaba (sin cambios net).
- **Para `UninstallRequest`** (sin `BuildPlanFn` inyectable, a diferencia de `InstallRequest`):
  - `TestUninstall_MapsHomeDirAndRegistryToOptions`: un adaptador espía (`homeDirCapturingAdapter`)
    registra qué `homeDir` recibe al resolver cada ruta — el mismo valor que
    `uninstall.BuildPlan` usa internamente para construir las rutas de snapshot — y se afirma que
    coincide con `UninstallRequest.HomeDir`. Esto cubre el único campo de ese mapeo que no tenía
    ninguna prueba dedicada; que la prueba llegue a `UninstallDryRun` en vez de `UninstallPlanFailed`
    ya exige que `Registry` llegó también (si no, `BuildPlan` falla con "no adapter registered").
  - `TestUninstall_RestoreManifestAndOverwriteEditedReachOptions`: combina en una sola prueba lo
    que `TestUninstall_RestoreWithManifest` / `_RestoreWithoutManifest` (ya existentes) afirman por
    separado, dejando explícito que `RestoreManifest` y `OverwriteEdited` llegan a `Options`.
  - `Lang` de `UninstallRequest` queda sin afirmar (es intencionalmente no usado, documentado en
    `uninstall.go:34-37`; no hay nada que mapear).
  - **JUICIO:** no se agregó un seam de `BuildPlanFn` a `UninstallRequest` para poder espiar
    `Options` directamente, como sí tiene `InstallRequest`. Hacerlo habría sido más simétrico y más
    robusto a futuros campos nuevos, pero es un cambio de superficie de `UninstallRequest` que el
    encargo no pidió y que convendría que el responsable evalúe aparte (impacto en
    `headless`/`gui`/goldens). Si se decide agregarlo más adelante, este archivo de pruebas es el
    lugar natural para la prueba simétrica a la de `Install`.

## Verificación final

- `go vet ./...`: sin salida, en los tres commits.
- `go test -skip 'TestAddToUserPath' ./cmd/active-stack/... ./internal/tui/... ./internal/install/... ./internal/uninstall/... ./internal/app/... -count=1`:
  todos los paquetes `ok` después de cada commit (corrido también una última vez después del
  commit 3).
- Ningún golden tocado. Ninguna prueba preexistente editada (solo `deps_test.go`, que es la prueba
  explícitamente señalada para arreglar por el encargo).

## SHAs

1. `5d39640` — fix(app): corregir deps_test para que detecte imports prohibidos reales (Tarea 1, B1).
2. `514cc32` — test(app): agregar TestMain hermético contra autoinstalación real (Tarea 2, I1).
3. `7ac26e6` — test(app): espiar el mapeo completo de InstallRequest/UninstallRequest (Tarea 3, I2).

## Pendiente / a criterio del responsable

- El seam de `BuildPlanFn` para `UninstallRequest` (ver JUICIO de la tarea 3) queda sin resolver;
  documentado para que el responsable decida si vale la pena agregarlo en este PR o como deuda.
- Nada más de la auditoría quedó pendiente dentro del alcance de este encargo (menores M1-M6 e
  informativos no se tocaron, no estaban en las 3 tareas pedidas).
