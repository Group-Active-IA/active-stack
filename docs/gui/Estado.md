# Estado: fase de mejoras de la interfaz

Rama de trabajo: `ui-mejoras-UI` (sale de `main-UI`). Este archivo es la única fuente de verdad de la fase. Si dice otra cosa que un chat anterior, vale este archivo.

## Objetivo

Corregir la interfaz ya implementada (GUI-00 a GUI-27) según el [informe unificado](informe-unificado-ui-2026-12-02.md) (215 hallazgos de cinco auditorías, commit auditado `50998b6`) y la [auditoría de Juan Cruz](auditoria-ui-2026-12-02.md). El orden de trabajo es la sección 6.3 del informe (pasos 0 a 11). Cada paso se ejecuta como un goal.

## Cómo se trabaja (leer antes de actuar)

**Quien abre el repo dice «continuar».** No hace falta decir nombre ni ficha. Esta fase no usa fichas.

1. Leer este archivo, `git status` y `git log -5`. Leer del informe solo las filas que el goal actual cubre (busca por ID).
2. Si el bloque «Preguntas iniciales» tiene filas `pendiente`, hacerlas **todas juntas, en un solo mensaje**, con el default recomendado de cada una, y esperar una respuesta («ok a todo» o los cambios). Registrar las respuestas aquí, commitear y seguir. **Es la única vez que se pregunta.**
3. Si el usuario no indicó que `/goal` está activo, mostrar una sola vez, en una línea, el texto del goal actual listo para pegar con `/goal`. Claude no puede escribir `/goal`. Seguir trabajando sin esperar.
4. Ejecutar el goal. Delegar con la herramienta Agent por área (Go: `internal/gui/`; web: `web/`), con archivos a cargo, criterios verificables y resultado corto con evidencia. En paralelo solo si no comparten archivos. TDD: prueba que falla, cambio, prueba verde.
5. **Después de cada tarea terminada** (no solo al cerrar el goal): actualizar el «Punto de reanudación», commitear y pushear. Así una compactación automática a mitad de goal no pierde progreso.
6. Al cerrar el goal: pruebas verdes, commit, push, bloque «Punto de reanudación» sobrescrito, goal siguiente listo, y recomendar compactar. Después de compactar, el usuario dice «continuar» y pega el goal siguiente.

### Cero interrupciones

Durante un goal no se pregunta nada. Sin excepciones:

- **Falta una decisión:** usar el default de «Decisiones» (o el que recomiende el informe), anotarlo en «Decisiones tomadas por defecto» y seguir.
- **Es governance ALTO** (CSP, selector nativo de carpeta, hooks o statusline de uso, `backup`, `filemerge`, `pipeline`, `install`, `uninstall`): si la tanda inicial lo aprobó, implementar en un commit propio con prefijo `[revisar]` y listarlo en «Revisión final». Si no lo aprobó, saltarlo y anotarlo.
- **Algo falla dos veces:** anotarlo en «Bloqueos» con la evidencia y seguir con una tarea independiente.
- **Algo no se puede probar** (teléfono, mando físico, agente no instalado): anotarlo en «Validaciones para el usuario» y seguir.
- **No pedir confirmación** para commit, push, tests, typecheck ni para compilar y levantar la app en un puerto aparte con `HOME` descartable. La tanda inicial lo autoriza para esta fase.

### Ramas y PR (excepción a las reglas de la UI, solo esta fase)

- Una sola rama larga `ui-mejoras-UI`. Commits chicos, `conventional commits`, sin atribución de IA. Push a `origin ui-mejoras-UI` (no a `main-UI`).
- Un único PR de `ui-mejoras-UI` a `main-UI`, abierto con la plantilla `ui.md` cuando el usuario lo pida o al terminar el último goal. **El agente nunca lo mergea** ni abre ningún PR de `main-UI` a `main`.
- Todo, documentos incluidos, vive en `main-UI`. Cuándo pasan los documentos de seguimiento a `main` lo decide Juan Cruz.

### Cada goal termina así

