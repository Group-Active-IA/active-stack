# Informe: propose, intento 2, plan-reviewer

Autor: subagente plan-reviewer (2026-11-30). Segunda ronda sobre el change `gui-capa-compartida`
(ficha GUI-03). Rama verificada: `ui03-gui-capa-compartida-UI`. Sin ediciones de artefactos ni de
código, sin commits, sin build, sin `go test ./...` completo. Decisiones del responsable
(PR a `main-UI`; defecto `restore` y buffer `plain` a un change propio en `main`) tomadas como
dadas.

**Veredicto: PLAN APTO.** Los 5 MAYOR del intento 1 están cerrados; de los 13 MENOR, 12 cerrados y
1 parcial (m1). Aparecen 6 observaciones nuevas, todas MENOR y de coherencia entre secciones
(texto viejo que no se actualizó); ninguna cambia el diseño. Recomiendo corregirlas en el mismo
commit de propose, pero no bloquean apply.

## Comandos y reutilización

| Comando | Hora | Resultado |
|---|---|---|
| `git diff --stat HEAD -- cmd internal` y `git status --short cmd internal` | 20:15 | vacío: ningún archivo de código cambió desde la primera ronda |
| `openspec validate gui-capa-compartida --strict` | 20:15 | `Change 'gui-capa-compartida' is valid` |
| `go test ./cmd/active-stack/headless/... ./internal/tui/...` | 20:02 (ronda 1) | ok; reutilizado porque el código no cambió |

## Estado de los hallazgos del intento 1

