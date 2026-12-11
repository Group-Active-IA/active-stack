# Verificación de GUI-37

Se compiló la GUI y se probó en Chrome con Codex App Server 0.176.0-alpha.10 instalado, un directorio personal descartable, un proveedor sintético de Responses y una herramienta MCP de solo lectura por stdio. App Server emitió una notificación `mcpToolCall` completada con tres elementos.

- Al abrir el resultado se cargó un PNG sintético de 720 px desde el endpoint de medios con la sesión. Se comprobó que el ancho visible aumenta al ampliar y que otro proyecto recibe HTTP 404 con el mismo ID.
- El CSV embebido presentó `rosa,2` y se abrió como texto plano en otra pestaña.
- El enlace MCP de PDF no produjo ninguna solicitud al origen y mostró el aviso de disponibilidad. No hubo errores de página.
- Se inspeccionaron capturas de escritorio (1440 × 900) y móvil (390 × 844), con la vista ampliada y el recurso de texto desplazable.

Los fixtures Go cubren el resultado de generación en línea, la imagen de herramienta dinámica, asociación al turno, referencia de archivo sin acceso, MIME incorrecto, dimensiones excesivas y artefacto interactivo no disponible. JPEG y GIF se admiten con validación por tamaño y dimensiones. Su flujo individual con App Server queda sin verificar. WebP, PDF, Office, hojas binarias, presentaciones y apps interactivas no tienen vista activa en esta ficha. No se probó una generación de imágenes real del proveedor ni una captura que llegue solo por ruta.

Pasaron las pruebas Go de los drivers y del panel con detector de carreras, 374 pruebas web, typecheck, build web y validación estricta del change.

### Revisión de la PR 178

- Un fixture del protocolo `imageGeneration` sirvió PNG de 704.918 y 922.138 bytes en Chrome, a 1440×900 y 390×844. Ambas tarjetas abrieron la imagen y devolvieron por el endpoint autenticado la cantidad exacta de bytes. El segundo mensaje supera 1 MiB en el transporte. La prueba unitaria también verifica el aviso con un PNG mayor a 2 MiB y que un resultado genérico con el mismo tamaño de mensaje mantenga el límite anterior.
- Un proveedor Responses sintético no produjo eventos nativos de generación en App Server 0.176.0-alpha.10. La prueba de Chrome usó notificaciones sintéticas del mismo contrato, con el hilo y turno activos de App Server.
- En la prueba MCP con App Server y la misma imagen de 922.138 bytes, la herramienta devolvió el PNG pero App Server sustituyó su imagen por texto antes de emitir el resultado. La GUI recibió un aviso de protocolo y el turno terminó. El límite ampliado permite la imagen nativa en línea y no recupera datos eliminados en el transporte MCP.
- Pasaron Go con detector de carreras en los drivers, sesiones y servidor, el chequeo de tipos, las 375 pruebas web y la validación estricta de OpenSpec.

### Verificación sobre main-UI

- Codex App Server 0.176.0-alpha.10 generó una imagen real de 1254 × 1254. El resultado en línea contenía 1.592.968 caracteres Base64 y 1.194.724 bytes de imagen. Se reprodujo la notificación capturada en la GUI compilada con otro hilo de prueba, ajustando solo la correlación de hilo y turno. Chrome mostró la misma imagen a 1440 × 900 y 390 × 844. El endpoint de medios entregó un contenido idéntico por SHA-256, sin avisos de protocolo ni errores de página.
- Con fuentes web ya integradas, cada llamada MCP conserva el mismo identificador desde su inicio. El resultado de falla produce un solo evento y la tarjeta conserva sus fuentes o artefactos cuando corresponde. Pasaron TypeScript, 399 pruebas web, build, OpenSpec y Go con detector de carreras.

### Segunda revisión del PR #178

- Se verificó una generación en línea de aproximadamente 3,4 MiB y el estado no disponible para una imagen por encima de 5 MiB. El fixture descarta una notificación que excede el límite del lector, procesa el siguiente mensaje del turno y comprueba que solo la tarjeta pendiente queda como no disponible.
- Un resultado con cuatro imágenes y texto común conserva sus cuatro imágenes sin aviso. Una quinta imagen mantiene el límite y produce el aviso de artefacto omitido. La lectura desde `savedPath` queda fuera del alcance de esta revisión.
