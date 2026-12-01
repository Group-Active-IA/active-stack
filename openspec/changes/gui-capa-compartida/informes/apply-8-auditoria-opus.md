# Informe: auditoría adversarial previa al PR (apply, fase final)

Autor: auditor (Claude Opus, 2026-12-01). Change `gui-capa-compartida` (GUI-03), governance
MEDIO con gates ALTO-adyacentes. Rama `ui03-gui-capa-compartida-UI`, HEAD `496e574`. Base fija
`b2e49f8`; punto de retorno de los goldens `6039e4b`. El auditor no editó código de producción, pruebas
ni goldens, y no hizo commit ni push. Este informe tampoco se commitea.

## Veredicto

**No apto para PR hasta corregir un único hallazgo bloqueante (B1).** El arreglo es chico: unas pocas
líneas en un archivo de prueba. Fuera de B1, el refactor está bien hecho:

- La equivalencia de comportamiento se sostiene línea por línea en las funciones auditadas.
- El gate ALTO, la inmutabilidad de los goldens y la compilación completa pasan cuando se verifican de forma independiente.
- La regla de dependencia **se cumple hoy en el código real**.

Lo que falla es la **prueba** que debía hacerla cumplir: no detecta nada. Con B1 corregido, el veredicto pasa a **apto con reservas**. Las reservas son los hallazgos importantes I1 e I2, que se pueden resolver en el mismo PR o registrar como deuda.

Conteo: **1 bloqueante, 2 importantes, 6 menores, 9 informativos.**

## Verificaciones independientes (qué corrí yo)

| Verificación | Comando | Resultado |
|---|---|---|
| Regla de dependencia (código real) | `go list -deps ./internal/app/... \| grep -E 'cmd/active-stack\|internal/tui\|internal/gui'`, también con `-test` | sin coincidencias en ambos casos: la regla **se cumple** |
| La prueba de la regla falla cuando corresponde | mutación en un worktree descartable (en el scratchpad, borrado al terminar): `internal/app/zz_mutation.go` con `import _ ".../internal/gui/server"` | `go list -deps` muestra `internal/gui/server`, y aun así `TestAppPackageHasNoForbiddenImports` da **PASS** → ver B1 |
| Gate 8.2 (ALTO) | `git diff --stat b2e49f8 HEAD -- internal/backup internal/filemerge internal/pipeline internal/install internal/uninstall`, también contra el árbol de trabajo | **vacío** |
| Gate 8.2 (TUI, main, installer) | `git diff --stat 171c396 HEAD -- internal/tui cmd/active-stack/*.go installer`; `git log b2e49f8..HEAD --no-merges` sobre esos paths | vacío; el único commit que los toca es `78beb2d` (GUI-02, entrado por `171c396`) |
| Gate 8.3 (goldens) | `git diff --stat 6039e4b HEAD -- cmd/active-stack/headless/testdata/contract '*golden*_test.go'` | **vacío** |
| Gate 8.3 (pruebas preexistentes) | `git diff --diff-filter=MDR --name-only b2e49f8 HEAD -- '*_test.go'` | vacío: ninguna prueba preexistente fue modificada ni borrada (16 archivos nuevos, ver M5) |
| Superficie exportada de `headless` | comparación de los `func`/`type`/`var`/`const` exportados entre `b2e49f8` y `HEAD` | idéntica; solo cambian métodos de observadores no exportados. `StarterCatalog` pasa a alias, con la misma identidad de tipo |
| Compilación completa | `go build ./...` | **OK**, todos los paquetes |
| vet | `go vet ./...` | sin salida |
| Suite completa (Windows) | `go test -skip 'TestAddToUserPath' ./... -count=1` | **exit 0**, todos los paquetes `ok` |
| Cobertura de `app` (solo sus pruebas) | `go test ./internal/app/... -cover` | **89,5 %** |
| Cobertura de `app` (sumando `headless` y `main`) | `go test ./cmd/active-stack/... ./internal/app/... -coverpkg=./internal/app` | **95,2 %** |

## Hallazgos

### Bloqueante

**B1. `TestAppPackageHasNoForbiddenImports` no puede fallar nunca: la regla de dependencia no está verificada.**

