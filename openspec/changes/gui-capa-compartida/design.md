# Design: gui-capa-compartida

Motivación y alcance: ver `proposal.md`. Requisitos: `specs/app-layer/spec.md`. Las rutas con
número de línea se verificaron en el árbol de `main-UI` en `b2e49f8` (no en copias de
`.claude/worktrees/`).

## Context

`cmd/active-stack/headless/` tiene unas 2.100 líneas de producción (más de 5.500 de pruebas) y hace
tres trabajos a la vez: leer flags, ejecutar casos de uso del motor y presentar resultados (JSON
del contrato de Windows y texto de terminal). Lo llaman `package main`
(`cmd/active-stack/{main,starter_add,starter_dispatch,tui_wiring,uninstall_dispatch,
windows_dispatch}.go`) y la TUI (`internal/tui/model.go:10`, `internal/tui/uninstall_screen.go:9`
importan `headless` para usar `ParsedUninstallFlags`; es una dependencia de `internal` hacia `cmd`).

Tres hechos del código actual condicionan el diseño:

1. **El texto de terminal es parte del contrato JSON.** `runWindowsPipeline`
   (`windows.go:239-314`) llama a `RunHeadless` con un buffer, y reenvía cada línea que este escribió
   como un evento `step_output` (`windows.go:291-304`). Esas líneas incluyen los glifos `→ ✓ ✗ ⚠ ↩`,
   el reporte de verify y el resumen de degradados (`executor.go:42-62`, `:158-172`). Cambiar o
   reordenar ese texto cambia el flujo JSON que consume el instalador de Windows.
2. **Las dos rutas de desinstalación ya difieren.** `RunHeadlessUninstall` (`uninstall_executor.go:
   46-66`) pasa `OverwriteEdited` y lee `RestoreManifestPath`; `RunWindowsUninstall`
   (`windows.go:351-355`) arma `uninstall.Options` sin ninguno de los dos, de modo que
   `windows uninstall --strategy restore` siempre termina en `uninstall: StrategyRestore requires
   RestoreManifest in Options` (`internal/uninstall/plan.go:52-53`) y emite `step_failed`. Además el
   buffer `plain` de `windows.go:345` nunca se escribe, así que el bloque que lo replica en el
   camino de error (`windows.go:418-429`) no emite nada. Un `app.Uninstall` único cambiaría
   silenciosamente el comportamiento de Windows. El defecto se deriva a un change propio en `main`
   (decisión del responsable, 2026-11-30; ver D5).
3. **Las pruebas actuales no fijan los bytes.** Decodifican estructuras parciales
   (`TestRunWindowsInstall_JSONStream`, `windows_test.go:644-756`, busca tipos de evento; ninguna
   compara el flujo entero). No existe hoy una prueba que falle si cambia un campo, un orden, el
   escape de un carácter o un `null` por `[]`.

## Inventario: qué es aplicación y qué es transporte

Líneas de `cmd/active-stack/headless/` salvo indicación.

