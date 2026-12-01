# Active Stack — Arquitectura (blueprint v0)

> Instalador **methodology-first** del harness de desarrollo asistido por IA.
> Materializa el `MANUAL-METODOLOGICO.md`: un comando instala y configura el
> sustrato (harnesses), y un único orquestador de fundación deja el proyecto
> listo para el ciclo OPSX (`explore → propose → apply → verify → archive`).

Estado: **planificación**. Este documento es la fuente de verdad del diseño
mientras arrancamos. Se construye desde cero, portando la infraestructura
probada del active-stack actual (no reescribiéndola a ciegas).

---

## 1. Qué es (y qué NO es)

**Es:** un configurador del harness metodológico. Toma el/los agente(s) de IA
del usuario y les inyecta, de forma modular y actualizable, los harnesses que
exige la metodología.

**NO es** (decisión: sacar del scope, no van en la metodología):

- ❌ GGA (code review en commit) — harness aparte, no parte del ciclo SDD.
- ❌ Themes / statusline / keybindings — cosmético.
- ❌ Persona como producto de marketing ("Your own Gentleman!").
- ❌ Framing "supercharge any agent" / relación con Gentleman.Dots.

La persona puede sobrevivir como harness **opcional** (configuración), sin el
envoltorio de marketing.

### 1.1 Mantener / Modificar / Sacar

El repo es nuevo por el volumen de cambios, pero NO se tira todo. Buckets:

| Bucket | Qué | Detalle |
|--------|-----|---------|
| **MANTENER** | Núcleo del instalador e interfaz | Detección OS/deps, adapters por agente, backup/rollback, merge por markers, pipeline, verify, y la **interfaz de install/uninstall** de la TUI. |
| **MODIFICAR** | Flujo de instalación + branding | El **flujo de install se rediseña**: antes era selección de componentes por agente; ahora hay **muchos más módulos (harnesses)** → selección/agrupación por harness, árbol de deps entre harnesses, modos. Limpiar todo leftover `gentle-ai` / `gentle-stack` / `Gentleman.Dots`. |
| **SACAR** | Lo no-metodológico | GGA, theme, persona-marketing, statusline, keybindings, framing "supercharge any agent". |

> Nota: el flujo de install **no es un port directo** — es un rediseño. La
> mecánica de bajo nivel (merge, backup, adapters) se reusa; la **orquestación
> de qué se instala y cómo se presenta** se rehace alrededor del catálogo de
> harnesses (§3). El uninstall se mantiene pero debe entender harnesses, no
> componentes viejos.

### 1.2 Interfaz visual: ampliación del alcance

Aprobada el 2026-11-30 (ficha [GUI-00](knowledge-base/entrega/GUI-00.md)). El producto suma una
**interfaz visual local** sobre el mismo motor: ver el estado de los proyectos, administrar la
máquina sin romper la configuración y dirigir agentes con aprobaciones informadas. Se levanta
con `active-stack gui` desde el mismo binario. Todavía no está construida.

| Hito | Qué suma |
|------|----------|
| A | Ver y administrar: catálogo, máquina y proyectos |
| B | Trabajar desde el panel: sesiones en terminal, fichas y fundación |
| C | Dirigir agentes: chat, aprobaciones, más agentes y consumo |

Límites decididos:

- Corre en la máquina de la persona y escucha solo en `127.0.0.1`; no es un servicio en la nube.
- No lee, guarda ni transmite credenciales de ningún agente; el inicio de sesión ocurre en el
  agente oficial.
- No reemplaza a la TUI ni al instalador de Windows (este se reevalúa después del hito B).
- No es un editor de código ni se presenta como el producto de un proveedor.
- Las pantallas no preguntan por nombres de agente ni de harness: los datos salen del catálogo.

Rutas:

