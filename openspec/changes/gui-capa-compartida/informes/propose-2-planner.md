# Informe: propose, intento 2, planner

Autor: subagente planner (Claude Code, 2026-11-30). Encargo: corregir solo la lista de
`informes/propose-1-plan-reviewer.md` (APTO CON CORRECCIONES: 5 MAYOR, 13 MENOR) y registrar las
decisiones del responsable. Sin código de producción, sin commits, misma rama
(`ui03-gui-capa-compartida-UI`). `openspec validate gui-capa-compartida --strict`: **valid**.

## Decisiones del responsable registradas (Giuliano Espejo, 2026-11-30)

- Destino del PR: **(a) `main-UI`**. Las opciones (b) y (c) pasaron a «Alternativas descartadas» en
  `proposal.md`; la decisión salió de las tareas (ya no hay 8.5 de destino) y consta también en
  `design.md` («Decisiones del responsable») y en el encabezado de `tasks.md`.
- Defecto de `windows uninstall --strategy restore` y buffer `plain` sin uso: **change propio en
  `main`**, fuera de GUI-03. Documentado como derivación (`proposal.md`, `design.md` D5,
  seguimiento en `tasks.md`); el golden lo fija tal como está hoy, pasando por `ParseUninstallFlags`
  con `--restore-manifest` y también sin manifiesto (tarea 2.5).

## Hallazgo → cambio aplicado

| Hallazgo | Cambio | Dónde |
|---|---|---|
| M1 | `detect` se fija en tres piezas: golden de forma de la corrida real con valores enmascarados, `detected_agents` con falsos y `dependencies` con reporte fijo. El requisito «idénticos byte a byte» se parte: las respuestas de lectura sin `detect` por un lado, y un requisito propio de `detect` (sobre y contenido con entradas fijas) por otro, con dos escenarios. | spec (dos requisitos); design D7 y D11; tasks 1.6, 1.7 |
| M2 | `headless` conserva con la misma firma `detectAgents`, `detectSupportedAgents`, `toWindowsDependenciesResponse` y `runWindowsPipeline`; los dos primeros delegan en `app` y convierten a `string`. Se eliminó la excepción de «editar puntos de llamada» de las tareas. | design D2; tasks encabezado, 4.2 |
| M3 | Destino decidido y registrado con fecha; `(b)`/`(c)` descartadas; la tarea de destino eliminada. La contradicción de la ficha (líneas 6 y 25) queda como acción de la rama `docs/gui-NN` hacia `main`. | proposal («Decisiones del responsable», KB Impact); design; tasks encabezado y follow-up |
| M4 | Un commit local por grupo, SHA de los grupos 0 a 2 registrado (2.7), diff final de goldens contra ese SHA (8.3), gate ALTO y de producción contra la base fija `b2e49f8` (8.2). | proposal Clasificación gates 1 y 3; design D12; tasks 2.7, 8.2, 8.3 y cierre de cada grupo |
| M5 | Casos de «paso falla durante la ejecución con reversión exitosa y fallida» en la desinstalación de terminal y en la de Windows (esta última, única cobertura del bloque con `plain`), más fallo de `OnSuccess` en Windows. Escenarios nuevos en el spec. | spec (requisito de desinstalación); design D11; tasks 2.3, 2.4, 7.1 |
| m1 | `DownloadObserver` opcional: `app` asigna `opts.OnDownload` solo si el observador lo implementa. Caso de `RunHeadless` con arnés externo y `DownloadEventFn == nil`. Escenario en el spec. | design D3, D11; tasks 2.2, 6.1; spec (instalación) |
| m2 | `OnSuccess` envoltorio en `headless` que imprime el reporte de verify y el resumen de degradados antes del `OnSuccess` original; caso con `OnSuccess` que inspecciona el buffer. Escenario en el spec. | design D4, D11; tasks 2.2, 6.3; spec (instalación) |
| m3 | La costura de la guarda es `InstallRequest.DetectDeps`; `SetDetectDepsForFn` conserva su variable en `headless` y la inyecta. El requisito de inyección prohíbe además estado global modificable. | design D3 y D7; tasks 6.1, 6.2; spec (inyección) |
| m4 | Gate 7.5 ampliado a `json:"`, `os.Getenv`, `os.Args`, `"flag"`, o prueba de reflexión. | tasks 7.5 |
| m5 | Verificador puro `forbiddenImports` con su prueba sobre listas falsas, comparación por segmentos, `exec.LookPath("go")` con `t.Skip`, `-deps` sin `-test` declarado. | design D1; tasks 3.1 |
| m6 | `*BackupListError`, `ErrBackupNotFound`, `ErrUnknownBackupAction` y error crudo de la acción; orden de chequeo (id antes que acción). Casos: acción desconocida con id existente y con id inexistente, y manifiesto ilegible. | design D8, D11; tasks 1.5, 5.1, 5.2; spec (acciones de backup) |
| m7 | Normalización `<PROJECT>` además de `<HOME>`; costuras de `uninstall` (`uninstall.SetSnapshotCreate`) en la lista; `NoSelfInstall` y falsos de descarga fijados por la dependencia de `runtime.GOOS`. | design D11; tasks 1.2, 2.1 |
| m8 | Se exige una corrida en Linux o WSL antes del PR, o un registro expreso de «sin verificar en Linux»; nota de que solo existe `release.yml` en `windows-latest`. | design Riesgos; tasks 8.1 |
| m9 | Las corridas usan `-skip 'TestAddToUserPath'` y se acotan a paquetes con `TestMain` hermético; tarea 0.2 confirma qué pruebas de `package main` llegan a la autoinstalación (el PATH de usuario no se aísla con `LOCALAPPDATA`). | design D11; tasks encabezado, 0.2, 1.1, 8.1 |
| m10 | Golden de `restore` por `ParseUninstallFlags` con `--restore-manifest` válido y también sin manifiesto; `plain` documentado como sin golden propio, cubierto por 2.4. | design D5, D11; tasks 2.4, 2.5; spec (restore con y sin manifiesto) |
| m11 | D12 lista los mismos pasos que los grupos de `tasks.md` (backups ya no se repite). | design D12 |
| m12 | `StarterCatalog` con las cuatro firmas; la cadena de errores con `%w` se conserva (`errors.Is`). | design D3; tasks 4.5 |
| m13 | Checkpoints de revisión de Emiliano tras el grupo 2 (2.8) y tras el grupo 6 (6.5). | proposal Clasificación gate 4; design D12; tasks 2.8, 6.5 |
| Redacción del spec 1 | Escenarios para los flujos de `windows uninstall` y `windows starters install`. | spec |
| Redacción del spec 2 | Tarea que prueba «Dos consumidores obtienen el mismo resultado» (compara `app` con `headless`). | tasks 4.4; spec |
| Redacción del spec 3 | `--events-file`: nota de que lo cubre la prueba existente y no se toca `windows.go:239-314`. | design D11 |
| Extra (JUICIO del reviewer) | Prueba de sensibilidad por familia de golden y registro de la salida RED en los grupos 3 a 7. | design D11; tasks 1.3, 8.5 |

