# Verificación de GUI-37

Se compiló la GUI y se probó en Chrome con Codex App Server 0.176.0-alpha.10 instalado, un directorio personal descartable, un proveedor sintético de Responses y una herramienta MCP de solo lectura por stdio. App Server emitió una notificación `mcpToolCall` completada con tres elementos.

- Al abrir el resultado se cargó un PNG sintético de 720 px desde el endpoint de medios con la sesión. Se comprobó que el ancho visible aumenta al ampliar y que otro proyecto recibe HTTP 404 con el mismo ID.
- El CSV embebido presentó `rosa,2` y se abrió como texto plano en otra pestaña.
- El enlace MCP de PDF no produjo ninguna solicitud al origen y mostró el aviso de disponibilidad. No hubo errores de página.
- Se inspeccionaron capturas de escritorio (1440 × 900) y móvil (390 × 844), con la vista ampliada y el recurso de texto desplazable.

Los fixtures Go cubren el resultado de generación en línea, la imagen de herramienta dinámica, asociación al turno, referencia de archivo sin acceso, MIME incorrecto, dimensiones excesivas y artefacto interactivo no disponible. JPEG y GIF se admiten con validación por tamaño y dimensiones. Su flujo individual con App Server queda sin verificar. WebP, PDF, Office, hojas binarias, presentaciones y apps interactivas no tienen vista activa en esta ficha. No se probó una generación de imágenes real del proveedor ni una captura que llegue solo por ruta.

Pasaron las pruebas Go de los drivers y del panel con detector de carreras, 374 pruebas web, typecheck, build web y validación estricta del change.