| Lógica | Dónde (archivo:línea) | Clasificación | Destino |
|---|---|---|---|
| Detectar carpetas de configuración de agentes y filtrar por adaptador registrado | `windows.go:145-157`, `:172-184`, `:513-534` (`detectAgents`, `detectSupportedAgents`, `configStateAgent`) | Aplicación | `app` (devuelve `[]model.Agent`) |
| Detectar sistema y dependencias; error de `system.Detect` se traga y devuelve vacío | `windows.go:125-137` | Aplicación | `app.DetectMachine` con detector inyectable |
| Unir comandos de instalación en un texto con `" "` y `"\n"`; forma JSON de dependencias | `windows.go:21-76` (`toWindowsDependenciesResponse`) | Transporte | queda en `headless`, sin cambio de firma |
| Opciones de instalación: universo del selector, deduplicado, separar forzados de custom, descripción localizada con respaldo por tipo, tiers y capacidad | `windows.go:186-226`, `:536-551`, `:557-565`, `:575-607` | Aplicación (devuelve valores localizados sin JSON) | `app.InstallOptions` |
| Modos de instalación localizados y estrategias de desinstalación | `windows_uninstall_options.go:37-73` | Aplicación | `app.UninstallOptions` |
| Listar starters y resolver arneses y MCP | `windows_starters.go:32-78`, `starter_params.go:15-108` | Aplicación | `app.ListStarters`, `app.ResolveStarterInstall`; `StarterCatalog` pasa a `app` y `headless` la re-exporta con alias |
| Ranuras de backup, lectura de manifiestos, origen localizado | `windows_backups.go:24`, `:60-87`, `:89-107`, `:113-120` | Aplicación | `app.ListBackups` |
| Buscar backup por id y accionar (restaurar, borrar, renombrar) | `windows_backups_action.go:24-58`, `:61-72` | Aplicación (devuelve error tipado); los mensajes `"Backup restored successfully."`, `"backup %q not found"`, `"list backups: %v"` y `"unknown backup action %q"` son transporte | `app.BackupAction` + mensajes en `headless` |
| Instalar: armar plan, `--dry-run`, guarda de dependencias antes de escribir, ejecutar con orquestador y reversión, `OnSuccess` | `executor.go:66-100`, `:100-110`, `:111-133`, `:135-155`, `:174-182` | Aplicación | `app.Install` |
| Qué arneses valida la guarda y filtro por agente | `executor.go:187-215` (`selectHarnessesForGate`, `filterByAgents`) | Aplicación | `app` (privado) |
| Costura de pruebas de la guarda | `gate_seam.go:12-23` (`SetDetectDepsForFn`) | Aplicación | la costura viaja en `InstallRequest.DetectDeps`; `headless.SetDetectDepsForFn` conserva su variable en `headless` y la inyecta (D3, D7) |
| Texto de terminal: glifos de avance, líneas de dry-run, reporte de la guarda, mensajes de fallo y reversión, reporte de verify, resumen de degradados | `executor.go:42-62`, `:100-109`, `:119-131`, `:141-152`, `:158-172` | Transporte | `headless` (renderizador de texto) |
| Desinstalar (terminal): construir opciones con `OverwriteEdited`, leer el manifiesto de restore, plan, dry-run, ejecutar, `OnSuccess` | `uninstall_executor.go:28-113` | Aplicación (ejecución) / Transporte (lectura del manifiesto y texto) | `app.Uninstall`; `headless` lee el manifiesto y renderiza |
| Desinstalar (Windows): plan, dry-run, ejecución, eventos | `windows.go:316-454` | Aplicación (ejecución) / Transporte (estrategia por defecto en `:346-348`, eventos, mensajes) | `app.Uninstall` sin manifiesto ni `OverwriteEdited`, como hoy |
| Tuberías de eventos JSON: archivo de eventos, `emit` con marca de tiempo, reenvío del texto como `step_output`, evento final | `windows.go:239-314` | Transporte | `headless` |
| Tipos de la forma JSON y mapeo de `ProgressEvent` a evento, mensajes de fase | `windows.go:21-44`, `:78-123`, `:456-511`, `:609-614`; `windows_backups.go:28-45`; `windows_starters.go:13-30`; `windows_uninstall_options.go:14-30` | Transporte | `headless` |
| Lectura de flags y validación de `--mode/--tier/--agent/--custom/--strategy`, idioma, ruta del proyecto | `flags.go:22`, `:109-137`, `:138-295`; `uninstall_flags.go:17`, `:59-189`; `starter_flags.go:16`, `:65-147`, `:148-168`, `:169-181` | Transporte | `headless`, sin cambio |
| Despacho de subcomandos `windows ...` y cableado (registro, plan con `assets.SkillsFS`, gancho de verify, `OnSuccess` con `update.*`) | `cmd/active-stack/windows_dispatch.go:44-375`, `main.go:172-190`, `:331-410` | Transporte y raíz de composición (`package main`) | no se toca en este change |

Dato aprovechable: la TUI lista backups con `backup.ListManifests(BackupDir)`
(`internal/tui/backups_screen.go:32`) y el contrato de Windows lee las dos ranuras fijas, por las
razones que documenta `windows_backups.go:46-58`. Son dos comportamientos distintos hoy. `app` solo
expone el de las ranuras (el contrato que se debe conservar). Unificarlos sería un cambio de
comportamiento y queda fuera.

## Decisiones del responsable (2026-11-30)

- **Destino del PR:** `main-UI`, desde la rama `ui03-gui-capa-compartida-UI` (opción (a) del
  proposal). Las opciones (b) y (c) quedan como alternativas descartadas. Consecuencia para el
  diseño: no se divide el change y la decisión deja de ser una tarea de apply.
- **Defecto de `windows uninstall --strategy restore` y buffer `plain` sin uso:** change propio en
  `main`, fuera de GUI-03; se conservan y se fijan con un golden (D5).

## Goals / Non-Goals

**Goals:**

- Una capa `internal/app/` con las operaciones de la tabla y sin JSON, flags ni `os.Stdout`.
- Que `headless` quede como transporte fino y que su salida no cambie ni un byte.
- Que GUI-02, GUI-05, GUI-06, GUI-08 y GUI-09 consuman `app` sin importar `package main` ni
  `headless`.
