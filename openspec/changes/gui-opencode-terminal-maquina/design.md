# Diseño

## Context

Verificado en `origin/main-UI` (36579ff9) y con OpenCode 1.18.32:

- `resume.go` solo reanuda terminales de Claude, que aceptan un identificador elegido por el panel. OpenCode no: acepta `--session <id>` de una conversación que ya existe.
- `validSessionModel` valida contra `preferences.Models`, que para OpenCode solo tiene lo que se le haya informado.
- `opencode models` listó 66 modelos; `session list --format json` trae `id`, `title`, `directory`, `created` y `updated`; `auth list` termina con un recuento de credenciales.
- `agent list` no marca los agentes ocultos; `opencode debug agent <nombre>` sí informa `hidden`.
- En la fuente de `v1.18.32`, `session list` corta en 100 si no se pide otro máximo y mezcla worktrees.
- `auth list` no ve las claves puestas en `opencode.json` (señalado en la revisión; sin reproducir).
- `probeSession` solo consulta Claude y Codex.

## Goals / Non-Goals

**Goals:** que el panel se pueda usar con OpenCode en terminal, configuración, máquina e inspector. **Non-Goals:** los de la propuesta.

## Decisions

### D1. El catálogo sale de la CLI, no de un chat
`opencode models` y `opencode agent list`, con entorno acotado, límite de salida y de tiempo, y caché corta. De cada agente principal se consulta `debug agent` y se descartan los ocultos; si la consulta falla, no se ofrece. Los modelos se registran con `preferences.ReportModels`, así terminal y preferencias usan la misma validación. Se descarta abrir un proceso ACP solo para listar, porque cada `session/new` crea una conversación.

### D2. Elegir de una lista es el camino principal
`session list` con un máximo explícito, filtrado por `directory` dentro del proyecto, y `--session`. Si la respuesta llega al máximo, se avisa.

### D3. El panel crea la conversación antes de abrir la terminal
Con `session/new` por ACP, y abre `opencode --session <id>`. Así la identidad no se deduce. Se descarta comparar la lista antes y después: un chat del panel también crea conversaciones, así que «una sola nueva» no prueba que sea la de esa terminal. Falta probar que la TUI abre una conversación vacía creada así (tarea 1.2). Si no la abre, no hay reanudación automática y queda la lista.

La conversación se crea solo cuando la terminal trabaja en la carpeta del proyecto: un worktree separado todavía no existe en ese momento, y allí se abre sin identidad.

### D4. Estado de proveedores
`opencode auth list`, leyendo solo el recuento. La salida no se guarda ni se muestra. Con credenciales: «proveedor configurado». Sin ellas, o ante cualquier duda: «desconocido», porque puede haber claves en `opencode.json` y hay modelos gratuitos.

### D5. La pantalla decide por capacidades
Los selectores y botones aparecen según lo que informa el servidor para cada agente, sin preguntar por su nombre.

## Risks / Trade-offs

- Las salidas de `agent list`, `debug agent` y `auth list` no son interfaces estables: ante un formato desconocido se informa «desconocido» o lista vacía.
- Abrir una terminal y cerrarla sin escribir deja una conversación vacía en OpenCode.
- Cuando el PR 212 integre el perfil del chat, la conversación que se crea para una terminal no debe quedar con el agente restringido (señalado en la revisión). Hoy, con `--agent plan`, la TUI abrió en `plan`.
- **Permisos:** la revisión del 208 reporta que OpenCode no consulta con su configuración por defecto. Este change no suma niveles de permiso; lo resuelve el 208.
- El panel ejecuta más comandos de OpenCode: son de lectura y con límites.

## UI Mockups

Decision: no (project policy). `design-system/README.md`: `Mode: system-only`, revisión 4.

## Open Questions

- `(TBD)` Si el agente `sdd-orchestrator` debe venir preseleccionado en proyectos con SDD.
