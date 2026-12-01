## Why

GUI-08 necesita mostrar los pasos del motor antes de tocar la configuración. La confirmación debe ejecutar el plan que se mostró para que un nuevo cálculo no cambie el alcance aprobado.

## What Changes

- Ofrecer una vista previa estructurada con etapas, identificadores ordenados y destinos locales conocidos por el motor.
- Conservar el plan ejecutable en memoria hasta que se confirme o cancele.
- Reutilizar el orquestador y las políticas de respaldo y rollback existentes.

## Capabilities

### New Capabilities

- `reviewable-engine-plan`: preparación, vista previa y ejecución de un único plan del motor.

### Modified Capabilities

Ninguna.

## Impact

Capa compartida de instalación y desinstalación y motor `internal/pipeline`. Entrega hacia `main-UI`. GUI-10 consume la API desde la interfaz.
