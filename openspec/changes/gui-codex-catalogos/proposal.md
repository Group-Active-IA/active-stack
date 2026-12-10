## Why

El chat de Codex admite skills y compactación, pero sus comandos locales todavía no muestran el estado de sesión, los servidores MCP observados ni la preparación de la memoria nativa.

## What Changes

- Agregar `/mcp`, `/status`, `/review` y `/memories` al compositor de Codex.
- Mostrar el estado MCP y las herramientas observadas en el hilo, junto con los errores de disponibilidad en un vocabulario controlado.
- Describir las skills invocables con la información del App Server y conservar `/compact`.
- Mostrar la preparación de la memoria nativa de Codex separada de Engram.

## Capabilities

### Modified Capabilities

- `gui-codex-driver`: observar capacidades de la sesión y resolver los comandos locales de inspección sin abrir una conversación nueva.

## Impact

Driver de Codex, rutas de chat autenticadas, catálogo de comandos y compositor.