- `go test ./internal/gui/... ./internal/app/...` y `go vet` verdes; en `web/`: `npm test`, `npm run typecheck` y `npm run build` verdes.
- App real compilada a una carpeta temporal y levantada en otro puerto, con `HOME` descartable: capturas a 390×844 y 1440×900 de las pantallas tocadas, consola sin errores, y la prueba de aceptación de cada ítem.
- Nunca declarar un hallazgo corregido sin haberlo visto corriendo. Si solo hay prueba unitaria, decirlo.
- Guardar en Engram decisiones y causas raíz (`mem_save`).

## Preguntas iniciales (una sola tanda)

Estado de la tanda: **pendiente**. Hacerlas juntas, con estos defaults. Registrar la respuesta en la columna final.

| N.º | Pregunta | Default recomendado | Respuesta |
|---|---|---|---|
| Q1 | Rama larga `ui-mejoras-UI` con un PR sin mergear, en lugar de una rama por cambio | Sí | pendiente |
| Q2 | Todo (documentos incluidos) en `main-UI` durante esta fase | Sí | pendiente |
| Q3 | Compilar y levantar la app en un puerto aparte para verificar (excepción a «NUNCA build») | Sí | pendiente |
| Q4 | U-26 (governance ALTO): CSP con `style-src 'self' 'unsafe-inline'` en `internal/gui/server/controls.go` | Sí, solo estilos; los scripts siguen en `self` | pendiente |
| Q5 | U-15: tema de la terminal | Colores del sistema de diseño y fuente mono concreta (no `var(--as-font-mono)`) | pendiente |
| Q6 | U-27 y U-29: aceptar drivers por rango de versión o por `initialize`, y filtrar `CLAUDECODE` y `CLAUDE_CODE_*` al lanzar agentes | Sí | pendiente |
| Q7 | U-28: edición del chat de Claude (`claude.NewPermissionVerification`) | Encendida por defecto; la aprobación con diff por cambio sigue siendo la barrera | pendiente |
| Q8 | U-2: proyecto activo en la URL (`#/proyectos/<id>/…`) | Sí | pendiente |
| Q9 | U-4 y U-16: cerrar y olvidar sesiones (borra metadatos de `~/.active-stack/gui/`), con confirmación si la sesión está viva | Sí | pendiente |
| Q10 | U-11: verificar con la app real (390×844 y 1440×900) y tomar el Figma como referencia, sin un mockup por pantalla | Sí | pendiente |
| Q11 | U-31: los 17 cambios archivados con «Visual verify: differences» no se reabren; el informe es la fuente | Sí | pendiente |
| Q12 | Agentes reales instalados en esta máquina (Claude Code, Codex, OpenCode) para verificar los drivers | Responder cuáles hay | pendiente |

Fuera de alcance de esta fase, salvo que el usuario lo pida: selector nativo de carpeta y cupo por statusline (paso 9, governance ALTO), barra contraíble y «Esta máquina» (paso 6), modo de trabajo y Sesiones completa (paso 7), Codex y modelos (paso 8), alineación con el Figma (paso 11). Decisiones que los bloquean: U-3, U-5, U-6, U-12 a U-14, U-18 a U-20, U-30, U-32.

## Goals (en orden; ejecutar uno por vez)

Cada texto se pega con `/goal`. Los IDs remiten a las filas del informe.

### G0: Preparación (paso 0)

> Dejar la base lista: hacer las preguntas iniciales y registrar las respuestas, correr la línea base (`go test`, `go vet`, `npm test`, `typecheck`, `build`) y anotar cuántas pruebas hay en verde y qué falla de antes. La política `system-only` ya está integrada en esta rama (`design-system/README.md` y nota en GUI-00); este repo no tiene `.active-orchestrator-state.json`, así que el modo se registra en ese README. Sin código de producto. Terminar con `Estado.md` al día y push.

### G1: Terminal y drivers (pasos 1A, 1B, 1C)

