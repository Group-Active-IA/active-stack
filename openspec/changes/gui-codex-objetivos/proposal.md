## Why

La ficha GUI-34 incorpora el objetivo nativo de Codex al chat de Active Stack. Un hilo guardado recupera el objetivo y su progreso al reabrirse.

## What Changes

- Comando `/goal` y controles para crear, editar, pausar, reanudar y quitar un objetivo.
- Estado, tiempo y consumo obtenidos del App Server, con presupuesto de tokens opcional.
- Manejo de los turnos que Codex inicia al activar o continuar un objetivo.

## Capabilities

### New Capabilities

### Modified Capabilities

- `gui-codex-driver` — objetivo nativo por hilo guardado.

## Impact

Driver de Codex, API autenticada del chat y compositor de Sesiones.