- Poder demostrar «el comportamiento no cambia» con pruebas fijadas antes de mover código.

**Non-Goals:**

- Migrar la TUI para que use `app` (no se toca `internal/tui`; ver D10).
- Mover el cableado de `package main` (ver D9).
- Vista previa estructurada (GUI-08), backup manual (GUI-09), salida completa del catálogo
  (GUI-05), tres estados por agente (GUI-07), servidor y seguridad (GUI-02).
- Corregir los defectos hallados (D5): se informan y se arreglan, si corresponde, en `main`.
- Unificar el listado de backups de la TUI con el del contrato de Windows.

## Dirección de dependencias

```mermaid
flowchart TB
  subgraph FE["Front ends (transporte)"]
    HL["cmd/active-stack/headless"]
    GUI["internal/gui (GUI-02 en adelante)"]
    TUI["internal/tui (sin cambios)"]
    MAIN["package main: despacho y cableado"]
  end
  APP["internal/app"]
  ENG["Motor: model, install, uninstall, backup, pipeline, system, verify, i18n"]
  MAIN --> HL
  MAIN --> GUI
  TUI -->|hoy, por ParsedUninstallFlags| HL
  HL --> APP
  GUI --> APP
  APP --> ENG
  APP -. "prohibido (prueba go list)" .-> HL
  APP -. prohibido .-> GUI
  APP -. prohibido .-> TUI
```

*`app` depende solo del motor. La flecha de la TUI hacia `headless` ya existe y se conserva.*

## Decisiones

### D1. Qué importa `app` y cómo se verifica

`app` importa `internal/{model,install,uninstall,backup,pipeline,system,verify,i18n}` y la
biblioteca estándar. No importa `cmd/...`, `headless`, `internal/tui` ni `internal/gui`. Una
prueba en `internal/app` ejecuta `go list -deps -f '{{.ImportPath}}' .` y falla si aparece alguno
de esos paquetes. Detalles de la prueba:

- El verificador es una función pura (`forbiddenImports(deps []string) []string`) con su propia
  prueba sobre listas falsas; así «falla si aparece un import prohibido» se demuestra sin editar
  código real.
- Compara por segmentos de ruta (`internal/tui` y `internal/tui/...`, no `internal/tuiextra`).
- Localiza `go` con `exec.LookPath("go")` y, si falta, `t.Skip` con un mensaje claro.
- Usa `-deps` sin `-test`: ignora a propósito los imports de las pruebas de `app`.
- `go list` no compila ni instala; no se invoca `go build`.

Alternativa descartada: revisar a mano en la reseña; no escala a cinco consumidores.

### D2. `app` define sus propios tipos de entrada; los tipos de flags no cambian

`ParsedFlags` mezcla campos de transporte (`TUI`, `Yes`, `WindowsEventsFile`) con datos de la
operación (`Intent`, `HomeDir`, `Target`, `ProjectRoot`, `Starter`, `DryRun`, `Lang`, ...).
`app` define solo lo que usa (`InstallRequest`, `UninstallRequest`) y `headless` convierte desde
`ParsedFlags` y `ParsedUninstallFlags`. Esos tres tipos (`ParsedFlags`, `ParsedUninstallFlags`,
`ParsedStarterAddFlags`) quedan intactos porque los usan `package main` y la TUI. Alternativa
descartada: mover `ParsedFlags` a `app`; arrastraría `flag`, `TUI` y `WindowsEventsFile`.

**Envoltorios no exportados que se conservan.** Las pruebas internas de `headless` (`package
headless`) llaman funciones no exportadas: `detectAgents(homeDir)` con retorno `[]string`
(`windows_detect_agents_test.go:31`), `toWindowsDependenciesResponse(report, profile)`
(`windows_dependencies_test.go:21`) y `runWindowsPipeline(...)` (`windows_pipeline_test.go:138`).
Para que pasen sin editarse, `headless` conserva con la **misma firma** `detectAgents`,
`detectSupportedAgents`, `toWindowsDependenciesResponse` y `runWindowsPipeline`; los dos primeros
delegan en `app` y convierten `[]model.Agent` a `[]string`. No hay excepción para editar pruebas
preexistentes.

### D3. API propuesta (borrador; los nombres definitivos salen de la fase RED)

