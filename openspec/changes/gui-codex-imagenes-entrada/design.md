## Context

La GUI envía los adjuntos binarios aceptados con el mensaje. Codex App Server 0.176.0-alpha.10 recibe `UserInput.image.url` y el modelo interpreta una URL de datos.

## Decisions

- El driver anuncia PNG y JPEG. La API de chat conserva sus topes por archivo, cantidad y suma. El driver comprueba la decodificación y limita la imagen a 16 Mi píxeles para acotar la memoria aun con bytes comprimidos.
- El driver genera la URL de datos a partir de los bytes recibidos. El evento de usuario muestra el nombre y el tamaño de los adjuntos.
- Se reutilizan el selector, el arrastre, el portapapeles y el aviso de transferencia del compositor.

## UI Mockups

Decision: no (project policy)

## Verificación

- Con Chromium en la GUI compilada y Codex App Server 0.176.0-alpha.10, se adjuntó y retiró un PNG por selector y arrastre. Se pegó otro desde el portapapeles y el modelo reconoció un círculo rojo a la izquierda y un cuadrado azul a la derecha.
- Inspección a 1440 × 900 y 390 × 844. Se vieron la miniatura, el nombre, el control de retiro y el aviso de transferencia.
- El conjunto `TestPrepareTurnInput` verifica la representación nativa de PNG y JPEG, el envío sin texto y el rechazo de entradas corruptas, incompatibles o demasiado grandes.
