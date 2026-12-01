# Evidencia de tiempo y tokens

- Fuente: registros locales de las sesiones de Claude Code `d6a32364-7fa7-4d54-a613-5513165ecf9b` (propuesta, grupo 1 y prueba 4, con un subagente) y `649fc3ac-ce30-45df-ad29-bd627285cff1` (sistema de diseño, mockups, código, verificación y cierre). Una fila por solicitud con sus contadores facturables; no se copia contenido de la conversación.
- `intervalos.json`: bloques de trabajo de la ficha. Cada bloque va de la primera a la última actividad del registro, con un hueco máximo de 30 minutos. Se agrega uno al retomar y se cierra al suspender.
- `solicitudes.jsonl`: contadores hasta la última captura (2026-12-01T13:10:36Z). Las solicitudes posteriores se agregan en el siguiente bloque, sin duplicar por `request_id`. Las filas con `agent` son de un subagente.
- Se deduplicó por `request_id`: el registro repite la misma solicitud una vez por bloque de contenido, y contarla todas inflaría el consumo.
- Excluida a propósito la sesión `20a2e3e3`: es la revisión de los goldens de GUI-03, no trabajo de esta ficha.
- Facturación: suscripción. El costo se expresa como equivalente a tarifas API.

## Totales a la captura

| Modelo | Entrada | Lectura de caché | Escritura de caché | Salida |
|---|---|---|---|---|
| claude-sonnet-5-5 | 686 | 55.262.435 | 730.399 | 243.759 |
| claude-opus-5-5 | 236 | 28.543.354 | 351.038 | 100.354 |
| claude-haiku-5-5 | 3 | 5.095 | 28.240 | 3.053 |

Tiempo de actividad: 365 minutos en 5 bloques (2026-11-30 y 2026-12-01).

## Falta para archivar

- Tarifas con fuente y fecha de consulta, una fila por modelo, categoría y nivel.
- Datos del PR mergeado (estado, rama base, `mergedAt`, commit de merge y enlace) y que el commit sea ancestro de `main-UI`.
- El tiempo y los tokens de lo que falta: apertura del PR, revisión de Matías Torres, correcciones y merge.
- Validación con `usage.py` y el informe guardado junto al cambio archivado.

## Límites

- La telemetría de OpenTelemetry no estaba activa durante el trabajo, así que el recuento sale de los registros locales de sesión (el mismo método que usó GUI-02). No se anotaron horas de inicio y fin en el momento: los intervalos se infieren de la actividad registrada y pueden incluir tiempo de espera del modelo.
- La preparación general previa a las fichas no se atribuye a este change.