## EVIDENCIA

- La tarea 0.2 no se ejecutó: es trabajo de apply. Se verificó antes, con grep, que existen
  `TestAddToUserPath*` en `internal/system/path_test.go` (el `-skip` es útil) y que `SetAddToUserPathFn`
  solo se instala en los `TestMain` de `headless` e `internal/install`.
- Citas nuevas verificadas en `b2e49f8`: `internal/install/steps.go:81` y las llamadas internas del
  reviewer (`windows_detect_agents_test.go:31`, `windows_dependencies_test.go:21`,
  `windows_pipeline_test.go:138`) las tomé del informe del reviewer sin reabrirlas.

## SUPOSICIÓN (no verificado)

- Que el envoltorio `OnSuccess` de `headless` reproduce exactamente el orden de hoy porque los
  degradados los acumula el observador de `headless`; el golden de 2.2 con el `OnSuccess` que
  inspecciona el buffer lo demostrará en apply.
- Las suposiciones del intento 1 sobre las suites .NET y `go list` en CI Linux siguen vigentes
  (tareas 7.4 y 3.1).

## Fuentes

`informes/propose-1-plan-reviewer.md`; `informes/propose-1-planner.md`; los cuatro artefactos del
change; mensaje del coordinador con las decisiones del responsable (2026-11-30); grep sobre
`TestAddToUserPath` y `SetAddToUserPathFn`.

## Ronda 2 del reviewer (PLAN APTO, N1 a N6)

Aplicado sin tocar nada más: N1 (fila del inventario alineada con `InstallRequest.DetectDeps`, design Inventario), N2 (D11 sin la salvedad de editar puntos de llamada), N3 (D4: el envoltorio imprime verify y degradados antes de `OnSuccess`), N4 (D3: dos tipos de observador según `DownloadEventFn != nil` y viñeta «Descargas» separada de `UninstallRequest`; tarea 6.3), N5 (tareas 0.2 y 8.1: grep de `AddToUserPath` sobre las demás pruebas y comando exacto), N6 (tarea 2.8: SHA definitivo tras la revisión de Emiliano). `openspec validate --strict`: valid.