> Con Claude Code real dentro del panel, la terminal se ve con colores, columnas alineadas y alto útil, y la consola del navegador no tiene errores de CSP. Cubre: CSP `style-src` (`internal/gui/server/controls.go:12`, Q4); `TerminalViewport.tsx:75` con `theme`, fuente concreta y alto `calc(100vh - 260px)` (Q5); drivers de Codex (hoy exige `0.171.0-alpha.13.2`) y OpenCode (solo 2.x) por rango o `initialize` (Q6); filtrar `CLAUDECODE` y `CLAUDE_CODE_*` (`subscriptionEnv()`); `usage_http.go` explica el fallo en vez de responder vacío; favicon sin autenticación; edición del chat de Claude (`internal/gui/session/chat.go:52`, Q7). IDs: E-B1, E-B4, E-B3, E-P1 a E-P4, E-m2, Gi-4, Gi-6, SES-01 a SES-04, M-07 (arranque). Aceptación: 191 a 0 errores de consola en una sesión nueva; chat de Codex y OpenCode arrancan o muestran un motivo claro.

### G2: Contexto de proyecto (paso 2B)

> El proyecto activo está en la URL, se valida y se muestra; la barra de proyecto aparece solo con proyecto elegido; todas las pantallas de proyecto dicen nombre y carpeta; hay un solo componente y un solo texto de «elegí un proyecto». IDs: NAV-01 a NAV-05, NAV-18, M-20, M-04, M-05, Gi-0, Gi-0a, Gi-0b, Gi-0c, Gi-5, G-03, G-04, G-06, G-21, G-22, E-M1. Aceptación (M-20): A → lista → B → Atrás dos veces = A, Adelante dos veces = B; `#/sesiones` sin proyecto pide elegir uno.

### G3: Ciclo de vida de sesiones (paso 3)

> Cualquier sesión se puede cerrar y olvidar (X en cada pestaña, también las anteriores, con confirmación si está viva), al cerrar se selecciona la activa más cercana, volver a una sesión no relee el búfer desde `offset=0` (offset por sesión) y el PTY nace con el tamaño real del xterm. IDs: E-B2, E-M5, E-P6, SES-05, SES-08, SES-09, M-17, G-12, G-13. Líneas: `SesionesTerminal.tsx:143` y `:202`, `TerminalViewport.tsx:30`. Aceptación: cerrar 4 sesiones seguidas deja la lista vacía; ida y vuelta entre dos sesiones pide `offset>0`.

### G4: Cimientos visuales (paso 2A)

> Shell sin desborde, logo definitivo sin chip PROVISORIO, `Boton` con todas sus variantes y estados, foco visible, jerarquía tipográfica y un componente de campo común; ningún `<button>` crudo. IDs: VIS-01, 02, 04 a 07, 11 a 13, 19, G-01, G-02, E-M11.

### G5: Chat (paso 4)

> El arranque fallido del chat se recupera con un diagnóstico, el chat es una sesión más de la lista (no se destruye al cambiar de pestaña) y el composer y los recuadros siguen el sistema de diseño. IDs: M-07, SES-11, SES-15, SES-18, G-08, G-10, G-43, E-B3. Depende de G1 y G4.

### G6: Pantallas de proyecto (paso 5)

> Proyectos como tablero (contadores, filtros, estado y rama), Fundación con la información por fase que el backend ya entrega, Arneses con la versión instalada, Resumen y Trabajo con contrato, alta de carpeta que abre el proyecto. IDs: Gi-1, E-M2, E-M7, NAV-06, NAV-08, NAV-15, NAV-16, M-09 a M-12. Depende de G2.

## Punto de reanudación

(Se sobrescribe al cerrar cada goal: evidencia, tareas abiertas, decisiones, siguiente acción.)

- **Goal actual:** G0.
- **Hecho:** nada todavía. El repo está preparado con este archivo, los dos informes y las reglas.
- **Siguiente acción:** las preguntas iniciales, luego G0.

## Decisiones tomadas por defecto

(Una línea por decisión: fecha, qué, por qué, ID del informe.)

## Bloqueos

(Qué falló, evidencia, qué se hizo en su lugar.)

## Revisión final

Commits `[revisar]` (governance ALTO) y cosas que solo puede validar una persona.

### Validaciones para el usuario

- Teléfono y dedos reales, y mando físico, si algún goal los toca.
- Agentes reales no instalados en esta máquina.
- macOS (las pruebas previas fueron en Windows 11 y macOS por separado).
