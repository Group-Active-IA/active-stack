# Proposal

## Why

La interfaz visual amplía el alcance del producto y `ARCHITECTURE.md`, fuente de verdad del diseño, no lo registra. Las decisiones de GUI-00 se aprobaron el 2026-11-30 y el equipo necesita el alcance escrito en `main-UI` antes de empezar GUI-01 a GUI-04.

## What Changes

- Nueva sección 1.2 en `ARCHITECTURE.md`: hitos, límites decididos, rutas y dependencia pendiente sobre términos de uso.
- No hay cambios de código ni de comportamiento.

Las decisiones, el reparto y el estado de las pruebas quedan en los documentos de seguimiento (`knowledge-base/entrega/GUI-00.md` y `CHANGES.md`), publicados en `main`. Las seis pruebas de F0 pasaron a las fichas que las usan y no forman parte de este change.

## Capabilities

### New Capabilities

Ninguna.

### Modified Capabilities

Ninguna. Es un cambio de documentación (`skip_specs: true`): cada capacidad de la interfaz suma su especificación en el change que la construye.

## Impact

- `ARCHITECTURE.md`.
- Sin impacto en el binario, el catálogo ni las pruebas.
