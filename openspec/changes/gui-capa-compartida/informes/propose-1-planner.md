# Informe: propose, intento 1, planner

Autor: subagente planner (Claude Code, fase propose del change `gui-capa-compartida`, ficha GUI-03,
2026-11-30). Rama `ui03-gui-capa-compartida-UI`, base `origin/main-UI` en `b2e49f8`. Sin código de
producción, sin commits, sin pushes, sin `go build`. Solo artefactos de OpenSpec.

Artefactos: `proposal.md`, `specs/app-layer/spec.md`, `design.md`, `tasks.md`.
`openspec validate gui-capa-compartida --strict`: **valid**. `openspec status`: 4/4 artefactos.

## EVIDENCIA (verificado leyendo el árbol de `main-UI`)

- `RunHeadless` escribe texto de terminal y `runWindowsPipeline` lo reenvía línea por línea como
  eventos `step_output` (`cmd/active-stack/headless/windows.go:291-304`); el texto incluye glifos,
  reporte de verify y degradados (`executor.go:42-62`, `:158-172`). El texto es parte del contrato
  JSON.
- Las dos rutas de desinstalación difieren: `RunHeadlessUninstall` pasa `OverwriteEdited` y lee el
  manifiesto (`uninstall_executor.go:46-66`); `RunWindowsUninstall` no (`windows.go:351-355`).
  `internal/uninstall/plan.go:52-53` devuelve error si la estrategia es `restore` sin manifiesto.
  Consecuencia: `windows uninstall --strategy restore` no puede funcionar. El buffer `plain`
  (`windows.go:345`) nunca se escribe, así que `:418-429` no emite nada.
- `internal/tui` importa `headless` (`internal/tui/model.go:10`, `uninstall_screen.go:9`), una
  dependencia de `internal` hacia `cmd`.
- El cableado (`agentRegistryAdapter`, verify, `BuildPlanFn` con `assets.SkillsFS`, `OnSuccess` con
  `update.*`) está en `package main` (`main.go:172-190`, `:232-250`, `:342-410`;
  `windows_dispatch.go:110-133`) y está repetido entre `main.go` y `windows_dispatch.go`.
- Las pruebas actuales decodifican estructuras parciales (p. ej. `windows_test.go:644-756`); no hay
  goldens del contrato. Precedente de goldens: `internal/install/no_team_golden_test.go`.
- `headless` tuvo 6 commits desde septiembre; el último, `cdd1f24`, del 2026-11-18 (`git log`).
- Tamaño: unas 2.128 líneas de producción en `headless` (12 archivos); 7.643 con pruebas.
- `RunWindowsDetect` llama al `system.Detect` real (`windows.go:128`, `internal/system/detect.go:46-66`).
- La TUI lista backups con `backup.ListManifests` (`internal/tui/backups_screen.go:32`); el contrato
  de Windows lee las dos ranuras fijas (`windows_backups.go:24`, `:89-107`).
- Reglas de la UI: `docs/reglas-para-trabajar-en-la-ui.md` §1 (changes de OpenSpec y
  `ARCHITECTURE.md` de la UI van a `main-UI`), §3 (`internal/app/` en PR propio; fuera de la UI,
  `main` si también le sirve a `main`, `main-UI` si es exclusivo), §6 (CI), §9 (agentes).
- Propuesta GUI: §3 «Arquitectura» (capa de aplicación entre servidor y motor), F1
  («Extraer la capa de aplicación desde `headless` sin cambiar comportamiento»), §9 «Estructura de
  carpetas» y «API local», §10 riesgos (superposición con el instalador de Windows), D8.
- Specs vigentes relevantes: `windows-hub-contract` (ya tiene un requisito de refactor que prohíbe
  cambiar el comportamiento observable), `windows-install-contract`, `windows-gui-engine-client`.

## JUICIO (mi evaluación, discutible)

- **Spec nueva `app-layer` en lugar de `skip_specs`.** Es un contrato interno durable del que
  dependen cinco fichas posteriores; los requisitos se escribieron como comportamiento (resultados
  equivalentes, un solo sentido de dependencia, inyección) y sin identificadores de Go, que quedan
  en design.md. No se modifican las specs `windows-*`.
