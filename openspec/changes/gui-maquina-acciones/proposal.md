## Why

GUI-10 permite administrar la configuración de esta máquina a través de una vista previa confirmable. Antes de exponer esas mutaciones se incorporan las defensas M2 y M3 identificadas en GUI-02.

## What Changes

- Preparar, cancelar y confirmar operaciones de instalación, reinstalación, desinstalación, permisos y respaldos a través del motor compartido.
- Mostrar etapas y destinos conocidos, y devolver estados de progreso y resultado sin contenido de configuración.
- Requerir una segunda credencial de sesión en la API y revocar ambas ante un segundo canje del mismo código.

## Capabilities

### New Capabilities

- `machine-operations`: vista previa, aplicación y protección de operaciones locales.

### Modified Capabilities

Ninguna publicada. La defensa amplía el contrato aún activo de GUI-02.

## Impact

Panel Esta máquina, servidor local, capas de instalación y desinstalación y lista de respaldos. GUI-12 reutiliza la defensa de sesión.