| Id | Estado | Fuente de la corrección |
|---|---|---|
| M1 `detect` | **Cerrado** | spec: requisito propio «La respuesta de detect conserva su forma y su contenido» con dos escenarios; el requisito de «idénticos byte a byte» ya no lista `detect`. design D7 y D11 (tres piezas: golden de forma de la corrida real con valores enmascarados, `detected_agents` con falsos, `dependencies` con reporte fijo). tasks 1.6 y 1.7. Ahora lo prometido coincide con lo verificable. |
| M2 envoltorios no exportados | **Cerrado** | design D2 («Envoltorios no exportados que se conservan»: `detectAgents`, `detectSupportedAgents`, `toWindowsDependenciesResponse`, `runWindowsPipeline`, misma firma, los dos primeros delegan y convierten a `[]string`); tasks encabezado («Ninguna prueba preexistente se edita») y 4.2. Queda un resto textual en D11 (ver N2). |
| M3 destino | **Cerrado** | proposal «Decisiones del responsable» (con motivos, riesgo aceptado y alternativas descartadas), design «Decisiones del responsable», tasks encabezado; ya no hay tarea de destino. La contradicción de líneas 6 y 25 de la ficha se deriva a la rama `docs/gui-NN` (proposal KB Impact, tasks follow-up), correcto porque la ficha va a `main`. |
| M4 reversibilidad e inmutabilidad | **Cerrado** | tasks: commit local por grupo (3.4, 4.6, 5.3, 6.5, 7.6), SHA de los grupos 0 a 2 en 2.7, gate 8.3 (`git diff <SHA>` sobre `testdata/contract` y `*golden*_test.go` vacío, y `git diff b2e49f8 -- '*_test.go'` sin aserciones modificadas), gate 8.2 contra `b2e49f8`. design D12 y proposal Clasificación gates (1), (3). |
| M5 fallo de ejecución en desinstalaciones | **Cerrado** | tasks 2.3 (terminal: `Uninstall failed:` con `Rollback: succeeded|failed`), 2.4 (Windows: fallo con reversión exitosa y fallida, `Details` del error, fallo de `OnSuccess` en `windows.go:440-445`), 7.1; spec: escenarios «Flujos de desinstalación de Windows» y «Fallo de ejecución por la terminal»; design D11. |
| m1 `OnDownload` nulo | **Parcial** | design D3 («Descargas»): `app` asigna `opts.OnDownload` solo si el observador implementa `DownloadObserver`; tasks 2.2 y 6.1; spec escenario «Evento de descarga sin observador de descargas». Falta decir cómo lo resuelve `headless` (ver N4). |
| m2 orden de `OnSuccess` | **Cerrado** | design D4 («Orden de `OnSuccess`»: envoltorio de `headless` que imprime verify y degradados antes del `OnSuccess` original); tasks 2.2 y 6.3; spec «El registro de la selección conserva su lugar en el texto». El envoltorio es siempre no nulo, así que también cubre el caso sin `OnSuccess` original. |
| m3 costura global | **Cerrado** (con resto en N1) | design D3 (`InstallRequest.DetectDeps`) y D7; tasks 6.1 y 6.2; spec: el requisito de inyección suma «ni guardar estado global modificable». |
| m4 grep 7.5 | **Cerrado** | tasks 7.5: `encoding/json`, `json:"`, `fmt.Fprint`, `os.Stdout`, `os.Getenv`, `os.Args`, `"flag"`, o prueba de reflexión. |
| m5 prueba de dependencias | **Cerrado** | design D1 y tasks 3.1: `forbiddenImports` pura con prueba sobre listas falsas, comparación por segmentos, `exec.LookPath("go")` con `t.Skip`, `-deps` sin `-test`. |
| m6 backups | **Cerrado** | design D8 (`*BackupListError`, `ErrBackupNotFound`, `ErrUnknownBackupAction`, error crudo; id inexistente gana sobre acción desconocida); tasks 1.5, 5.1, 5.2; spec: «almacén ilegible». |
| m7 normalización | **Cerrado** | design D11 y tasks 1.2 y 2.1: `<PROJECT>`, `uninstall.SetSnapshotCreate`, `NoSelfInstall` y falsos de descarga. |
| m8 Linux | **Cerrado** | design Riesgos y tasks 8.1: corrida en Linux o WSL antes del PR, o registro expreso de «sin verificar en Linux». Es la mitigación posible hoy (verificado: solo existe `release.yml` en `windows-latest`). |
| m9 PATH de usuario | **Cerrado** | tasks 0.2, 1.1, 8.1 y design D11: `-skip 'TestAddToUserPath'` (verificado: `internal/system/path_test.go:13,46,79` define `TestAddToUserPathAlreadyPresent`, `...AddsToProcessEnv`, `...NoOpOnNonWindows`) y acotación de paquetes. Verificado también que `cmd/active-stack/*_test.go` solo menciona `--no-self-install` en listas de argumentos esperados, lo que apoya la hipótesis de 0.2. Residuo menor en N5. |
| m10 restore y `plain` | **Cerrado** | tasks 2.5 (con y sin `--restore-manifest` vía `ParseUninstallFlags`), design D5 (`plain` sin golden propio, cubierto por 2.4); spec con dos escenarios. |
| m11 numeración D12 | **Cerrado** | design D12 lista los mismos pasos que los grupos. |
| m12 `StarterCatalog` | **Cerrado** | design D3 (cuatro firmas con la fuente `starter_params.go`), tasks 4.5 (`%w`, `errors.Is`). |
| m13 checkpoints | **Cerrado** | tasks 2.8 y 6.5; proposal gate (4); design D12. |
| Spec 1, 2, 3 | **Cerrado** | escenarios de flujos de desinstalación y de starters; tarea 4.4 para «Dos consumidores» (compara `app` con `headless`); nota de `--events-file` en D11. |
| Sensibilidad y RED | **Cerrado** | design D11 («Sensibilidad») y tasks 1.3 y 8.5 (salida RED por grupo y pruebas de sensibilidad en el informe de apply). |

## Lo nuevo, revisado

- **Envoltorio `OnSuccess` y orden del texto (D4, 6.3, spec).** Correcto y coherente con
  `executor.go:158-179`: hoy el reporte de verify y los degradados se imprimen antes de
  `OnSuccess`; el envoltorio siempre presente los imprime y recién entonces invoca el original;
  `app` lo llama solo tras éxito. Los degradados los acumula el observador de `headless`, que
  existe antes. El mensaje de error de `OnSuccess` se imprime después, como hoy. El caso 2.2 con
  buffer inspeccionado lo prueba. Sin objeciones; solo la incoherencia textual N3.
- **`DownloadObserver` opcional.** Resuelve el riesgo real (`internal/install/steps.go:81`
  distingue `OnDownload == nil`). Matiz pendiente en N4.
- **`InstallRequest.DetectDeps`.** Resuelve m3 y satisface el requisito de inyección sin estado
  global. `SetDetectDepsForFn` conserva su variable en `headless` (como hoy), así que `gate_test.go`
  no cambia. Resto textual en N1.
- **Tarea 0.2 (autoinstalación y PATH).** Razonable: la verificación es previa a las corridas y su
  resultado decide el alcance de 1.1, 2.7 y 8.1. El `-skip` cubre las únicas pruebas conocidas
  que tocan el PATH real. Observación N5.