```go
package app // internal/app

// Detección y opciones (lectura, sin efectos)
func DetectAgents(homeDir string, reg install.Registry) []model.Agent        // sin filtrar
func SupportedAgents(homeDir string, reg install.Registry) []model.Agent     // con adaptador
type Machine struct { Agents []model.Agent; Detection system.DetectionResult }
type MachineDeps struct{ Detect func(context.Context) (system.DetectionResult, error) } // nil = system.Detect
func DetectMachine(ctx context.Context, homeDir string, reg install.Registry, d MachineDeps) Machine

func InstallOptions(cat install.Catalog, agents []model.Agent, lang i18n.Lang) InstallOptionSet
func UninstallOptions(homeDir string, reg install.Registry, lang i18n.Lang) UninstallOptionSet

// Starters
type StarterCatalog interface {      // mismas firmas que headless.StarterCatalog (starter_params.go:15)
    StarterByID(id string) (model.Starter, bool)
    AllStarters() []model.Starter
    ResolveStarter(id string) ([]model.Harness, error)
    ResolveStarterMCPs(id string) ([]model.MCP, error)
}
func ListStarters(cat StarterCatalog, lang i18n.Lang) ([]StarterInfo, error)
func ResolveStarterInstall(cat StarterCatalog, id string, agents []model.Agent) (StarterInstall, error)

// Backups (solo ranuras install y uninstall)
func ListBackups(homeDir string, lang i18n.Lang) ([]BackupInfo, error)
func BackupAction(homeDir, action, id, description string) error   // ver D8

// Ejecución
type Observer interface{ OnProgress(pipeline.ProgressEvent) }
type DownloadObserver interface{ OnDownload(install.DownloadEvent) } // opcional
func Install(ctx context.Context, in InstallRequest, cat install.Catalog, reg install.Registry, obs Observer) InstallOutcome
func Uninstall(ctx context.Context, in UninstallRequest, cat uninstall.Catalog, reg uninstall.Registry, obs Observer) UninstallOutcome
```

- Los tipos de opciones (`InstallOptionSet`, `ModeOption`, `ComponentOption`, `PermissionTier`,
  `UninstallStrategy`, `StarterInfo`, `BackupInfo`) llevan los textos ya localizados (`lang`) y
  **no llevan etiquetas JSON**. `headless` define sus propios DTO con las etiquetas actuales y
  los llena campo a campo. Así el contrato de Windows y la API futura de la GUI
  (`GET /machine`, `GET /backups`, `POST /machine/plan|apply`) evolucionan por separado.
- `InstallRequest` lleva `HomeDir`, `Target`, `ProjectRoot`, `Starter`, `Intent`, `DryRun`,
  `NoSelfInstall`, `BinaryPath`, `Lang`, `BuildPlan`, `VerifyHook`, `DetectDeps` (detector de la
  guarda; por defecto `system.DetectDepsFor`) y `OnSuccess`.
- **Descargas.** `app.Install` asigna `opts.OnDownload` solo si el observador implementa
  `DownloadObserver`. El motor distingue `OnDownload == nil` de no nulo (`internal/install/
  steps.go:81`: solo entonces pasa la devolución al instalador externo), y la terminal corre con
  `DownloadEventFn == nil`; cablearlo siempre llamaría a una función nula al primer evento de
  descarga. Un mismo tipo Go no puede implementar `DownloadObserver` «a veces», así que `headless`
  tiene **dos tipos de observador** y elige según `params.DownloadEventFn != nil`: uno que solo
  implementa `Observer` (terminal, donde `DownloadEventFn == nil` y `opts.OnDownload` debe quedar
  nulo) y otro que además implementa `DownloadObserver` (contrato de Windows, que sí reenvía las
  descargas como eventos).
- `UninstallRequest` lleva `HomeDir`, `Intent`, `DryRun`, `OverwriteEdited`,
  `RestoreManifest *backup.Manifest` y `OnSuccess`.
- `InstallOutcome` y `UninstallOutcome` llevan un `Kind` (éxito, dry-run, plan fallido, guarda
  bloqueada, ejecución fallida, fallo al registrar), el error, el resultado de reversión, los
  pasos previstos (`[]StepRef{Stage, ID}`) y, para la instalación, los eventos degradados. No
  llevan texto.
- Cobertura frente a la API local de la propuesta: `GET /machine` → `DetectMachine`;
  `GET /backups` → `ListBackups`; `POST /backups` → `BackupAction`; `POST /machine/plan` y
  `/apply` → `Install` y `Uninstall` (el plan estructurado con archivos afectados lo agrega
  GUI-08 sobre `StepRef`); `GET /catalog` completo es de GUI-05 (acá solo se expone el universo del
  selector que hoy ya existe); `GET /meta` y `/auth/exchange` son de GUI-02.