- **Governance MEDIO se mantiene.** No se modifica ningún paquete ALTO; pero el orquestador de
  llamadas es ALTO-adyacente (decide cuándo corre el plan: guarda, dry-run, reversión,
  `OnSuccess`). Por eso los gates extra: diff vacío en los cinco paquetes ALTO, caracterización
  de esos puntos y revisión de Emiliano.
- **No unificar las dos desinstalaciones.** Unificarlas cambiaría Windows. Se fijan con una prueba
  y el defecto se informa (no se arregla acá: «lo que main también necesita se hace en main»).
- **TUI sin migrar y cableado sin mover.** Mantienen la zona de la ficha (`internal/app/` y
  `headless/`) y reducen el riesgo; GUI-02 usa `cmd/active-stack/gui.go` (también `package main`)
  y GUI-08 extrae el cableado repetido.
- **Recomendación de destino: (a) `main-UI`.** La capa es exclusiva de la interfaz y la regla manda
  lo exclusivo a `main-UI`. Cambia si GUI-08/09 se llevan a `main` o si `main` toca `headless`
  antes de fusionar. No se decidió; consta como decisión del responsable.
- Los tipos de `app` llevan textos localizados y sin etiquetas JSON: Windows y la GUI comparten la
  fuente de los textos y evolucionan sus formas por separado.

## SUPOSICIÓN (no verificado)

- Las suites .NET (`installer/windows/ui/*.Tests`) parsean JSON de ejemplo y simulan el proceso; no
  ejecutan el binario de Go (por nombres de archivo: `ProcessInstallerEngineClientTests.cs`,
  `*ParserTests.cs`). No se abrió su contenido; la tarea 7.4 lo confirma y, si `dotnet` no está
  disponible, lo registra.
- `go list -deps` es utilizable dentro de `go test` en el CI de Windows y Linux (se asume por la
  cadena de herramientas estándar).
- El alias de tipo `type StarterCatalog = app.StarterCatalog` mantiene compilables
  `cmd/active-stack/*` y sus pruebas; no se compiló.
- `GUI-08` es la primera ficha que ejecuta instalaciones desde la GUI (por la tabla de la propuesta
  §12: `motor-plan-estructurado` y `gui-maquina-acciones`); si no lo fuera, la extracción del
  cableado cambia de dueño.
- Las tareas 1.3 a 2.4 asumen que los falsos `fakeExec*` y las costuras existentes bastan para
  producir flujos deterministas; si falta un falso, se agrega como archivo de prueba (riesgo
  declarado en design.md).

## Decisiones pendientes del responsable

1. **Destino del PR** (`(TBD)` de la ficha): (a) `main-UI`, (b) `main` con rama sin `-UI`, (c)
   pruebas de caracterización a `main` y extracción a `main-UI`. Recomendación (a). Detalle y
   criterios en `proposal.md` («Decisión pendiente del responsable»).
2. **Defecto de `windows uninstall --strategy restore`**: ¿change propio en `main`?
3. (Diferible) Migración de la TUI a `app` y extracción del cableado repetido (GUI-08).

## Fuentes

`knowledge-base/entrega/GUI-03.md`; `docs/gui/propuesta.md` (§3, F1, §9, §10, §11 D8, §12);
`docs/reglas-para-trabajar-en-la-ui.md`; `CLAUDE.md` (§3, §4, §5); `ARCHITECTURE.md` §1.2, §5;
`cmd/active-stack/headless/*.go` y sus pruebas; `cmd/active-stack/{main,windows_dispatch,
starter_add,tui_wiring}.go`; `internal/tui/{model,uninstall_screen,backups_screen}.go`;
`internal/uninstall/plan.go`; `internal/system/detect.go`; `internal/install/no_team_golden_test.go`;
`openspec/specs/{windows-hub-contract,windows-install-contract,windows-gui-engine-client}`;
`openspec/changes/gui-decisiones-y-pruebas/*`; `openspec/changes/archive/2026-11-13-claude-native-opsx/*`
(formato de `Clasificación` y de informe); `git log` sobre `cmd/active-stack/headless`.
