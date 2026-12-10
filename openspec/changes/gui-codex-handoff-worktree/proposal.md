## Why

Un hilo guardado de Codex puede cambiar de carpeta efectiva. La GUI necesita mostrar qué cambios locales viajarían con el hilo y ofrecer una salida recuperable ante conflictos.

## What Changes

- Preparar una vista previa de traslado entre el checkout del proyecto y un worktree administrado del mismo repositorio.
- Reabrir el hilo con el mismo ID en el destino y verificar el directorio efectivo y su contexto.
- Revalidar ambos árboles antes de copiar los cambios expresamente seleccionados.

## Capabilities

### Modified Capabilities

- `gui-codex-driver`: handoff de un hilo persistido entre carpetas autorizadas de un proyecto.

## Impact

Gestor de sesiones guardadas, política de worktrees, App Server de Codex y panel de la conversación. La ejecución del traslado requiere revisión de gobernanza alta.
