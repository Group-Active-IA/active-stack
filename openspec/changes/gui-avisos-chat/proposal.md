## Why

Al trabajar con varias sesiones no había forma de saber que un agente había terminado o estaba esperando.

## What Changes

- Marca «Sin leer» en la pestaña, contador en el encabezado y un punto en el título del navegador.
- Campana corta generada en el navegador, que se puede apagar.
- El servidor informa cuántos turnos terminaron en cada chat.

## Capabilities

### New Capabilities

### Modified Capabilities
- `gui-agent-driver`: avisos de chats que la persona no está mirando.

## Impact

`internal/gui/session`, `web/src/shell`, `web/src/screens`. Sin mensajes ni servicios nuevos hacia fuera.