| Ruta | Qué es | Regla de dependencia |
|------|--------|----------------------|
| `cmd/active-stack/gui.go` | Entrypoint de `active-stack gui`, `package main` | Compone `internal/gui` y `internal/app`; no lo importa nadie |
| `internal/gui/` | Servidor local (`127.0.0.1`) y assets de la interfaz | Importa `internal/app`; no lo importa `internal/app` (regla de un solo sentido, ver abajo) |
| `web/` | Cliente web servido por `internal/gui` | Sin Go; no participa de la regla de dependencias |
| `internal/app/` | Capa de aplicación compartida (GUI-03): detección, opciones, starters, backups, install/uninstall sin JSON ni flags | Importa solo el motor (`internal/{model,install,uninstall,backup,pipeline,system,verify,i18n}`); NUNCA importa `cmd/active-stack`, `cmd/active-stack/headless`, `internal/tui` ni `internal/gui` (ni sus subpaquetes). Verificado por una prueba (`internal/app/deps_test.go`, `go list -deps`) |

`cmd/active-stack/headless/` (contrato JSON del instalador de Windows) consume `internal/app` de la
misma manera que `internal/gui`: la dependencia es de un solo sentido, de los transportes hacia
`internal/app`, nunca al revés. El chat con agentes de la fase F6 depende de la respuesta sobre
términos de uso `(TBD)`. Detalle: [propuesta](docs/gui/propuesta.md) (donde difiera de las
[reglas](docs/reglas-para-trabajar-en-la-ui.md) o de GUI-00, valen estas).

---

## 2. Definición de Harness

Un **harness** es cualquier módulo que prepara o guía el entorno de la IA.
**No es sinónimo de "repo".** Se materializa de tres formas:

| Forma | Qué es | Origen | Ejemplos |
|-------|--------|--------|----------|
| **Skill** | `SKILL.md` + assets, cargada bajo demanda | repo propio o de terceros, se baja al instalar | kb-creator, roadmap-generator, agent-instruction, active-orchestrator, skill-registry (propias); find-skill, skill-creator, emil-design-eng, design-taste-frontend-v1 (terceros; las dos de diseño, Claude/Codex/OpenCode y pineadas por SHA) |
| **Configuración** | Texto/archivos que configuran el agente | bundleado en el instalador | `sdd-orchestrator` (orquestador con toggles: TDD, Engram, …), config de `AGENTS.md`/`CLAUDE.md`, permisos, MCP |
| **Herramienta externa** | Binario/servicio de terceros | instalado/configurado, no es nuestro repo | Engram, OpenSpec CLI, Context7 (MCP) |

Principio: el instalador no instala "repos", instala **harnesses**, y cada
harness sabe cómo se materializa.

### 2.1 El harness `sdd-orchestrator` (clave)

Es un harness de **configuración** que arma el orquestador SDD con piezas
**toggleables modularmente**. El usuario elige qué capacidades activar:

- Estricto TDD (sí/no)
- Memoria Engram (sí/no)
- Routing de modelos por fase (sí/no)
- Delegación a sub-agentes (sí/no)
- Governance por dominio (sí/no)
- … (extensible)

Para Claude (`ConfigDeliveryManagedSkill`) se conserva la entrega por capas de 03:
la skill explícita `/sdd-orchestrator`, con `disable-model-invocation: true`, marca
de propiedad y módulos según toggles, y el bloque universal de `CLAUDE.md`
(`active-stack:universal-rules`). Una versión insuficiente o desconocida conserva
el bloque legado; la detección y sus avisos siguen siendo específicos de Claude.
La partición sigue `openspec/matriz-reglas-opsx.md`.

En Codex Machine, el resultado se entrega como skill administrada de invocación
explícita `$sdd-orchestrator`, con política en `agents/openai.yaml`, módulos por
acción y reglas universales en `AGENTS.md`. La instalación Project conserva su
entrega legada. El adapter resuelve las rutas de destino. El ciclo de migración
mantiene un punto persistente de reversión con estado esperado por archivo; una
edición posterior genera un conflicto recuperable. El mismo enum de entrega se
despacha por cliente en instalación, verificación y retiro, preservando opciones
Claude y estados de escritura Codex. Antigravity y OpenCode conservan su estrategia
de entrega. La aceptación por cliente e interfaz se registra en el
change `codex-native-opsx`.

