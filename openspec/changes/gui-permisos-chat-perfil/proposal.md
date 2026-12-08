## Why

El chat de Claude arrancaba siempre en Manual aunque el perfil de la persona fijara otro modo, y en «Omitir permisos» seguía pidiendo aprobar cada escritura: la regla `ask` que el panel agrega para conservar la revisión gana sobre cualquier modo, y los pedidos vencían sin respuesta.

## What Changes

- El chat arranca en el `permissions.defaultMode` de la persona (donde Active Stack escribe su perfil).
- El panel responde por sí mismo las escrituras que el modo activo no debe preguntar, sin quitar la regla `ask`.
- Aviso permanente mientras el chat omite permisos. Decisión de la persona responsable (08/12/2026): no se pide confirmación al arrancar; sí al cambiar de modo a mano.

## Capabilities

### New Capabilities

### Modified Capabilities
- `gui-autorizaciones`: modo inicial de permisos y efecto del modo sobre las escrituras.

## Impact

`internal/gui/drivers/claude`, `internal/gui/session`, `web/src/agents`. Governance ALTO `[revisar]`. Codex y OpenCode no cambian.
