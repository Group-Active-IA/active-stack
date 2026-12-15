# Diseño

## Context

- OpenCode usa `ConfigDeliveryPrimaryAgent`: el orquestador va como agente `sdd-orchestrator` en `opencode.json` y se purga de `AGENTS.md`, para que no se filtre a todos los agentes.
- La guía de entrega (`claudeDeliveryGuidance`, `codexDeliveryGuidance`) solo se compone para Claude y Codex.
- La desinstalación genérica quita la sección `sdd-orchestrator` y las secciones ajenas. `universal-rules` es propia, así que hoy se conservaría.
- OpenCode 1.18.32 lista skills de `~/.claude/skills`, `~/.config/opencode/skills` y `.opencode/skills`.

## Goals / Non-Goals

**Goals:** paridad de activación de `active-delivery` en OpenCode, sin cambiar lo que reciben Claude, Codex y Antigravity.

**Non-Goals:** los de la propuesta.

## Decisions

### D1. La guía va en `AGENTS.md`, sección `universal-rules`

Contenido: `claudeDeliveryGuidance`, `workflowGuidance` y `deliveryAccounting`, sin reescribirlos (el texto no nombra a Claude). Reutiliza un ID que ya es propio del instalador.

Se descarta ponerla solo en el prompt del agente primario: los agentes `build` y `plan` no lo ven, y son los de uso por defecto. No se duplica en ese prompt, porque las instrucciones globales ya alcanzan a todos los agentes `(a confirmar en OpenCode real, tarea 1.1)`.

### D2. Una sola copia de seguridad y una sola escritura

`InjectPrimaryAgent` ya guarda `AGENTS.md` antes de purgarlo. Agregar la guía en un segundo paso con el mismo directorio de copias podría reemplazar esa copia por el archivo ya modificado. Se calcula el contenido final (purga más guía), se guardan `AGENTS.md` y `opencode.json` antes de escribir, y se escribe cada uno una vez. Si no cambia ningún byte, no se escribe.

### D3. Desinstalación (ALTO, requiere revisión antes de escribir código)

En `markerRemovalStep`, solo cuando el harness es `sdd-orchestrator` y el adapter usa `ConfigDeliveryPrimaryAgent`, se quita además `universal-rules`. El plan de desinstalación ya incluye `AGENTS.md` en su snapshot, así que el rollback lo cubre; una prueba lo confirma. El resto de los agentes no cambia.

### D4. `verify` con aviso, no con error

Quien instaló antes no tiene la sección hasta reinstalar. El chequeo nuevo es `Soft`.

### D5. Medición desde `opencode export`

Campos por mensaje del asistente: `providerID`, `modelID`, `time`, `tokens.input`, `output`, `reasoning`, `cache.read`, `cache.write`. En un mensaje observado, `total` es la suma de los cinco, así que `input` excluye la caché y el razonamiento se suma a la salida. La referencia trae un filtro que deja solo esos campos. `usage.py` no cambia.

```mermaid
flowchart LR
    I[install en OpenCode] --> S[skill en .config/opencode/skills]
    I --> A[AGENTS.md: guía de entrega]
    I --> J[opencode.json: agente sdd-orchestrator]
    A --> R[cualquier agente invoca active-delivery]
    S --> R
    R --> M{ODD o SDD}
```

## Risks / Trade-offs

- **La guía llega también a los subagentes**, que no pueden preguntar. Claude ya funciona así. Se prueba que un subagente con encargo acotado no se frene (tarea 5.3); si se frena, se agrega una frase que lo exceptúe.
- **Instalación por proyecto:** el adapter resuelve `.opencode/AGENTS.md` y no está comprobado que OpenCode lo lea. Se prueba antes de codificar (tarea 1.2). Si no lo lee, la guía queda declarada solo para la instalación global y el problema se anota aparte.
- **Skill repetida** si conviven Claude y OpenCode. En una prueba con copia global y de proyecto, la ganadora no fue la misma en todas las corridas. `update` refresca todas las copias; se documenta.
- **Subagentes en la medición:** falta comprobar cómo se exportan sus sesiones (tarea 1.3).

## Migration Plan

Usuarios existentes: reinstalar para recibir la skill y la guía; `update --skills-only` solo refresca lo ya instalado. Para volver atrás alcanza con desinstalar o restaurar la copia previa.

## UI Mockups

Decision: no (no UI).

## Open Questions

- `(TBD)` Cómo se capturan los tokens de la implementación de este change: la sesión de Claude Code no tiene OpenTelemetry habilitado. Inicio registrado: 2026-12-15T01:21:33Z.