> Hoy los toggles salen del catálogo (`toggles:` en `harnesses.yaml`): el usuario
> **no** los elige en la TUI/GUI, que solo muestran harnesses. Por eso una capacidad
> opt-in (que el usuario deba poder activar o no) va como **harness `config` propio**
> con sección propia en el archivo de instrucciones (`active-stack:<id>`), registrada
> en `sectionFragments` de `internal/harness/config` (`isOwnedSection` la protege del
> purge). `design-mockups` se inyecta a Claude, Codex, OpenCode y Antigravity bajo el mismo marker. En Full se instala automáticamente; en Custom se selecciona. Depende de la skill embebida `design-system`, que Active Orchestrator invoca tras la KB para registrar una política persistente: `system-and-mockups`, `system-only`, `off` o `deferred`. Solo el primer modo exige un sistema aprobado y mockups HTML/CSS aprobados por change. `off` evita nuevas solicitudes de mockup; `deferred` retoma la elección en el primer change visual. Proyectos con una fundación anterior agregan `visual_design` al estado sin repetir fases. Nombre y logo pueden quedar `(TBD)` en rutas estables. En `verify`, Playwright es opcional y existe checklist manual. No requiere Artifact Design ni servicio externo.

---

## 3. Catálogo de harnesses (embebido)

El instalador lleva embebido un **catálogo maestro** (p. ej. `harnesses.yaml`)
que es la fuente de verdad de qué harnesses existen. Cada entrada declara:

```yaml
- id: kb-creator
  type: skill            # skill | config | external
  source:
    repo: Group-Active-IA/kb-creator
    ref: latest          # tag/branch/commit
  install_modes: [full]  # lite | full | ...
  depends_on: [openspec] # otros harness id
  agents: [claude, opencode, ...]   # dónde aplica
- id: sdd-orchestrator
  type: config
  toggles: [tdd, engram, model-routing, delegation, governance]
  install_modes: [lite, full]
  ...
- id: design-mockups
  type: config           # sección propia: <!-- active-stack:design-mockups -->
  install_modes: [full]
  agents: [claude, codex, opencode, antigravity]
  depends_on: [sdd-orchestrator, design-system]
- id: design-system
  type: skill
  source: { method: embed }
  install_modes: [full]
  agents: [claude, codex, opencode, antigravity]
- id: engram-cloud
  type: config           # sección propia: <!-- active-stack:engram-cloud -->
  install_modes: [full]
  agents: [claude, codex]   # OpenCode y Antigravity quedan fuera
  depends_on: [engram, sdd-orchestrator]
- id: playwright
  type: external
  external: { method: mcp, mcp: { name: playwright, command: npx, args: [-y, "@playwright/mcp@<x.y.z>"] } }
  install_modes: [full]
  agents: [claude, codex, opencode, antigravity] # el install externo saltea agentes no soportados
- id: engram
  type: external
  install: { method: homebrew | download, ... }
```

La TUI lee este catálogo para construir la lista de selección. Para
agregar/actualizar un harness se toca el catálogo y se saca release del
instalador (tradeoff aceptado: simple y versionado con el instalador).

---

## 4. Flujo de uso

### 4.1 Instalación (una vez por máquina)

```
active-stack install  →  TUI (Bubbletea)
  1. Detectar OS/arch/agentes/deps
  2. Elegir agente(s)
  3. Elegir modo (Lite / Full / Custom)
  4. Resolver catálogo → árbol de dependencias de harnesses
  5. Backup de configs existentes
  6. Instalar deps externas (Engram, OpenSpec) + harnesses
  7. Inyectar configs por agente (merge por markers)
  8. Verificar (health checks)
```

