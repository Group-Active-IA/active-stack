# Proposal: gui-capa-compartida

> Ficha GUI-03 de la interfaz visual (`knowledge-base/entrega/GUI-03.md`). Fase F1, hito A de
> [`docs/gui/propuesta.md`](../../../docs/gui/propuesta.md). Responsable: Giuliano Espejo
> Mezzabotta. Revisa: Emiliano Caceres. Base: `origin/main-UI` en `b2e49f8`. Rama:
> `ui03-gui-capa-compartida-UI`. Modo SDD, governance medio. Destino del PR decidido por el
> responsable el 2026-11-30: `main-UI` (ver «Decisiones del responsable»).

## Why

Los casos de uso del motor (detectar agentes y dependencias, armar las opciones de instalación,
listar starters, listar y accionar backups, planificar y ejecutar install y uninstall) viven hoy
en `cmd/active-stack/headless/`, mezclados con la lectura de flags, la serialización JSON del
contrato de Windows y el texto de terminal. La GUI (GUI-02, GUI-05, GUI-06, GUI-08 y GUI-09)
necesita esos mismos casos de uso y no puede importar `package main` ni copiar el JSON de
Windows. Sin una capa común habría dos implementaciones de cada operación (la propuesta lo marca
como riesgo: «El instalador Windows y la GUI se superponen: doble mantenimiento»). Hay que
extraerla ahora, antes de que GUI-05, GUI-06 y GUI-08 la necesiten, y sin cambiar ni un byte de lo
que hoy ven el instalador de Windows y la TUI.

## What Changes

- Paquete nuevo `internal/app/` con los casos de uso, tipos de entrada y de resultado sin
  etiquetas JSON ni texto de terminal. Dirección de dependencias: `app` depende del motor
  (`model`, `install`, `uninstall`, `backup`, `pipeline`, `system`, `verify`, `i18n`);
  `headless` y la futura GUI dependen de `app`; `app` no importa `cmd/...`, `headless`,
  `internal/tui` ni `internal/gui`.
- `cmd/active-stack/headless/` pasa a ser una capa de transporte: lee flags, llama a `app`,
  convierte el resultado al JSON del contrato de Windows o al texto de terminal y escribe en
  `stdout`. Sus funciones exportadas (`RunWindows*`, `RunHeadless*`, `Parse*Flags`,
  `BuildStarterInstallParams`, `SetDetectDepsForFn`) conservan firma y comportamiento.
- Antes de mover código se agregan pruebas de caracterización que fijan, byte a byte, la salida
  actual del contrato de Windows (modo RED/GREEN de refactor: las pruebas nacen en verde sobre el
  código sin tocar y deben seguir en verde después).
- Una prueba de arquitectura comprueba que `app` no importa `cmd/...`, `headless`, `internal/tui`
  ni `internal/gui`.
- **Sin cambio de comportamiento.** Dos diferencias que ya existen entre rutas (uninstall de
  Windows frente a uninstall de terminal; ver design.md D5) se conservan tal cual. El defecto de
  `windows uninstall --strategy restore` y el buffer `plain` sin uso se derivan a un change propio
  en `main` (decisión del responsable, 2026-11-30); no se arreglan acá.
- Fuera de alcance: la TUI (`internal/tui`, que hoy importa `headless`), el cableado de
  `package main`, la vista previa estructurada del motor (GUI-08), el backup manual y previo a
  restaurar (GUI-09), la salida completa del catálogo (GUI-05) y cualquier código del servidor
  (GUI-02).

## Capabilities

### New Capabilities

- `app-layer`: la capa de aplicación común del motor. Qué operaciones expone, que sus resultados
  coinciden con los que hoy entrega el contrato de Windows y que la dependencia es de un solo
  sentido (la capa no conoce a sus consumidores).

### Modified Capabilities

Ninguna. Las specs `windows-install-contract`, `windows-hub-contract`, `windows-gui-engine-client`
y `windows-gui-localization` no cambian de requisito: el contrato de Windows queda idéntico y se
protege con pruebas, no con texto nuevo en esas specs. Se evaluó `skip_specs: true` y se
descartó: el cambio crea un contrato interno durable del que dependen cinco fichas posteriores
(GUI-05, 06, 08, 09 y el servidor), y esa dependencia merece requisitos verificables propios. Los
requisitos de `app-layer` se escriben como comportamiento (resultados equivalentes, un solo
sentido de dependencia) y los nombres de funciones quedan en design.md.

## Impact

- Código nuevo: `internal/app/` (paquete nuevo, sin consumidores externos hasta GUI-02).
- Código modificado: `cmd/active-stack/headless/{windows.go,windows_backups.go,
  windows_backups_action.go,windows_starters.go,windows_uninstall_options.go,executor.go,
  uninstall_executor.go,starter_params.go,gate_seam.go}` (pasan a delegar en `app`; los tipos de
  flags `ParsedFlags`, `ParsedUninstallFlags` y `ParsedStarterAddFlags` no cambian).
- Pruebas nuevas: goldens del contrato de Windows en `cmd/active-stack/headless/testdata/` y
  pruebas unitarias y de arquitectura de `internal/app/`.
- Sin cambios en `internal/{backup,filemerge,pipeline,install,uninstall}` (governance ALTO), en
  `internal/tui`, en `cmd/active-stack/*.go` (`package main`), en el catálogo ni en
  `installer/windows/`.
- Dependencias de la ficha: GUI-00 (ya fusionada). Desbloquea GUI-05, GUI-08 y GUI-09 y aporta
  casos de uso a GUI-06.