### D4. El texto de terminal sigue en `headless` y se emite en el mismo orden

El avance se emite a un `Observer` mientras corre el plan; todo lo demás (plan fallido, dry-run,
guarda, fallo y reversión) se devuelve en el `Outcome` y lo imprime `headless` después. La
excepción es el reporte de verify y el resumen de degradados: los imprime el `OnSuccess`
envoltorio de `headless` justo antes de invocar el `OnSuccess` original (ver el párrafo «Orden de
`OnSuccess`»). El orden de las líneas se conserva porque durante `Execute` solo se escriben líneas
de avance y todo lo demás ocurre antes (plan fallido, dry-run, guarda) o después (fallo, reporte,
degradados, `OnSuccess`). El observador de `headless` hace, en este orden, lo que hace hoy
`progressFn`: reenviar a `ProgressEventFn` y luego escribir la línea con su glifo y acumular
degradados. Para el contrato de Windows, `runWindowsPipeline` sigue pasando un `bytes.Buffer` al
renderizador de texto y replicando cada línea como `step_output` después de que `Install` vuelve,
exactamente como hoy.

**Orden de `OnSuccess`.** Hoy `OnSuccess` corre después de imprimir el reporte de verify y el
resumen de degradados (`executor.go:158-179`). Para conservar ese orden, `headless` pasa a `app` un
`OnSuccess` envoltorio que primero imprime esas dos piezas (los degradados los acumula el propio
observador de `headless`) y después invoca el `OnSuccess` original; `app` solo lo llama tras una
ejecución exitosa. El mensaje `error: save installation selection: ...` se imprime después, como
hoy. Una prueba de caracterización con un `OnSuccess` que registra el contenido del buffer lo fija.

Particularidad conservada, no corregida: el reporte de verify que imprime `RunHeadless`
(`executor.go:158-159`) se construye con `verify.BuildReport(nil)`, es decir, siempre «todo pasó»; las
verificaciones reales corren como paso del plan. Queda en `headless`.

### D5. Dos rutas de desinstalación, sin unificar

`app.Uninstall` recibe `RestoreManifest` y `OverwriteEdited` como datos opcionales. La ruta de
terminal los completa (lee el manifiesto como hoy, con el mismo mensaje `error: read manifest: ...`
si falla); la ruta de Windows no los completa, y por eso `--strategy restore` por Windows sigue
fallando en `BuildPlan`. La estrategia por defecto (`windows.go:346-348`: vacía → `targeted`) se
queda en la ruta de Windows. El código muerto de `plain` en `windows.go:345`/`:418-429` se conserva
(no emite nada hoy y no debe empezar a emitir).

**Decisión del responsable (2026-11-30): el defecto va a un change propio en `main`, fuera de
GUI-03.** Este change lo conserva y lo fija con un golden; no lo corrige. Hallazgo: `windows uninstall --strategy
restore` no puede funcionar, aunque la GUI de Windows ofrece `restore` como estrategia
(`windows_uninstall_options.go:50-57`). Un arreglo cambia comportamiento observable y, según
`docs/reglas-para-trabajar-en-la-ui.md` §3, «un arreglo que main también necesita se hace en main».
La prueba de caracterización lo fija (D11) y ese change la actualizará. El buffer `plain` sin uso
no se puede fijar con un golden propio porque no emite nada; su cobertura es la del caso «paso
falla con reversión» (D11).

### D6. Localización dentro de `app`, JSON fuera

El motor ya traduce (`i18n.T`) y la propuesta pide español e inglés desde F1 (D10). Por eso las
opciones y los backups se resuelven con `lang` en `app`: la GUI y Windows obtienen el mismo texto
de la misma fuente. Los mensajes del flujo de eventos (`windows.install.starting`,
`windows.step.*`, fases) siguen en `headless`, porque dependen del formato de evento.
Fidelidad de `json.Encoder`: el mapeo de `app` a DTO conserva la nulidad (un
`MissingRequired nil` sigue serializándose `null`, una lista creada con `make` sigue siendo `[]`),
el escape HTML por defecto y el salto de línea final. Los DTO mantienen el orden de campos.

### D7. Detección con costura de inyección

