## Context

La GUI envía los adjuntos binarios aceptados con el mensaje. Codex App Server 0.176.0-alpha.10 recibe `UserInput.image.url` y el modelo interpreta una URL de datos.

## Decisions

- El driver anuncia PNG y JPEG. La API de chat conserva sus topes por archivo, cantidad y suma. El driver comprueba la decodificación y limita la imagen a 16 Mi píxeles para acotar la memoria aun con bytes comprimidos.
- El driver genera la URL de datos a partir de los bytes recibidos. El evento de usuario muestra el nombre y el tamaño de los adjuntos.
- Se reutilizan el selector, el arrastre, el portapapeles y el aviso de transferencia del compositor.

## UI Mockups

Decision: no (project policy)