- Archivo: `internal/app/deps_test.go:31-36` (prefijos), `:18-29` (`forbiddenImports`) y `:111-121` (prueba real).
- Causa: los prefijos prohibidos son rutas cortas (`"internal/tui"`, `"cmd/active-stack"`, ...). En cambio, `go list -deps -f '{{.ImportPath}}'` devuelve rutas completas del módulo (`github.com/Group-Active-IA/active-stack/internal/tui`). `dep == prefix || strings.HasPrefix(dep, prefix+"/")` nunca coincide con una ruta real.
- Por qué no se notó: las dos pruebas sobre listas falsas (`:44-68` y `:79-91`) usan el mismo formato corto que los prefijos. El RED y el GREEN de la tarea 3.1 demostraron que la función pura funciona sobre datos inventados, pero no sobre la salida real de `go list`.
- Evidencia empírica:
  - Contra `./cmd/active-stack`, que sí importa `internal/tui`, el patrón corto da **0** coincidencias y el patrón con módulo da **4**.
  - En la mutación descrita arriba, la prueba pasa con `internal/gui/server` dentro del grafo de `app`.
- Impacto:
  - Incumple el escenario «Comprobación automática de imports» del spec («la prueba falla si aparece una»).
  - Vuelve inexactas estas afirmaciones: `tasks.md:64` (3.1 «la real pasa sobre `app`»), `doc.go:22-26`, `ARCHITECTURE.md:75` («Verificado por una prueba») y `ARCHITECTURE.md:270-271`.
  - Es el único guardián automático de la regla para los cinco consumidores futuros (GUI-02, 05, 06, 08 y 09).
  - El código actual cumple la regla: lo verifiqué con `go list -deps` y con `-deps -test`.
- **Arreglo recomendado** (solo pruebas):
  1. Anteponer el path del módulo a los prefijos. Seguir el precedente de `internal/gui/server/imports_test.go` (`const internalPackages = "github.com/Group-Active-IA/active-stack/internal/"`), o derivarlo en tiempo de prueba con `go list -m` / `{{.Module.Path}}`.
  2. Pasar los fixtures de `TestForbiddenImports_DetectsFakeList` y `TestForbiddenImports_EmptyOnCleanFakeList` a rutas completas. Conservar la trampa `github.com/.../internal/tuiextra` y agregar un caso de ruta de **otro** módulo, como `example.com/x/internal/tui`, que no debe coincidir.
  3. Registrar en `tasks.md` 3.1 una prueba de sensibilidad real: un import temporal de `internal/gui/server` en `app` hace fallar la prueba, y después se revierte.
  4. Nota: la entrada `cmd/active-stack/headless` es redundante, porque `cmd/active-stack` + `/` ya la cubre. No hace daño.

### Importantes

**I1. Las pruebas de `internal/app` no son herméticas: no tienen `TestMain`, a diferencia de `headless`.**

- Archivos: `internal/app/install_test.go` (por ejemplo `:135-170` y `:385-432`). Comparar con `cmd/active-stack/headless/hermetic_main_test.go`.
- Las pruebas de `app.Install` corren `install.BuildPlan` real en modo Lite con `NoSelfInstall: false` (ninguna fixture lo fija). Por eso el plan incluye el paso `self-install` (`internal/install/plan.go:131`).
- La única protección contra copiar el binario y escribir el PATH de usuario en el registro de Windows es la comprobación del nombre `.test` en `internal/install/self_install.go:83`. Tampoco se neutraliza `SetAddToUserPathFn` ni `SetClaudeDetectFn`.
- Esto se aparta del criterio que el propio change fijó en 0.2 y D11: limitar las corridas a paquetes con `TestMain` hermético o confirmar que no llegan a la autoinstalación. `internal/app` es un paquete nuevo que 0.2 no evaluó.
- Hoy no hay daño: la comprobación `.test` funciona, y el arnés `cfg-h` no está en `sectionFragments`, así que es un no-op. Pero queda una sola barrera, y depende del nombre del binario.
- **Arreglo recomendado:** agregar `internal/app/hermetic_main_test.go` con el mismo `TestMain` de `headless`, que fija `SetClaudeDetectFn` y `SetAddToUserPathFn` en no-op. Además, o en su lugar, poner `NoSelfInstall: true` en las fixtures de `InstallRequest` que no prueban la autoinstalación.

**I2. La clase de bug de `Target` (grupo 6) no está protegida en `app`.**

