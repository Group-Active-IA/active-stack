# Verificación de GUI-29

Prueba integrada en macOS ARM64 con Codex CLI 0.176.0-alpha.10 autenticado y Chrome. Se usó una GUI compilada con perfil descartable y proyectos Git sintéticos.

- Con guardado voluntario, se inició un chat en un worktree administrado y se hizo un turno real. Después de detener el chat y reiniciar el panel, el hilo volvió a aparecer y conservó el ID de Codex, la carpeta y los mensajes previos sin duplicarlos. Codex recordó la palabra clave en un turno posterior.
- Sin guardado, el chat quedó efímero. Se comprobó la ausencia de ID de reanudación en la GUI y que no figuraba en el historial. La prueba automatizada también cubre el aviso en una pestaña de un chat efímero terminado.
- La lectura y la reanudación rechazaron un ID ajeno y devolvieron HTTP 404 al retirar la carpeta original. También se rechazó el hilo desde un checkout registrado aparte que comparte el mismo repositorio Git. Las pruebas del gestor cubren el rechazo de una segunda instancia activa del mismo hilo.
- Las pruebas del driver comprueban la política de permisos al reanudar y el aviso al recuperar solo parte del historial. Se revisó el selector a 1440×900 y el chat a 390×844.

## Correcciones de revisión

- GUI-31 quedó integrada en #176. GUI-29 se actualizó a esa base y conserva tanto el tratamiento de ecos de imagen como el de las respuestas grandes de historial.
- Con la GUI compilada, Chrome y Codex App Server 0.176.0-alpha.10 sobre un proveedor Responses local, un PNG de 2.007.203 bytes se envió como único contenido de un mensaje guardado. Una página nativa de 2.677.832 bytes antes se descartaba. Tras el cambio, tanto la vista previa como la reanudación conservaron el indicador, los mensajes vecinos y el mismo identificador de hilo. Se verificó cero avisos de protocolo y ausencia de URLs de datos, bytes o rutas privadas en la GUI.
- El fixture Go verifica una página de más de 5 MiB con un resultado de herramienta y partes de imagen. La GUI recibe el texto de conversación y un indicador. Una respuesta grande fuera de una petición pendiente conserva el aviso habitual.
- Un fixture del transporte combina dos imágenes codificadas de 9 MiB en la misma respuesta. El driver conserva el cursor al reducir los tamaños 12, 6, 3 y 1. La página recuperada conserva el indicador de imagen y el cursor siguiente sin emitir avisos de protocolo por los intentos recuperados. El tope sigue siendo de 16 MiB por respuesta.

### Verificación sobre main-UI

- Se repitió la prueba en Chrome con la GUI compilada y App Server 0.176.0-alpha.10 sobre un proveedor local de prueba. Tras reiniciar el panel, tanto la vista previa como la reanudación conservaron la imagen guardada y el texto adyacente. Las dos respuestas nativas midieron 2.677.832 bytes y se verificaron cero avisos de protocolo, el mismo ID de hilo y la ausencia de Base64 y rutas privadas en la GUI.
- El fixture de dos imágenes que exceden 16 MiB confirmó los reintentos con el mismo cursor. En la rama actual también pasaron la consulta de memoria, las pruebas de subagentes y redirección, TypeScript, 402 pruebas web, build, OpenSpec y Go con detector de carreras.

### Compatibilidad con GUI-37 integrada

El lector combina los límites de ecos de adjuntos, de notificaciones de generación y de respuestas de historial. Para una línea superior al tope de historial conserva solo la cabecera necesaria para reintentar una petición de historial pendiente. Las imágenes generadas mantienen su tope de 5 MiB y las tarjetas de generación sin resultado mantienen su aviso al cerrar el turno.

En Chrome con el binario actualizado, la vista previa y la reanudación conservaron los mensajes y el ID del hilo en el caso de dos respuestas de 2.677.832 bytes. Los fixtures de generación en la misma compilación verificaron una imagen de 3.562.338 bytes, idéntica por SHA-256, y el aviso de su tarjeta para una notificación descartada de 10.401.555 bytes. Pasaron 403 pruebas web, TypeScript, build, OpenSpec y Go con detector de carreras.
