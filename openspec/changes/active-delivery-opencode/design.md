# Diseño

## Context

- OpenCode usa `ConfigDeliveryPrimaryAgent`: el orquestador va como agente `sdd-orchestrator` en `opencode.json` y se purga de `AGENTS.md`, para que no se filtre a todos los agentes.
- La guía de entrega (`claudeDeliveryGuidance`, `codexDeliveryGuidance`) solo se compone para Claude y Codex.
- OpenCode 1.18.32 (`session/instruction.ts`) carga un solo archivo global: `~/.config/opencode/AGENTS.md` y, solo si no existe, `~/.claude/CLAUDE.md`. En un proyecto busca `AGENTS.md` hacia arriba; no lee `.opencode/AGENTS.md`.
- Las rutas de `instructions` se suman a esos archivos, y entre configuraciones las listas se concatenan sin repetir.
- `filemerge.MergeJSONObjects` reemplaza las listas en vez de concatenarlas.
- OpenCode 1.18.32 lista skills de `~/.claude/skills`, `~/.config/opencode/skills` y `.opencode/skills`.

## Goals / Non-Goals

**Goals:** paridad de activación de `active-delivery` en OpenCode, sin cambiar lo que reciben Claude, Codex y Antigravity.

**Non-Goals:** los de la propuesta.

## Decisions

### D1. La guía va en un archivo propio, referenciado desde `instructions`

Archivo: `active-stack/delivery.md` junto a la configuración de OpenCode. Contenido: `claudeDeliveryGuidance`, `workflowGuidance` y `deliveryAccounting`, sin reescribirlos. En la instalación global la entrada es la ruta absoluta; en la de proyecto, `.opencode/active-stack/delivery.md`.

Se descarta escribir en `AGENTS.md`: crearlo haría que OpenCode deje de leer `~/.claude/CLAUDE.md`, y en proyecto el archivo que lee es el de la raíz, que comparte con otros agentes. También se descarta el prompt del agente primario, porque `build` y `plan` no lo ven.

### D2. Agregar sin pisar la lista, con copia previa

La lista resultante se calcula antes de fusionar: entradas actuales más la propia, si no está. Se guarda `opencode.json` una sola vez, antes de escribir el agente primario y la entrada, y se escribe una vez. Si no cambia ningún byte, no se escribe.

### D3. Desinstalación (ALTO, requiere revisión antes de escribir código)

Solo para `sdd-orchestrator` con `ConfigDeliveryPrimaryAgent`: quita de `instructions` la entrada propia (y la clave si queda vacía) y borra el archivo. Ambos entran en el snapshot del plan, así que el rollback los restaura; una prueba lo confirma. Los demás agentes no cambian.

### D4. `verify` con aviso, no con error

Quien instaló antes no tiene la guía hasta reinstalar. El chequeo nuevo es `Soft`.

### D5. Medición desde `opencode export`

Campos por mensaje del asistente: `providerID`, `modelID`, `time`, `tokens.input`, `output`, `reasoning`, `cache.read`, `cache.write`. En un mensaje observado, `total` es la suma de los cinco, así que `input` excluye la caché y el razonamiento se suma a la salida. La referencia trae un filtro que deja solo esos campos. `usage.py` no cambia.

```mermaid
flowchart LR
    I[install en OpenCode] --> S[skill en .config/opencode/skills]
    I --> A[active-stack/delivery.md]
    I --> J[opencode.json: agente e instructions]
    J --> A
    A --> R[cualquier agente invoca active-delivery]
    S --> R
    R --> M{ODD o SDD}
```

## Risks / Trade-offs

- **La guía llega también a los subagentes**, que no pueden preguntar. Claude ya funciona así. Se prueba que un subagente con encargo acotado no se frene (tarea 5.3); si se frena, se agrega una frase que lo exceptúe.
- **Instalación global y de proyecto a la vez:** la guía llega dos veces. Es el mismo texto y se acepta.
- **Otras secciones del instalador** ya escriben en `AGENTS.md` de OpenCode (por ejemplo `design-mockups`), y en proyecto usan `.opencode/AGENTS.md`. Ese problema es anterior y no se corrige acá.
- **Skill repetida** si conviven Claude y OpenCode. En una prueba con copia global y de proyecto, la ganadora no fue la misma en todas las corridas. `update` refresca todas las copias; se documenta.
- **Subagentes en la medición:** falta comprobar cómo se exportan sus sesiones (tarea 1.3).

## Migration Plan

Usuarios existentes: reinstalar para recibir la skill y la guía; `update --skills-only` solo refresca lo ya instalado. Para volver atrás alcanza con desinstalar o restaurar la copia previa.

## UI Mockups

Decision: no (no UI).

## Open Questions

- `(TBD)` Cómo se capturan los tokens de la implementación de este change: la sesión de Claude Code no tiene OpenTelemetry habilitado. Inicio registrado: 2026-12-15T01:21:33Z.