- Revisé campo por campo, contra `b2e49f8`, el mapeo `ParsedFlags` → `InstallRequest` → `install.Options` (`executor.go:117-131` y `internal/app/install.go:133-150`). Están todos:
  - `HomeDir`, `Target`, `ProjectRoot`, `Starter`, `Registry`, `Profile`, `NoSelfInstall`, `SelfInstallBinaryPath`, `OnProgress` y `Lang`;
  - `OnDownload`, que ahora llega por `DownloadObserver`;
  - `VerifyHook`, `BuildPlan` y `DetectDeps`.
- También están completos `UninstallRequest` → `uninstall.Options` (`HomeDir`, `Registry`, `OnProgress`, `OverwriteEdited` y `RestoreManifest`) y la ruta de Windows, que no lleva manifiesto ni `OverwriteEdited`, igual que antes. El bug corregido está bien corregido, y **no encontré otro caso igual sin detectar**.
- Sin embargo, nada en `internal/app` lo fija. Los goldens no detectaron la omisión de `Target`; la detectaron por casualidad dos pruebas de `starter add`. Un campo nuevo de `install.Options` que se olvide en `app.Install` pasaría inadvertido salvo que una prueba de `headless` lo ejercite.
- **Arreglo recomendado:** una prueba en `internal/app` con un `BuildPlan` espía que capture `opts`. Debe recibir un `InstallRequest` con todos los campos poblados y valores distintos de cero, y afirmar campo por campo lo que llegó a `install.Options`. También tiene que afirmar que `OnDownload` llega nulo con un `Observer` simple. Puede ir en este PR o quedar como deuda explícita.

### Menores

**M1. El diseño falla abierto: el valor cero de `Kind` es «éxito».**

- `InstallSucceeded` (`install.go:52`) y `UninstallSucceeded` (`uninstall.go:50`) son `iota` = 0.
- Los tres renderizadores tratan `default:` como éxito:
  - `executor.go:176` devuelve 0;
  - `uninstall_executor.go:118` devuelve 0;
  - `windows.go:476` emite `uninstall_finished` con `success:true`.
- Un `Outcome{}` mal construido, por ejemplo por una rama nueva de `app` que olvide asignar `Kind`, se renderizaría como una instalación exitosa en un camino ALTO-adyacente.
- Recomendación: un `Kind` centinela inválido en 0, o `case ...Succeeded:` explícito con un `default` que devuelva 1. No cambia ningún golden.

**M2. La nota 1 de Emiliano (`manifest_path`) quedó resuelta solo en parte.**

