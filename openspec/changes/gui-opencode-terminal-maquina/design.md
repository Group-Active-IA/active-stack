# Diseño

## Context

Verificado en `origin/main-UI` (36579ff9) y con OpenCode 1.18.32:

- `resume.go` solo reanuda terminales de Claude, que aceptan un identificador elegido por el panel. OpenCode no: acepta `--session <id>` de una conversación que ya existe.
- `validSessionModel` valida contra `preferences.Models`, que para OpenCode solo tiene lo que se le haya informado.
- `opencode models` listó 66 modelos; `opencode agent list` distingue principales y subagentes; `session list --format json` trae `id`, `title`, `directory`, `created` y `updated`; `auth list` termina con un recuento de credenciales.
- `probeSession` solo consulta Claude y Codex.

## Goals / Non-Goals

**Goals:** que el panel se pueda usar con OpenCode en terminal, configuración, máquina e inspector. **Non-Goals:** los de la propuesta.

## Decisions

### D1. El catálogo sale de la CLI, no de un chat
`opencode models` y `opencode agent list`, con entorno acotado, límite de salida y de tiempo, y caché corta. Los modelos se registran con `preferences.ReportModels`, así terminal y preferencias usan la misma validación. Se descarta abrir un proceso ACP solo para listar. Los agentes internos (compaction, summary, title) no se ofrecen.

### D2. Elegir de una lista es el camino principal
`session list` filtrado por carpeta del proyecto y `--session`. No depende de adivinar nada.

### D3. Atribución automática solo si es única
Se compara la lista antes de arrancar y al terminar; si hay exactamente una conversación nueva en esa carpeta, se guarda su id y habilita reanudar y cambiar de modelo. Dos terminales a la vez en la misma carpeta dejan la atribución sin hacer.

### D4. Estado de proveedores
`opencode auth list`, leyendo solo el recuento. La salida no se guarda ni se muestra. OpenCode funciona sin credenciales con modelos gratuitos, así que el texto dice «proveedor configurado» y no «sesión iniciada».

## Risks / Trade-offs

- Las salidas de `agent list` y `auth list` son texto para personas y pueden cambiar entre versiones: ante un formato desconocido se informa «desconocido» o lista vacía.
- `session list` puede no incluir conversaciones de otras carpetas del mismo repositorio (worktrees): se verifica antes de codificar (tarea 1.1).
- El panel ejecuta más comandos de OpenCode: son de lectura y con límites.

## UI Mockups

Decision: no (project policy). `design-system/README.md`: `Mode: system-only`, revisión 4.

## Open Questions

- `(TBD)` Si el agente `sdd-orchestrator` debe venir preseleccionado en proyectos con SDD.
