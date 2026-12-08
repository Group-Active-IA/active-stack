## Why

El chat solo adjuntaba texto: no se podía pegar una captura ni mandar un PDF.

## What Changes

- Pegar, arrastrar o elegir imágenes (PNG, JPEG, GIF, WebP) y PDF, con miniatura.
- El mensaje lleva los archivos como bytes; el driver de Claude los envía como bloques de contenido.
- Cada agente declara qué tipos recibe. Codex y OpenCode no declaran ninguno todavía.

## Capabilities

### New Capabilities

### Modified Capabilities
- `gui-agent-driver`: adjuntos binarios en un mensaje.

## Impact

`internal/gui/drivers`, `internal/gui/session`, `web/src/agents`. Sube el límite del cuerpo solo en `/api/v1/chat/send` (servidor local, governance ALTO `[revisar]`).
