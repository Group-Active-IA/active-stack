# Roadmap activo

## Interfaz visual (GUI)

Empezá por el [índice de la interfaz](docs/gui/index.md). [Propuesta](docs/gui/propuesta.md) · [Reglas de trabajo](docs/reglas-para-trabajar-en-la-ui.md).

| Ficha | Resultado | Depende de | Responsable | Estado |
|---|---|---|---|---|
| Preparación del repo | Repo ordenado, propuesta y método versionados | Ninguna | Juan Cruz Robledo | integrada ([PR #97](https://github.com/Group-Active-IA/active-stack/pull/97)) |
| [GUI-00](knowledge-base/entrega/GUI-00.md) | Decisiones, pruebas técnicas y división de tareas | Preparación del repo | Juan Cruz Robledo | cerrada para el desarrollo; consulta y archivo pendientes |
| [GUI-01](knowledge-base/entrega/GUI-01.md) | Los PR corren pruebas automáticas (`ci-pr`) | GUI-00 | Matías Torres | fusionada ([PR #108](https://github.com/Group-Active-IA/active-stack/pull/108)) |
| [GUI-02](knowledge-base/entrega/GUI-02.md) | `active-stack gui` levanta un servidor local seguro (`gui-servidor-seguro`) | GUI-00 | Gianfranco Canciani | fusionada ([PR #107](https://github.com/Group-Active-IA/active-stack/pull/107)) |
| [GUI-03](knowledge-base/entrega/GUI-03.md) | Capa de aplicación común extraída de `headless` (`gui-capa-compartida`) | GUI-00 | Giuliano Espejo Mezzabotta | fusionada ([PR #113](https://github.com/Group-Active-IA/active-stack/pull/113)) |
| [GUI-04](knowledge-base/entrega/GUI-04.md) | Aplicación web embebida, navegación y componentes base (`gui-frontend-base`) | GUI-00 | Emiliano Caceres | fusionada ([PR #111](https://github.com/Group-Active-IA/active-stack/pull/111)) |
| [GUI-05](knowledge-base/entrega/GUI-05.md) | Catálogo completo y registro de componentes (`gui-catalogo-y-registro`) | GUI-02, GUI-03, GUI-04 | Matías Torres | Fusionado en `main-UI` en `b9b1d03` ([PR #121](https://github.com/Group-Active-IA/active-stack/pull/121)); archivo pendiente |
| [GUI-06](knowledge-base/entrega/GUI-06.md) | Esta máquina en lectura: agentes, dependencias y backups (`gui-maquina-lectura`) | GUI-05 | Matías Torres | Fusionado en `main-UI` en `05154b4` ([PR #122](https://github.com/Group-Active-IA/active-stack/pull/122)); archivo pendiente |
| [GUI-07](knowledge-base/entrega/GUI-07.md) | Tres estados por agente (`gui-estado-de-agentes`) | GUI-06 | Matías Torres | Fusionado en `main-UI` en `85045c9` ([PR #124](https://github.com/Group-Active-IA/active-stack/pull/124)); archivo pendiente |
| [GUI-08](knowledge-base/entrega/GUI-08.md) | Vista previa estructurada del motor (`motor-plan-estructurado`) | GUI-03 | Matías Torres | Fusionado en `main-UI` en `415bb24` ([PR #118](https://github.com/Group-Active-IA/active-stack/pull/118)); archivo pendiente |
| [GUI-09](knowledge-base/entrega/GUI-09.md) | Backup manual, backup previo a restaurar y registro de operaciones (`motor-backup-manual-y-previo`) | GUI-03 | Matías Torres | Fusionado en `main-UI` en `cbd6bbd` ([PR #117](https://github.com/Group-Active-IA/active-stack/pull/117)); archivo pendiente |
| [GUI-10](knowledge-base/entrega/GUI-10.md) | Instalar, reinstalar, desinstalar y permisos desde la interfaz (`gui-maquina-acciones`) | GUI-07, GUI-08, GUI-09 | Matías Torres | Fusionado en `main-UI` en `4fde3c0` ([PR #125](https://github.com/Group-Active-IA/active-stack/pull/125)); archivo pendiente |
| [GUI-11](knowledge-base/entrega/GUI-11.md) | Verificar y actualizar desde la interfaz (`gui-verificacion-y-actualizacion`) | GUI-10 | Matías Torres | Fusionado en `main-UI` en `5857f80` ([PR #128](https://github.com/Group-Active-IA/active-stack/pull/128)); archivo pendiente |
| [GUI-12](knowledge-base/entrega/GUI-12.md) | Agregar, crear y clonar proyectos (`gui-registro-de-proyectos`) | GUI-05 | Matías Torres | Fusionado en `main-UI` en `0d9805a` ([PR #123](https://github.com/Group-Active-IA/active-stack/pull/123)); archivo pendiente |
| [GUI-13](knowledge-base/entrega/GUI-13.md) | Resumen y arneses de un proyecto (`gui-resumen-y-arneses`) | GUI-12 | Matías Torres | Fusionado en `main-UI` en `2a8eca1` ([PR #126](https://github.com/Group-Active-IA/active-stack/pull/126)); archivo pendiente |
| [GUI-14](knowledge-base/entrega/GUI-14.md) | Documentos del proyecto en lectura (`gui-documentos`) | GUI-12 | Matías Torres | Fusionado en `main-UI` en `a7e5b96` ([PR #127](https://github.com/Group-Active-IA/active-stack/pull/127)); archivo pendiente |
| [GUI-15](knowledge-base/entrega/GUI-15.md) | Sesiones en terminal embebida (`gui-sesiones-terminal`) | GUI-13 | Matías Torres | Fusionado en `main-UI` en `fa507f5` ([PR #129](https://github.com/Group-Active-IA/active-stack/pull/129)); archivo pendiente |
| [GUI-16](knowledge-base/entrega/GUI-16.md) | Reconexión, eventos y guardado (`gui-eventos-y-guardado`) | GUI-15 | Matías Torres | Fusionado en `main-UI` en `335640e` ([PR #132](https://github.com/Group-Active-IA/active-stack/pull/132)); archivo pendiente |
| [GUI-17](knowledge-base/entrega/GUI-17.md) | Una carpeta de trabajo por sesión (`gui-worktrees`) | GUI-15 | Matías Torres | Fusionado en `main-UI` en `5cd75e2` ([PR #131](https://github.com/Group-Active-IA/active-stack/pull/131)); archivo pendiente |
| [GUI-18](knowledge-base/entrega/GUI-18.md) | Mis fichas y revisiones (`gui-trabajo`) | GUI-16 | Matías Torres | Fusionado en `main-UI` en `ff2d61f` ([PR #134](https://github.com/Group-Active-IA/active-stack/pull/134)); archivo pendiente |
| [GUI-19](knowledge-base/entrega/GUI-19.md) | Fases de fundación y pedido al agente (`gui-fundacion`) | GUI-16 | Matías Torres | Fusionado en `main-UI` en `f20d05a` ([PR #133](https://github.com/Group-Active-IA/active-stack/pull/133)); archivo pendiente |
| [GUI-20](knowledge-base/entrega/GUI-20.md) | Chat con Claude Code (`gui-driver-claude`) | GUI-16, GUI-17 | Matías Torres | Fusionado en `main-UI` en `e377598` ([PR #135](https://github.com/Group-Active-IA/active-stack/pull/135)); archivo pendiente |
| [GUI-21](knowledge-base/entrega/GUI-21.md) | Aprobar y rechazar viendo el cambio (`gui-autorizaciones`) | GUI-20 | Matías Torres | Fusionado en `main-UI` en `d705af0` ([PR #136](https://github.com/Group-Active-IA/active-stack/pull/136)); archivo pendiente |
| [GUI-22](knowledge-base/entrega/GUI-22.md) | Chat con Codex (`gui-driver-codex`) | GUI-21 | Matías Torres | Fusionado en `main-UI` en `ef5cf1d` ([PR #138](https://github.com/Group-Active-IA/active-stack/pull/138)); archivo pendiente |
| [GUI-23](knowledge-base/entrega/GUI-23.md) | Driver común ACP (`gui-driver-acp`) | GUI-21 | Matías Torres | Fusionado en `main-UI` en `b31c460` ([PR #137](https://github.com/Group-Active-IA/active-stack/pull/137)); archivo pendiente |
| [GUI-24](knowledge-base/entrega/GUI-24.md) | Chat con OpenCode (`gui-driver-opencode`) | GUI-23 | Matías Torres | Fusionado en `main-UI` en `b94856d` ([PR #140](https://github.com/Group-Active-IA/active-stack/pull/140)); archivo pendiente |
| [GUI-25](knowledge-base/entrega/GUI-25.md) | Consumo y evidencia de uso (`gui-uso-y-evidencia`) | GUI-22, GUI-24 | Matías Torres | Fusionado en `main-UI` en `89acc4d` ([PR #141](https://github.com/Group-Active-IA/active-stack/pull/141)); archivo pendiente |
| [GUI-26](knowledge-base/entrega/GUI-26.md) | Elegir modelos por fase sin perderlos al reinstalar (`motor-modelos-por-fase`) | GUI-11 | Matías Torres | Fusionado en `main-UI` en `fe8d06b` ([PR #130](https://github.com/Group-Active-IA/active-stack/pull/130)); archivo pendiente |
| [GUI-27](knowledge-base/entrega/GUI-27.md) | Entrada por problema y configuración (`gui-configuracion-e-intencion`) | GUI-21, GUI-26 | Matías Torres | Fusionado en `main-UI` en `88df658` ([PR #139](https://github.com/Group-Active-IA/active-stack/pull/139)); archivo pendiente |

Reparto **aprobado** por Juan Cruz Robledo el 2026-11-30. Cada ficha tiene su detalle y sus criterios en `knowledge-base/entrega/`. Revisa cada PR la persona siguiente en esta ronda: Gianfranco → Giuliano → Emiliano → Matías → Gianfranco (el trabajo de cada uno lo revisa quien le sigue). Estado y responsables se siguen en [ClickUp](https://app.clickup.com/1600300000005032/v/l/li/1600300000050818).

### Hito A: ver y administrar

```mermaid
flowchart LR
  G00["GUI-00"]
  G01["GUI-01 ci-pr"]
  G02["GUI-02 gui-servidor-seguro"]
  G03["GUI-03 gui-capa-compartida"]
  G04["GUI-04 gui-frontend-base"]
  G05["GUI-05 gui-catalogo-y-registro"]
  G06["GUI-06 gui-maquina-lectura"]
  G07["GUI-07 gui-estado-de-agentes"]
  G08["GUI-08 motor-plan-estructurado"]
  G09["GUI-09 motor-backup-manual-y-previo"]
  G10["GUI-10 gui-maquina-acciones"]
  G11["GUI-11 gui-verificacion-y-actualizacion"]
  G12["GUI-12 gui-registro-de-proyectos"]
  G13["GUI-13 gui-resumen-y-arneses"]
  G14["GUI-14 gui-documentos"]
  G00 --> G01
  G00 --> G02
  G00 --> G03
  G00 --> G04
  G02 --> G05
  G03 --> G05
  G04 --> G05
  G05 --> G06
  G06 --> G07
  G03 --> G08
  G03 --> G09
  G07 --> G10
  G08 --> G10
  G09 --> G10
  G10 --> G11
  G05 --> G12
  G12 --> G13
  G12 --> G14
```

## Cambios de OpenSpec abiertos

- [active-delivery en OpenCode](openspec/changes/active-delivery-opencode/proposal.md): distribuye la skill y su guía de entrega también a OpenCode; implementado, en revisión en el PR 210.
- [Fundación y cierre de cambios](openspec/changes/v0-9-2-delivery/proposal.md) (0.9.2): publicado; falta la evidencia final de tiempo, tokens y costo para archivar.
- [Línea base OPSX](openspec/changes/opsx-baseline/proposal.md): 10 de 16 tareas.
- [Pilotos de modelo y caché](openspec/changes/opsx-model-cache-pilots/proposal.md): 8 de 12 tareas.

## Modo equipo + Engram Cloud

[Trabajo en equipo e incorporación guiada en Active Stack](docs/research/trabajo-en-equipo-active-stack-2026-11-18.md)

- [Guía de implementación en equipo](docs/guia-implementacion-equipo.md): frase de inicio «Soy <nombre>, quiero implementar lo mío».
- [Roadmap integrado](docs/roadmap-implementacion-equipo.md): fichas R-01 a R-25, responsables, dependencias y decisiones abiertas.
- [Estado del equipo](docs/estado-equipo.md): único escritor, el dueño.
- [Modo equipo](docs/equipo.md) y [memoria de equipo con Engram Cloud](docs/engram-cloud-equipo.md): guías de lo construido (R-22, [ficha](docs/equipo/fichas/R-22.md); PR en el [informe](docs/equipo/informes/R-22.md)).
- [Pruebas pendientes](docs/pruebas-pendientes.md): Codex real, dos personas, cloud real y otros sistemas; se retoman con «continuar».
- [R-27: aviso y actualización del binario](docs/equipo/fichas/R-27-autoactualizacion.md): pendiente, avisa y pide confirmación; nunca actualiza solo.
- Planes de origen: [trabajo en equipo](docs/plan-trabajo-en-equipo.md) y [Engram Cloud](docs/plan-engram-cloud-equipo.md).
