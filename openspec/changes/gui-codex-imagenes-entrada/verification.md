# Verificación de GUI-31

Se probó una compilación independiente desde `main-UI` con Codex CLI 0.176.0-alpha.10 autenticado, Chrome y un proyecto descartable en macOS ARM64.

- Seleccionar, arrastrar y pegar un PNG creó una ficha removible. Antes del envío se mostró el aviso del proveedor. Codex reconoció el círculo rojo y el cuadrado azul de la imagen sintética.
- Se inspeccionó el compositor a 1440×900 y 390×844. La prueba de navegador no registró errores de consola.
- Pasaron las pruebas del driver y el gestor con `-race`, las pruebas del compositor y los adjuntos, typecheck y build. El driver tiene pruebas de validación para PNG y JPEG.

## Revisión de imágenes grandes

En macOS, Chrome y Codex App Server 0.176.0-alpha.10 autenticado, un PNG sintético de 2.007.203 bytes produjo dos avisos de protocolo y el aviso de contenido omitido en la versión anterior. Con la corrección, Codex reconoció el mismo círculo rojo y cuadrado azul. La GUI conservó el nombre del adjunto y el aviso de transferencia, sin publicar la URL de datos en el historial. El recuento fue cero para avisos de protocolo, eventos omitidos y errores de navegador.

Los fixtures cubren ambas notificaciones grandes del mismo mensaje de usuario y verifican que la respuesta posterior completa el turno. Un resultado grande de herramienta sigue generando un aviso sin terminar el chat.