### 4.2 Fundación del proyecto (una vez por proyecto)

Un **único comando** que orquesta la fase de fundación con lazy-loading de
skills, en este orden (evolución de la skill `active-orchestrator`):

```
1. openspec init        (solo la carpeta openspec/)
2. kb-creator           (armar knowledge-base/)
3. design-system        (guardar elección visual; crear sistema si se elige)
4. roadmap-generator    (armar CHANGES.md)
5. find-skill           (instalar skills faltantes según stack)
6. skill-registry       (indexar skills instaladas)
7. agent-instruction    (armar AGENTS.md/CLAUDE.md con todas las referencias)
```

### 4.3 Ciclo iterativo (por change)

`explore → propose → apply → verify → archive`, vía OPSX. El orquestador
delega a sub-agentes; OpenSpec CLI es la fuente de verdad del estado.

---

## 5. Arquitectura del instalador (Go + Bubbletea)

Se **porta** la infraestructura probada del active-stack actual (260+ tests):

```
cmd/active-stack/            entrypoint CLI
internal/
  system/                detección OS/arch/WSL/Termux, deps, guards   [PORT]
  catalog/               parseo del harnesses.yaml embebido           [NEW]
  model/                 tipos de dominio (harness, agente, modo)     [PORT/adapt]
  planner/               grafo de dependencias, orden, review payload [PORT]
  agents/                adapters por agente (claude/opencode/...)    [PORT, slim]
  harness/               install/inject por tipo de harness           [NEW]
    skill/  config/  external/
    hooks/               hooks de lectura de memoria (Claude y Codex)  [NEW]
    proxyreg/            registro del proxy en la entrada MCP de Engram [NEW]
    autosync/            ENGRAM_CLOUD_AUTOSYNC en el entorno del MCP   [NEW]
  jsonedit/              editor mínimo de JSON que conserva bytes ajenos [NEW]
  memory/                modo de memoria por proyecto, rama y slug,     [NEW]
                         etiquetado de guardados (PrepareSave)
    projectinit/         `memory init`: .engram/ y .gitignore del proyecto [NEW]
  memoryproxy/           proxy MCP stdio que etiqueta el guardado       [NEW]
  filemerge/             merge por markers (inyectar sin pisar)       [PORT]
  backup/                snapshot + restore de configs                [PORT]
  pipeline/              ejecución por etapas + rollback              [PORT]
  verify/                health checks post-install                   [PORT]
  tui/                   Bubbletea (sin theme cosmético del viejo)    [PORT, slim]
  app/                   capa de aplicación compartida (GUI-03): detección,    [NEW]
                         opciones, starters, backups, install/uninstall sin
                         JSON ni flags; headless y gui la consumen
  gui/                   servidor local de la interfaz visual (GUI-02 en     [NEW]
                         adelante), consume internal/app
assets/                  catálogo + configs bundleadas (sdd-orchestrator, etc.)
```

`[PORT]` = traer del repo actual y limpiar. `[NEW]` = construir.
Se descarta: `components/gga`, `components/theme`, `components/persona`
(marketing), `components/permissions` se mantiene (seguridad no es opcional).

**Regla de dependencia de un solo sentido de `internal/app/` (GUI-03).** `internal/app` importa
solo el motor (`internal/{model,install,uninstall,backup,pipeline,system,verify,i18n}`) y la
biblioteca estándar; nunca importa `cmd/active-stack`, `cmd/active-stack/headless`, `internal/tui`
ni `internal/gui` (ni sus subpaquetes). Los transportes (`cmd/active-stack/headless`, `internal/gui`
y la raíz de composición en `package main`) importan `internal/app`, nunca al revés. Una prueba
(`internal/app/deps_test.go`, `go list -deps -f '{{.ImportPath}}' .`) falla si aparece alguno de
esos paquetes prohibidos, comparando por segmento completo de ruta (`internal/tui` coincide con
`internal/tui/...`, pero no con `internal/tuiextra`). `internal/tui` no se migra a `internal/app`
en GUI-03: sigue importando `cmd/active-stack/headless` solo por `ParsedUninstallFlags`, una
dependencia invertida ya existente y aceptada (ver `openspec/changes/gui-capa-compartida/design.md`
D10).

