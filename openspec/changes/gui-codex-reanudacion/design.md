## Context

El chat de Codex usa `thread/start` efímero. La GUI ya ofrece guardado voluntario y recuperación de mensajes para Claude.

## Decisions

- Usar `thread/start` con persistencia cuando la persona marca Guardar. Identificar esos hilos en Codex con una etiqueta derivada del ID del proyecto, sin incluir la ruta ni el contenido. Leer y reanudar mediante el App Server. Active Stack no guarda una segunda copia.
- Comprobar el origen del hilo y su carpeta canónica antes de leer o reanudar. Aceptar la carpeta registrada y sus worktrees administrados con vínculo Git comprobado. El cliente HTTP aporta el ID del hilo y el proyecto, y el gestor resuelve la carpeta.
- Aplicar la política de permisos del driver al reanudar y verificar la respuesta del servidor. Reproducir el texto reciente por la vía de historial del chat. La reserva del gestor evita dos sesiones activas del mismo hilo.
- Las respuestas pendientes de `thread/items/list` admiten páginas de hasta 16 MiB. Cuando se rebasa el tope, el driver repite la consulta conservando el cursor y reduce la cantidad de elementos hasta uno. En la carga inicial mantiene el menor tamaño que funcionó para las páginas siguientes. Si un solo elemento rebasa el límite, aplica el aviso de historial parcial. El contador de texto visible y los límites normales de otras operaciones se mantienen. Cuando una parte del historial indica una imagen, se muestra un indicador genérico; rutas y bytes de la imagen quedan fuera de los eventos de la GUI.
- Decision: no (project policy). El selector reutiliza el sistema aprobado en modo `system-only`.

## Risks / Trade-offs

- Una versión del App Server que no confirme el contrato de historial devuelve un error de disponibilidad.
- El dueño del historial es Codex. El panel consulta los hilos guardados que siguen accesibles en la carpeta original.
- Si falla una página de mensajes anteriores, se conserva la parte recuperada y se avisa en el chat. El hilo nativo puede retomarse.
