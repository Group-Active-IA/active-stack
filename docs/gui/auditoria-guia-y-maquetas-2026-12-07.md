# Auditoría de la GUI contra la guía del equipo y las maquetas (2026-12-07)

Fuentes: guía del equipo v0.9.1 (`active-stack-guia-equipo.vercel.app`, incompleta pero base de contrato), `internal/gui/providers/assets/phase-catalog.json`, `foundation_state.go`, `RielFases.tsx`, `FundacionProyecto.tsx` y las maquetas de `design-system/propuesta-rev5/`.

> **Actualización 2026-12-07 (rama `ui39-contrato-eventos-UI`):** quedaron cerrados los estados «Diferida» y «Reutilizada», la pregunta pendiente con la fundación en chat, el encabezado de Detallado, el inspector de siete pestañas, la entrega con el estado real de OpenSpec y los traspasos de ODD, y la política visual. Siguen abiertos: la recomendación y confirmación de ODD o SDD, la promoción de ODD a SDD (la confirma el agente, no hay botón), la etiqueta de la tarea de seguimiento y la prueba con Codex y OpenCode. Detalle en `Estado.md`.

Estado de cada hallazgo: **corregido** (en este commit), **abierto** (decisión o trabajo pendiente) o **no verificado**.

## A. Fundación: lo que dice la guía y lo que hace la GUI

| Guía | GUI real | Estado |
| --- | --- | --- |
| La fundación «se planifica»: las fases se eligen, se reutilizan o se difieren. Las opcionales pueden quedar afuera. | El recorrido contaba las 10 fases del catálogo. Una opcional que el plan no incluía quedaba como «Falta» y **«Fundación completada» casi nunca aparecía**. | **Corregido.** El backend expone `planned`; el recorrido cuenta solo las fases del plan y avisa cuántas opcionales quedaron afuera. |
| Solo KB, roadmap e instrucciones son resultados centrales; no se saltean. El resto puede omitirse o diferirse. | El recorrido trataba «Omitida» como resuelta también para fases centrales. | **Corregido.** Una fase central omitida ya no completa la fundación. |
| «Gestión de tareas con ClickUp» es opcional; también se puede seguir local. | El catálogo fijado a la skill marca `task-management` como obligatoria (la decisión de seguimiento es obligatoria, ClickUp no). La GUI muestra «Obligatoria» sin matiz. | **Abierto.** Decidir si la etiqueta dice «Decisión obligatoria» o si se corrige el catálogo en la skill (el pin lo impide hoy). |
| Fases omitidas, diferidas o reutilizadas **se explicitan**. | La GUI junta omitida, diferida y política `off` en «Omitida», y «reutilizada» en «Presente». | **Abierto.** Faltan estados «Diferida» y «Reutilizada» en el recorrido y en Fundación. |
| «Elegir no equivale a aprobar»: el agente muestra un resumen del plan y espera aprobación explícita. | La GUI abre el agente en terminal con `init` y no decide nada, bien. Pero las preguntas («¿querés sistema de diseño?», «¿conectás ClickUp?») viven dentro de la terminal; el recorrido solo ve «En curso». | **Abierto.** Falta mostrar «Hay una pregunta pendiente» y, mejor, lanzar la fundación en chat para que las preguntas salgan en pantalla como en las sesiones de chat. |
| Dependencias: roadmap necesita KB; instrucciones necesitan KB, roadmap y decisión de tareas; registry va después de find-skill. | Las dependencias duras están en `foundationHardDeps` y bloquean; las blandas no. Coincide con el catálogo. | OK. |
| Si el roadmap no se pide solo (`action: null`), se genera dentro de `init`. | La GUI dice «no se pide por separado». | OK. |
| Reutilizar antes de recrear; retomar desde la evidencia. | La GUI lee el archivo de estado y marca «deriva» cuando faltan artefactos. | OK. |
| Visual: cuatro políticas (`system-and-mockups`, `system-only`, `off`, `deferred`). | Se muestra la variante en código. No hay una pantalla que explique cada política ni el estado de aprobación de cada mockup. | **Abierto.** |
| OpenSpec no es automático: se prepara al acordar SDD. | La GUI no inicializa OpenSpec. | OK. |

## B. Desarrollo (ODD y SDD)

| Guía | GUI real | Estado |
| --- | --- | --- |
| `active-delivery` recomienda ODD o SDD **por unidad de trabajo** y espera la primera confirmación. | El recorrido cuenta trabajos por modo a partir de las fichas. No muestra la recomendación ni la confirmación pendiente. | **Abierto.** |
| ODD guarda traspaso en `knowledge-base/entrega/<id>.md`. | La GUI no lee esos traspasos. | **Abierto.** |
| ODD puede promoverse a SDD pidiendo confirmación. | No hay acción ni aviso en la GUI. | **Abierto.** |
| SDD: la CLI `openspec status --change X --json` es la fuente de estado. | El recorrido muestra los cinco pasos de OPSX como lista fija, sin estado real. | **Abierto.** Falta leer el estado real por cambio. |

## C. Maqueta rev. 5 contra la pantalla real

| Elemento de la maqueta | Pantalla real | Estado |
| --- | --- | --- |
| Compositor con Adjuntar, Modelo, permisos y Enviar; chat casi a pantalla completa. | Hecho, verificado con Claude real a 1440×900 y 390×844. | OK |
| Menú de modos con descripciones y nota «cada agente muestra los suyos». | Hecho. | OK |
| Encabezado de dos filas: nombre del proyecto, estado «Trabajando», «Necesita tu atención · N» y, en Detallado, rama, modelo, contexto % y tokens. | La sesión muestra el título «Sesiones», la ruta y chips de estado y rama. **No hay modelo, contexto % ni tokens.** El estado «Trabajando» y «Necesita tu atención» existen en el panel del proyecto (`proyecto.trabajando`, `proyecto.atencion`), no en el chat. | **Abierto.** |
| Inspector con seis secciones: Cambios, Todo, Agentes, Jobs, Revisión, Sesión. | Hay Cambios, Tareas, Sesión y Anteriores. **Faltan Agentes, Jobs y Revisión (diff de git).** | **Abierto.** |
| Menú «/» con grupos «Active Stack» y «Otros». | Existe `MenuComandos`; no verifiqué que agrupe así. | **No verificado.** |
| Filas de herramienta técnicas en Detallado y diff dentro del chat. | Implementado en tests; no lo vi en vivo con un permiso real en Detallado. | **No verificado.** |
| Banner «Se omitió una parte de la respuesta». | El texto existe (`chat.formatoDesconocido`). | OK |
| Sin pestañas de sesión en la maqueta. | La pantalla real mantiene las pestañas de sesiones (necesarias para varias sesiones). | Diferencia aceptable, a confirmar con Juan Cruz. |
| Tema oscuro (rev. 6). | Implementado; aprobación pendiente. | **Abierto.** |

## D. Maquetas antiguas (GUI-05 a GUI-27)

Son maquetas mínimas con datos de ejemplo y anteriores a las revisiones 4 y 5. Para Fundación (GUI-19) la pantalla real **supera** la maqueta (agrega selector de agente, artefactos, bloqueos, derivas). No encontré contradicciones con lo aprobado en esas pantallas; la verificación visual de aquel momento está en cada `mockups/verify/README.md`. Pendiente: repetir la comparación pantalla por pantalla de Catálogo, Documentos, Trabajo y Máquina contra la rev. 4 con capturas nuevas.

## E. Sin probar con agentes reales

Codex (no hay suscripción), OpenCode (modos ACP sin verificar) y el recorrido con una fundación real en un proyecto nuevo.