### 5.1 Memoria de equipo con Engram Cloud (`engram-cloud`)

`engram-cloud` es un harness `config` (Full automático, Custom seleccionable, solo
Claude y Codex, depende de `engram` y `sdd-orchestrator`). Inyecta la sección propia
`active-stack:engram-cloud` en `CLAUDE.md` / `AGENTS.md` (registrada en
`sectionFragments`, protegida del purge por `isOwnedSection`); no edita
`engram-protocol.md`. Nada se activa solo: el proyecto opta con el marcador
`.engram/active-stack.json` (`{"memory_policy": "cloud-branch"}`), que crea
`active-stack memory init`. Sin marcador, ningún guardado se reescribe.

| Pieza | Paquete | Qué hace |
|---|---|---|
| Modo, rama y slug | `internal/memory` | `Detect(dir)` decide `off` / `cloud-branch`, la rama y el slug (git de solo lectura). `PrepareSave` etiqueta un guardado |
| Config por proyecto | `internal/memory/projectinit` | Crea o completa `.engram/config.json` y `.engram/active-stack.json` y las reglas de `.gitignore`; solo **propone** el commit |
| Proxy de guardado | `internal/memoryproxy` | `active-stack memory proxy -- <comando de Engram>`: proxy MCP stdio, etiqueta `mem_save` y las vías narrativas, deja pasar el resto byte a byte y falla abierto |
| Registro del proxy | `internal/harness/proxyreg` | Reescribe la entrada `engram` de `~/.claude.json` y de `~/.codex/config.toml` para arrancar el proxy; backup, idempotente, mismos bytes al quitar |
| Hooks de lectura | `internal/harness/hooks` | `session-start` y `pre-read` en `~/.claude/settings.json` y `~/.codex/config.toml`; agregan la rama actual como contexto y nunca bloquean |
| Autosync | `internal/harness/autosync` | `ENGRAM_CLOUD_AUTOSYNC=1` en el entorno del MCP de Engram |
| Edición de JSON | `internal/jsonedit` | Editor mínimo compartido por hooks, proxyreg y projectinit (no usa `filemerge`: `MergeJSONObjects` reemplaza arrays) |
| Verificación | `internal/verify` | Checks `cloud:*` solo de lectura, solo si el harness está instalado, solo Claude y Codex, es/en |

**Decisión DA-13: proxy y no hook de guardado.** El diseño original etiquetaba con
un hook `PreToolUse` que reescribe la entrada (`updatedInput`). Se midió (R-05,
Claude Code 2.1.327, Windows, Engram 3.7.2, plugin 0.1.22): el hook corre en
paralelo con el `PreToolUse` del propio plugin de Engram y su reescritura se
descarta bajo carga (9/12 contra 12/12 del proxy). Por eso el guardado se etiqueta
con un **proxy MCP** entre el agente y Engram, en Claude y en Codex, y **no se
instala ningún hook de guardado**. Los hooks de lectura se mantienen. El proxy no
agrega tokens propios y, ante error o más de 3 s, reenvía el mensaje original.

**Pieza de modo equipo (sin Engram).** `active-delivery` lee `.active-stack/team.json`
(contrato en `assets/skills/active-delivery/references/team-mode.md`, validador
`team.py`), `roadmap-generator` verifica las fichas (`fichas.py`) y
`active-orchestrator` funda y actualiza el equipo (fase `team-mode`, acción
`:team`; fase `memory-policy`, acción `:memory`). El harness `permissions` agrega en
Claude `deny` de push a `main`. Guías: [docs/equipo.md](docs/equipo.md) y
[docs/engram-cloud-equipo.md](docs/engram-cloud-equipo.md).