`system.Detect` consulta herramientas reales (git, curl, brew, node, npm) y la carpeta de
usuario real. `DetectMachine` recibe un detector inyectable (por defecto `system.Detect`), y el
error se traga y se reemplaza por un resultado vacío, como hoy (`windows.go:128-131`). `headless`
sigue llamando con el detector por defecto: no se agrega ninguna costura nueva a `headless`. Como
`RunWindowsDetect` no es inyectable, los bytes completos de `detect` no son reproducibles; el
requisito del spec se limita a la forma del sobre y al contenido con entradas fijas (D11). La
costura de la guarda de dependencias tampoco es una variable global de `app`: viaja en
`InstallRequest.DetectDeps`; `headless.SetDetectDepsForFn` conserva su variable de `headless` (como
hoy) y la inyecta en cada solicitud, de modo que un servidor con solicitudes concurrentes (GUI-02)
no comparte estado mutable.

### D8. Backups: solo las ranuras, mensajes en el transporte

`app.ListBackups` y `app.BackupAction` conservan la regla de ranuras `install` y `uninstall`
(`windows_backups.go:24`). `BackupAction` distingue tres familias de error: un tipo
`*BackupListError` que envuelve el error de lectura del almacén (mensaje `list backups: %v`),
`ErrBackupNotFound` y `ErrUnknownBackupAction`, y el error crudo de restaurar, borrar o renombrar
(mensaje `err.Error()`). El orden de chequeo es el actual: primero se lee y se busca el id (un id
inexistente gana sobre una acción desconocida), después se despacha la acción
(`windows_backups_action.go:24-58`). `headless` reconstruye los mensajes exactos.
No se usa `backup.ListManifests` (la TUI lo usa; ver Inventario). `internal/backup` no se modifica.

### D9. Raíz de composición: se inyecta, no se mueve

El catálogo, el registro de agentes (`agentRegistryAdapter`, `uninstallRegistryAdapter`,
`main.go:172-190`), la función de plan con `assets.SkillsFS`, el gancho de verify
(`resolveVerifyAdaptersForTarget`, `collectSelectedHarnesses`, `main.go:342-410`) y los `OnSuccess`
con `update.SaveIntent|DropAgents|RecordStarter` viven en `package main` y `app` los recibe por
inyección (requisito «Las dependencias del motor llegan inyectadas»).

**Cómo obtendrá GUI-02 el mismo cableado sin duplicar `windows_dispatch.go`:** el punto de entrada de
la GUI es `cmd/active-stack/gui.go`, que también es `package main` y por lo tanto puede llamar a los
mismos ayudantes sin exportarlos; el servidor de `internal/gui` recibe un `app.Deps` ya armado, no
importa `package main`. La sección de instalación que hoy está repetida entre
`windows_dispatch.go:110-133` y `main.go:232-250` (registro, gancho de verify, plan con
`SkillsFS`, `OnSuccess`) **no se extrae en este change** (tocaría `package main`, fuera de la zona
de la ficha, y la GUI no instala hasta GUI-08). Queda asignada: GUI-08 (`motor-plan-estructurado`),
la primera ficha que ejecuta instalaciones desde la GUI, extrae una función única en
`package main` que los tres puntos de entrada comparten. Se anota como deuda en la ficha.

### D10. La TUI no se migra

`internal/tui` importa `headless` solo por `ParsedUninstallFlags`. Como esos tipos no cambian,
la TUI sigue compilando y sus pruebas no se editan (criterio de aceptación 2). Moverla a `app`
corregiría la dependencia invertida (`internal` → `cmd`) pero amplía la superficie y no es
necesario para GUI. Se registra como mejora posterior; si se hiciera, se resuelve con un alias de
tipo en `headless` para no romper a `package main`.

### D11. Estrategia de prueba: caracterizar primero, mover después

Es un refactor: el RED es «una prueba que describe el comportamiento actual y que debe seguir
pasando»; el GREEN es «la misma prueba después de mover el código». Las pruebas de
caracterización se escriben y se registran **contra el código sin modificar** (`git diff` de
producción vacío en ese momento) y no se editan después: `headless` conserva los envoltorios no
exportados de D2, de modo que ningún punto de llamada ni ningún byte esperado cambia.

Reglas de los goldens (precedente: `internal/install/no_team_golden_test.go`, bandera `-update`,
carpeta `testdata/`):

- Ubicación: `cmd/active-stack/headless/testdata/contract/` y `windows_contract_golden_test.go`.
- Solo se usan las costuras que existen hoy: `install.SetSnapshotCreate`,
  `install.SetExternalInstallFnWithDownload`, `install.SetClaudeDetectFn`,
  `install.SetAddToUserPathFn` (`hermetic_main_test.go`), `uninstall.SetSnapshotCreate` (para los
  flujos de desinstalación, como en `windows_test.go:832`), `headless.SetDetectDepsForFn` y los
  falsos `fakeExec*` de `executor_test.go`. Los flujos fijan `NoSelfInstall` y falsos de descarga:
  `runtime.GOOS` entra en el perfil y los pasos de autoinstalación difieren por plataforma. **No se agrega una costura de reloj** antes de tomar
  los goldens, porque eso cambiaría código antes de fijar el comportamiento.
