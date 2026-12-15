# active-delivery en OpenCode

## Why

OpenCode no recibe `active-delivery` ni la instrucción que manda invocarla, así que no tiene el flujo guiado de ODD o SDD. Hoy solo la ve quien además instaló Claude, porque OpenCode lee `~/.claude/skills`.

## What Changes

- **Cambia una decisión aprobada**: `docs/plan-trabajo-en-equipo.md` §3.10 limita `active-delivery` a Claude y Codex y §10 deja OpenCode como extensión posterior. Este change es esa extensión, solo para OpenCode.
- El catálogo distribuye `active-delivery` a OpenCode (Lite, Full y Custom).
- La instalación de `sdd-orchestrator` en OpenCode escribe la guía de entrega en un archivo propio y lo suma a `instructions` en `opencode.json`. No toca `AGENTS.md`, para no ocultar `~/.claude/CLAUDE.md`. Desinstalar la quita y `verify` la comprueba.
- La skill indica cómo preparar OpenSpec en OpenCode y cómo medir tokens con `opencode export`.
- Se actualizan las pruebas que fijan la exclusión y el golden de instalación, con la razón documentada.

## Capabilities

### New Capabilities

- `active-delivery-distribution`: en qué clientes se instala el flujo de entrega, cómo se activa, cómo se retira y con qué evidencia se mide.

### Modified Capabilities

Ninguna.

## Impact

- `internal/catalog/harnesses.yaml` (governance BAJO).
- `internal/harness/config` (MEDIO) y `internal/uninstall` (**ALTO**: toca archivos del usuario).
- `internal/verify`.
- `assets/skills/active-delivery/` (`SKILL.md`, `references/usage-accounting.md`).
- Pruebas: T-F7-1 (`team_agents_test.go`), T-F7-2 (`no_team_golden_test.go`), instalación, actualización y desinstalación.
- Documentos: `docs/plan-trabajo-en-equipo.md`, `docs/equipo.md`, `README.md`, `CHANGES.md`.

## Fuera de alcance

- `active-roadmap`: sigue en Claude y Codex. La sincronización con ClickUp no se declara para OpenCode.
- Antigravity.
- El texto de `active-orchestrator` que dice que OpenCode no tiene validador: vive en otro repo y pide un PR allá y subir el `ref`.
- Etiquetado de memoria de equipo, permisos de OpenCode e interfaz visual.