---

## 6. Roadmap de construcción (incrementos)

1. **Esqueleto + fundación** ← (en curso) repo, go.mod, .gitignore, este doc, openspec init.
2. **Modelo + catálogo**: tipos `Harness`, parser de `harnesses.yaml`, catálogo inicial.
3. **Port de infra**: system, filemerge, backup, planner desde el active-stack actual (limpios).
4. **Adapters slim**: claude + opencode primero (P0), resto después.
5. **Harness installers**: `skill` (clone+copy), `external` (engram/openspec), `config` (sdd-orchestrator componible).
6. **TUI**: flujo Lite/Full/Custom leyendo catálogo.
7. **active-orchestrator como orquestador de fundación**: lazy-load del flujo §4.2.
8. **Verify + E2E**: health checks + Docker E2E portados.

Cada incremento será un **change OPSX** (dogfooding) en `openspec/` (ignorado por git).

---

## 7. Decisiones tomadas y abiertas

### Resueltas
- **Fetch de skills (C-08) — mixto por tipo**: skills propias (active-orchestrator, etc.)
  → `git clone` del repo; terceros (find-skill, skill-creator) → `npx skills add`;
  core openspec (atadas a la versión del orquestador) → embebidas. El modelo de
  skill necesita un campo de método de fetch (clone/npx/embed), análogo a
  `External.Method`.
- **Pin de skills por commit (design-skills-harnesses)**: si `source.ref` es un SHA completo de
  40 hex, el installer de skills (`internal/harness/skill/clone.go`) hace `git init` +
  `git fetch --depth 1 <url> <sha>` + `git checkout --detach FETCH_HEAD` en vez de
  `git clone --branch` (que no acepta SHAs). Un hex más corto se sigue tratando como rama/tag.
  Si el fetch falla, el error nombra harness, repo y ref (sin fallback a clone completo). Para
  actualizar un pin: `gh api repos/<owner>/<repo>/commits/main --jq .sha`, releer el diff del
  `SKILL.md` y editar el `ref` en el catálogo (bump manual). El installer también respeta
  `agents:` del harness: no instala la skill en agentes no soportados.
- **active-orchestrator — activador modular**: orquesta la fase de fundación y activa/llama
  los módulos (kb-creator, roadmap-generator, etc.) según cuáles estén instalados/
  activos (lazy-loading, §4.2). No es una skill monolítica.
- **Toggles del `sdd-orchestrator`**: el texto sale de los assets del stack viejo.
  base (siempre) + `delegation` (en base) + `model-routing` (bloque ya marcado) +
  `engram` (engram-protocol) + `tdd` (strict-tdd) + `governance` (niveles, Etapa 4).

### Follow-ups / abiertas
- ~~**Fix engram download**~~ → **RESUELTO**: `model.External` ya separa `Repo`
  (`Gentleman-Programming/engram`) del `Pkg` (ver `internal/model/harness.go` y el catálogo).
- ~~**Nombre del repo remoto en GitHub**~~ → **RESUELTO** (2026-05-30): el viejo
  `JuanCruzRobledo/jr-stack` (repo fuente original) queda **archivado como legacy**; este conserva `active-stack`.
- ~~**Mapeo harness↔modo**~~ → **RESUELTO** ([roadmap de construcción](docs/archive/CHANGES-2026-06-04-installer-y-starters.md), C-20): Lite = sustrato,
  Full = sustrato + fundación guiada, Custom = todos. `active-orchestrator` movido a Full-only.
- **Empaquetado de skills de terceros** → C-22 adoptó el clonado del repo de origen y la copia del
  subdirectorio de la skill. Skill de Vercel = `find-skills` (plural).
- **Custom + `permissions`** → decisión histórica de C-21, no desactivable (security-first).
