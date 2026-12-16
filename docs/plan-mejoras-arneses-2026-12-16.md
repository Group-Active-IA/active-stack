# Mejoras de los arneses: qué va primero

**Fecha:** 2026-12-16. **Estado:** puntos 0, 1 y la fila de temáticos y de «frenar» escritos, con PR abiertos sin fusionar. Sin probar en una sesión real. El resto, sin empezar.

**Fuentes:** informe de Active Buddy (mejoras 1 a 17) y aportes de Gianfranco, Giuliano y Emiliano. Giuliano solo completó su sistema ideal, sin aportes concretos.

**Criterio:**
- **Prompt:** se corrige editando el `SKILL.md` o sus plantillas, con sus tests de contrato.
- **Grande:** necesita código Go, hooks, una integración o cambiar cómo se comportan varias piezas.

## 0. Antes de tocar nada: rescatar lo que ya está hecho

Las mejoras 1 a 4, 7 a 10 y 14 del informe están **solo en las copias instaladas en esta PC** (`~/.claude/skills/discovery-research` y `kb-creator`). Una reinstalación las pisa.

- Llevarlas a sus repos, con la mejora 6 suavizada (marcar «verificada» o «sin verificar» en vez de frenar).
- Sumar los tests de contrato (mejora 16).
- Corregir las referencias a `jr-orchestrator` que siguen en `discovery-research`.
- Subir en `internal/catalog/harnesses.yaml` la versión fijada de cada skill que la tenga (`kb-creator` la tiene; `discovery-research` usa `latest`).

## 1. Prioridad principal: sumar funcionalidades después del MVP

**Hoy no existe.** `roadmap-generator` solo genera si falta `CHANGES.md` (o sugiere editar un punto), `kb-creator` se descarta si la KB está completa, y `active-delivery` solo reconcilia estados. Coinciden tu pedido, Gianfranco A y Emiliano 3.

**Propuesta: una ruta nueva en `active-orchestrator`, «evolucionar el proyecto».** Se usa al pedir «sumá estas funcionalidades» o «cambió el plan».

1. **Impacto, en solo lectura:** documentos de la KB, fichas `C-NN`, fichas en curso, instrucciones del agente, sistema de diseño y personas afectadas. Incluye qué trabajo hecho se pierde.
2. **Aprobación** de la lista antes de escribir.
3. **KB:** queda solo lo vigente. Cada reemplazo se anota en `09_decisiones_y_supuestos.md` (qué, por qué, quién aprobó).
4. **Roadmap:** fichas nuevas con IDs nuevos. Las terminadas pasan completas a un archivo aparte y en `CHANGES.md` queda una línea `[x]`, para no romper las dependencias. Las que están en curso se terminan y el ajuste va en una ficha nueva.
5. **Instrucciones del agente:** regenerar su bloque (`agent-instruction` ya tiene la variante `update`).
6. **Contraste final:** ningún documento vigente contradice a otro.

**Alcance:** es solo prompt, pero en cuatro repos: `active-orchestrator` (la ruta), `kb-creator` (modo actualizar), `roadmap-generator` (modo actualizar y archivo) y `agent-instruction` (leer lo nuevo). Es el cambio de prompts más grande de la lista.

**Sin verificar:** que el panel y `active-roadmap` (ClickUp) lean bien un `CHANGES.md` con fichas archivadas.

## 2. Cambios de prompt

