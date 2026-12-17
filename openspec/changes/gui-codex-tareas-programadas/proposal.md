## Cancelado

El 14 de diciembre de 2026 se decidió retirar del producto el Calendario de Codex y las tareas programadas de GUI-42. Los datos existentes de tareas permanecen en el perfil local de Active Stack.

## Why

La interfaz necesita preparar, revisar y supervisar tareas recurrentes de un proyecto. Cada ejecución debe responder a una autorización vigente y quedar asociada a una ocurrencia de calendario.

## What Changes

- Proponer una ficha de tarea con proyecto, prompt, entorno, zona horaria, frecuencia y próxima ocurrencia.
- Diseñar una ejecución local de alcance acotado y un historial de ocurrencias persistente.
- Definir pausa, cancelación, reinicio y concurrencia sin ejecutar turnos duplicados.

## Capabilities

### New Capabilities

- `gui-tareas-programadas`: programación y seguimiento de ejecuciones acotadas a un proyecto de Active Stack.

## Impact

Gestor de sesiones, almacenamiento propio de la aplicación y pantalla del proyecto. La ejecución sin supervisión depende de GUI-29 y de una nueva revisión y aprobación del perfil desatendido desde `main-UI`. GUI-36 integrada en #177 cubre metadatos observables.
