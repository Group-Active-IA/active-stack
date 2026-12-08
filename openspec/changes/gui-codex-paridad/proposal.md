## Why

En el chat de Codex no se podían llamar skills ni comandos, no se veía qué herramientas usaba y sus preguntas se descartaban.

## What Changes

- Skills con `$nombre` o `/nombre`, a partir de `skills/list`; comando `/compact`.
- Los items que empieza el agente se muestran como herramientas usadas.
- `item/tool/requestUserInput` se muestra como pregunta y devuelve las respuestas.
- Líneas de protocolo mayores de 1 MiB ya no cierran el chat; el motivo de un cierre inesperado queda en el diagnóstico local.

## Capabilities

### New Capabilities

### Modified Capabilities
- `gui-codex-driver`: skills, preguntas y herramientas visibles.

## Impact

`internal/gui/drivers`, `internal/gui/session`, `web/src/agents`. El proceso de Codex mantiene deshabilitados shell, plugins y MCP.