## Clasificación

- **Modo:** SDD (lo fija la ficha GUI-03; la decisión D7 de la propuesta GUI también recomienda
  SDD). Hay un contrato público que no debe cambiar y varios consumidores futuros.
- **Governance:** MEDIO, como indica la ficha. Los paquetes que se modifican son `headless` (cmd)
  y el nuevo `app`, equivalentes a «adapters e installers» de `CLAUDE.md` §4 (implementa con
  checkpoints).
- **Por qué no se eleva a ALTO:** el código movido llama a `install.BuildPlan`,
  `uninstall.BuildPlan`, `pipeline.Orchestrator`, `backup.RestoreService/DeleteBackup/RenameBackup`,
  pero no modifica esos paquetes; solo cambia quién los llama. El snapshot previo a escribir, los
  markers de `filemerge` y el rollback viven dentro de los pasos del plan y no se tocan.
- **Qué riesgo sí queda («ALTO-adyacente») y qué gates se aplican:** el orquestador de llamadas
  decide *cuándo* corre el plan. Un error ahí (saltear la guarda de dependencias, ejecutar en
  `--dry-run`, llamar a `OnSuccess` tras un fallo, no revertir) puede dañar configuración del
  usuario aunque los paquetes ALTO sean correctos. Gates: (1) `git diff --stat b2e49f8` (base fija, no una referencia móvil) sin cambios en
  los cinco paquetes ALTO; (2) caracterización previa de dry-run sin mutación, guarda de dependencias
  que aborta antes de escribir, rollback, `OnSuccess` solo tras éxito y acciones de backup
  (restaurar, borrar, renombrar); (3) un commit local por grupo de tareas, con el SHA de los grupos 1 y 2 registrado y un diff final
  de los goldens contra ese SHA que debe salir vacío; (4) pausas de revisión de Emiliano Caceres
  tras el grupo 2 (goldens fijados) y tras el grupo 6 (instalación), además de la revisión previa a
  fusionar; (5) si algún
  paquete ALTO necesitara cambiar, se detiene el trabajo y ese cambio va en un PR propio con
  governance ALTO (`docs/reglas-para-trabajar-en-la-ui.md` §3).

## Decisiones del responsable (2026-11-30)

Giuliano Espejo Mezzabotta resolvió el `(TBD)` de la ficha y el destino del hallazgo.

1. **Destino del PR: (a) PR a `main-UI`** desde `ui03-gui-capa-compartida-UI`. Motivos
   registrados: la capa es exclusiva de la interfaz (nada en `main` la consume; el instalador de
   Windows y la TUI no cambian) y las reglas (`docs/reglas-para-trabajar-en-la-ui.md` §1 y §3)
   mandan lo exclusivo de la UI a `main-UI`. La casilla «Este PR no toca paquetes fuera de la UI» de
   la plantilla `ui.md` queda sin marcar y el PR lo explica (toca `cmd/active-stack/headless/`).
   Riesgo aceptado: `headless` tuvo 6 commits desde septiembre (el último, 2026-11-18, `cdd1f24`);
   un cambio de `main` en `windows.go` o `executor.go` produciría conflictos en la sincronización
   semanal, que los goldens permiten detectar. Se reabre solo si GUI-08 o GUI-09 se asignan a `main`
   o si `main` toca `headless` antes de fusionar.
2. **Defecto de `windows uninstall --strategy restore` y buffer `plain` sin uso: change propio en
   `main`, fuera de GUI-03.** Este change los conserva tal cual y los fija con un golden de
   caracterización (design.md D5); no los arregla. Derivación: abrir en `main` un change de
   corrección (por ejemplo `windows-uninstall-restore`) por el flujo normal; cuando se fusione,
   actualizará el golden de este change en la sincronización.

### Alternativas descartadas para el destino

- (b) PR propio a `main` con una rama sin `-UI` y la carpeta del change movida: descartada, la
  capa no sirve a `main` y obligaba a rehacer la rama base.
- (c) Dividir (pruebas de caracterización a `main`, extracción a `main-UI`): descartada, parte el
  change y complica la reseña sin un consumidor en `main` que lo justifique.

## Knowledge Base Impact

- `docs/gui/propuesta.md` (publicado en `main` por la rama `docs/gui-NN-<tema>`): §9 «Estructura de
  carpetas» ya nombra `internal/app/`; corresponde agregar la lista de operaciones expuestas y la
  regla de dependencia de un solo sentido. §10 riesgos: anotar la mitigación aplicada.
- `ARCHITECTURE.md` (va a `main-UI` con este change): en §1.2, la fila de rutas
  `internal/app/` pasa de «capa compartida» a «capa de aplicación: casos de uso del motor sin JSON
  ni texto»; y en §5 (estructura de paquetes) se agrega `internal/app/` con su regla de
  dependencia.
- `knowledge-base/entrega/GUI-03.md` y `CHANGES.md` (seguimiento, van a `main` por una rama
  `docs/gui-NN-<tema>` y no en este PR): la ficha hoy se contradice (línea 6 dice «PR a `main-UI`»,
  línea 25 dice destino `(TBD)`); hay que cerrar el `(TBD)` con `main-UI` (2026-11-30), registrar la
  derivación del defecto de `restore` y la evidencia de cierre.
- `openspec/specs/app-layer/spec.md`: nace al archivar este change.
- No cambian `CLAUDE.md`/`AGENTS.md` (el §5 de interfaz visual ya describe la capa).
