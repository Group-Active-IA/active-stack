## Why

El panel necesita distinguir mediciones reales, estimaciones por tarifa y evidencia válida para cerrar una ficha.

## What Changes

- Proyecta los contadores de sesión y el cupo verificable por proveedor.
- Calcula una referencia de API para suscripciones con modelo y categorías facturables verificables.
- Permite revisar y descargar evidencia validada por el programa de Active Delivery después de verificar el merge.

## Capabilities

### New Capabilities

- `gui-consumption`: vista de consumo, cupo y exportación explícita de evidencia de uso.

### Modified Capabilities

Ninguna.

## Impact

Paquete de consumo, drivers, rutas locales autenticadas y vista Uso. La evidencia se genera con entradas medidas de Active Delivery y la metadata de GitHub.
