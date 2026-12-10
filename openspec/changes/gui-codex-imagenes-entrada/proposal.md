## Why

El chat de Codex rechaza imágenes que el compositor de la GUI ya puede adjuntar. Un archivo visual seleccionado debe llegar al modelo sin escribirlo en el proyecto.

## What Changes

- Admitir PNG y JPEG en el chat de Codex al seleccionar, arrastrar o pegar archivos.
- Validar formato, tamaño y dimensiones antes de enviar. Mantener la ficha de adjunto y el aviso de envío al proveedor.

## Capabilities

### New Capabilities

### Modified Capabilities

- `gui-codex-driver`: entrada de imágenes durante el chat.

## Impact

Driver de Codex y compositor existente.
