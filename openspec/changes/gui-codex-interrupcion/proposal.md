# Interrumpir y continuar en el chat de Codex

## Why

El botón Interrumpir termina el proceso de Codex y deja el hilo efímero inaccesible. La ficha GUI-28 necesita que cancelar un turno permita seguir conversando en el mismo hilo.

## What Changes

- Solicitar la interrupción del turno activo al App Server.
- Liberar el turno cuando el servidor confirme su finalización y cerrar las solicitudes que le pertenecían.
- Proteger el orden de los seguimientos en cola cuando el compositor vuelve a estar disponible.

## Capabilities

### New Capabilities

### Modified Capabilities

- `gui-codex-driver`: continuidad del hilo tras interrumpir un turno.

## Impact

Driver de Codex y compositor compartido. El endpoint HTTP de interrupción conserva su contrato.
