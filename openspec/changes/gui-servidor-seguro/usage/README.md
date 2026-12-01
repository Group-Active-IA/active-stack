# Evidencia de tiempo y tokens

- Fuente: registro local de la sesión de Claude Code (`b4100b1a-b6ce-4666-8bda-9095f8d6e609`), con una fila por solicitud y sus contadores facturables. No se copia contenido de la conversación.
- `intervalos.json`: bloques de trabajo de la ficha. Se agrega uno al retomar y se cierra al suspender.
- `solicitudes.jsonl`: contadores hasta la última captura. Las solicitudes posteriores a la captura se agregan en el siguiente bloque, sin duplicar por `request_id`.
- La preparación previa (general para las seis fichas) no se atribuye a este change.
- Las filas con `agent` son de un subagente (revisión de seguridad); se incluye solo su registro, no su contenido.
- Falta para archivar: tarifas con fuente y fecha, datos del PR mergeado y validación con `usage.py`.
