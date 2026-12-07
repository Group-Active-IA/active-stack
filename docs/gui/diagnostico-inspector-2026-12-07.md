# Diagnóstico del Inspector: qué datos hay y cuáles faltan

Fecha: 2026-12-07. Rama `ui39-contrato-eventos-UI`. Estado: **diagnóstico; el panel todavía no existe en el código** (no hay ninguna pantalla «Inspector» en `web/src`).

Regla: no se muestra ningún dato sin fuente real; si falta, se dice por qué.

| Sección | Fuente real | ¿Se obtiene hoy? | Qué falta |
|---|---|---|---|
| Sesión (agente, modelo, esfuerzo, modo de permisos, carpeta) | `Details` del driver y `permissionMode` del manager | Sí | Solo mostrarlo |
| Cambios / Revisión | `git status` (`chat_changes.go`, ya expuesto en `/api/v1/chat/changes`) | Sí | Mostrar el diff por archivo (`git diff` acotado) |
| Uso y contexto | `usage` del evento de resultado (tokens y caché, ya capturados) | Sí | Mostrarlo en el panel |
| Costo | `total_cost_usd` del resultado de Claude | **No capturado** | Leer el campo en `claude/protocol.go`. Con suscripción no es un cobro real: rotular «estimado» |
| Pendientes (Todo) | Entrada de la herramienta `TodoWrite` | **No**: el perfil de herramientas (`--tools`) no la incluye | Agregar `TodoWrite` a `--tools` y emitir un evento `todo.updated` |
| Agentes (subagentes) | Herramienta `Task` | **No**: no está en el perfil | Habilitarla es decisión de gobernanza ALTO: pedir aprobación |
| Trabajos en segundo plano | Bash en background | **No**: el perfil no ofrece Bash | Depende de una decisión de seguridad; no se implementa |
| Comandos y skills | `slash_commands` / `skills` del init | Sí (ya en el menú «/») | Listarlos también en el panel |

## Orden propuesto para implementarlo
1. Capturar `total_cost_usd` (Claude) y mostrar Sesión, Uso, Cambios con datos que ya existen.
2. Agregar `TodoWrite` al perfil y su evento (cambio chico, de gobernanza MEDIA).
3. Subagentes y trabajos en segundo plano quedan fuera hasta que se decida abrir esas herramientas.

Codex y OpenCode: no se verificó qué datos de costo o pendientes informan; ver `datos-por-agente-2026-12-07.md`.
