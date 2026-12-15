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

De la revisión del PR 208 (perfil aislado y modelo falso local; no reproducido por nosotros): OpenCode no consulta con su configuración por defecto; `OPENCODE_PERMISSION` se anula con un permiso por agente; ``!`cmd` `` corre el shell sin consultar; el pedido de permiso de un subagente se descarta y el turno queda colgado; un archivo nuevo llega con `oldText: ""`; `allow_always` vale para todo el proceso; en Windows `"x" > r.txt` escribió con `bash: ask`.

Comprobado en la fuente de `v1.18.32`: gana la última regla que coincide; las reglas de un agente de configuración van después de las globales de la persona; `OPENCODE_CONFIG_CONTENT` se carga después de la configuración del proyecto y antes de la administrada; los argumentos se sustituyen en la plantilla antes de ejecutar su shell.

## Goals / Non-Goals

**Goals:** los cuatro bloques de la propuesta, reutilizando los eventos y componentes comunes del chat.

**Non-Goals:** cupo de cuenta, transcripción de subagentes, preguntas del agente y archivos subidos por ruta. No se probó que OpenCode los informe.

## Decisions

1. **El driver traduce a los eventos que ya existen.** La pantalla decide por capacidades, no por nombre de agente. Descartado: un componente de chat propio de OpenCode.
2. **El driver se separa en archivos** (`events.go`, `config.go`, `history.go`, `permissions.go`) porque `protocol.go` ya concentra todo.
3. **Los modos son los que informa la sesión**, no una lista fija: dependen de la configuración del usuario y del proyecto.
4. **Comandos «/»:** solo los informados, más `/compact`, que funciona y no se anuncia. `/undo` y `/redo` no existen por ACP. Se rechazan ``!` `` en los argumentos, y los comandos o skills del proyecto cuya plantilla lo use no se ofrecen.
5. **Herramientas distintas de editar** pasan a aprobación `KindTool` mostrando la entrada completa acotada; si no se puede mostrar entera, se rechaza. A OpenCode se responde siempre `allow_once`. «En esta sesión» lo recuerda el driver para el texto exacto del comando en ese chat; no se ofrece para ediciones. Se descarta `allow_always`, que alcanza a sesiones nuevas y a cualquier archivo.
6. **Aprobaciones de edición:** se mantiene la verificación actual del diff.
7. **Niveles restrictivos con un agente propio.** El proceso se lanza con `OPENCODE_CONFIG_CONTENT`, que define un agente primario de nombre aleatorio como `default_agent`, sin escribir archivos. Reglas, en este orden: `"*"` en `ask` (en «solo leer», `deny`); lectura y búsqueda permitidas; `task: deny`; y al final las prohibiciones de la persona y la consulta de `.env`. Esas se copian porque las reglas del agente ganan a las suyas; se leen de `opencode debug agent build`, que devuelve las reglas resueltas, sin credenciales. Si no se pueden leer, el nivel no se ofrece. En esos niveles no se ofrecen otros modos, incluido `sdd-orchestrator`. Se descarta `OPENCODE_PERMISSION`, porque un permiso por agente o una regla global lo anulan.
8. **Historial:** `session/list` filtrado por la carpeta del proyecto. OpenCode guarda sus sesiones siempre; la pantalla lo dice en vez de prometer un chat privado.
9. **Versión verificada.** Los niveles restrictivos solo se ofrecen con una versión de OpenCode probada (hoy 1.18.x). La v2 podría ignorar este mecanismo (issue 36990 del proyecto OpenCode, sin comprobar).
10. **Fallas del driver.** `oldText: ""` se acepta si el archivo no existe. Un turno que espera un permiso que no llega se puede interrumpir, y en los niveles restrictivos `task: deny` evita el caso de los subagentes.
11. **Esfuerzo:** se ofrece solo si la sesión informa variantes para el modelo; está leído en la fuente y sin probar.
12. **ACP o `opencode serve`:** antes de construir, una prueba acotada de `serve`, que expone por HTTP sesiones hijas, permisos y preguntas. Si resuelve las fallas anteriores, el diseño vuelve a revisión.

## UI Mockups

- Decision: no (project policy). `design-system/README.md`: `Mode: system-only`, revisión 4.

## Risks / Trade-offs

- [Un `session/prompt` posterior a `session/load` no respondió en 150 s en una prueba; la revisión no lo reprodujo] → probar cargando desde otra carpeta antes de construir; si no se resuelve, ese bloque queda fuera y se avisa.
- [El protocolo cambia entre versiones de OpenCode] → ignorar lo desconocido y fijar las pruebas con los mensajes grabados.
- [Aprobar comandos amplía lo que se puede ejecutar desde el panel] → rechazo por defecto, entrada visible y pruebas de rechazo.
- [`bash: ask` no cubre todo: una redirección escribió sin preguntar en Windows] → la pantalla no promete que todo comando pide permiso y «solo leer» niega `bash`.
- [La configuración administrada se carga después y puede relajar las reglas] → se declara; no se probó.
- [Un `deny` de lectura no frena la búsqueda de texto sobre ese archivo] → se verifica en 1.4.
- [Copiar solo prohibiciones deja sin efecto excepciones `allow` de la persona] → queda más restrictivo, nunca menos.
- [Salidas grandes] → acotar y marcar como truncadas, como en los otros drivers.
