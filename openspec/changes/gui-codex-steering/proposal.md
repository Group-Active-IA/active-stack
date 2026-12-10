## Why

Mientras Codex trabaja, el compositor solo puede dejar mensajes para un turno posterior. La ficha GUI-35 agrega una acción para enviar una corrección al turno en curso.

## What Changes

- Redirigir el turno activo usando su ID como precondición.
- Conservar el envío en cola para quien quiere un turno posterior.
- Conservar el borrador si la redirección no es aceptada.

## Capabilities

### New Capabilities

### Modified Capabilities

- `gui-codex-driver`: intervención en un turno en curso.

## Impact

Driver de Codex, endpoint autenticado de envío y compositor del chat.