- Normalización (portable entre Windows y Linux): el valor de `"timestamp"` se reemplaza por
  `<TS>`; el `HomeDir` temporal y el `ProjectRoot` temporal (el flujo de starters usa `ProjectRoot`
  y deja `HomeDir` vacío, `starter_params.go:123-125`), en su forma cruda y en su forma escapada
  por JSON, por `<HOME>` y `<PROJECT>`; los separadores de ruta de `manifest_path` se llevan a `/`.
  `.gitattributes` fija `eol=lf`, de modo que los goldens no sufren conversión CRLF. Nada más se normaliza: orden de campos,
  espacios, escape, `null` y `[]` se comparan literalmente.
- Idiomas: `en` y `es` donde el comando acepta `--lang`.
- Qué se captura:
  - Contrato de Windows: `windows options` (uno y varios agentes, con y sin Codex), `uninstall-options`
    (con agente no soportado filtrado), `starters list` (con y sin starters), `backups list` (con
    ranuras fabricadas, vacío y con directorio interno que no debe aparecer), `backups
    restore|delete|rename` (éxito, id inexistente, acción desconocida con id existente y con id
    inexistente, y manifiesto ilegible, que da `list backups: ...`), `detect` (acotado, ver abajo),
    flujo `install` (éxito con descarga y degradado, `--dry-run`, guarda que aborta, paso que falla
    con reversión), flujo `starters install` (`starter_finished`), flujo `uninstall` (éxito,
    `--dry-run`, plan fallido, paso que falla durante la ejecución con reversión exitosa y con
    reversión fallida, fallo de `OnSuccess`, y **`restore` → `step_failed` +
    `uninstall_finished:false`**, interpretado con `ParseUninstallFlags` con
    `--strategy restore --restore-manifest <ruta válida>` y también sin manifiesto, para distinguir
    «ruta ignorada» de «ruta ausente»).
  - Texto de terminal que alimenta el flujo: la salida de `RunHeadless` y de `RunHeadlessUninstall`
    para éxito, `--dry-run`, guarda, fallo con reversión (exitosa y fallida), degradados, un arnés
    externo cuyo falso invoca la devolución de descarga con `DownloadEventFn == nil`, un
    `OnSuccess` que registra el contenido del buffer al ser llamado (orden de D4), fallo al leer el
    manifiesto y fallo al registrar la selección. En la desinstalación de terminal se cubre
    además `Uninstall failed:` con `Rollback: succeeded|failed`.
- `detect`: `RunWindowsDetect` llama al real `system.Detect` (git, curl, npm de la máquina) y no
  tiene costura, así que los bytes completos no son reproducibles. Se fijan tres piezas:
  (1) un **golden de forma** de la corrida real de `RunWindowsDetect`, con los valores
  dependientes de la máquina enmascarados (nombres y orden de claves, tipos, `[]` frente a `null`
  en `detected_agents`, salto de línea final), que protege el sobre que reescribe el paso 4.2;
  (2) `detected_agents` con carpetas de configuración y registro falsos; (3) el bloque
  `dependencies` mediante `toWindowsDependenciesResponse` con un reporte fijo (con y sin listas
  `null`). Las pruebas actuales (`windows_dependencies_test.go`) no se tocan. Con la costura de D7,
  `internal/app` prueba la respuesta completa con detector falso.
- Sensibilidad: por cada familia de golden se demuestra que la prueba falla si se altera un campo
  a mano (y se registra la salida en el informe de apply). Para los grupos 3 a 7 se registra además
  la salida RED (fallo de compilación o de aserción) antes de implementar.
- Consumidores equivalentes: una prueba compara el resultado de `app` con la respuesta de
  `headless` para la misma entrada (escenario «Dos consumidores obtienen el mismo resultado»).
- `--events-file` (tee del flujo a un archivo) ya lo cubre
  `TestRunWindowsInstall_WritesJSONStreamToEventsFile` y no se toca `windows.go:239-314`.
- Alcance de las corridas: las líneas base y los cierres usan `-skip 'TestAddToUserPath'` y se
  limitan a paquetes con `TestMain` hermético (`headless`, `internal/install`) o se confirma que
  `package main` no llega a la autoinstalación (el PATH de usuario vive en el registro de Windows
  y un directorio `LOCALAPPDATA` aislado no lo aísla).
