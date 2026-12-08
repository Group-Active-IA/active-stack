# Contraste de la interfaz con la guía v0.9.3 (2026-12-07)

Fuente de verdad: la guía se redactó a partir del código. Donde no coinciden, se decidió caso por caso. Rama revisada: `ui39-contrato-eventos-UI`.
Complementa la [auditoría contra la guía v0.9.1](auditoria-guia-y-maquetas-2026-12-07.md), cuyos hallazgos de fundación, ODD/SDD y maqueta quedaron en su mayoría cerrados.

## Verificado: la guía y el código coinciden

Puerto 7420; permiso que vence a los 45 s; cola de 5 mensajes; adjuntos de 24 KB por archivo y 48 KB en total; 8 sesiones a la vez; Documentos con 500 archivos de 1 MiB; Python 3.8 para Trabajo; las 10 fases y sus variantes (`phase-catalog.json`); nueve pantallas y sus rutas; verificación de `SHA256SUMS.txt` al actualizar.

## Corregido en esta tanda

| Hallazgo | Corrección |
| --- | --- |
| El diálogo «Pedir esta fase» siempre decía «Se abrirá una terminal», aunque ofreciera «Abrir en chat». | Texto neutro en `es.ts` y `en.ts` («El agente trabaja en esta carpeta, pregunta y pide aprobación»). |

## Incongruencias abiertas (para decidir)

| # | Qué dice la guía o el producto | Qué hace la interfaz | Propuesta |
| --- | --- | --- | --- |
| 1 | La fundación depende de preguntas del agente (hasta cuatro en una llamada; si el cliente no tiene selector, lista numerada con atajos). | Solo el driver de Claude resuelve preguntas en el chat. Codex y OpenCode no tienen cómo mostrarlas, y «Abrir en chat» se ofrece igual para ambos. | Avisar en el diálogo cuando el agente no soporta preguntas y sugerir la terminal. Probar si la lista numerada alcanza en el chat. |
| 2 | El producto tiene cuatro clientes: Claude Code, Codex, OpenCode y Antigravity. | Esta máquina detecta también Gemini y la terminal lo acepta. Antigravity, que sí se instala, no tiene chat ni terminal en el panel. | Decidir si Gemini sale de la lista y si Antigravity gana terminal. |
| 3 | El CLI tiene `starter add`, `update --skills-only`, desinstalar con estrategia `restore` y `memory init`. | La interfaz no ofrece ninguna de las cuatro. Desinstalar siempre usa `targeted`. | Decidir el alcance. Si quedan en el CLI, decirlo en «Qué no hace» de la guía. |
| 4 | Los backups tienen una retención de 5 copias sin fijar. | Ningún camino de instalación ni de desinstalación la invoca, tampoco el panel. Hoy no se poda nada. | Gobernanza ALTO (`backup`). Proponer y esperar aprobación. |
| 5 | `active-delivery` recomienda ODD o SDD y espera confirmación; el ODD se promueve a SDD con confirmación. | El panel no muestra la recomendación pendiente ni la promoción; solo refleja el modo. | Abierto desde la auditoría anterior. Decidir si el panel solo lo refleja o suma una señal. |
| 6 | La fundación tiene variantes por fase (`interview`, `import`, `reuse`, `system-only`, etc.). | El detalle de cada fase las muestra como códigos sueltos, sin explicar qué hace cada una. | Mejora de texto desde `phase-catalog.json`, sin tocar la lógica. |
| 7 | Revisión muestra `git diff`. | Cualquier archivo seguido y modificado, también uno con secretos. | Pendiente de revisión de seguridad (gobernanza ALTO). Sin cambios hasta aprobarla. |

## Sin contradicciones encontradas

Las pantallas Resumen, Trabajo, Arneses, Documentos y Catálogo, el modelo de seguridad del servidor y los modos de permisos reales por agente coinciden con lo que describe la guía.

## Qué no se pudo contrastar

La guía y el código no sustituyen una corrida real. Siguen sin probarse: Codex y OpenCode con cuenta, la primera pregunta del agente en «Abrir en chat», una fundación completa en un proyecto nuevo, macOS y teléfono.

## Decisiones del 2026-12-07 sobre las incongruencias 1 a 3

1. **Preguntas en Codex y OpenCode.** Se difiere. El uso real del stack es en sesiones con chat; la terminal no es prioridad. Se implementan las preguntas en esos drivers al final, con una persona que tenga Codex u OpenCode para probarlas. No se cambia código ahora.
2. **Gemini y Antigravity.** Se deja como está. Son diferencias de alcance de la interfaz, no un error de la guía: la guía ya dice que Gemini solo tiene terminal y que Antigravity solo figura en el comando de fundación.
3. **Acciones del CLI.** `starter add`, desinstalar con `restore` y `memory init` quedan en el CLI y se documentan en «Qué no hace». `update --skills-only` se sumó a la interfaz (Esta máquina → Actualizaciones → «Skills instaladas»): plan revisable, confirmación y backup previo, solo para las skills de la carpeta de usuario con registro de propiedad. Las de un proyecto siguen en el CLI. Cubierto con pruebas en `machine_skills_test.go` y `Actualizaciones.test.tsx`.
