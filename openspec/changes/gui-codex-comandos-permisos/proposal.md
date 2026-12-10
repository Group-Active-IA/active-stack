## Why

El chat de Codex identifica una llamada de shell, pero la persona no puede comprobar su estado ni el código de salida.

## What Changes

- Correlacionar cada ejecución nativa con el turno y el ítem que informa App Server.
- Mostrar el estado final y el código que informa el servidor.
- Comprobar el comportamiento vigente de los perfiles y sus aprobaciones. La política de ejecución confinada y la mediación nueva requieren una revisión nueva desde `main-UI`.

## Capabilities

### Modified Capabilities

- `gui-codex-driver`: incorporar evidencia observable de la ejecución de comandos nativos del chat.

## Impact

Driver de Codex, sobre de eventos del chat y tarjeta de herramientas de la interfaz.