- Seguridad de ALTO-adyacente (gates del proposal): dry-run sin mutación (se compara el árbol de
  archivos antes y después), guarda que aborta sin escribir, `OnSuccess` no se llama ante fallo ni
  `--dry-run`, y restaurar/borrar/renombrar backup sobre ranuras reales fabricadas.

Pruebas de las suites existentes que deben seguir sin editar: todo `cmd/active-stack/headless/`,
`cmd/active-stack/*_test.go`, `internal/tui/`. Cliente del instalador de Windows
(`installer/windows/ui/*.Tests`): sus pruebas parsean JSON de ejemplo y, según
`ProcessInstallerEngineClientTests.cs`, simulan el proceso; no ejecutan el binario de Go
(SUPOSICIÓN a confirmar al correrlas, tarea 7.4). Los goldens de Go son entonces la única prueba
byte a byte del contrato, y se documenta que las suites .NET no la reemplazan.

### D12. Orden de movimiento y reversibilidad (los pasos coinciden con los grupos de `tasks.md`)

1. Grupos 1 y 2: goldens y pruebas de caracterización (solo pruebas).
2. Grupo 3: `internal/app` con la prueba de dependencias y los tipos base, sin consumidores.
3. Grupo 4: lecturas puras (agentes, opciones, starters). `headless` delega.
4. Grupo 5: backups y acciones.
5. Grupo 6: `Install` con el observador y los resultados; `headless` renderiza el texto.
6. Grupo 7: `Uninstall` con sus dos rutas.
7. Grupo 8: verificación final y gates.

Cada grupo termina con las suites de `headless`, TUI y goldens en verde y se guarda en **un commit
local por grupo** (con la autorización del responsable, que cubre `CLAUDE.md` §3). El SHA del
commit de los grupos 1 y 2 se registra en el informe de apply: es el punto de retorno y la
referencia de inmutabilidad. Si un paso rompe un golden, se vuelve al commit del grupo anterior y
no se edita el golden. Un `git diff <SHA grupos 1-2>` sobre `cmd/active-stack/headless/testdata/
contract` y sobre los archivos `*golden*_test.go` que salga vacío al final demuestra que ningún
golden se editó después (un diff contra `origin/main-UI` no lo detectaría, porque son archivos
nuevos). Los gates de producción se miden contra la base fija `b2e49f8`, no contra una referencia
móvil.

Checkpoints de revisión (governance MEDIO): pausa para Emiliano Caceres tras el grupo 2 (contrato
fijado) y tras el grupo 6 (instalación, la pieza ALTO-adyacente).

## Risks / Trade-offs

- **[Cambiar el texto o su orden altera el flujo JSON de Windows]** → goldens del flujo y del texto
  antes de mover (D11) y observador que reproduce el orden de hoy (D4).
- **[Unificar las dos rutas de desinstalación cambia Windows]** → no se unifican; la prueba fija el
  fallo de `restore` (D5).
- **[El orquestador de llamadas es ALTO-adyacente]** → gates del proposal: diff sin cambios en los
  cinco paquetes ALTO, pruebas de dry-run, guarda, reversión y `OnSuccess`, revisión de Emiliano.
- **[Conflictos con `main` en `windows.go`/`executor.go` en la sincronización semanal]** →
  decisión de destino del PR (proposal); goldens detectan una mala resolución; PR corto y fusión
  rápida.
- **[Goldens frágiles por rutas o marcas de tiempo]** → normalización mínima y portable (D11); nada
  más se normaliza.
- **[Que `app` crezca más de lo que se usa]** → solo las operaciones que hoy tienen consumidor en
  `headless` o que una ficha posterior de la lista ya pide (D3); nada de catálogo completo ni plan
  estructurado.
- **[Dependencia `tui` → `headless` invertida sigue]** → conocida y aceptada (D10).
- **[No hay CI de pruebas en Linux]** → hoy solo existe `release.yml` en `windows-latest`; el
  workflow de pruebas llega con GUI-01. Los goldens podrían romper en Linux recién entonces. Se
  exige una corrida en Linux o WSL antes del PR, o se registra expresamente como no verificada.
- **[Los `fakeExec*` de las pruebas actuales no cubren todo]** → si un golden necesita un falso
  nuevo, se agrega como archivo de prueba y se registra; no se cambia producción para hacerlo
  posible.

## Open Questions

- Nombres definitivos de los tipos de `app` (D3 es un borrador): se cierran en la fase RED sin
  cambiar los requisitos.
- Si, tras fusionar, la TUI pasa a depender de `app` y se elimina la dependencia invertida: change
  posterior, sin efecto en este.
