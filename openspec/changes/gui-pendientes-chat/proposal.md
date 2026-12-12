## Why

El documento de pruebas «Active Stack V31» y el informe «Chat de la UI frente a Claude Desktop» (09/12) dejaron fallas que siguen abiertas en `main-UI` (`8904bc2`). Se verificaron una por una en el panel con Claude real el 11/12/2026: un PDF de más de 6 MB se rechaza aunque Claude lo acepta, al retomar un chat se pierden el mensaje con un PDF y el modelo usado, el selector de modelo y esfuerzo no dice qué se usa con «Predeterminado» ni respeta los niveles de cada modelo, un turno fallido no dice por qué y el contador de tokens omite el caché.

## What Changes

Etapa 1, chat de Claude:

- PDF: tope de 30 MB por archivo. El panel cuenta las páginas y muestra páginas y tokens aproximados antes de enviar. Hasta 600 páginas se envía completo; con más, solo el texto. Si el modelo no lo acepta, el chat lo explica y ofrece enviar solo el texto. **Reemplazado por GUI-28 (12/12):** el PDF de Claude ya no viaja dentro del mensaje: se sube a una carpeta temporal del chat (`~/.active-stack/adjuntos/<chat>/`, tope 100 MB) y Claude lo lee con la herramienta Read; los 30/32 MB quedan sin efecto.
- Retomar: el historial conserva los mensajes con adjuntos grandes sin cargarlos en memoria y muestra que había un adjunto. La conversación vuelve con el modelo que se usó. La lista para retomar se ve sin activar «Guardar».
- Modelo y esfuerzo: «Predeterminado» muestra entre paréntesis el modelo y el esfuerzo que se van a usar. Cada modelo ofrece solo los niveles que Claude declara para él; sin niveles, no hay selector. Se puede volver a «Predeterminado».
- Un turno fallido muestra el motivo y qué hacer.
- El contador de tokens incluye los tokens leídos y escritos en caché.
- Compactar la conversación desde el chat, si Claude Code lo acepta por el protocolo del chat.
- Limpieza: comentario desactualizado de los modos de permiso y documentación de los alias por fase.

Etapa 2, chat de Codex (solo la parte del navegador, sin tocar el driver de Codex ni los archivos de PR abiertas): mensaje correcto cuando el texto de un PDF supera el tope, tope propio de Codex separado del de OpenCode, menú de skills con `$` en cualquier posición y selector de esfuerzo visible al abrir.

## Capabilities

### New Capabilities

### Modified Capabilities

- `gui-agent-driver`: adjuntos PDF grandes, retomar conversaciones, modelo y esfuerzo por defecto, motivo de un turno fallido, uso con caché y compactación en el chat de Claude.

## Impact

`internal/gui/drivers` (adjuntos), `internal/gui/drivers/claude`, `internal/gui/session` (historial, retomar, HTTP del chat) y `web/src/agents`, `web/src/screens/SesionesTerminal.tsx`, `web/src/i18n`. Los topes de adjuntos y la lectura del historial validan datos de la persona: van marcados `[revisar]`. Fuentes: documento V31 (fuera del repo) e informe del 09/12.