- `TestListBackups_ManifestPathRawSeparatorOnWindows` (`internal/app/backups_test.go:182-203`) afirma `app.BackupInfo.ManifestPath`, no el JSON que emite `RunWindowsBackupsList`, que es lo que lee `BackupListParser.cs`. Un `filepath.ToSlash` agregado en el mapeo de `headless` (`windows_backups.go`) pasaría esta prueba y también el golden normalizado.
- Además, la disposición del checkpoint pedía agregar la aserción **antes** de mover el código. Se agregó en el mismo grupo 5, sobre el código ya movido.
- El riesgo real es bajo, porque el código es `filepath.Join` literal.
- Recomendación: una aserción solo en Windows sobre la salida cruda de `RunWindowsBackupsList` (el valor de `manifest_path` decodificado contiene `\`).

**M3. Huecos de cobertura con sentido.**

- `BackupListError.Unwrap` está al 0 %: ninguna prueba afirma `errors.Is(err, <causa>)` a través del envoltorio (`doc.go:103`), y el método existe justamente para eso.
- Las ramas de error de `ListStarters` (`starters.go:52-64`) no tienen prueba ni en `app` ni a través de `headless` (88,2 % con `-coverpkg`). Si `ResolveStarter` o `ResolveStarterMCPs` fallan, `RunWindowsStartersList` devuelve el error crudo, y eso no está fijado.
- `selectHarnessesForGate` en modo Custom tiene 37,5 % en las pruebas propias de `app`. Lo cubre `headless` (95,2 % combinado), pero la guarda es lógica ALTO-adyacente que ahora vive en `app`.
- Recomendación: una prueba de `Unwrap` y una del error de `ListStarters`. Una prueba de la guarda en modo Custom en `app` es deseable.

**M4. Estado global modificable en `app`.**

- `var backupSlots = []string{"install", "uninstall"}` (`backups.go:24`) es un slice de paquete mutable. El spec dice «MUST NOT ... guardar estado global modificable».
- No se muta en ningún lado, pero conviene `func backupSlots() []string` o un array `[...]string`.

**M5. Conteo inexacto en la evidencia de 8.3.**

- `apply-7-verificacion-final.md:35-39` dice «15 archivos: 4 de GUI-02 y 11 propios». `git diff --name-status b2e49f8 HEAD -- '*_test.go'` da **16**:
  - 6 de GUI-02: `cmd/active-stack/gui_test.go` y 5 en `internal/gui/server/`, incluido `fake_listener_test.go`;
  - 10 de GUI-03: 2 goldens de `headless`, `windows_two_consumers_test.go` y 7 de `internal/app`.
- La conclusión («todos nuevos») sigue siendo válida. Corregir el texto.

**M6. Comentario ilegible en `headless`.**

- `windows.go:164-168` (`agentsToStrings`) dice «preserving order and nilness isn't load-bearing here: ...». Son dos frases fusionadas.
- Además, la afirmación de nulidad es engañosa: `agentsToStrings` **siempre** devuelve un slice no nulo, incluso con entrada `nil`, y eso es lo que garantiza `[]` en el JSON. Conviene decirlo así.

### Informativos

1. **El orden de `DetectMachine` se invirtió.** Antes (`b2e49f8`, `windows.go:126-131`) se calculaban primero los agentes soportados y después `system.Detect`. Ahora `internal/app/detect.go:100-111` corre `Detect` primero. Son lecturas independientes y no hay efecto observable.
2. **`SetDetectDepsForFn(nil)`.** Antes provocaba un panic por llamar a una función nula. Ahora `app.Install` cae en `system.DetectDepsFor` (`install.go:172-175`). Solo cambia un caso patológico, sin consumidores.
3. **Duplicación y parámetros sin uso:**
   - `InstallOutcome.Degraded` duplica el acumulador de `headless` (`executor.go:79-81`), y ningún consumidor lo lee.
   - `UninstallRequest.Lang` no se usa (está documentado).
   - El `ctx` de `Uninstall` no se usa, y el de `Install` solo llega a la guarda: no hay cancelación de `Execute`. GUI-08 lo va a necesitar.
   - `StepRef.Stage` no lo lee ningún consumidor.
4. **`Observer` con puntero nil tipado.** Por ejemplo `(*T)(nil)`: pasa el chequeo `obs != nil` y hace panic en `OnProgress` (`install.go:125`, `uninstall.go:96`). Ningún consumidor actual lo hace. Si se quiere, se puede documentar en `doc.go`.
5. **Concurrencia.** No encontré goroutines en `internal/pipeline`, `internal/install` ni `internal/harness/external`. Los acumuladores de `app.Install` y de `headless` se escriben en serie, así que no hay condición de carrera hoy. Para GUI-02 en adelante, `app` no comparte estado por solicitud (D7 cumplido), pero el motor sí tiene costuras globales (`install.Set*`), fuera del alcance de este change.
6. **Linux sin verificar en el estado final.** Emiliano corrió `internal/app`, `headless` y TUI en macOS sobre `c23f541` (grupo 6). El grupo 7 (desinstalación) y el estado final solo se verificaron en Windows. La SUPOSICIÓN de `apply-1` sobre el golden `guard_aborts` (si `system.RequiredDependencies` devuelve deps para npm en Linux) sigue abierta.
7. **Notas de Emiliano en el checkpoint 2.8:**
   - (1) Ver M2.
   - (2) `display_label` sin traducir: se movió tal cual, verificado en `app.ListBackups`, y está anotado.
   - (3) `install_finished` y `uninstall_finished` siguen distintos, verificado en el diff de `windows.go`.
   - (4) El defecto de `restore` en Windows se conserva tal cual: `RunWindowsUninstall` no pasa manifiesto ni `OverwriteEdited`, y el buffer `plain` sigue sin usarse (`windows.go:375`). Pero **todavía no hay un artefacto** (issue o change en `main`) que lo siga; solo está en «Workflow follow-up» de `tasks.md`. Conviene abrirlo antes de archivar el change para que no se pierda.
   - (5) `roadmap-state.json` fue intencional.
8. **JUICIOS y SUPUESTOS de los constructores.** Los revisé uno por uno, en `tasks.md` y en `apply-1` a `apply-6`, y todos me parecen razonables, salvo dos:
   - el JUICIO de `apply-2` («la demostración de fallo de 3.1 es la prueba sobre listas falsas»), que es justamente donde se escondió B1;
   - el SUPUESTO implícito de que `internal/app` no necesitaba `TestMain` hermético (I1).

   También reviso estos tres en particular:
   - El código muerto retirado de `headless` (`configStateAgent`, `windowsModeOptions` y otros) no tiene referencias: `go build ./...` y `go vet` limpios.
   - `ListBackups` devuelve el error crudo, coherente con el `RunWindowsBackupsList` original, que nunca anteponía `list backups:`.
   - El orden de comprobación de `BackupAction` (id inexistente antes que acción desconocida) se conserva. `errors.As` y `errors.Is` sobre errores crudos de `internal/backup` no pueden coincidir con los centinelas nuevos.
9. **Consumidor futuro.** El test de imports de GUI-02 (`internal/gui/server/imports_test.go`, `serverRules.imports`) no incluye `internal/app`. GUI-05 en adelante tendrá que ampliar esa lista explícitamente. Es intencional según ese archivo, pero conviene tenerlo presente.

## Equivalencia de comportamiento (punto 2 del encargo)

Comparé línea por línea, contra `b2e49f8`: `RunHeadless` → `app.Install` y el renderizador, `RunHeadlessUninstall` y `RunWindowsUninstall` → `app.Uninstall`, `RunWindowsBackupsAction` → `app.BackupAction`, `BuildStarterInstallParams` → `app.ResolveStarterInstall`, `RunWindowsOptions` y `RunWindowsUninstallOptions` → `app.InstallOptions` y `app.UninstallOptions`, y `RunWindowsDetect` → `app.DetectMachine`. Resultado:

- **Orden de validaciones conservado:**
  1. el plan;
  2. el dry-run, antes de la guarda;
  3. la guarda, antes de `Execute`;
  4. `Execute`;
  5. el informe de verify y los degradados, antes del `OnSuccess` original, gracias al envoltorio;
  6. el mensaje de `OnSuccess` fallido, después.

  En la desinstalación, la lectura del manifiesto sigue antes de `BuildPlan`, con el mismo mensaje.
- **Envoltura de errores conservada:**
  - `unknown starter %q. Available starters: %s` y los dos `%w` de starters;
  - `list backups: %v`, reconstruido por `BackupListError.Error()`, mismo texto;
  - `backup %q not found` y `unknown backup action %q`;
  - el texto crudo de restore, delete y rename.
- **Comprobaciones de nil:**
  - `DownloadEventFn == nil` → `OnDownload` nulo, por el observador de dos tipos, lo que cubre el caso del motor en `steps.go:81`;
  - `VerifyHookFn` nulo → hook nulo;
  - `BuildPlanFn` nulo → `install.BuildPlan`.

  No desapareció ninguna. Las únicas diferencias son los informativos 1 y 2.
- **Nulidad JSON:** los mapeos `toWindows*` y `agentsToStrings` siempre crean slices con `make`. Los `Includes` nulos de starters siguen como `[]`.

## Riesgo de regresión para consumidores actuales (punto 8)

- **TUI:** importa `headless` solo por `ParsedUninstallFlags`, que no cambió. Sus suites están en verde.
- **`package main`:** la superficie exportada de `headless` es idéntica, y `StarterCatalog` como alias es compatible por identidad de tipo.
- **Instalador de Windows:** los goldens fijan los bytes, y se suman las suites .NET, aunque estas simulan el proceso.
- **GUI-02:** todavía no consume `app`.

Riesgos no cubiertos por ningún golden: los que describen I2 (un campo de `install.Options` olvidado) y M1 (un `Kind` cero renderizado como éxito). Ninguno se materializa hoy.

## Recomendación de cierre

1. Corregir B1. Es obligatorio antes del PR.
2. Resolver I1 e I2 en el mismo PR (son solo pruebas) o registrarlos como deuda con dueño.
3. Corregir el texto de M5 y el comentario de M6. Considerar M1 y M3.
4. Abrir el artefacto que sigue el defecto de `restore` en Windows (informativo 7, nota 4).
5. Volver a correr `go test -skip 'TestAddToUserPath' ./internal/app/... ./cmd/active-stack/...` y la mutación de B1 para cerrar la evidencia.
