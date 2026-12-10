# Verificación de GUI-35

En macOS ARM64 con Codex CLI 0.176.0-alpha.10 autenticado, se probó la GUI compilada en Chrome con un proyecto descartable.

1. Se pidió una respuesta larga para mantener el turno activo y se redactó un cambio de pedido.
2. Al pulsar «Redirigir turno», la GUI envió el ID observado. Codex respondió al nuevo pedido en ese turno.
3. Se encoló un seguimiento. El panel lo envió después de observar la finalización del turno original. El recorrido de red fue envío, redirección, finalización, envío y finalización.
4. Las pruebas del driver y del compositor comprueban que un ID anterior o una respuesta nativa de otro turno dejan el borrador intacto, sin reenvío automático. El compositor ofrece las dos acciones también con una aprobación pendiente.

En la prueba de navegador, los tres envíos devolvieron HTTP 204 y la consola no registró errores de la aplicación.

La regresión del driver cubre compactación y la carrera donde Stop se registra antes del acuse nativo. El acuse normal distingue la aceptación de la redirección de su aplicación por parte del modelo.