| Orden | Cambio | Skill | Origen |
|---|---|---|---|
| A | Leer el `README.md` de la KB y usar los archivos temáticos en «Leer antes» y en las instrucciones. Hoy la plantilla enlaza solo los núcleo | `roadmap-generator`, `agent-instruction` | Informe 5 |
| A | Al cerrar una ficha, proponer qué documentos de la KB cambian y esperar aprobación | `active-delivery` | Emiliano 1 |
| A | Al cerrar, registrar la decisión con quién la aprobó y qué reemplaza | `active-delivery` | Gianfranco B, Emiliano 2 |
| A | Frenar antes de cambiar lenguajes, herramientas o algo ya aprobado | `agent-instruction` (regla de proyecto) | Gianfranco C |
| B | No repreguntar al pasar del discovery a la KB | `kb-creator` | Informe 13 |
| B | Aceptar repos propios y apps de referencia como fuentes | `discovery-research` | Informe 11 |
| B | Guardar insumos pendientes en el estado y recordarlos en cada fase | `active-orchestrator` | Informe 12 |
| B | Ofrecer 2 o 3 direcciones visuales para elegir | `design-system` | Emiliano 4 (sin Penpot) |
| B | Preguntar qué ve y decide cada rol antes de dibujar pantallas | `design-mockups.md` | Informe 17 |
| C | «Ponete al día»: resumen de roadmap, PR, estado local y decisiones | `active-delivery` | Emiliano 6 |
| C | Registro de bugfix (síntoma, causa, arreglo, PR, ficha) | `active-delivery` | Emiliano 5 |
| C | Ficha corta para ideas descartadas o en pausa | `discovery-research` | Emiliano, paso 1 |

`active-delivery`, `design-system` y `design-mockups` viven en este repo. El resto, en repos externos.

## 3. Grandes, para después

| Cambio | Por qué es grande |
|---|---|
| Lectura mínima obligatoria con declaración verificada (Emiliano 7) | Hooks nuevos en Go y distintos por agente |
| Hook que no deja cerrar sin revisar la documentación, o que bloquea dependencias (Emiliano 1, Gianfranco C) | Ídem. Primero probar la versión de prompt |
| Penpot (Emiliano 4) | Integración externa. Su MCP necesita una ventana abierta (según Emiliano, sin verificar) |
| Prototipo navegable único y nuevo flujo de mockups (Informe 15) | Cambia `design-system`, el gate y las capturas. El propio informe (17) dice que la causa no está probada |

## Menos de 10 archivos en la KB (informe 4)

**Corrección:** antes figuraba como cambio grande y no lo es. Ni el código Go ni la interfaz dependen de esos nombres (solo un dato de prueba en `test_team.py`). Dependen los prompts y plantillas de `kb-creator`, `roadmap-generator` y `agent-instruction`, más sus tests.

| Opción | Qué implica |
|---|---|
| A. Dejar 10; el que no aplica queda como nota breve | Ya está. Sin trabajo |
| **B. Núcleo obligatorio chico y el resto solo si aplica, con los mismos nombres** (recomendada) | Prompt en tres skills. Las KB actuales siguen sirviendo |
| C. Nombres libres guiados por el `README.md` | Cambia plantillas y contratos, y hay que resolver las KB existentes |

Núcleo propuesto para B: `README`, `01`, `02`, `06`, `09` y `10`. Opcionales: `03`, `04`, `05`, `07` y `08`.

## Decisiones pendientes

1. **Qué hacer con lo viejo.** Giuliano: no se borra. Emiliano: la KB muestra solo lo vigente. Propuesta: la KB vigente sin lo viejo, y lo reemplazado en un archivo que el agente no lee por defecto, más Git.
2. **ADR en archivos separados** (Emiliano) o ampliar `09_decisiones_y_supuestos.md` (Gianfranco). Propuesta: ampliar el `09` primero.
3. **Lista de «decisión fundamental»** (Gianfranco la dejó `(TBD)`). Propuesta: lenguajes, frameworks, base de datos, proveedores pagos y lo que esté aprobado en el `09`.
4. **Costo obligatorio para archivar.** Hoy `active-delivery` lo exige; Emiliano lo quiere opcional.

## Orden de entrega sugerido

1. Rescatar lo local (punto 0).
2. Ruta «evolucionar el proyecto» (punto 1), junto con los archivos temáticos, porque tocan las mismas skills.
3. Cierre de ficha: documentación, decisiones y regla de frenar.
4. El resto de la tabla B y C.
