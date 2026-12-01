# Reconexión, eventos y guardado

## Why

GUI-16 recupera la sesión en el navegador después de una recarga o interrupción y permite elegir si se conserva la salida en disco.

## What Changes

- Conservar el último terminal seleccionado en la pestaña, recuperar su salida y permitir reconexión por cursor.
- Mantener visibles las sesiones terminadas y conservar sus metadatos.
- Añadir una copia de salida acotada, por proyecto y perfil, que empieza desactivada y se puede borrar.

## Capabilities

### New Capabilities

- `gui-terminal-recuperacion`: recuperación de una terminal y control de su salida persistida.

### Modified Capabilities

Ninguna.

## Impact

Gestor de sesiones, rutas autenticadas de terminal, almacenamiento local y vista Sesiones.
