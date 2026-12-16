# Design

## Context

Probado el 14/12/2026 con `opencode acp` 1.18.32, turnos sintéticos en una carpeta descartable:

| Dato | Mensaje ACP |
|---|---|
| Modelo | `configOptions` `model`; `session/set_config_option` |
| Comandos y skills | `available_commands_update` |
| Texto y razonamiento | `agent_message_chunk`, `agent_thought_chunk` |
| Herramientas | `tool_call`, `tool_call_update` (`kind`, `rawInput`, `content`, `rawOutput`) |
| Tareas | `rawInput.todos` de `todowrite` |
| Contexto y costo | `usage_update` `{used,size,cost}` |
| Tokens | `usage` en el resultado de `session/prompt` |
| Historial | `session/list`, `session/load` |
| Permisos | `allow_once`, `allow_always`, `reject_once` |

Comprobado en la fuente de `v1.18.32`: un comando que declara `agent` corre con ese agente en lugar del de la sesión, y uno con `subtask` abre un subagente; una sesión cargada recupera su modo anterior; los argumentos se sustituyen en la plantilla antes de ejecutar su shell embebido.

De la revisión (no reproducido por nosotros): `allow_always` vale para todo el proceso; en Windows una redirección escribió sin preguntar con `bash: ask`.

## Goals / Non-Goals

**Goals:** los bloques de la propuesta, reutilizando los eventos y componentes comunes del chat, sin debilitar el perfil del PR 212.

**Non-Goals:** subagentes, herramientas MCP, selector de agente, cupo de cuenta, preguntas del agente y archivos subidos por ruta.

## Decisions

1. **El driver traduce a los eventos que ya existen.** La pantalla decide por capacidades, no por nombre de agente. Descartado: un componente de chat propio de OpenCode.
2. **El driver se separa en archivos** (`events.go`, `config.go`, `history.go`, `permissions.go`) porque `protocol.go` ya concentra todo.
3. **Sin cambio de modo.** El chat usa siempre el agente del PR 212 y el driver rechaza otro. Después de `session/load` fija ese agente y lo confirma antes de mandar nada; si no puede, cierra la sesión.
4. **Comandos «/»:** se ofrecen solo los que se puede verificar que no declaran `agent` ni `subtask`, no usan shell embebido y no referencian archivos con `@`. `/compact` pasa por la misma verificación, porque un `compact.md` del proyecto reemplaza al integrado y su shell corre sin permiso. Se rechazan ``!` `` y `@` en los argumentos: `@archivo` entrega el contenido aunque la lectura esté negada. Las definiciones se piden a `GET /command` de `opencode serve`; el mismo servidor entrega las claves en `/config`, así que arranca en loopback con puerto 0 y una `OPENCODE_SERVER_PASSWORD` aleatoria, y se cierra apenas se leen. Si no se pueden obtener, no se ofrece ningún comando. Descartado: `debug config`, que puede incluir claves.
5. **Ampliación del perfil, solo en «pedir permiso»:** `bash`, `webfetch` y `skill` pasan de `deny` a `ask`, con los `deny` de la persona copiados al final, también para esas tres. **En Windows `bash` sigue en `deny`**: una redirección escribe sin preguntar (reproducido en la revisión). «Solo leer» queda exactamente como en el PR 212. `task` y MCP siguen negados.
6. **Herramientas distintas de editar** pasan a aprobación `KindTool` mostrando la entrada completa acotada; si no se puede mostrar entera, se rechaza. A OpenCode se responde siempre `allow_once`. «En esta sesión» lo recuerda el driver para el texto exacto del comando en ese chat.
7. **Aprobaciones de edición:** sin cambios respecto del PR 212.
8. **Historial:** `session/list` filtrado por la carpeta del proyecto. OpenCode guarda sus sesiones siempre; la pantalla lo dice en vez de prometer un chat privado.
9. **Esfuerzo:** se ofrece solo si la sesión informa variantes para el modelo; leído en la fuente, sin probar.

## UI Mockups

- Decision: no (project policy). `design-system/README.md`: `Mode: system-only`, revisión 4.

## Risks / Trade-offs

- [Un comando puede leer secretos o escribir aunque la lectura esté negada] → cada comando se aprueba viendo su texto completo; la pantalla no promete más que eso.
- [`bash: ask` no cubre todo: en Windows una redirección escribe sin preguntar] → allí `bash` queda negado; en Linux se verifica en 1.2 antes de ofrecerlo.
- [No se probó si la herramienta `skill` ejecuta shell embebido] → se verifica en 1.5; si lo hace, `skill` queda en `deny`.
- [La ampliación hace el perfil menos estricto que el del PR 212] → requiere aprobación explícita; si no se aprueba, el bloque 5 se quita y el resto sigue.
- [Un `session/prompt` posterior a `session/load` no respondió en 150 s en una prueba; la revisión no lo reprodujo] → probar cargando desde otra carpeta; si no se resuelve, el retomar queda fuera.
- [El protocolo cambia entre versiones de OpenCode] → ignorar lo desconocido y fijar las pruebas con los mensajes grabados.
- [Salidas grandes] → acotar y marcar como truncadas, como en los otros drivers.

## Open Questions

- `(TBD)` Si la skill `active-orchestrator` puede correr Fundación con este perfil o necesita la terminal.
