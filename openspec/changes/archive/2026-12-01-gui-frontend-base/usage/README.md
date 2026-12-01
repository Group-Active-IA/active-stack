# Evidencia de tiempo y tokens

Validada con `usage.py` de Active Delivery el 2026-12-01 (código 0). El resultado está en `informe.json`.

- Fuente: registros locales de las sesiones de Claude Code `d6a32364-7fa7-4d54-a613-5513165ecf9b` (propuesta, grupo 1 y prueba 4, con un subagente) y `649fc3ac-ce30-45df-ad29-bd627285cff1` (sistema de diseño, mockups, código, verificación, apertura del PR y correcciones de la revisión). Una fila por solicitud con sus contadores facturables; no se copia contenido de la conversación.
- `intervalos.json`: bloques de trabajo de la ficha. Cada bloque va de la primera a la última actividad del registro, con un hueco máximo de 30 minutos, y termina antes del merge.
- `solicitudes.jsonl`: una fila por solicitud hasta el merge del [PR #111](https://github.com/Group-Active-IA/active-stack/pull/111) (2026-12-01T15:04:46Z). Las filas con `agent` son de un subagente.
- Se deduplicó por `request_id`: el registro repite la misma solicitud una vez por bloque de contenido, y contarla todas inflaría el consumo.
- `evidencia.json`: la entrada de `usage.py`, con los totales por modelo y categoría, las tarifas y los datos del merge. `informe.json`: la salida validada.
- Excluida a propósito la sesión `20a2e3e3`: es la revisión de los goldens de GUI-03, no trabajo de esta ficha.
- Facturación: suscripción. El costo se expresa como equivalente a tarifas API; no es un cargo.

## Totales hasta el merge

433 solicitudes únicas.

| Modelo | Entrada | Lectura de caché | Escritura de caché | Salida | Equivalente API (USD) |
|---|---|---|---|---|---|
| claude-sonnet-5-5 | 828 | 82.258.197 | 814.075 (1 h) | 296.770 | 14,45 |
| claude-opus-5-5 | 236 | 28.543.354 | 351.038 (1 h) | 100.354 | 10,52 |
| claude-haiku-5-5 | 3 | 5.095 | 28.240 (5 min) | 3.053 | 0,01 |
| **Total** | | | | | **24,98** |

- Tiempo de actividad: 25.970 s (7 h 13 min) en 6 bloques.
- Del primer bloque al merge: 62.067 s (17 h 14 min).
- Tarifas: [precios de Anthropic](https://platform.claude.com/docs/en/about-claude/pricing), consultados el 2026-12-01. Nivel estándar, inferencia global, sin lotes ni modo rápido. Haiku 5.5 con la tarifa de prompts de hasta 100.000 tokens (el mayor fue de 28.241).
- Merge: commit `160e0a3266302f878ababc22a64067a2b6e61aaa`, ancestro de `origin/main-UI` (verificado con `git merge-base --is-ancestor`).

## Límites

- La telemetría de OpenTelemetry no estaba activa durante el trabajo, así que el recuento sale de los registros locales de sesión (el mismo método que usó GUI-02). No se anotaron horas de inicio y fin en el momento: los intervalos se infieren de la actividad registrada y pueden incluir tiempo de espera del modelo.
- Cubre las sesiones del responsable. La revisión de Matías Torres con sus dos commits (`e790d46`, `9d8ec82`) y las revisiones de Gianfranco Canciani se hicieron en sus máquinas y no forman parte de este recuento.
- La preparación general previa a las fichas no se atribuye a este change.
