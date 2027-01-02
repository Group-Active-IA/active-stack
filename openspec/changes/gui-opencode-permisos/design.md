# Design

## Context

`drivers/acp` lanza `opencode acp` sin opciones de permiso y solo sabe aprobar ediciones. Comprobado con OpenCode 1.18.32 y un modelo falso en `127.0.0.1`, con perfil aislado:

| Prueba | Resultado |
|---|---|
| Configuración por defecto | Ejecuta sin consultar |
| `OPENCODE_PERMISSION` | Un permiso por agente del proyecto, o un `"*": "allow"` global, lo anula |
| Agente `sdd-orchestrator` del instalador | No consulta ni forzando `ask` |
| Subagente que pide permiso | El turno queda colgado |
| Agente propio con `"*": "deny"`, frente a `allow` global y de proyecto | Solo se ofrecen `edit`, `glob`, `read`, `todowrite`, `write`; comando, subagente y MCP no corren; editar consulta |
| Ese agente con `read: allow` | `.env` y rutas externas negadas; **levanta los `deny` de la persona** de `read` y `edit` |
| Ese agente con los `deny` copiados | Vuelven a bloquear |
| `opencode debug agent build` | Informa las reglas resueltas de la persona y del proyecto |

## Goals / Non-Goals

**Goals:** que lo que la pantalla promete se cumpla en el chat de OpenCode, fallando cerrado.

**Non-Goals:** aprobar comandos u otras herramientas (PR 208); la terminal; corregir el `sdd-orchestrator` del instalador (change aparte, escribe configuración del usuario); `apply_patch` con varios archivos, que se sigue rechazando.

## Decisions

### D1. Agente propio por `OPENCODE_CONFIG_CONTENT`

Nombre aleatorio por arranque, `mode: primary`, como `default_agent`:

```json
{"*": "deny", "read": {"*": "allow", "<secretos>": "deny", "<deny heredados>": "deny"},
 "glob": "allow", "todowrite": "allow", "edit": {"*": "ask", "<deny heredados>": "deny"}}
```

La lista de secretos parte de la de Claude (`baseReadDeny`), reescrita para que valga a cualquier profundidad (`*id_rsa`, `*credentials*`): OpenCode compara contra la ruta relativa al repositorio, y en una carpeta sin Git contra la ruta desde la raíz del disco, así que un nombre exacto no coincide. `grep` queda negado porque devuelve contenido de archivos. Si el entorno ya trae `OPENCODE_CONFIG_CONTENT`, se combina; si no se puede leer, no arranca.

Descartado: `OPENCODE_PERMISSION` (se anula); escribir `opencode.json` (toca archivos de la persona); `ask` para todo (hoy no hay cómo aprobar otra cosa que ediciones, y rechazar corta el turno); `OPENCODE_DISABLE_PROJECT_CONFIG` (pierde las reglas y el contexto del proyecto).

### D2. Heredar los `deny`

Antes de arrancar, `opencode debug agent build` en la carpeta del proyecto, con tiempo y salida acotados. Se copian las reglas `deny` de `read`, `glob` y `edit`; un `ask` de `read` se copia como `deny`. Las excepciones `allow` no se copian: queda más estricto. La salida no se guarda ni se registra. Si el comando falla o no se entiende, el chat no arranca.

Descartado: leer los archivos de configuración uno por uno (habría que reimplementar la precedencia de OpenCode).

### D3. Comprobar antes de ofrecer el chat

Solo versiones `1.18` o posteriores de la rama 1 (`opencode --version`). Tras `session/new`, `configOptions.mode` debe ser el agente propio; si no, se cierra la sesión. La v2 queda en terminal hasta verificarla.

### D4. Archivo nuevo

`oldText: ""` sobre un archivo que no existe es una creación. `null` sigue siéndolo. Las demás comprobaciones de ruta y diff no cambian.

### D5. La pantalla

El driver deja de declarar `BroadPermissions` y declara que solo edita; la web muestra «El chat de OpenCode no ejecuta comandos; usá la terminal». La pantalla decide por la capacidad, no por el nombre del agente.

## Risks / Trade-offs

- [Los servidores MCP y plugins del proyecto igual se inician con el proceso] → no se controla aquí; se documenta. Sus herramientas MCP quedan negadas.
- [`glob` muestra nombres de archivos de secretos] → nombres, no contenido; igual que la lista de cambios.
- [El chat deja de usar el agente predeterminado de la persona, con su prompt y modelo propios] → se avisa; las instrucciones `AGENTS.md` se siguen cargando.
- [Una versión nueva cambia la precedencia] → la comprobación D3 y una prueba en vivo repetible.
- [Configuración administrada] → no probada.

## Migration Plan

Sin datos que migrar. Volver atrás es revertir el PR.

## UI Mockups

- Decision: no (project policy). `design-system/README.md`: `Mode: system-only`, revisión 4.
