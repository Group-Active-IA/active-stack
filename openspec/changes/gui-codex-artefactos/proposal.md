# Artefactos en el chat de Codex

## Why

Los resultados visuales y archivos autocontenidos que informa Codex deben poder inspeccionarse junto a la llamada de herramienta que los produjo.

## What Changes

- Mostrar imágenes rasterizadas que App Server entregue en línea en resultados de MCP, herramientas dinámicas y generación de imágenes.
- Mostrar la vista previa de recursos MCP de texto admitidos y permitir abrir el contenido como texto.
- Indicar cuando un resultado requiere una ruta, origen, formato o integración de host que esta interfaz no puede abrir.

## Capabilities

### New Capabilities

### Modified Capabilities

- `gui-codex-driver`: proyección de artefactos del turno al visor del chat.

## Impact

Driver de Codex, almacenamiento existente de imágenes, API de eventos y visor del chat. Se conservan el endpoint de medios, sus controles de acceso y la política de contenido.
