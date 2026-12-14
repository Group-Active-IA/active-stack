# Design

## Context

Probado el 14/12/2026 con `opencode acp` 1.18.32, turnos sintéticos en una carpeta descartable:

| Dato | Mensaje ACP |
|---|---|
| Modelo y agente | `configOptions` `model` y `mode`; `session/set_config_option` |
| Comandos y skills | `available_commands_update` |
| Texto y razonamiento | `agent_message_chunk`, `agent_thought_chunk` |
| Herramientas | `tool_call`, `tool_call_update` (`kind`, `rawInput`, `content`, `rawOutput`) |
| Tareas | `rawInput.todos` de `todowrite` |
| Contexto y costo | `usage_update` `{used,size,cost}` |
| Tokens | `usage` en el resultado de `session/prompt` |
| Historial | `session/list`, `session/load` |
| Permisos | `allow_once`, `allow_always`, `reject_once` |

## Goals / Non-Goals

**Goals:** los cuatro bloques de la propuesta, reutilizando los eventos y componentes comunes del chat.

**Non-Goals:** cupo de cuenta, nivel de esfuerzo, transcripción de subagentes, preguntas del agente y archivos subidos por ruta. No se probó que OpenCode los informe.

## Decisions

1. **El driver traduce a los eventos que ya existen.** La pantalla decide por capacidades, no por nombre de agente. Descartado: un componente de chat propio de OpenCode.
2. **El driver se separa en archivos** (`events.go`, `config.go`, `history.go`, `permissions.go`) porque `protocol.go` ya concentra todo.
3. **Los modos son los que informa la sesión**, no una lista fija: dependen de la configuración del usuario y del proyecto.
4. **Los comandos «/» se aceptan solo si están en la lista informada.**
5. **Herramientas distintas de editar** pasan a aprobación `KindTool` mostrando la entrada completa acotada; si no se puede mostrar entera, se rechaza. «En esta sesión» responde `allow_always`; no se ofrece «siempre» hasta verificar cuánto dura esa regla en OpenCode.
6. **Aprobaciones de edición:** se mantiene la verificación actual del diff.
7. **«Pedir permiso» obliga a preguntar.** Con su configuración por defecto OpenCode edita y ejecuta sin preguntar, y el panel no lo cambia. Se propone lanzar el proceso con `edit`, `bash` y `webfetch` en `ask` en ese nivel, sin escribir archivos del usuario. **Requiere aprobación**, y verificar primero el mecanismo (`OPENCODE_PERMISSION` u `OPENCODE_CONFIG_CONTENT`).
8. **Historial:** `session/list` filtrado por la carpeta del proyecto. OpenCode guarda sus sesiones siempre; la pantalla lo dice en vez de prometer un chat privado.

## UI Mockups

- Decision: no (project policy). `design-system/README.md`: `Mode: system-only`, revisión 4.

## Risks / Trade-offs

- [Un `session/prompt` posterior a `session/load` no respondió en 150 s en una prueba] → reproducirlo antes de construir el retomar; si no se resuelve, ese bloque queda fuera y se avisa.
- [El protocolo cambia entre versiones de OpenCode] → ignorar lo desconocido y fijar las pruebas con los mensajes grabados.
- [Aprobar comandos amplía lo que se puede ejecutar desde el panel] → rechazo por defecto, entrada visible y pruebas de rechazo.
- [Salidas grandes] → acotar y marcar como truncadas, como en los otros drivers.
