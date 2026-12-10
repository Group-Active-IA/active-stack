# Verificación de GUI-29

Prueba integrada en macOS ARM64 con Codex CLI 0.176.0-alpha.10 autenticado y Chrome. Se usó una GUI compilada con perfil descartable y proyectos Git sintéticos.

- Con guardado voluntario, se inició un chat en un worktree administrado y se hizo un turno real. Después de detener el chat y reiniciar el panel, el hilo volvió a aparecer y conservó el ID de Codex, la carpeta y los mensajes previos sin duplicarlos. Codex recordó la palabra clave en un turno posterior.
- Sin guardado, el chat quedó efímero. Se comprobó la ausencia de ID de reanudación en la GUI y que no figuraba en el historial. La prueba automatizada también cubre el aviso en una pestaña de un chat efímero terminado.
- La lectura y la reanudación rechazaron un ID ajeno y devolvieron HTTP 404 al retirar la carpeta original. También se rechazó el hilo desde un checkout registrado aparte que comparte el mismo repositorio Git. Las pruebas del gestor cubren el rechazo de una segunda instancia activa del mismo hilo.
- Las pruebas del driver comprueban la política de permisos al reanudar y el aviso al recuperar solo parte del historial. Se revisó el selector a 1440×900 y el chat a 390×844.

Quedan pendientes la CI en GitHub, la revisión humana y la integración. GUI-29 se preparó sobre el commit de GUI-28 mientras su PR sigue en revisión.
