## Why

El chat de Codex identifica una llamada de shell, pero la persona no puede comprobar su estado ni el código de salida.

## What Changes

- Correlacionar cada ejecución nativa con el turno y el ítem que informa App Server.
- Mostrar el estado final y el código que informa el servidor.
- Incorporar en `/status` un diagnóstico interactivo que resume los cambios preparados de Git con confirmación de un solo uso y una política de solo lectura y sin red.
- Comprobar el comportamiento vigente de los perfiles y sus aprobaciones. La política de ejecución confinada y la mediación nueva requieren una revisión nueva desde `main-UI`.

## Capabilities

### Modified Capabilities

- `gui-codex-driver`: incorporar evidencia observable de la ejecución de comandos nativos del chat.

## Impact

Driver de Codex, rutas autenticadas de diagnóstico, sobre de eventos del chat, tarjeta de herramientas y panel `/status`.
