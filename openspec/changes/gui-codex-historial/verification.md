# Verificación de GUI-30

Prueba en la GUI compilada con Codex CLI 0.176.0-alpha.10 autenticado, Chrome y repositorios sintéticos en macOS ARM64. Se reinició el panel antes de buscar.

- Una consulta por texto de un turno posterior al inicial encontró el hilo. El mismo resultado apareció al buscar su rama de worktree. Una consulta sin coincidencias mostró el estado vacío.
- Se abrió el resultado en modo lectura y se retomó en el mismo hilo y worktree. Se verificó la conservación de contexto con una respuesta del modelo.
- El historial excluyó hilos efímeros y conversaciones de otro proyecto, incluso con checkouts registrados del mismo repositorio. El acceso directo a un ID ajeno devolvió HTTP 404.
- Las pruebas automatizadas cubren reanudar una búsqueda empezada en una página sin coincidencias, paginar los mensajes anteriores y rechazar un cursor ajeno. Se revisaron la búsqueda a 1440×900 y el detalle a 390×844. La prueba de navegador no registró errores de consola.

La búsqueda consulta los mensajes a demanda y pagina su recorrido. Si el App Server no entrega una página, la GUI muestra el estado de error. Quedan pendientes la CI en GitHub, la revisión humana y la integración después de GUI-29.

## Verificación sobre main-UI

En `8904bc2`, la GUI compilada con Chrome y Codex verificó la búsqueda por contenido y rama, una búsqueda vacía, la exclusión de hilos ajenos y efímeros, y la reapertura en el worktree correcto con el ID nativo y el contexto conservados. Se comprobó que el historial anterior aparece una sola vez. Pasaron 405 pruebas web, TypeScript, build, OpenSpec estricto y Go con detector de carreras.
