## Context

GUI-29 es la base de identidad y reanudación. El App Server instalado admite `thread/resume` con `cwd`; la versión 0.176.0-alpha.10 devolvió el mismo hilo al reabrirlo en ambas direcciones y conservó el contexto. La ronda usó un proyecto descartable, un worktree y un proveedor Responses local. El protocolo cambió la carpeta efectiva. Los archivos del checkout quedaron en su lugar.

## Decisions

- El servidor selecciona ambos destinos a partir del proyecto registrado y sus worktrees administrados. Canonicalizar y validar que representan el mismo repositorio. La vista previa consulta Git con metadatos temporales y configuración aislada. Lee el índice y los objetos existentes, así que la configuración del repositorio no puede activar filtros, hooks ni fsmonitor al calcular el estado. Muestra archivos seguidos y no seguidos sin publicar contenidos. La vista previa enumera las rutas excluidas con el motivo.
- Vincular la aprobación al ID del hilo, rutas canónicas, identidades de las carpetas, estados Git y huellas de los archivos ofrecidos durante diez minutos. Repetir las comprobaciones bajo la reserva de sesión y antes de aplicar. Exigir mismo commit y destino limpio. Antes de sustituir un archivo seguido, verificar que coincide byte a byte con su blob en el commit y que el índice lo registra sin flags de ocultación.
- La primera versión copia archivos regulares seleccionados en la raíz de hasta 1 MiB y conserva el origen. Excluye eliminaciones, renombres, enlaces, rutas protegidas y cambios de modo. La publicación usa enlaces que fallan si el destino ya existe. Los predecesores quedan en un directorio privado de recuperación, cuya ruta informa el resultado incluso si un editor tenía abierto el archivo anterior. Un archivo de exclusión dentro de ese mismo directorio impide que Git agregue las copias en operaciones normales. Al fallar, revertir únicamente archivos todavía iguales a los aplicados. Una modificación concurrente se conserva y la GUI indica dónde revisar las copias.
- Usar un hilo guardado detenido desde el flujo habitual. Reabrir el mismo ID en la carpeta de destino y verificar el ID y cwd antes de actualizar la sesión. El hilo reabre con el perfil inicial de solo lectura. Ante un fallo después de que Codex haya registrado la nueva carpeta, informar la carpeta efectiva y permitir recuperar el hilo con «Retomar conversación guardada». Esta operación no ejecuta scripts de entorno.
- Decision: no (project policy).

## Flujo

```mermaid
flowchart LR
  A[Hilo guardado e inactivo] --> B[Vista previa de origen y destino]
  B --> C[Confirmación de la persona]
  C --> D[Volver a validar árboles y permisos]
  D -->|Coinciden| E[Copiar archivos seleccionados]
  E --> F[Reabrir y verificar mismo hilo y carpeta]
  D -->|No coinciden| G[Conservar origen y mostrar conflicto]
  F -->|Fallo| G
```
