## Why

Vale adjuntar un PDF con texto seleccionable en el chat de Codex. El protocolo nativo no define un adjunto de documento PDF y el contenido del archivo se puede enviar como texto.

## What Changes

- Extraer el texto de PDFs locales en el navegador y usar el mismo envío que para los adjuntos TXT.
- Mostrar el alcance de la extracción y distinguir los archivos ilegibles, sin texto o demasiado grandes.

## Capabilities

### New Capabilities

### Modified Capabilities

- `gui-codex-driver`: adjuntar texto de un PDF a un turno.

## Impact

Compositor, capacidad de extracción del driver y worker local de PDF.js.