- **Checkpoints 2.8 y 6.5.** Cumplen «implementa con checkpoints» de `CLAUDE.md` §4. Observación N6
  sobre el orden de 2.7 y 2.8.
- **Contradicciones nuevas entre artefactos:** ninguna sustancial; las que hay son restos de texto
  anterior (N1 a N3).

## Observaciones nuevas (todas MENOR)

- **N1. Inventario obsoleto.** design.md, tabla «Inventario», fila «Costura de pruebas de la
  guarda»: dice «`app` define la variable; `headless.SetDetectDepsForFn` delega». Contradice D3 y
  D7 (la costura es `InstallRequest.DetectDeps`; la variable queda en `headless`). Corregir la fila.
- **N2. Excepción vieja en D11.** design D11, primer párrafo: «no se editan después, salvo los puntos
  de llamada a funciones no exportadas que cambien de firma». Contradice D2 y el encabezado de
  tasks («no hay excepción»). Quitar la salvedad para no habilitar ediciones que el gate 8.3
  prohíbe.
- **N3. D4 con dos descripciones.** El primer párrafo de D4 dice que el reporte de verify y el
  resumen de degradados se devuelven en el `Outcome` y los imprime `headless` después; el párrafo
  «Orden de `OnSuccess`» dice que los imprime el envoltorio dentro de la llamada. Es la segunda
  la que coincide con 6.3. Ajustar el primero («todo lo demás, salvo el reporte de verify y los
  degradados, que imprime el envoltorio antes de `OnSuccess`»).
- **N4. `DownloadObserver` y el observador de `headless`.** Un mismo tipo Go no puede implementar
  una interfaz «a veces». Para que `opts.OnDownload` quede nulo en la terminal y no nulo en
  Windows, `headless` necesita dos tipos de observador (o dos envoltorios) elegidos según
  `params.DownloadEventFn != nil`. Conviene decirlo en D3 o en 6.3; el caso 2.2 con
  `DownloadEventFn == nil` ya lo protege, pero la implementación debería nacer sabiéndolo. Además,
  en D3 el viñeta de «Descargas» quedó con la descripción de `UninstallRequest` pegada en medio de
  la frase (error de maquetación).
- **N5. Alcance de 8.1.** «`go test ./...` acotado como indica 0.2» es ambiguo: 0.2 solo audita
  `cmd/active-stack/*_test.go`. Otros paquetes (`internal/system`, `internal/harness/external`)
  tocan el PATH; tienen `TestMain` hermético (`external`) o quedan cubiertos por el `-skip`
  (`system`). Declarar en 0.2 que también se revisó `grep -rn AddToUserPath --include=*_test.go`
  y listar el comando exacto resultante.
- **N6. Orden de 2.7 y 2.8.** El SHA de punto de retorno se registra en 2.7, antes de la revisión
  de Emiliano (2.8). Si la revisión pide cambiar un golden, hay que recomitir y volver a registrar
  el SHA (todavía sobre código de producción intacto). Agregar esa frase a 2.8. Nota de proceso, no
  de diseño: los checkpoints pueden demorar el apply; los grupos 3 a 5 no dependen de la reseña
  de 6.5 pero sí de 2.8 en la redacción actual.

## SUPOSICIÓN (no verificado)

- Que la prueba de forma de `detect` (1.6a) pueda enmascarar de forma estable la lista de
  dependencias de una máquina real (longitud variable); se demostrará al capturarla.
- Que un paso con reversión fallida sea construible con los falsos existentes de `uninstall`
  (2.3 y 2.4); se comprueba en apply.
- Las suposiciones heredadas (suites .NET, `go list` en Linux) siguen vigentes (tareas 7.4 y 3.1).

## Fuentes

`informes/propose-2-planner.md`; `informes/propose-1-plan-reviewer.md`; `proposal.md`, `design.md`,
`tasks.md` y `specs/app-layer/spec.md` actualizados; `cmd/active-stack/headless/executor.go:158-179`;
`internal/install/steps.go:81`; `internal/system/path_test.go`; `git status` y `git diff --stat`
sobre `cmd` e `internal`; `openspec validate`.

## Contaminación

Leí el informe del planner de la ronda 2 antes de abrir los artefactos, y mi informe de la ronda 1.
Cada estado de la tabla se verificó contra el texto actual de los artefactos y, donde corresponde,
contra el código; N1 a N6 no figuran en el informe del planner.
