# Autorizaciones de cambios en chat

## Why

GUI-21 presenta el cambio solicitado y permite decidir una vez para cada autorización vigente.

## What Changes

- Ver la ruta, operación y texto a cambiar y enviar una aprobación o un rechazo.
- Caducar y consumir solicitudes una sola vez. Limitar rutas, operaciones y tamaño al mostrar la vista previa.
- Indicar que un agente con permisos amplios puede escribir sin preguntar. D16 queda informativo hasta comprobar controles nativos por ruta.

## Capabilities

### New Capabilities

- `gui-autorizaciones`: revisión y decisión de cambios de archivo solicitados por drivers.

### Modified Capabilities

Ninguna.

## Impact

Contrato de drivers, gestor de chat autenticado y panel de autorización.
