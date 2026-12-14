# Estado: fase de mejoras de la interfaz

Rama de trabajo de G14: `ui33-chat-layout-y-cierre-datos-UI` (y `ui32-ocultar-consola-claude-codex-UI`, `ui31-propuesta-chat-consola-UI`), derivadas de `main-UI` con G13 integrado. La fase 1 se trabajó en `ui-mejoras-UI`. Este archivo es la fuente de verdad para retomar las fases.

## GUI-28 · Pendientes del chat (2026-12-12)

Rama `ui49-chat-pendientes-UI`, desde `main-UI` (`062b4a5c`), en modo ODD con la ficha [GUI-28](../../knowledge-base/entrega/GUI-28.md). Probado con Claude de verdad (Claude Code 2.1.319, Haiku 5.5) además de las pruebas automáticas.

- **PDF por carpeta temporal:** el PDF se sube con `POST /chat/upload` a `~/.active-stack/adjuntos/<chat>/` (tope 100 MB, rechazo al adjuntar con el motivo) y Claude lo lee con Read, con permiso de lectura solo sobre esa carpeta `[revisar]`. Con más de 100 páginas también sube el texto: Claude busca en él y abre solo las páginas que necesita. La carpeta se borra al detener el chat.
- **Complemento de lectura de PDF (Poppler 26.09.0-0, Windows):** no se descarga solo: al adjuntar un PDF, si falta, un aviso arriba del cuadro propone instalarlo (Instalar/Reintentar; https fijo, sha256, descompresión en Go, sin consola) `[revisar]`; mientras instala, el archivo dice «Esperando el complemento…» y Enviar espera. Cada adjunto le dice a Claude si el complemento está y su ruta, porque un Claude abierto antes de instalarlo no lo encuentra solo y lo corre con Bash `[revisar]`. macOS y Linux: Poppler 26.12.0 de conda-forge con una lista fija de paquetes por plataforma (`internal/gui/pdftools/locks/`, sha256 y tamaño de cada archivo); el panel los baja y verifica y micromamba 2.10.0 los instala sin conexión y sin la configuración de la persona `[revisar]`. Probado en Docker (Debian, usuario común, sin root): Linux x64 en 19 s y Linux ARM emulado, con `pdftoppm` convirtiendo una página. macOS sin probar.
- **Modelo y esfuerzo:** el «Modelo inicial» de Claude en Esta máquina → Configuración se guarda en `~/.claude/settings.json` (clave `model`, con backup) `[revisar]` y el panel ya no pasa `--model`. Al pasar a Claude desde otro agente, la clave no se borra: solo «Predeterminado» elegido con el valor a la vista la quita (revisión del PR #204). «Nueva sesión» y el chat muestran «Predeterminado (…)» con el modelo y el esfuerzo de la configuración para cada modelo (Opus 4.8 con su `modelSettings`, Haiku 4.5 sin esfuerzo) y avisan si el modelo lo fija el proyecto o `ANTHROPIC_MODEL`.
- **Cuadro del chat:** chips solo con el valor, menús de modelo y esfuerzo que entran en la ventana, archivo rechazado en rojo en la lista, «Compactar» en el anillo de contexto, insignias en el pie.
- **Vista:** «Mostrar recorrido · N de M» en la cabecera, «Nueva sesión» siempre arriba, Calmo/Detallado solo con chat a la vista, Calendario de Codex solo sin sesión a la vista. Se quitó la regla de `@media (--as-bajo)` que achicaba los títulos.

**Falta o queda a decidir:** probar el complemento en una Mac; aprobación del PR por otra persona; abiertos de la revisión del PR #204 en [GUI-28](../../knowledge-base/entrega/GUI-28.md).

## Pendientes del chat: V31 e informe del 09/12 (2026-12-11)

Rama `ui48-pendientes-chat-UI`, desde `main-UI` (`8904bc2`). Change OpenSpec `gui-pendientes-chat` (propuesta, diseño, specs, tareas y verificación con las pruebas en vivo). Probado con Claude de verdad (Claude Code 2.1.319, Haiku 5.5 y Haiku 4.5) además de las pruebas automáticas.

- G1 PDF grandes en Claude: hasta 30 MB (32 MB por mensaje; reemplazado en GUI-28 por la carpeta temporal con tope de 100 MB), páginas y tokens aproximados según el modelo, más de 600 páginas como texto, aviso cuando Claude no puede leer el PDF y «Enviar solo el texto», destino «Anthropic» en el aviso de adjuntos.
- G2 Motivo de un turno fallido (contexto excedido, PDF rechazado, tope del plan con hora, saturación) y reintentos visibles.
- G3 Retomar sin perder mensajes: historial leído sin cargar adjuntos, marca de adjunto, modelo de la conversación antes del primer mensaje, compactación como separador; lista para retomar sin «Guardar».
- G4 Modelo y esfuerzo: «Predeterminado» con el modelo real y el esfuerzo de la configuración (usuario, proyecto y local; `medium` medido para 5.x), niveles por modelo, volver a «Predeterminado», contador con caché, «Compactar» y aviso de contexto al 80 %.
- G5 Codex del lado del navegador: menú `$` en cualquier posición, tope de texto de 64 KiB, PDF que supera el tope, selector de esfuerzo al abrir. Sin tocar el driver de Codex.
- G6 Menú `@` de archivos, solo hacia adentro de la carpeta, carpeta por carpeta, sin archivos sensibles `[revisar]`.
- G7 Recorrido del proyecto: botón «Mostrar recorrido · N de M» y preferencia por proyecto; costo de Codex por modelo con precios oficiales (H8); nota de alias en `model_assignments.go` (H12).

**Falta o queda a decidir:** reabrir pestañas solas al reiniciar el panel y «Guardar» activado por defecto (fuera de alcance, decisión del equipo); el menú `@` no ejecuta los hooks `PreToolUse` de Claude (documentado por Anthropic) y queda a revisión; el `medium` por defecto de 5.x hay que volver a medirlo cuando cambie Claude Code; aprobación del PR por otra persona.

## Paridad del chat de Claude con Claude desktop (2026-12-09)

Rama `ui47-paridad-claude-UI`, desde `main-UI` (`c43fecc`), en revisión en el PR #174. Siete goals, un commit por goal, más los arreglos de la revisión.

- G1 interrumpir sin cerrar el chat, aprobaciones en cola, vencimiento de 5 min, permitir siempre `[revisar]`.
- G2 ToolSearch, WebSearch, WebFetch, Skill, Grep, NotebookEdit; Write y Edit con reemplazo `[revisar]`.
- G3 streaming, comando y salida de herramientas, razonamiento, subagentes indentados.
- G4 plan mode con ExitPlanMode `[revisar]`.
- G5 imágenes de herramientas y Markdown, endpoint `/api/v1/chat/media`.
- G6 retomar chats (opt-in), hooks y config local por proyecto, contexto usado, modelos anteriores `[revisar]`.
- G7 descripciones en el menú «/», topes de adjuntos por bytes y por agente.
- Revisión (2026-12-10): «En esta sesión» y «Siempre» solo aparecen si hay una regla que guardar (un comando de varias líneas no la tiene), y «Siempre» además pide la configuración local cargada. La sesión rechaza esos pedidos sin quitar la tarjeta, así se puede aprobar o rechazar igual `[revisar]`.

### Skill sin pedir permiso en Manual (investigado 2026-12-10, sin cambios de código)

Nuestro código no la deja pasar: `editSettings` solo pone `ask: [Edit, Write]` y `deny`; no hay reglas `allow`, y `reviewableApproval` manda `Skill` a aprobación cuando el CLI la consulta. Con `--setting-sources user,project` el CLI sí lee `~/.claude/settings.json` del usuario: en esta máquina tiene `permissions.defaultMode: "bypassPermissions"` y `allow: []` (sin regla `Skill`), y `startPolicy` respeta ese modo porque viene de la configuración propia. Causa probable si la pantalla decía Manual: el CLI (2.1.340) decide por su cuenta no preguntar por ciertas skills. No se pudo confirmar en vivo: la sesión OAuth del CLI estaba vencida (`Failed to authenticate`). Pendiente: repetir con el CLI autenticado y un `--permission-mode default` mirando si llega `can_use_tool` para `Skill`.

**Falta:** probar todo en vivo con el CLI autenticado (stream_event, tool_result con imágenes, interrupt, updatedPermissions, ExitPlanMode, session_id y --resume, hooks y Engram, ToolSearch difiriendo MCP); aprobación del PR #174 por otra persona. Sin implementar: modo rápido (no disponible en stream-json), binarios en adjuntos, dictado por voz, herramientas del host. La salida de herramientas no enmascara secretos (tope de 8 KiB).

## Fallas del documento de prueba (2026-12-08)

Se corrigen en ramas apiladas desde `main-UI`, una por bloque: `ui40-permisos-chat-UI`, `ui41-arreglos-chat-UI`, `ui42-disposicion-chat-UI`, `ui43-adjuntos-chat-UI`, `ui44-notificaciones-chat-UI` y `ui45-paridad-codex-UI`. Se integran en ese orden (PR #167 y siguientes). El chat de Claude arranca en el modo del perfil de la persona.

**Falta probar a mano:** sonido de aviso; arranque con perfil «Omitir permisos»; salir y volver a una sesión; y todo lo de Codex con un Codex instalado (skills, `/compact`, preguntas).

## Punto de reanudación anterior (2026-12-07, rama `ui39-contrato-eventos-UI`)

La rama tiene 71 commits sobre `main-UI` (`31c0287`). El 08/12 se subió y se abrió el PR a `main-UI`; la fusión espera la aprobación de otra persona. Todo lo de abajo está commiteado.

**Hecho y verificado en vivo con Claude real el 07/12:**
- Chat rehecho según la maqueta rev. 5, inspector de siete pestañas (Cambios, Todo, Agentes, Jobs, Revisión, Sesión, Anteriores), recorrido de fases, encabezado de Detallado con modelo, tokens y costo cuando el agente los informa, entrega con el estado real de OpenSpec y política visual en Fundación.
- «Abrir en chat» de la fundación: la prueba encontró que el primer mensaje `/active-orchestrator init` se rechazaba con 400, porque Claude informa sus comandos recién después del primer mensaje. Arreglado en `bfa305d`: se pide la lista al arrancar y el primer mensaje con «/» la espera hasta 15 s. Con el arreglo el mensaje se envía solo y aparece en el chat.
- Revisión: muestra el `git diff` real de la carpeta de la sesión, solo lectura; sin credencial el endpoint responde 401.
- Sin plan registrado, las fases opcionales ya no figuran «Fuera del plan» (`0a6dcc0`).
- Catálogo, Documentos y Máquina repasados a 1440×900 contra las maquetas aprobadas: sin contradicciones. La barra lateral de íconos de la rev. 5 reemplaza el menú de texto de las maquetas viejas.
- Pruebas: typecheck, 331 pruebas web, build y `go test` de `providers`, `server`, `session`, `drivers/claude` y `cmd/active-stack` en verde.

**Falta:**
- Ver la primera pregunta del agente en «Abrir en chat»: Claude respondió «alcanzaste tu límite de 5 horas» (se reinicia a las 18:00, hora de Argentina). Repetir después.
- Probar con Codex y OpenCode reales, y con una fundación completa en un proyecto nuevo.
- **Para corregir próximamente (anotado el 08/12):** una segunda sesión abre un worktree que solo trae lo que Git ya conoce; los archivos sin commitear y los ignorados (por ejemplo `.claude/settings.local.json`) no llegan, y el agente responde como si el proyecto estuviera vacío. Falta avisarlo en el panel, o copiarlos al worktree. Además: preguntas del agente en el chat de Codex y OpenCode (se implementan con una persona que tenga esos agentes), y probar el menú «/» y la configuración de Claude en otra máquina y en macOS o Linux.
- Decisión de la persona responsable: aprobar el modo oscuro y la maqueta rev. 6; revisar el endpoint de Revisión (governance ALTO); prueba manual antes de cualquier push.
- Coautoría: el 07/12 se reescribieron los commits de la rama para quitar la línea `Co-Authored-By` de la IA (regla de `AGENTS.md`, sección 3), con el OK de la persona responsable. El contenido quedó idéntico. Los SHA de arriba cambiaron; la rama local `backup/ui39-antes-de-reescribir` guarda la versión anterior y se puede borrar tras verificar.
- Observaciones sin resolver: Revisión muestra el contenido de cualquier archivo seguido y modificado, también uno con secretos (la lista de Cambios solo muestra nombres); el diálogo «Pedir montar la fundación» dice «Se abrirá una terminal» aunque ofrece chat; la primera carga de Máquina tarda varios segundos.

## Objetivo

Corregir la interfaz ya implementada (GUI-00 a GUI-27) según el [informe unificado](informe-unificado-ui-2026-12-02.md) (215 hallazgos de cinco auditorías, commit auditado `50998b6`) y la [auditoría de Juan Cruz](auditoria-ui-2026-12-02.md). El orden de trabajo es la sección 6.3 del informe (pasos 0 a 11). Cada paso se ejecuta como un goal.

## Cómo se trabaja (leer antes de actuar)

**Quien abre el repo dice «continuar».** No hace falta decir nombre ni ficha. Esta fase no usa fichas.

1. Leer este archivo, `git status` y `git log -5`. Leer del informe solo las filas que el goal actual cubre (busca por ID).
2. Si el bloque «Preguntas iniciales» tiene filas `pendiente`, hacerlas **todas juntas, en un solo mensaje**, con el default recomendado de cada una, y esperar una respuesta («ok a todo» o los cambios). Registrar las respuestas aquí, commitear y seguir. **Es la única vez que se pregunta.**
3. **Apenas se registren las respuestas**, decirle al usuario que ejecute el goal, con el comando completo en un bloque listo para copiar (Claude Code no puede escribir `/goal`; Codex puede crear el goal solo con `create_goal`, ver `AGENTS.md`):

   ````
   Ejecutá el goal. Pegá esto:

   /goal <texto completo del goal actual, copiado de «Goals»>
   ````

   Si el usuario ya tiene un `/goal` activo en este chat, conservarlo y no repetir el bloque. No esperar a que lo pegue: empezar a trabajar en el goal de inmediato.
4. Ejecutar el goal. Delegar con la herramienta Agent por área (Go: `internal/gui/`; web: `web/`), con archivos a cargo, criterios verificables y resultado corto con evidencia. En paralelo solo si no comparten archivos. TDD: prueba que falla, cambio, prueba verde.
5. **Después de cada tarea terminada** (no solo al cerrar el goal): actualizar el «Punto de reanudación», commitear y pushear. Así una compactación automática a mitad de goal no pierde progreso.
6. **Al cerrar el goal:** pruebas verdes, commit, push, «Punto de reanudación» sobrescrito (incluido el bloque «Mensaje para pegar» con el goal siguiente) y, como último mensaje, este bloque con el texto real del goal siguiente ya copiado:

   ````
   Goal Gn cerrado (resumen en una línea, con evidencia). Para seguir:

   1. En esta sesión: escribí /compact. Cuando termine, escribí «continuar» y pegá el goal.
   2. O abrí una sesión nueva en la rama indicada en el punto de reanudación y pegá los dos mensajes.

   Mensaje 1:
   continuar

   Mensaje 2:
   /goal <texto completo del goal siguiente>
   ````

   Si fue el último goal, decirlo, listar «Revisión final» y «Validaciones para el usuario», y ofrecer abrir el PR a `main-UI`.
7. **Si el contexto se llena a mitad de un goal** (aviso de límite o compactación automática): terminar la tarea en curso, actualizar el «Punto de reanudación» como en el paso 5 y mostrar el mismo bloque, pero con el mismo goal. Después de compactar, «continuar» retoma desde el último punto guardado.

### Cero interrupciones

Durante un goal no se pregunta nada. Sin excepciones:

- **Falta una decisión:** usar el default de «Decisiones» (o el que recomiende el informe), anotarlo en «Decisiones tomadas por defecto» y seguir.
- **Es governance ALTO** (CSP, selector nativo de carpeta, hooks o statusline de uso, `backup`, `filemerge`, `pipeline`, `install`, `uninstall`): si la tanda inicial lo aprobó, implementar en un commit propio con prefijo `[revisar]` y listarlo en «Revisión final». Si no lo aprobó, saltarlo y anotarlo.
- **Algo falla dos veces:** anotarlo en «Bloqueos» con la evidencia y seguir con una tarea independiente.
- **Algo no se puede probar** (teléfono, mando físico, agente no instalado): anotarlo en «Validaciones para el usuario» y seguir.
- **No pedir confirmación** para commit, push, tests, typecheck ni para compilar y levantar la app en un puerto aparte con `HOME` descartable. La tanda inicial lo autoriza para esta fase.

### Ramas y PR de la fase 1 (histórico)

- Una sola rama larga `ui-mejoras-UI`. Commits chicos, `conventional commits`, sin atribución de IA. Push a `origin ui-mejoras-UI` (no a `main-UI`).
- Un único PR de `ui-mejoras-UI` a `main-UI`, abierto con la plantilla `ui.md` cuando el usuario lo pida o al terminar el último goal. Por Q1, habilitar el merge automático del PR final a `main-UI` tras los checks y las revisiones requeridos. El agente nunca abre un PR de `main-UI` a `main`.
- Todo, documentos incluidos, vive en `main-UI`. Cuándo pasan los documentos de seguimiento a `main` lo decide Juan Cruz.

### Cada goal termina así

- `go test ./internal/gui/... ./internal/app/...` y `go vet` verdes; en `web/`: `npm test`, `npm run typecheck` y `npm run build` verdes.
- App real compilada a una carpeta temporal y levantada en otro puerto, con `HOME` descartable: capturas a 390×844 y 1440×900 de las pantallas tocadas, consola sin errores, y la prueba de aceptación de cada ítem.
- Nunca declarar un hallazgo corregido sin haberlo visto corriendo. Si solo hay prueba unitaria, decirlo.
- Guardar en Engram decisiones y causas raíz (`mem_save`).
- En goals con pantallas: bucle de diseño por pantalla (máximo dos vueltas) según «Skills de diseño», y registrar en el commit qué se pulió.

## Skills de diseño

Qué se usa y por qué: [informe, sección 6.4](informe-unificado-ui-2026-12-02.md). Esta sección es el procedimiento.

| Skill | Origen | Versión fijada | Rol |
|---|---|---|---|
| Impeccable | `pbakaus/impeccable` (Apache-2.0) | npm `4.13.0` | Núcleo: bucle de diseño, detector, hook |
| emil-design-eng | `emilkowalski/skills`, `skills/emil-design-eng` (MIT) | `e8a175de22ae1e49370fc144c1f3bb9aeedf988d` | Núcleo: animación e interacción |
| design-taste-frontend-v1 | `Leonxlnx/taste-skill`, `skills/taste-skill-v1` (MIT) | `b482f7a970abb98c4108d4a9f761e458c64cefc8` | Respaldo (no se instala salvo que falten las núcleo) |
| frontend-design | `anthropics/skills`, `skills/frontend-design` | `6e83444ffacecd38b93d1be8381967de84a427f6` | Respaldo (ídem) |

### Instalación (la hace el agente en G0 si Q13 es sí)

1. **Detectar.** Mirar `~/.claude/skills/` (en PowerShell: `Get-ChildItem "$HOME\.claude\skills"`) y `~/.impeccable/`. Lo que ya esté instalado no se reinstala ni se pisa.
2. **Impeccable, global.** (Con Codex ver «Si el agente es Codex» en `AGENTS.md`: otro proveedor, otra ruta de skills y el hook se aprueba en `/hooks`.) Requiere Node (el repo ya exige Node 26 o superior para `web/`).

```powershell
npx impeccable@4.13.0 install --providers=claude --scope=global   # con Codex: --providers=codex
```

   El instalador ofrece el hook de diseño: aceptarlo solo si Q14 es sí. Si el modo no interactivo no deja elegirlo, correr `npx impeccable@4.13.0 install --help` y usar la opción que corresponda `(TBD: verificar el flag del hook)`. Reiniciar Claude Code para que cargue la skill. Después, una vez por proyecto, `/impeccable init` (escribe `PRODUCT.md`): responder con `docs/gui/propuesta.md` y marcar `(TBD)` lo que no se pueda inferir. Luego `/impeccable document` para `DESIGN.md`, derivado de `design-system/`.
3. **emil-design-eng, versión fijada.**

```powershell
$d = Join-Path $env:TEMP "as-skill-emil"
git clone --filter=blob:none https://github.com/emilkowalski/skills $d
git -C $d checkout e8a175de22ae1e49370fc144c1f3bb9aeedf988d
Copy-Item "$d\skills\emil-design-eng" "$HOME\.claude\skills\emil-design-eng" -Recurse
```

   Las de respaldo se instalan igual, cambiando repo, subcarpeta y commit, solo si las núcleo no pudieron instalarse.
4. **Comprobar.** Que `~/.claude/skills/emil-design-eng/SKILL.md` exista, que Impeccable responda en la sesión y que `npx impeccable detect --list-rules` liste reglas. Anotar versiones y commits en «Decisiones tomadas por defecto».
5. **Si algo falla** (sin red, flag distinto, Node faltante): anotarlo en «Bloqueos», usar el respaldo de abajo y seguir. No se pregunta.

### Bucle de diseño por pantalla (máximo dos vueltas)

1. Implementar con las skills cargadas.
2. App real en otro puerto; capturas a 390×844 y 1440×900.
3. Auditar y criticar con Impeccable; correr `npx impeccable detect http://localhost:<puerto>` contra la app levantada.
4. Pulir y animar (emil-design-eng para el movimiento).
5. Recapturar, registrar qué se pulió y pasar a la siguiente pantalla.

### Reglas

- **El sistema de diseño manda.** `design-system/` decide; las skills proponen. Si una propuesta se aparta de los tokens, se sigue el sistema. Si conviene el cambio, subir `Revision:` en `design-system/README.md`, registrarlo y avisar en «Revisión final».
- **Movimiento con propósito:** duraciones y curvas de `tokens.css`, `prefers-reduced-motion` respetado, nada de animar la terminal.
- **Respaldo sin interrumpir:** sin Impeccable, usar la primera de emil-design-eng, design-taste-frontend-v1 o frontend-design que esté disponible; sin ninguna, lista manual de jerarquía, contraste, foco, estados y responsive. Anotar en «Validaciones para el usuario».

## Preguntas iniciales (una sola tanda)

Estado de la tanda: **respondida** el 2026-12-02.

| N.º | Pregunta | Default recomendado | Respuesta |
|---|---|---|---|
| Q1 | Rama larga `ui-mejoras-UI` con un único PR | Sí | Sí. Habilitar merge automático del PR final a main-UI cuando cumpla las revisiones y los checks requeridos. |
| Q2 | Todo (documentos incluidos) en `main-UI` durante esta fase | Sí | Sí. |
| Q3 | Compilar y levantar la app en un puerto aparte para verificar (excepción a «NUNCA build») | Sí | Sí. |
| Q4 | U-26 (governance ALTO): CSP con `style-src 'self' 'unsafe-inline'` en `internal/gui/server/controls.go` | Sí, solo estilos; los scripts siguen en `self` | Sí, solo estilos. Mantener los scripts en self. |
| Q5 | U-15: tema de la terminal | Colores del sistema de diseño y fuente mono concreta (no `var(--as-font-mono)`) | Colores del sistema de diseño y fuente monoespaciada concreta. |
| Q6 | U-27 y U-29: aceptar drivers por rango de versión o por `initialize`, y filtrar `CLAUDECODE` y `CLAUDE_CODE_*` al lanzar agentes | Sí | Sí. |
| Q7 | U-28: edición del chat de Claude (`claude.NewPermissionVerification`) | Encendida por defecto; la aprobación con diff por cambio sigue siendo la barrera | Encendida por defecto, con aprobación y diff por cambio. |
| Q8 | U-2: proyecto activo en la URL (`#/proyectos/<id>/…`) | Sí | Sí. |
| Q9 | U-4 y U-16: cerrar y olvidar sesiones (borra metadatos de `~/.active-stack/gui/`), con confirmación si la sesión está viva | Sí | Sí. |
| Q10 | U-11: verificar con la app real (390×844 y 1440×900) y tomar el Figma como referencia, sin un mockup por pantalla | Sí | Sí. |
| Q11 | U-31: los 17 cambios archivados con «Visual verify: differences» no se reabren; el informe es la fuente | Sí | Sí. |
| Q12 | Agentes reales instalados en esta máquina (Claude Code, Codex, OpenCode) para verificar los drivers | Responder cuáles hay | Solo Codex en esta máquina. Otra persona valida con Claude Code al final de la fase. |
| Q13 | Instalar las skills de diseño núcleo (Impeccable `4.13.0` global y emil-design-eng) desde las fuentes de «Skills de diseño», con versión fijada | Sí, las instala el agente en G0 | Sí. |
| Q14 | Aceptar el hook de diseño de Impeccable (escribe en la configuración de Claude Code de esta máquina y revisa cada archivo de UI editado) | Sí | Sí. En Codex el usuario lo aprueba en /hooks. |
| Q15 | Versionar `PRODUCT.md` y `.impeccable/config.json` generados por `/impeccable init` (`DESIGN.md` se deriva de `design-system/`) | Sí | Sí. |

Quedaron fuera de la fase 1 los pasos 6 a 11. La fase 2 empieza por el primer bloque del paso 6, detallado abajo.

## Goals (en orden; ejecutar uno por vez)

Cada texto se pega con `/goal`. Los IDs remiten a las filas del informe.

### G0: Preparación (paso 0)

> Dejar la base lista: hacer las preguntas iniciales y registrar las respuestas, instalar las skills de diseño según «Skills de diseño» (si Q13 es sí) y correr `/impeccable init`, correr la línea base (`go test`, `go vet`, `npm test`, `typecheck`, `build`) y anotar cuántas pruebas hay en verde y qué falla de antes. La política `system-only` ya está integrada en esta rama (`design-system/README.md` y nota en GUI-00); este repo no tiene `.active-orchestrator-state.json`, así que el modo se registra en ese README. Sin código de producto. Terminar con `Estado.md` al día y push.

### G1: Terminal y drivers (pasos 1A, 1B, 1C)

> Con una pasada liviana del bucle de diseño (ver «Skills de diseño»). Con Claude Code real dentro del panel, la terminal se ve con colores, columnas alineadas y alto útil, y la consola del navegador no tiene errores de CSP. Cubre: CSP `style-src` (`internal/gui/server/controls.go:12`, Q4); `TerminalViewport.tsx:75` con `theme`, fuente concreta y alto `calc(100vh - 260px)` (Q5); drivers de Codex (hoy exige `0.171.0-alpha.13.2`) y OpenCode (solo 2.x) por rango o `initialize` (Q6); filtrar `CLAUDECODE` y `CLAUDE_CODE_*` (`subscriptionEnv()`); `usage_http.go` explica el fallo en vez de responder vacío; favicon sin autenticación; edición del chat de Claude (`internal/gui/session/chat.go:52`, Q7). IDs: E-B1, E-B4, E-B3, E-P1 a E-P4, E-m2, Gi-4, Gi-6, SES-01 a SES-04, M-07 (arranque). Aceptación: 191 a 0 errores de consola en una sesión nueva; chat de Codex y OpenCode arrancan o muestran un motivo claro.

### G2: Contexto de proyecto (paso 2B)

> Con el bucle de diseño por pantalla (ver «Skills de diseño»). El proyecto activo está en la URL, se valida y se muestra; la barra de proyecto aparece solo con proyecto elegido; todas las pantallas de proyecto dicen nombre y carpeta; hay un solo componente y un solo texto de «elegí un proyecto». IDs: NAV-01 a NAV-05, NAV-18, M-20, M-04, M-05, Gi-0, Gi-0a, Gi-0b, Gi-0c, Gi-5, G-03, G-04, G-06, G-21, G-22, E-M1. Aceptación (M-20): A → lista → B → Atrás dos veces = A, Adelante dos veces = B; `#/sesiones` sin proyecto pide elegir uno.

### G3: Ciclo de vida de sesiones (paso 3)

> Cualquier sesión se puede cerrar y olvidar (X en cada pestaña, también las anteriores, con confirmación si está viva), al cerrar se selecciona la activa más cercana, volver a una sesión no relee el búfer desde `offset=0` (offset por sesión) y el PTY nace con el tamaño real del xterm. IDs: E-B2, E-M5, E-P6, SES-05, SES-08, SES-09, M-17, G-12, G-13. Líneas: `SesionesTerminal.tsx:143` y `:202`, `TerminalViewport.tsx:30`. Aceptación: cerrar 4 sesiones seguidas deja la lista vacía; ida y vuelta entre dos sesiones pide `offset>0`.

### G4: Cimientos visuales (paso 2A)

> Con el bucle de diseño por pantalla (ver «Skills de diseño»). Shell sin desborde, logo definitivo sin chip PROVISORIO, `Boton` con todas sus variantes y estados, foco visible, jerarquía tipográfica y un componente de campo común; ningún `<button>` crudo. IDs: VIS-01, 02, 04 a 07, 11 a 13, 19, G-01, G-02, E-M11.

### G5: Chat (paso 4)

> Con el bucle de diseño por pantalla (ver «Skills de diseño»). El arranque fallido del chat se recupera con un diagnóstico, el chat es una sesión más de la lista (no se destruye al cambiar de pestaña) y el composer y los recuadros siguen el sistema de diseño. IDs: M-07, SES-11, SES-15, SES-18, G-08, G-10, G-43, E-B3. Depende de G1 y G4.

### G6: Pantallas de proyecto (paso 5)

> Con el bucle de diseño por pantalla (ver «Skills de diseño»). Proyectos como tablero (contadores, filtros, estado y rama), Fundación con la información por fase que el backend ya entrega, Arneses con la versión instalada, Resumen y Trabajo con contrato, alta de carpeta que abre el proyecto. IDs: Gi-1, E-M2, E-M7, NAV-06, NAV-08, NAV-15, NAV-16, M-09 a M-12. Depende de G2.

## Fase 2 · G7: barra lateral y «Esta máquina» (paso 6, primer bloque)

Alcance acotado al shell, a la navegación de proyecto validado y de máquina, y a las capacidades existentes de lectura o consulta. Se reutiliza el sistema de diseño aprobado, revisión 3, `system-only`. La entrega continúa el flujo acotado de la fase 1 con contrato previo, TDD, delegación por área si los archivos son independientes, verificación y commit/push por tarea. La rama sigue la convención `uiNN-descripcion-UI` y su PR tiene base `main-UI`.

### Decisiones del bloque

| ID | Decisión registrada y evidencia actual | Disposición |
|---|---|---|
| U-13 · Documentos y Uso | D6 de [GUI-00](../../knowledge-base/entrega/GUI-00.md) ubica Documentos en proyecto y Uso en «Esta máquina». `rutas.ts` conserva ambos destinos en esos ámbitos. | Resuelta. Documentos requiere proyecto validado y Uso queda accesible desde «Esta máquina». |
| U-13 · Operaciones y Actualizaciones | `Pantalla.tsx` enruta a `OperacionesMaquina` y a `Actualizaciones`, ambas con acciones existentes. La verificación está dentro de Actualizaciones en la línea base y llama por GET a `/api/v1/machine/maintenance/verify`. | Aprobada el 2026-12-02. Conservar las URLs y ofrecer enlaces secundarios desde «Esta máquina» junto a Uso. |
| U-14 · Entrada y secciones | El goal activo pide acceso a Agentes, Backups, Configuración y Verificación. Hoy la barra tiene varias entradas de máquina y `Maquina.tsx` tiene pestañas internas que duplican destinos. | Una entrada «Esta máquina» y cuatro enlaces de sección con ruta propia. Las acciones por fila y el panel de instalación quedan para revisión de governance ALTO. |
| U-18 · Preferencias por agente | `ConfiguracionGUI.tsx` usa los agentes y modelos que informa la API y explica cuándo la elección de modelo o idioma depende del agente. `ModelosFase.tsx` corresponde al enrutamiento de Claude Code. | Mantener las capacidades existentes. Definir ampliaciones por driver y «Restablecer» fuera de este bloque, con revisión previa si implican escrituras. |

### Contrato de navegación

- La barra de escritorio tiene un control con nombre accesible y estado anunciado. Se opera con Tab, Enter y Espacio. En vista compacta los enlaces conservan nombre accesible, foco visible e indicador de ruta activa. En móvil el menú sigue siendo plegable y la ruta activa se identifica al abrirlo.
- La navegación de proyecto se muestra únicamente cuando el ID de la URL corresponde a un proyecto validado. «Todos los proyectos» vuelve a la navegación global. La ruta de Documentos conserva el ID del proyecto y el recorrido Atrás/Adelante conserva el contexto.
- Desde la navegación global, «Esta máquina» abre Agentes. Agentes, Backups, Configuración y Verificación son accesibles por enlace, URL directa e historial. El enlace de la sección actual se identifica semántica y visualmente.
- Agentes y Backups consumen la lectura de máquina. Configuración conserva el origen de datos actual. Verificación reutiliza la consulta existente y distingue carga, resultado y error. Los estados vacíos o no disponibles reflejan la respuesta de la fuente. Las modificaciones a instalación, configuración o backups requieren revisión previa.
- Aceptación: pruebas web en rojo y verde para las rutas, los estados del control y el contexto de proyecto. Verificar el recorrido por teclado en la app compilada con un perfil descartable, capturas de 390×844 y 1440×900, y revisión de consola.

### Punto de reanudación de la fase 2

- **Rama y base:** `ui06-barra-lateral-esta-maquina-UI`, creada desde `755cfdb`. Después de `git fetch origin --prune`, `origin/main-UI` y el HEAD inicial resolvieron al merge `755cfdb` del [PR #145](https://github.com/Group-Active-IA/active-stack/pull/145). `git merge-base --is-ancestor 755cfdb origin/main-UI` devolvió 0.
- **Estado:** G0–G6 cerrados. G7 integrado en `main-UI`. Contrato y revisión de U-13, U-14 y U-18 en `19cf83f`. G8 tiene contrato de diseño y aprobación para implementar las operaciones de governance ALTO.
- **Línea base en Windows, `19cf83f`:** `go test ./internal/gui/... ./internal/app/...` y `go vet ./internal/gui/... ./internal/app/...` verdes. En `web/`, `npm test -- --run` (160 pruebas, 27 archivos), `npm run typecheck` y `npm run build` verdes. Vite informó el aviso preexistente del bundle de 573,28 kB.
- **Arranque de referencia en Windows, `adefd43`:** `go test ./web ./cmd/active-stack` verde. Tras el build de web, también pasó `ACTIVE_STACK_REQUIRE_WEB=1 go test ./web -run '^TestFrontendEmbebido$' -count=1`. Se compiló `./cmd/active-stack` en una carpeta temporal y se levantó `gui --port <puerto libre> --no-open` con `HOME` y `USERPROFILE` descartables. El intercambio del código de un solo uso permitió obtener HTTP 200 en `/app/` y en el JavaScript embebido. Se detuvo el servidor y se eliminó la carpeta temporal.
- **Tanda inicial:** aprobada el 2026-12-02 («ok a todo»). G8 queda acordado para diseñar las acciones por agente y de backups restantes del paso 6, con revisión previa para las escrituras.
- **Pantallas de máquina, `96fd518`:** Agentes y Backups tienen contenido propio basado en la lectura existente. Verificación reutiliza el GET de mantenimiento y Actualizaciones enlaza a la nueva ruta. TDD: 4 fallos esperados en rojo, 10 pruebas verdes en las 3 suites del área; typecheck verde.
- **Shell, `2550676`:** se integraron el control de plegado, el enlace global de máquina, las secciones por URL y el resaltado de destinos desde el historial. TDD: 15 fallos esperados en rojo, 41 pruebas verdes en las 3 suites del área; typecheck verde.
- **G7 cerrado y verificado en Windows, evidencia en `8cea12a`:** `go test ./...`, `go vet ./...` y verificación del frontend embebido verdes. Web pasó 168 pruebas en 28 archivos, typecheck y build. Vite mantiene el aviso de chunks mayores a 500 kB (bundle principal de 576,59 kB).
- **Entrega:** [PR #146](https://github.com/Group-Active-IA/active-stack/pull/146) abierto a `main-UI`, con revisión solicitada a Gianfranco05. GitHub reportó los seis checks exitosos en `8cea12a`.
- **Próximo paso:** continuar con G9, Modo de trabajo y Sesiones.
- **Validaciones pendientes:** pruebas con teléfono físico y macOS.
- **Bloqueos resueltos:** la primera corrida de `go test ./...` coincidió con la escritura de capturas y detectó que el árbol cambió. El validador de consumo resolvía el alias de Python de Microsoft Store. La segunda corrida usó el árbol limpio y el Python de Codex con un ajuste de PATH limitado al proceso.

### Verificación de G7 en la app compilada

- Windows y Chrome, perfil descartable y puerto local libre. Tab llegó al control y recorrió los enlaces del riel. Enter contrajo la barra de escritorio y Espacio la expandió. El foco quedó en el control y los nombres accesibles, el enlace activo y el indicador visual se conservaron. Enter sobre «Esta máquina» movió el foco al encabezado. Menú móvil abierto y cerrado con teclado y cerrado al navegar. Sin desborde horizontal en las cuatro secciones ni en la comprobación intermedia de 800 px.
- Agentes listó agentes y dependencias reales. Backups mostró el estado vacío del perfil. Configuración cargó las preferencias del servidor. Verificación respondió HTTP 200 por GET, mostró el catálogo correcto y explicó que faltaban agentes en el registro de instalación para verificar la configuración. Se visitaron los enlaces secundarios de Operaciones, Actualizaciones y Uso.
- Un proyecto registrado dentro del perfil permitió entrar a Documentos, volver a la barra global y restaurar el contexto con Atrás y Adelante. Al entrar al proyecto solo se mostraron enlaces de proyecto. Se comprobó también la apertura directa de Verificación al recargar.
- Cero errores y advertencias de consola y cero respuestas HTTP de error. Las únicas solicitudes canceladas correspondieron a vistas abandonadas durante la navegación. Se detuvo el servidor y se limpió el perfil de prueba.
- Impeccable revisó las cuatro secciones a ambos tamaños a través de la sesión autenticada. Reportó el uso de Inter, tipografía del sistema aprobado revisión 3. Se inspeccionaron las capturas, incluida la cuadrícula móvil de secciones y el foco de los controles.

| Pantalla | 390×844 | 1440×900 |
|---|---|---|
| Agentes | [Móvil](evidencia/g7/390-agentes.png) | [Escritorio](evidencia/g7/1440-agentes.png) |
| Backups | [Móvil](evidencia/g7/390-backups.png) | [Escritorio](evidencia/g7/1440-backups.png) |
| Configuración | [Móvil](evidencia/g7/390-configuracion.png) | [Escritorio](evidencia/g7/1440-configuracion.png) |
| Verificación | [Móvil](evidencia/g7/390-verificacion.png) | [Escritorio](evidencia/g7/1440-verificacion.png) |
| Barra global | [Menú abierto](evidencia/g7/390-menu-abierto.png) | [Barra contraída](evidencia/g7/1440-barra-contraida.png) |
| Proyecto activo | [Móvil](evidencia/g7/390-proyecto.png) | [Escritorio](evidencia/g7/1440-proyecto.png) |

#### Mensajes de inicio de G8 (histórico)

```text
Mensaje 1
continuar

Mensaje 2
/goal Completar el diseño del segundo bloque del paso 6 de la fase 2 de la GUI de Active Stack. Desde la navegación de «Esta máquina» de G7, relevar las acciones existentes por agente y de backups. Escribir el contrato y los criterios de aceptación para las acciones por fila, el panel de instalación y los flujos de crear, renombrar y restaurar backups. Identificar las capacidades disponibles y sus fuentes, y especificar las vistas previas, confirmaciones, estados de error y resguardos que requieren las mutaciones. Aplicar el sistema de diseño aprobado en modo system-only. Marcar las operaciones de governance ALTO para revisión previa y obtener aprobación explícita antes de implementar escrituras. Registrar la evidencia y el punto de reanudación en Estado.md.
```

### G8: acciones por agente y de backups (paso 6, segundo bloque)

> Completar el diseño del segundo bloque del paso 6 de la fase 2 de la GUI de Active Stack. Desde la navegación de «Esta máquina» de G7, relevar las acciones existentes por agente y de backups. Escribir el contrato y los criterios de aceptación para las acciones por fila, el panel de instalación y los flujos de crear, renombrar y restaurar backups. Identificar las capacidades disponibles y sus fuentes, y especificar las vistas previas, confirmaciones, estados de error y resguardos que requieren las mutaciones. Aplicar el sistema de diseño aprobado en modo system-only. Marcar las operaciones de governance ALTO para revisión previa y obtener aprobación explícita antes de implementar escrituras. Registrar la evidencia y el punto de reanudación en Estado.md.

#### Punto de reanudación de G8

- **Contrato:** [Acciones de agentes y backups](contrato-g8-acciones-maquina.md). Incluye fuentes de datos, capacidades, confirmación, recuperación, criterios de aceptación y el flujo Mermaid editable. Revisión 3 aprobada, `system-only`.
- **Base verificada el 2026-12-02:** `e3cfd76` es el head de G7. El [PR #146](https://github.com/Group-Active-IA/active-stack/pull/146) figura abierto, con revisión pendiente y base `main-UI`. `origin/main-UI` está en `755cfdb` y `git merge-base --is-ancestor e3cfd76 origin/main-UI` devolvió 1. El contrato vive en una rama derivada para mantener separado el PR de G7.
- **Propuestas para revisar:** conservar Operaciones como acceso secundario, incluir el retiro sin recibo solamente allí y habilitar el renombrado inicialmente en copias manuales de la GUI. Extender el contrato para devolver el ID creado, la elegibilidad de renombrado y el resultado de recuperación. El cambio de permisos está incluido. Borrar backups queda fuera de este bloque.
- **Aprobación ALTO:** el usuario aprobó expresamente el 2026-12-03 todas las operaciones del contrato G8, incluidas instalación, reinstalación, desinstalación, permisos, creación, renombrado y restauración de backups y las extensiones de máquina que habilitan esas escrituras. Los commits correspondientes llevan `[revisar]`.
- **Verificación de referencia:** `go test ./internal/gui/providers ./internal/gui/server ./internal/backup` verde. `Maquina.test.tsx` y `OperacionesMaquina.test.tsx` pasaron sus 7 pruebas. Enlaces locales del contrato verificados. G8 se sigue por goal en este archivo. El roadmap describe las fichas históricas GUI-06, GUI-09 y GUI-10 y no tiene un vínculo propio para G8.
- **Revisión del contrato contra el motor:** precisados la vigencia del plan, la ejecución tras desconexión y los archivos que integran la fuente de restauración. Los criterios distinguen vistas previas con cero escrituras de confirmaciones aceptadas una sola vez.
- **Motor implementado [revisar]:** renombrado atómico para copias manuales, verificación del plan bajo el bloqueo de backups, ID de copia y resultado de recuperación, y consulta autenticada de resultados recientes por ID de plan. El retiro gestionado reconstruye los arneses del recibo mediante el mismo catálogo que la instalación, incluidos los permisos obligatorios cuando Custom quedó sin adicionales. La estrategia de retiro conserva los ajustes de permisos compartidos. Pruebas focalizadas verdes en `internal/gui/providers`, `internal/gui/server`, `internal/backup` e `internal/pipeline`.
- **Interfaz implementada [revisar]:** Agentes y Backups abren el formulario con la entidad seleccionada. Operaciones conserva su URL y comparte la confirmación. La vista previa anuncia alcance, archivos, vencimiento y copia previa cuando corresponde. La interfaz recupera el resultado por ID si se pierde la respuesta y actualiza las listas, con foco visible y vuelta al control de origen al cancelar. Web pasó 172 pruebas en 28 archivos y el chequeo de tipos.
- **Entrega de G8 (2026-12-03):** [PR #147](https://github.com/Group-Active-IA/active-stack/pull/147) integrado en `main-UI` (`1df609d`), con la CI de Windows en verde y el requisito de una aprobación restaurado tras la excepción autorizada. Se incorporó `351f69b`, merge del [PR #146 de G7](https://github.com/Group-Active-IA/active-stack/pull/146), conservando `8289ce8` y `2ab47fc` como commits `[revisar]`. La protección de `main-UI` vuelve a exigir una aprobación tras la excepción autorizada solo para #146.
- **Verificación sobre la base actualizada:** en Windows pasaron las pruebas de GUI, backup, pipeline y frontend embebido (`ACTIVE_STACK_REQUIRE_WEB=1`), `go vet ./...`, 172 pruebas web, chequeo de tipos y build. El código y las capturas de G8 quedaron iguales al incorporar G7. El PR de G8 queda sujeto a la aprobación obligatoria para el merge automático.

#### Verificación de G8 en la app compilada

- Windows y Chrome a 390×844 y 1440×900 con un perfil descartable. Se recorrieron Agentes y el panel Instalación con teclado, se canceló la vista previa con Escape, se comprobó que el recibo siguió intacto y que el foco volvió al botón de origen. Con Codex se aplicó instalación Personalizada sin adicionales, reinstalación, cambio de permisos y desinstalación selectiva. El retiro eliminó el recibo de Codex y conservó los ajustes compartidos de permisos. Operaciones siguió abriendo por su URL directa.
- En Backups vacío, se eligió Codex y se confirmó crear un respaldo. Se verificó el ID devuelto y su presencia en la lista. Tras renombrar, el ID se mantuvo. Al restaurar, el archivo recuperó su contenido anterior y la copia previa permaneció en la lista con el ID informado. Al simular la pérdida de la respuesta tras aplicar un renombrado, el GET recuperó el resultado y se verificó un solo POST.
- Sin desborde horizontal, errores HTTP ni errores de consola durante el recorrido normal. La interrupción deliberada registró `net::ERR_FAILED`. Impeccable señaló únicamente Inter en Agentes a 1440×900 y la vista previa de restauración a 390×844. Inter pertenece al sistema de diseño aprobado. Se inspeccionaron las capturas y se cerraron el servidor y el perfil de prueba.
- **Suite:** `go test -p 4 ./...` verde con Python 3.12 del runtime de Codex y sin el alias de Microsoft Store en el `PATH` del proceso de pruebas y `go vet ./...`. Frontend embebido verificado con `ACTIVE_STACK_REQUIRE_WEB=1`. Web pasó 172 pruebas en 28 archivos, chequeo de tipos y build. Vite mantuvo el aviso de tamaño del bundle. Los fallos inducidos antes y durante la restauración se verificaron con pruebas Go, incluidos los estados de recuperación exitosa y fallida. La prueba de escritorio usó Codex en Windows. Otros agentes, macOS, Linux y teléfono físico quedan para validación en sus entornos.

| Pantalla | 390×844 | 1440×900 |
|---|---|---|
| Agentes | [Móvil](evidencia/g8/390-agentes.png) | [Escritorio](evidencia/g8/1440-agentes.png) |
| Instalación | [Móvil](evidencia/g8/390-instalacion.png) | [Escritorio](evidencia/g8/1440-instalacion.png) |
| Backups vacío | [Móvil](evidencia/g8/390-backups-vacios.png) | [Escritorio](evidencia/g8/1440-backups-vacios.png) |
| Crear backup | [Móvil](evidencia/g8/390-crear-backup.png) | [Escritorio](evidencia/g8/1440-crear-backup.png) |
| Renombrar backup | [Móvil](evidencia/g8/390-renombrar-backup.png) | [Escritorio](evidencia/g8/1440-renombrar-backup.png) |
| Restaurar backup | [Móvil](evidencia/g8/390-restaurar-backup.png) | [Escritorio](evidencia/g8/1440-restaurar-backup.png) |

## G9 · Modo de trabajo y Sesiones (paso 7)

- **Base:** `1df609d`, merge de G8 ([PR #147](https://github.com/Group-Active-IA/active-stack/pull/147)). Rama `ui07-modo-trabajo-sesiones-UI`.
- **Goal:** implementar el [contrato de G9](contrato-g9-modo-sesiones.md), con evidencia de Trabajo → Sesiones, pestañas, ruta y rama, autorizaciones y detalles basados en datos reales. Verificar a 390×844 y 1440×900 en la app compilada. Publicar el PR a `main-UI` con revisión solicitada y merge automático.
- **Entrega:** [PR #148](https://github.com/Group-Active-IA/active-stack/pull/148) integrado en `main-UI` (`9f05159`) con los seis checks verdes. Tras la excepción autorizada para ese PR, se restauró el requisito de una aprobación.
- **Pruebas:** regresiones en rojo y verde para arranque genérico, modo ODD de la ficha, enlace sin asignación, catálogo Claude y autorización en el panel. Go verde en `./internal/gui/... ./internal/app/... ./web/...` con `ACTIVE_STACK_REQUIRE_WEB=1` y `go vet ./...`. Web pasó 176 pruebas en 29 archivos, chequeo de tipos y build. Vite mantiene su aviso de tamaño del bundle (598,41 kB).
- **App compilada (Windows y Chrome):** proyecto Git descartable, Active Delivery consultado con Python 3.12, OpenCode ACP sintético sin tráfico a proveedor. Se verificó terminal desde R-01 (ODD), chat desde R-02 (SDD), borrador editable sin envío automático, detalles con carpeta y rama, rechazo del permiso sobre `work.md` y conservación del contenido. A 390×844 y 1440×900 no hubo desborde, errores de consola ni solicitudes fallidas. Impeccable señaló Inter (tipografía aprobada), el aviso dentro del panel de permisos y el salto del nombre de la carpeta de prueba en móvil.

| Pantalla | 390×844 | 1440×900 |
|---|---|---|
| Traspaso desde Trabajo | [Móvil](evidencia/g9/390-traspaso.png) | [Escritorio](evidencia/g9/1440-traspaso.png) |
| Terminal y detalles | [Móvil](evidencia/g9/390-terminal-detalles.png) | [Escritorio](evidencia/g9/1440-terminal-detalles.png) |
| Chat y permiso pendiente | [Móvil](evidencia/g9/390-chat-permiso.png) | [Escritorio](evidencia/g9/1440-chat-permiso.png) |

## G10 · Codex y modelos (paso 8)

- **Base:** `9f05159`, merge de G9 ([PR #148](https://github.com/Group-Active-IA/active-stack/pull/148)). Rama `ui08-codex-modelos-UI`.
- **Goal:** implementar el [contrato de G10](contrato-g10-codex-modelos.md), con evidencia del catálogo, el modelo y esfuerzo por chat y la consulta de cupo. Verificar en 390×844 y 1440×900 y publicar PR a `main-UI` con merge automático.
- **Entrega:** [PR #149](https://github.com/Group-Active-IA/active-stack/pull/149) integrado en `main-UI` (`36ba8ff`) con los seis checks verdes. Se restauró la aprobación obligatoria tras la excepción autorizada.
- **Pruebas:** regresiones en rojo y verde para catálogo paginado, filtrado, par modelo/esfuerzo inválido, consultas concurrentes, preservación de los valores del agente, recuperación tras cambio de catálogo y cupo ausente frente a cero. Windows pasó `go test -p 4 ./internal/gui/... ./internal/app/... ./web/...` con `ACTIVE_STACK_REQUIRE_WEB=1`, `go vet ./...`, 183 pruebas web en 29 archivos, chequeo de tipos y build. Vite informó el aviso de tamaño del bundle (604,00 kB).
- **App compilada (Windows y Chrome):** se comprobó a 390×844 y 1440×900 con un proyecto Git y `app-server` sintético local basado en los esquemas generados por Codex CLI `0.171.0-alpha.13.2`. El catálogo de dos páginas ocultó un modelo, mostró esfuerzos por modelo y limpió el esfuerzo al cambiar de modelo. Se abrió el chat con opciones explícitas y Detalles reflejó el modelo y esfuerzo confirmados por el doble. Uso distinguió dos ventanas, una ausente, 0 % observado y respuesta sin ventanas. La validación no usó una cuenta de suscripción.
- **Revisión visual:** cero desbordes, errores de consola y solicitudes fallidas. Se agrandó el texto de restablecimiento tras la primera pasada. Impeccable solo conservó los avisos de Inter (tipografía aprobada) y las tarjetas existentes de selección de carpeta dentro del alta. Las capturas de Sesiones se centran en los controles y los detalles; se ocultó la ruta temporal.

| Pantalla | 390×844 | 1440×900 |
|---|---|---|
| Modelos y esfuerzo | [Móvil](evidencia/g10/390-modelos.png) | [Escritorio](evidencia/g10/1440-modelos.png) |
| Modelo y esfuerzo efectivos | [Móvil](evidencia/g10/390-modelo-efectivo.png) | [Escritorio](evidencia/g10/1440-modelo-efectivo.png) |
| Ventanas de cupo | [Móvil](evidencia/g10/390-cupo.png) | [Escritorio](evidencia/g10/1440-cupo.png) |

## G11 · Selector nativo de carpeta y cupo de Claude (paso 9)

- **Base:** `36ba8ff`, merge de G10 ([PR #149](https://github.com/Group-Active-IA/active-stack/pull/149)). Rama `ui09-selector-cupo-claude-UI`.
- **Goal:** completar el selector nativo y el cupo de Claude tras aprobación de la [revisión de seguridad previa U-3/U-6](revision-seguridad-g11-selector-cupo-claude.md). Verificar la app compilada, registrar evidencia y publicar PR a `main-UI` con merge automático.
- **Aprobación ALTO:** ambos flujos aprobados por el usuario el 2026-12-03 (`6544e22`), con los controles de la revisión previa.
- **Selector:** el diálogo real de Windows devolvió selecciones al panel; se inspeccionaron sin registrar esas carpetas. También se comprobó la expiración del diálogo y el acceso al explorador dentro de HOME. En una compilación de verificación con un selector de fixture se inspeccionó un repositorio descartable fuera de HOME, se comprobó que seguía sin registrar y se confirmó el alta sin modificar sus archivos. En Windows no había un segundo volumen local para verificar la selección visual.
- **Escrituras fuera de HOME:** el selector permite abrir carpetas. Para crear o clonar, Linux requiere un cwd anclado a un descriptor de directorio en procfs. En Windows, el manejo por ruta no es suficiente en volúmenes que admiten puntos de reanálisis, incluido NTFS. Esos destinos, y macOS, mantienen el fallback para escrituras dentro de HOME. La UI informa cuando no puede usar un destino de escritura externo. [Indicadores del volumen en Windows](https://learn.microsoft.com/windows/win32/api/fileapi/nf-fileapi-getvolumeinformationbyhandlew)
- **Cupo de Claude:** en la app compilada, Chrome/Windows a 390×844 y 1440×900, un doble local de la CLI invocó el colector desde Git Bash con un ejecutable en una ruta con espacios. Se comprobó consentimiento desactivado de inicio, 48 % restante para 5 h, 0 % para 7 d, fecha de observación y `settings.json` preexistente intacto. Falta repetir con una suscripción real, y probar los diálogos en macOS/Linux. Las capturas ocultan las rutas de prueba. Los recorridos positivos no mostraron errores de consola, fallos HTTP ni desborde; Impeccable conservó el aviso de Inter y las tarjetas existentes del selector de carpeta.
- **Pruebas:** Windows pasó `go test -p 4 ./internal/gui/... ./internal/app/... ./web/...` con `ACTIVE_STACK_REQUIRE_WEB=1`, `go vet ./...`, 191 pruebas web, chequeo de tipos y build. Se compilaron las pruebas del backend para Linux amd64 y macOS arm64. La regresión de Git con sustitución de directorio en Linux se ejecuta en CI.
- **Entrega:** [PR #150](https://github.com/Group-Active-IA/active-stack/pull/150) integrado en `origin/main-UI` como `3356fa4` el 2026-12-03. GitHub confirma una aprobación obligatoria, también para administradores.

| Pantalla | 390×844 | 1440×900 |
|---|---|---|
| Alta e inspección de carpeta externa | [Móvil](evidencia/g11/390-selector-nativo.png) | [Escritorio](evidencia/g11/1440-selector-nativo.png) |
| Consentimiento por terminal | [Móvil](evidencia/g11/390-consentimiento.png) | [Escritorio](evidencia/g11/1440-consentimiento.png) |
| Cupo observado de Claude | [Móvil](evidencia/g11/390-cupo-claude.png) | [Escritorio](evidencia/g11/1440-cupo-claude.png) |

## G12 · Pulido y regresión (paso 10)

### Punto de reanudación

- **Base y rama:** `3356fa4`, merge de G11, verificado contra GitHub y `origin/main-UI`. Rama `ui10-pulido-regresion-UI`.
- **Contrato:** el shell móvil muestra marca, menú e idioma en la cabecera y mantiene el indicador local en el menú abierto. Escape cierra el menú y devuelve el foco. Proyectos y Configuración conservan la selección en sus rutas auxiliares. El alta por intención empieza por la consigna, conserva el borrador al alternar ejemplos y pide nombre y destino al avanzar. La confirmación de Sesiones describe el destino que se va a usar. Agentes y Operaciones conservan las lecturas del disco vigentes y reutilizan observaciones recientes de sesión. Se aplica el sistema de diseño `system-only`, revisión 3.
- **E-m3:** Agentes y Operaciones comparten la lectura de máquina. Las consultas de estado de Claude y Codex se ejecutan a la vez y se reutilizan por 15 segundos para el mismo HOME y ejecutable, incluso tras un timeout. Catálogo de binarios, dependencias, registro de instalación y backups se siguen leyendo en cada pedido. Prueba HTTP autenticada de la app compilada con HOME descartable y CLIs locales de prueba de 1,2 s por consulta. Base: 2560/2500/2504 ms, tres consultas por CLI. G12: 1262/77/76 ms, una por CLI. Con ambos CLI agotando el plazo, G12 volvió con estado desconocido en 2047/76/73 ms. `go test` dirigido y `go vet` de GUI y app verdes. Windows local carece de compilador C para repetir con `-race`.
- **Ya resuelto en la base:** Configuración se marcaba como sección actual en Modelos por fase (NAV-12). La pantalla de ruta pendiente ya no se alcanzaba (NAV-19). G4 dejó el foco contextual de la barra (VIS-23) y G6 compartió el estado sin proyecto (VIS-27), incorporó la ruta, la recarga y el acceso a Sesiones en Resumen. El árbol de Documentos ya usaba el botón compartido para archivos.
- **Navegación (NAV-12/19, VIS-14/15/22/24, M-16/22 y E-m1):** se distingue el destino activo incluso al pasar el cursor y se marca Proyectos en las rutas Nuevo e Intención. Escape cierra el menú móvil y devuelve el foco. La cabecera cerrada mide 78 px a 390 px de ancho (176,5 px hasta el contenido en la base). Menú e idioma conservan áreas de al menos 44×44 px. Se retiraron los textos de la ruta pendiente.
- **Alta y Sesiones (M-01/21 y E-m5):** primero la consigna y «Empezar», con tres ejemplos y acceso a abrir carpeta o clonar. Los ejemplos editados y la consigna propia sobreviven al alternar durante el alta. Los datos de destino aparecen al avanzar y reciben foco. En Sesiones cada opción tiene su propia confirmación. Las tarjetas de ejemplo del Figma quedan para la alineación del paso 11.
- **Sistema visual e i18n (NAV-17, VIS-09/10/16–18/20–22/25/26/28–31):** mensajes ES/EN en el diccionario común y parámetros tipados. Puntos de corte compartidos y linter de medidas, cobertura de contraste ampliada, iconos por acción, insignias neutras y estados de archivo legibles, título de Catálogo con ajuste de línea, detalles de Documentos con hover, estados de carga sin giro con movimiento reducido, y elevación de diálogos. Actualizado el [catálogo portable](../../design-system/components.html). Política `system-only` y revisión 3 aprobada.
- **Pruebas en Windows:** `go test ./internal/gui/... ./internal/app/... ./web/...` con `ACTIVE_STACK_REQUIRE_WEB=1`, y `go vet` en esos paquetes, verdes. Web: 211 pruebas en 29 archivos, typecheck y build verdes. Vite avisó por el tamaño del bundle principal (629,49 kB minificado).
- **App compilada:** Chrome con HOME descartable y puerto 17622. La prueba abrió el menú móvil, comprobó Escape y el foco, cambió ES/EN, alternó borradores y ejemplos, creó un proyecto de prueba desde la consigna, abrió un documento, y verificó las dos confirmaciones de carpeta. También recorrió Catálogo, Resumen, Agentes, Operaciones y Modelos por fase. Cero errores, advertencias de consola, fallos HTTP y desborde horizontal en las vistas capturadas a ambos tamaños. Las capturas ocultan las rutas locales de prueba.
- **Validaciones pendientes:** teléfono físico y macOS. Impeccable reportó cero antipatrones y un aviso de color computado en la galería portable. Su petición sin sesión a la GUI compilada recibió HTTP 403. La comprobación visual del panel usó Chrome autenticado en un perfil descartable.
- **Entrega:** [PR #151](https://github.com/Group-Active-IA/active-stack/pull/151) de `ui10-pulido-regresion-UI` a `main-UI`, con etiqueta UI y revisión solicitada a Gianfranco05. GitHub tiene habilitada la fusión automática, sujeta a CI y una aprobación de otra persona.

### Capturas de G12

| Pantalla | 390×844 | 1440×900 |
|---|---|---|
| Proyectos y cabecera | [Móvil](evidencia/g12/390-proyectos.png) · [menú abierto](evidencia/g12/390-menu-movil.png) | [Escritorio](evidencia/g12/1440-proyectos.png) |
| Alta por intención | [Consigna](evidencia/g12/390-intencion.png) · [destino](evidencia/g12/390-destino.png) | [Consigna](evidencia/g12/1440-intencion.png) · [destino](evidencia/g12/1440-destino.png) |
| Confirmación de carpeta en Sesiones | [Móvil](evidencia/g12/390-confirmacion-carpeta.png) | [Escritorio](evidencia/g12/1440-confirmacion-carpeta.png) |
| Resumen | [Móvil](evidencia/g12/390-resumen.png) | [Escritorio](evidencia/g12/1440-resumen.png) |
| Documentos | [Móvil](evidencia/g12/390-documentos.png) | [Escritorio](evidencia/g12/1440-documentos.png) |
| Catálogo | [Móvil](evidencia/g12/390-catalogo.png) | [Escritorio](evidencia/g12/1440-catalogo.png) |
| Agentes | [Móvil](evidencia/g12/390-agentes.png) | [Escritorio](evidencia/g12/1440-agentes.png) |
| Operaciones | [Móvil](evidencia/g12/390-operaciones.png) | [Escritorio](evidencia/g12/1440-operaciones.png) |
| Modelos por fase | [Móvil](evidencia/g12/390-modelos.png) | [Escritorio](evidencia/g12/1440-modelos.png) |

**Siguiente goal (paso 11, después del merge):**

```text
/goal Ejecutá G13, paso 11 de docs/gui/Estado.md y de la sección 6.3 del informe unificado. Desde origin/main-UI actualizado, definí U-30 y U-32 con el responsable, contrastá el Figma con barra, Proyectos, Fundación, Sesiones y Uso, y acordá el alcance de las propuestas pendientes antes de aplicar cambios.
```

## G13 · Alineación con Figma (paso 11)

- **Base y rama:** `ui11-alineacion-figma-UI` desde `origin/main-UI` en `3d359cd`, merge del [PR #151](https://github.com/Group-Active-IA/active-stack/pull/151).
- **Acuerdo de alcance:** U-30, U-32 y ODD aprobados por el responsable el 3 de diciembre de 2026. Las cinco fichas, las capturas de base y el orden de las propuestas están en [Alineación G13](alineacion-g13.md).
- **Primera intervención:** tarjetas de ejemplo y alta modal implementadas. [Contraste y capturas](alineacion-g13.md#primera-intervención--tarjetas-y-alta-modal) de la app compilada a 390×844 y 1440×900. En Windows pasaron Go para GUI, app y frontend embebido, `go vet`, typecheck, build y 213 pruebas web.
- **Integración:** el [PR #152](https://github.com/Group-Active-IA/active-stack/pull/152) tuvo aprobación independiente y seis checks verdes. El merge `d9c544f` está en `origin/main-UI`.
- **Cierre preparado:** `ui11-cierre-g13-UI` desde `d9c544f`. Están implementados y verificados localmente la revisión antes de aplicar, los datos que recibe el agente y el aviso de cupo de Claude. Ver [contraste, capturas y diferencias](alineacion-g13.md#verificación-de-cierre). La guía de primer uso quedó diferida según U-32.
- **Cierre integrado:** el [PR #153](https://github.com/Group-Active-IA/active-stack/pull/153) (`ui11-cierre-g13-UI`) está en `main-UI` (`fd7ab39`). Verificado el 2026-12-04 contra el historial de `origin/main-UI`. G13 queda cerrado; las validaciones manuales siguen en «Validaciones para el usuario».

## G14 · Consola al usar `--detach` y layout del chat (fuera de secuencia del informe)

Pedido directo del usuario, no una fila del informe unificado: arreglar la consola que se abría al usar el panel con `--detach`, rediseñar el layout del modo chat para que la conversación sea el elemento dominante y deje el resto del espacio al panel lateral, y permitir cerrar el aviso «Qué datos recibe el agente». Propuesta y roadmap en [propuesta-chat-consola-2026-12-03.md](propuesta-chat-consola-2026-12-03.md). Modo ODD (confirmado por el usuario).

- **PR #157** (documentación, aprobado por Gianfranco05): propuesta y roadmap de los tres cambios, rama `ui31-propuesta-chat-consola-UI`.
- **PR #158** (arreglo de la consola): diagnóstico inicial equivocado (parche por-driver en `claude.go`/`codex/driver.go` con `drivers.HideConsole`) corregido tras seguir probando en vivo con el usuario — el síntoma real («aun se siguen abriendo multiples pestañas cmd») no era el CLI de `claude`/`codex`, sino que **cualquier** subproceso que el panel lanza sin su propia bandera de consola (`git` para carpeta/rama, detección de agentes, los drivers) heredaba «sin consola» de `DETACHED_PROCESS` y Windows le asignaba una consola nueva y visible a cada uno, en cascada, mientras el panel corría con `gui --detach`. Arreglo de raíz en `internal/gui/launchproc/detach_windows.go`: `CREATE_NO_WINDOW` en vez de `DETACHED_PROCESS`, así el worker queda con una consola real pero invisible que todos sus descendientes comparten sin abrir ventana. Se sacó el parche por-driver de la primera vuelta por quedar redundante. Verificado con un test de comportamiento real (reexec de dos generaciones en `detach_windows_test.go`, igual al patrón de `acp_test.go`): falla contra `DETACHED_PROCESS` reproduciendo el bug exacto, pasa con `CREATE_NO_WINDOW`. `go test ./...` y `go vet ./...` completos, verdes. Rama `ui32-ocultar-consola-claude-codex-UI`. Revisión solicitada a Gianfranco05 y a MatyAlts.
- **PR #159** (layout del chat y cierre del aviso de datos): botón «x» de 44×44 px para cerrar «Qué datos recibe el agente» (con enlace para reabrirlo). La conversación pasa a usar el alto real de la ventana (`calc(100dvh - var(--chat-chrome))`, una sola fuente de alto) y el panel lateral se achica a su contenido (`fit-content(28rem)`) en vez de ocupar una fracción fija del ancho. Corregidos en el camino, al verificar con la app real (no estaban en la propuesta original): `minmax(18rem, min(max-content, 28rem))` es CSS inválido (se usó `fit-content(28rem)`); `--chat-chrome` necesita un valor distinto por breakpoint (240px escritorio, 320px móvil, medido en la app real, porque la cabecera apilada de móvil ocupa más arriba del panel). Verificado con una sesión real de chat de OpenCode (sin enviar mensajes) a 390×844 y 1440×900: cero errores de consola, cero solicitudes fallidas, compositor y botón de cierre visibles sin recortes en los dos tamaños. `npm test` (219 pruebas), typecheck y build verdes. Rama `ui33-chat-layout-y-cierre-datos-UI`.
- **Verificación en vivo del arreglo de consola (2026-12-03):** el usuario probó el panel real con `--detach` tras el arreglo de raíz — chat con una tool call, sesión de Terminal (usa ConPTY, mecanismo aparte que no debía verse afectado) y selector nativo de carpeta. Todo aprobado, sin consolas parpadeando.
- **Punto de reanudación (2026-12-04):** #157, #158, #159, #160 y [#161](https://github.com/Group-Active-IA/active-stack/pull/161) («Ampliar conversación» al 80 % de la ventana, que además se reduce sola cuando hay un permiso pendiente, porque el panel lateral con Aprobar y Rechazar queda oculto mientras está ampliada) están integrados en `main-UI`. No quedan PR abiertos a `main-UI`. Falta la verificación conjunta final.

## Punto de reanudación de la fase 1 (histórico)

- **Goals cerrados:** G0, G2, G3, G4, G5 y G6.
- **Siguiente goal de implementación:** ninguno registrado para el alcance aprobado.
- **Hecho:** respuestas Q1–Q15 registradas, skills de diseño preparadas, contexto de Impeccable versionado y línea base verificada en Windows.
- **G1, aceptación pendiente:** el usuario difirió la validación con Claude Code real al cierre de la fase y autorizó avanzar con G2 (2026-12-02, Q12).
- **Siguiente acción:** ninguna de implementación. Revisión final ejecutada el 2026-12-02 (ver «Revisión final de la fase» abajo); queda abrir el PR de `ui-mejoras-UI` a `main-UI` cuando el usuario lo pida.
- **G6, API:** tablero de proyectos y sesiones activas, inspección de seis fuentes, estados de lectura para Resumen, versión en arneses con metadatos instalados y dependencias de las fichas. Las comprobaciones Go y las pruebas del parser Python pasaron.
- **G6, web:** tablero con búsqueda, filtros y acceso al chat con revisión pendiente. Alta con inspección que abre el Resumen. Fundación con datos y pedido por fase, Resumen con recarga, Arneses con versión instalada cuando se puede comprobar y Trabajo con dependencias y acceso a preparación de sesión.
- **G5, API:** listado de chats por proyecto y recuperación paginada por cursor, incluidos chats terminados hasta su cierre explícito. El panel retiene hasta 1.024 eventos y 4 MiB de texto por chat en memoria. El historial dura hasta cerrar el chat o reiniciar el proceso del panel.
- **G5, web:** los chats son pestañas de Sesiones junto a las terminales. El sondeo retoma su cursor al volver y el historial se recupera al recargar. El arranque fallido ofrece las acciones que admite la causa. El compositor fijo usa el agente y el modelo efectivo cuando el driver lo informa.
- **G1, CSP (Q4):** xterm puede aplicar estilos inline y los scripts quedan en self. Regresión Go vista en rojo y suite de server verde.
- **G1, favicon (Gi-6, E-m2):** ruta pública local, marca embebida y regresión de aislamiento HTTP en verde.
- **G1, cupo:** API distingue proveedor sin soporte, apagado, fallo al consultar y ausencia de ventanas. La prueba de contrato está en verde.
- **G1, drivers y entorno (Q6):** negociación de protocolo, validaciones de sesión y filtrado de marcadores de Claude aplicados. Pruebas de drivers, ConPTY y compilación del launcher Linux en verde.
- **G1, terminal Windows:** ConPTY anuncia xterm-256color, como el launcher Unix. La prueba nativa reproduce TERM=dumb y valida el entorno de la terminal hija.
- **G1, inicio de chat:** se conserva el estado HTTP y se devuelven causas acotadas sin exponer la salida del agente. Regresiones de arranque y reserva de sesión en verde.
- **G1, Claude (Q7):** edición mediada por defecto, con opción de solo lectura mediante ACTIVE_STACK_CLAUDE_VERIFY_PERMISSIONS=0. Capacidades y barreras de aprobación probadas con fixtures.
- **G1, web:** tema de xterm desde los tokens, JetBrains Mono antes del fit, alto ajustado al viewport y diagnósticos localizados de chat y uso. 137 pruebas, typecheck y build en verde.
- **G2, API:** la consulta autenticada por ID devuelve nombre y carpeta del proyecto validado. Las pruebas de servidor y proveedores confirman 400 para ID mal formado y 404 para registro o carpeta ausentes.
- **G2, web:** navegación por ID, vista de proyecto con migas y carpeta, guarda común para enlaces sin proyecto y selección explícita del destino en Uso. Comprobado con dos proyectos en la app compilada.
- **G3, API:** el cierre valida el proyecto y borra los metadatos y la copia de salida de esa sesión tras terminar el proceso. Sesiones y Fundación aceptan filas y columnas iniciales. Regresiones de sesión, proveedores y servidor en verde.
- **G3, web:** cada pestaña de terminal tiene una X con área de 44×44 px. La confirmación del cierre vivo devuelve el foco a la pestaña seleccionada tras cerrar. Cada terminal visitada conserva su salida y retoma el sondeo al volver. El cierre explícito del chat usa la misma confirmación.
- **G4, cimientos:** shell sin desborde con contenido ancho, logo y favicon «AS» trazados, escala de encabezados, borde y foco comunes. `Boton` concentra el botón nativo. `Campo` está aplicado en nueve pantallas. Verificación a los dos tamaños en 18 rutas de la aplicación compilada.
- **Mensaje para pegar:** `continuar` retoma la revisión final. No hay otro `/goal` registrado.

## Contratos de las pantallas de G6

| Pantalla | Ámbito y objetivo | Datos, acciones y estados |
|---|---|---|
| Proyectos | Máquina. Elegir en qué proyecto trabajar. | El registro, los metadatos Git y el estado de Fundación alimentan el tablero. Los agentes detectados y las sesiones vivas tienen sus propios contadores. Buscar por nombre, ruta o rama. Filtrar por equipo o permisos pendientes de chat y abrir el chat correspondiente. Mostrar carga, fallo, ausencia de proyectos y filtros sin resultados. |
| Agregar proyecto | Máquina. Inspeccionar y registrar una carpeta. | Comprobar Git, Fundación, roadmap, diseño, OpenSpec y reglas de agente dentro de la carpeta elegida. Mostrar fuente, rama cuando se conoce, ausencia o fallo de lectura. El registro exitoso abre el Resumen del proyecto. |
| Resumen | Proyecto. Ver el estado de la carpeta y pasar al trabajo. | Identidad y carpeta del proyecto de la ruta. Rama y worktrees de Git, fases registradas cuando existen y estado de roadmap, OpenSpec, memoria, fichas y diseño. Permite volver a leer y abrir Sesiones o Fundación. |
| Fundación | Proyecto. Recorrer la fundación y revisar el pedido de una fase. | Catálogo de fases y estado local. Propósito, requisitos, obligatoriedad, skill y variantes junto a cada fase. El agente se elige una vez. El pedido es copiable y la terminal requiere confirmación. Roadmap explica su coordinación sin pedido individual. |
| Arneses | Proyecto. Identificar qué aporta el proyecto y qué llega de la máquina. | Marcadores y skills de la carpeta para los propios, registro de instalación para los heredados. Se muestra la versión declarada por la skill instalada cuando hay una versión comprobable. Acceso al catálogo de la máquina. |
| Trabajo | Proyecto. Identificar las fichas y preparar una sesión. | Identidad y fichas del equipo con estado, dependencias y fuente local. Revisiones de GitHub si se puede consultar la cuenta. Desde una ficha se prepara una sesión en el proyecto con su identificador. Mostrar por separado la ausencia de configuración y los problemas de lectura o de herramientas. |

## Verificación de G6 (Windows)

- **Proyectos y alta (Gi-1, E-M2, NAV-15, NAV-16, M-09 y M-10).** En la app compilada se buscaron proyectos por nombre y se filtraron por equipo y por atención. Se vio la bandeja vacía y, con un agente de prueba, se abrió y rechazó el permiso desde el enlace al chat exacto. El alta distinguió fuentes ausentes de una ruta de reglas ilegible y abrió el Resumen de la carpeta registrada. La inspección muestra la rama disponible en los metadatos y deja fuera los cambios del árbol de trabajo.
- **Fundación (E-M7, NAV-06 y M-12).** Se recorrieron Discovery, una fase diferida y Roadmap en el navegador. Discovery permitió revisar su comando desde la fila, con nombre y ruta del proyecto en el diálogo. Cancelar dejó la lista de sesiones vacía. La prueba de interfaz comprueba que la apertura confirmada envía las dimensiones de la terminal.
- **Resumen, Arneses y Trabajo (NAV-08 y M-11).** Cambiar la rama en el fixture y volver a leer actualizó Resumen. Se probó el acceso a Fundación y el destino de Sesiones. Arneses mostró la versión de un archivo instalado y el estado sin versión para el arnés detectado por un marcador. Trabajo leyó una ficha y su dependencia mediante el parser Python real. «Preparar sesión» llevó a Sesiones con el borrador de esa ficha. Se verificó el diagnóstico de GitHub CLI ausente.
- Se revisaron las seis pantallas en dos pasadas a 390×844 y 1440×900 en Chrome con un perfil descartable. El pulido elevó la legibilidad de los estados, plegó requisitos y variantes por fase, y ajustó el ancho y espaciado de Resumen, Arneses y Trabajo. Impeccable mantuvo el aviso sobre Inter, parte de la revisión 3 aprobada. Cero errores de consola, solicitudes fallidas o desborde horizontal en el recorrido.
- Pasaron Go (GUI, app y CLI), `go vet`, 83 pruebas de Active Delivery en Python, 160 pruebas web, typecheck y build. Vite conserva la advertencia de tamaño (573,19 kB). Las capturas y el informe de la última pasada quedaron en la carpeta temporal `active-stack-g6/segunda-DcM8yh`.

## Verificación de G5 (Windows)

- **M-07.** Con Chrome y la app compilada en un puerto aparte se simuló el 409 de arranque. El panel mostró el conflicto, mantuvo la selección y abrió la terminal solo al elegir «Abrir en terminal», en el mismo proyecto y carpeta. Codex 0.171.0-alpha.13.2 devolvió 503 `agent_protocol` en un perfil descartable. Se vio la causa y se abrió su terminal. OpenCode 1.18.34 real abrió el chat con ACP 1 y el modelo informado `big-pickle`, sin enviar mensajes.
- **SES-11 y SES-18.** En la app compilada se alternó entre dos chats y entre chat y terminal. Se conservó el borrador al cambiar de pestaña y el chat retomó el sondeo después del último evento. Recargar recuperó el historial sin otro arranque ni mensajes repetidos. Se comprobó el cierre explícito de ambos chats.
- **SES-15, G-08, G-10 y G-43.** Se capturaron conversación, permiso pendiente y error de arranque a 390×844 y 1440×900. Enter envió, Mayús + Enter insertó una línea y el campo se mantuvo fijo en 44 px. Código, tabla y diff largos permanecieron dentro de sus recuadros al alternar tamaños y el área de conversación creció con «Ampliar conversación». La segunda pasada dio más aire a la tabla, mantuvo el compositor visible en móvil y añadió acceso directo al permiso pendiente. Impeccable mantuvo avisos de Inter (revisión 3) y del anidamiento de burbujas en la conversación. La consola registró solo los HTTP 409 y 503 en las respectivas pruebas de error.
- **E-B3.** Con un agente ACP de prueba, el diff se mostró antes de decidir, rechazar conservó el archivo y aprobar aplicó el cambio mostrado. La prueba con Claude Code real sigue en «Validaciones para el usuario».
- Go y go vet de GUI y app, pruebas de CLI y frontend embebido, 156 pruebas web, typecheck y build pasaron. Vite conserva el aviso de tamaño de bundle (561,60 kB).

## Verificación de G4 (Windows)

- App compilada y levantada en un puerto aparte con perfil descartable. Dos pasadas a 390×844 y 1440×900 en 18 rutas, incluida la ruta inexistente. Cero errores de consola o solicitudes fallidas en la segunda. Las páginas y `main` conservaron su ancho. Se verificaron tabla y bloque de código con desplazamiento interno, ruta larga, menú móvil, riel a 800 px y terminal viva con ConPTY mediante un ejecutable de prueba.
- La primera pasada mostró una cabecera móvil de 299 px en Proyectos, celdas de tabla demasiado partidas y texto secundario pequeño en las opciones de alta. La segunda registró 115 px de cabecera plegada en las 18 rutas, columnas legibles con desplazamiento interno y opciones al tamaño `text-sm`. Impeccable mantuvo avisos sobre Inter (parte del sistema), una ruta larga del proyecto de prueba en Sesiones y líneas huérfanas de párrafo en Catálogo e Intención.
- El foco de teclado se ve en el menú, el selector de idioma, los filtros y los campos. Se probaron la selección, el cierre desde el menú, los estados inválido, deshabilitado y de solo lectura, el área de texto de tamaño vertical y el selector nativo en colores forzados. La prueba que detectó siete archivos con botones nativos fuera de `Boton` pasó después de la migración. En Uso se demoró una respuesta de prueba y se vio el indicador sobre el botón secundario. Conservó el foco y dos pulsaciones de Enter emitieron una sola consulta.
- Se abrió y cerró el compositor de un chat real de OpenCode en un proyecto descartable. En ambos tamaños el campo común mostró el foco y el botón Enviar se habilitó al escribir. No se enviaron mensajes.
- La confirmación de identidad en Trabajo se verificó con una respuesta de equipo de prueba y conservó la identidad en la pestaña. En Documentos se comprobó la previsualización del destino de un enlace sin salir del panel.
- Cinco capturas actualizadas del catálogo portable en [design-system/previews](../../design-system/previews). Se volvieron a renderizar las referencias archivadas que consumen tokens o logo para la revisión del sistema. La aplicación conservó la navegación, los componentes y los datos de cada flujo.
- Pasaron Go (GUI y app), go vet, 155 pruebas web, typecheck y build. Vite conserva el aviso de tamaño de bundle (556,03 kB).

## Verificación de G3 (Windows)

- La app compilada se probó en Chrome con un perfil descartable. Se cerraron tres terminales vivas y una anterior. Cancelar conservó la terminal. Al cerrar la seleccionada pasó a la viva más cercana y al cerrar otra conservó la selección. La sesión anterior se quitó con un clic. La lista quedó vacía al recargar y en el historial en disco solo quedó la preferencia `capture`.
- Al alternar entre dos sesiones, la primera lectura de cada regreso pidió offsets 550, 232 y 550. La salida ya dibujada seguía visible. El proceso de prueba midió ConPTY al nacer en 34×29 a 390×844 y 80×32 a 1440×900, tanto desde Sesiones como desde Fundación.
- OpenCode 1.18.34 abrió el chat. Cancelar el cierre conservó el compositor y confirmar cerró la sesión con HTTP 204. No se enviaron mensajes. El recorrido registró cero errores de consola y cero respuestas HTTP fallidas.
- Se revisaron capturas de Sesiones, del cierre y de Fundación en ambos tamaños. Impeccable señaló Inter, parte del sistema de diseño aprobado. Se verificaron el control de cierre de 44×44 px y el diálogo sin desborde móvil.
- Pasaron las pruebas Go de GUI, app, CLI y frontend embebido, `go vet` de GUI y app, 148 pruebas web, typecheck y build. Vite conserva la advertencia de tamaño de bundle (554,86 kB).

## Verificación de G2 (Windows)

- App compilada y levantada en un puerto aparte con perfil descartable. Alfa → lista → Beta → Atrás dos veces restauró Alfa. Adelante dos veces restauró Beta. Recargar o abrir el enlace en otra pestaña del panel conservó el proyecto de la URL.
- Las seis pantallas de proyecto mostraron nombre y ruta en el encabezado, migas y título de pestaña en 390×844 y 1440×900. Documentos abrió el README de Beta. La revisión del pedido de Fundación mostró nombre y carpeta antes de ofrecer la terminal.
- Una ruta directa sin ID pidió elegir proyecto aunque la pestaña conservara una selección antigua. Un ID desconocido y una carpeta registrada que se movió devolvieron 404 y mostraron el selector común, sin navegación de proyecto. En los recorridos válidos no hubo errores de consola.
- Agregar una carpeta desde el panel abrió su Resumen en la URL con ID. Uso exigió que se elija el destino de la evidencia y, tras revisar las capturas, muestra la ruta completa debajo del selector para que se lea también en móvil.
- Impeccable recorrió las seis pantallas y señaló Inter, que forma parte de la revisión 2 aprobada. La altura variable de la cabecera móvil venía de la línea base y queda registrada para G4. En Trabajo se validó el contexto de proyecto con los avisos de Python y GitHub CLI ausentes en esta máquina.
- Go (GUI y app), go vet, 144 pruebas web, typecheck y build pasaron. Vite conserva la advertencia de tamaño de bundle (550,32 kB).

## Verificación de G1 (Windows)

- App compilada en carpeta temporal con perfil descartable. Codex CLI 0.167.1 abrió su interfaz interactiva. A 1440×900 y 390×844 la terminal midió 640 y 584 px de alto, respectivamente, con JetBrains Mono cargada y filas separadas 20 px. Una sesión adicional con salida ANSI controlada verificó tres colores y columnas alineadas en ambos tamaños. Se observaron cero errores de consola, violaciones CSP y respuestas HTTP con error durante esa prueba de terminal.
- Impeccable en la app real detectó contraste de 3,3:1 en el texto ANSI atenuado por defecto. La segunda pasada validó el texto con el token muted y conservó los colores explícitos. El detector siguió señalando Inter, que forma parte de la revisión 2 aprobada.
- El favicon respondió 200 sin sesión en la app real. Las pruebas del servidor conservan los controles de host, origen y rutas privadas.
- Codex CLI 0.167.1 y 0.171.0-alpha.13.2 negociaron el protocolo. En perfiles descartables sin login, ambos devolvieron HTTP 503 con agent_subscription y Sesiones mostró que faltaba la sesión de suscripción y ofreció la terminal. Con 0.167.1, Uso mostró que había que iniciar sesión para consultar el cupo. Sin OpenCode en PATH, el endpoint devolvió agent_missing. Con OpenCode 1.18.34 real en un perfil temporal, el chat abrió desde Sesiones con HTTP 200, sesión activa, ACP 1, proveedor opencode y modelo big-pickle. Se comprobó el compositor y se cerró la sesión sin enviar mensajes. Los tests de ACP cubren negociación incompatible y requisitos de modelo.
- Pruebas Go de GUI y app, go vet del mismo alcance, tests de CLI y frontend embebido verdes. Web pasó 137 tests, typecheck y build. Sigue la advertencia de tamaño de bundle de Vite (548,83 kB).
- Falta la repetición con Claude Code real y la aprobación con diff en ese agente. Los fixtures de Claude y del gestor cubren la edición mediada. Validación externa registrada en «Validaciones para el usuario».

### Repetición con Claude Code real (2026-12-02, G1 satisfecha)

- **Entorno.** Windows 11 Pro 10.0.26200, Claude Code 2.1.334 con sesión de suscripción Claude Pro iniciada desde la CLI oficial, Go 1.26.2, Node 24.10.0 (el repo pide 26; `npm ci` solo avisó con `EBADENGINE`). Primera pasada sobre `0927698931b3fe49b1fe2b107621115eb149e266` (`ui-mejoras-UI`). La repetición, tras la corrección de abajo, sobre esa base más el commit de esta corrección. App compilada con `npm ci`, `npm run build` y `go build ./cmd/active-stack`; `ACTIVE_STACK_REQUIRE_WEB=1 go test ./web/...` verde. Panel en `127.0.0.1` con puerto aparte (17431, 17432 y 17433), lanzado sin variables `CLAUDE_*` ni `NO_COLOR`, sobre un proyecto Git descartable en la carpeta temporal. La persona usuaria aceptó el aviso de confianza de la carpeta en la terminal de Claude.
- **Defecto encontrado y corregido.** En la primera pasada el chat no pudo cambiar `prueba.txt` (archivo existente): `Edit` y `Write` fallaron con «File has not been read yet». El perfil mediado iniciaba Claude con `--tools Edit,Write` y esta versión exige haber leído el archivo antes de modificarlo. Corrección aprobada por la persona responsable (governance ALTO): `--tools Edit,Write,Read` y reglas `permissions.deny` para `.env`, `.env.*`, `*.pem`, `*.key`, `*.p12`, `*.pfx`, `id_rsa`, `id_ed25519`, `.npmrc`, `.netrc` y `credentials*` (`internal/gui/drivers/claude/claude.go`, función `arguments`). `Read` no pide aprobación dentro del proyecto; Claude Code rechaza las lecturas fuera de la carpeta y el driver deniega cualquier permiso que no sea un `Edit` o `Write` revisable. El aviso del chat aclara ahora que el contenido de los archivos leídos va al proveedor. Pruebas nuevas en `arguments_test.go` (argumentos del perfil de edición y de solo lectura, y denegación de un permiso `Read` sin aprobación).
- **Comprobaciones de la corrección con Claude real.** Dentro del proyecto `Read` lee sin aviso; fuera de él Claude pide permiso y no lee; un enlace (junction) del proyecto hacia afuera se resuelve y se bloquea como lectura exterior; con la regla `deny`, `.env` no se puede leer.
- **Terminal de Claude Code (SES).** Abrió con la interfaz real de Claude Code. A 1440×900 la terminal midió 711×640 px, 32 filas separadas 20 px y JetBrains Mono, y la página no desbordó (`scrollWidth` 1425). A 390×844 midió 309×574 px, 28 filas de 21 px y `scrollWidth` 390. Cero mensajes en la consola, también sin violaciones CSP, en ambos tamaños. Colores: logo y texto de Claude en naranja (`rgb(215, 119, 87)`, contraste 3,04:1 sobre `rgb(250, 251, 252)`, elemento gráfico), grises `rgb(110, 110, 110)` (4,92:1), `rgb(91, 100, 114)` (5,77:1) y `rgb(136, 136, 136)` (3,42:1, texto atenuado propio de Claude, por debajo de 4,5:1: queda anotado), marrón `rgb(155, 86, 63)` (5,34:1) y ámbar `rgb(134, 100, 1)` en el aviso de uso. Texto principal 17,14:1.
- **Nota sobre los colores.** La primera pasada vio la terminal monocromática porque el entorno de la prueba tenía `NO_COLOR=1`, que Claude Code respeta, y el panel lo heredó. No era un defecto del panel. Con la variable quitada aparecieron los colores de arriba.
- **Chat: diff, rechazo y aprobación sobre un archivo existente.** Pedido 1 («cambiá "original" por "MODIFICADO"»): el panel mostró «Permiso pendiente: Editar prueba.txt» con `- original` y `+ MODIFICADO` antes de decidir. Al rechazar, el SHA-256 del archivo no cambió. Pedido 2 («reemplazá "original" por "APROBADO"»): el diff mostró `- original` y `+ APROBADO`. Al aprobar, `git diff` mostró una sola línea cambiada, `contenido original de prueba` por `contenido APROBADO de prueba`, con los finales CRLF del archivo conservados.
- **Archivo nuevo (primera pasada).** `Write` sobre un archivo inexistente mostró el diff `+ alfa`, `+ beta`; el rechazo no lo creó y la aprobación de un segundo pedido escribió exactamente los bytes del diff (`gamma\ndelta\n`).
- **Pruebas.** `go vet` y `go test ./internal/gui/...` verdes; web con 27 archivos y 160 pruebas, typecheck y build verdes.

#### Ajuste: las denegaciones de lectura de la persona se conservan (PR #145)

- **Problema.** El panel arranca Claude con `--setting-sources ""`, así que las reglas `Read` de denegación del usuario y del proyecto no se cargaban. Con `Read` habilitado (00885cb), un archivo protegido por una regla personalizada se podía leer y enviar al proveedor. Reproducido con Claude Code 2.1.334 real: con `.claude/settings.json` conteniendo `deny: ["Read(./notas.txt)"]` y las fuentes vacías, `notas.txt` se leyó.
- **Decisión.** No se activan las fuentes de configuración (cargarían también reglas permisivas, hooks y más). El driver lee solo las reglas `Read` de `deny` de `~/.claude/settings.json`, `.claude/settings.json`, `.claude/settings.local.json` (también los del checkout de origen si la sesión corre en un worktree) y de la política gestionada, y las pasa en línea junto con la lista fija. Todo lo demás de esos archivos se ignora (`internal/gui/drivers/claude/deny.go`). Las reglas `/ruta` se reescriben: en settings de usuario pasan a `~/.claude/ruta` y en los del proyecto a una ruta absoluta (`//c/Users/…/ruta`), porque en línea `/ruta` no se ancla (comprobado: una regla `Read(/notas.txt)` en línea no bloqueó el archivo, y `//C:/…` tampoco; `//c/…` sí).
- **Falla cerrada.** Si un archivo de settings existe pero no se entiende (JSON roto, regla `Read` mal formada), la sesión arranca sin `Read` (`--tools Edit,Write`). Se pueden crear archivos, pero no editar uno existente, y no se lee nada.
- **Mediación por diff intacta.** `Edit` y `Write` siguen con `ask` y revisión por diff; cualquier permiso `Read` escalado se deniega sin mostrarse.
- **Regresión.** `arguments_test.go`: una regla personalizada `Read(notas.txt)` (nombre común, ausente de la lista fija) llega a `--settings`; solo se copian reglas `Read` de `deny`; reescritura de `/ruta`; falla cerrada ante 4 formas de archivo ilegible; worktree vinculado; el perfil de solo lectura no lleva reglas; `--setting-sources` sigue vacío. `go vet` y `go test ./internal/gui/...` verdes.
- **Claude Code real (2.1.334), en el panel, sobre `0927698` más los commits de esta rama.** Proyecto descartable con datos ficticios, `.claude/settings.json` con `Read(./notas.txt)`, `notas.txt` y `permitido.txt`. El chat contestó «File is in a directory that is denied by your permission settings» al pedirle `notas.txt` y el contenido no apareció en la página. En `permitido.txt` (permitido) el panel mostró `- linea uno` / `+ linea UNO` antes de decidir; al rechazar el SHA-256 no cambió. El segundo pedido mostró `- linea dos` / `+ linea DOS`; al aprobar, el archivo quedó `linea uno permitida\nlinea DOS permitida\n`, solo con ese cambio, y `notas.txt` siguió igual.
- **Límites.** La política gestionada se lee como respaldo y no se probó con un archivo real (no hay uno en esta máquina). Una regla personalizada con patrón relativo sin barra (`notas.txt`, `./notas.txt`) bloquea en cualquier subcarpeta, más de lo que bloquearía en su archivo de origen: es el lado seguro. Las reglas `Edit(...)` de denegación no se copian porque `Edit` y `Write` ya pasan por revisión.
- **Reproducción.** `npm ci && npm run build` en `web/`; `go build -o active-stack.exe ./cmd/active-stack`; `active-stack gui --port <puerto> --no-open` sin `CLAUDE*` ni `NO_COLOR` en el entorno; agregar la carpeta con «Elegir carpeta»; Sesiones → Nueva sesión → Claude Code → Terminal, y luego Chat. No se guardaron capturas en el repo: no contienen más que lo descrito.
- **Limpieza.** Se detuvieron los servidores de prueba y se quitaron solo el registro, el historial y el worktree del proyecto descartable de `~/.active-stack/gui`. No se tocaron credenciales de Claude.

## Línea base de G0 (Windows)

- Go 1.27.4, Node 26.14.0 y npm 11.21.3. Base de producto: 6d97b3d.
- Go (GUI y app): 173 pruebas principales y 49 subcasos pasaron en 8 paquetes. Un paquete sin tests. 12 pruebas omitidas por integración opt-in o ausencia de OpenCode (3), privilegio de enlaces simbólicos (6), fixtures POSIX (2) o Python 3.8+ (1).
- Go vet (GUI y app) y el test del frontend embebido con ACTIVE_STACK_REQUIRE_WEB=1 pasaron.
- Web: 134 pruebas pasaron en 22 archivos. Typecheck y build pasaron. Vite advirtió por un bundle minificado de 545,48 kB que supera 500 kB.

- App compilada y levantada en el puerto 17420 con perfil temporal. Proyectos abrió a 390×844 y 1440×900 sin errores de consola, solicitudes fallidas ni desborde horizontal. La cabecera móvil ocupa unos 380 px de alto antes del contenido (referencia para G4).

## Decisiones tomadas por defecto

- 2026-12-02 (G6): «Te necesitan» contiene permisos de chat vigentes de proyectos disponibles. La versión instalada se publica cuando la skill declara el valor y las instalaciones detectadas coinciden. La inspección previa se limita a metadatos Git para mantener la lectura confinada.

- 2026-12-02 (G5): el historial por cursor se mantiene en el proceso local. El compositor muestra el modelo efectivo que declara el driver. La elección de modelos y esfuerzo corresponde al alcance posterior. Si se eligió aislamiento para el chat, la recuperación ofrece explícitamente abrir la terminal en un worktree nuevo. Si el intento de chat ya creó uno, se conserva en disco según la política de worktrees.

- 2026-12-02 (G4): se conservó el monograma «AS» del informe y se trazó para prescindir de fuentes. El pie muestra el host real del panel. El contraste de bordes usa `#768092` y el foco de la barra toma el color de su superficie.

- 2026-12-02 (G3): en un empate entre sesiones vivas a la misma distancia se selecciona la de la derecha. Si ninguna sigue viva, se selecciona la pestaña vecina, primero a la derecha y luego a la izquierda. Al cerrar una pestaña de fondo se conserva la selección.

- 2026-12-02 (Q13): Impeccable 4.13.0 para Codex instalado globalmente. Motor Windows 0.1.34 y detector con 62 reglas verificados. El archivo instalado de emil-design-eng coincide con el único archivo de la skill en el commit e8a175de22ae1e49370fc144c1f3bb9aeedf988d.

- 2026-12-02 (Q15): PRODUCT.md se derivó de la propuesta, DESIGN.md y el sidecar de la revisión 2. El config compartido habilita el hook. El default de buildPath para landing pages queda sin configurar.

## Bloqueos

(Qué falló, evidencia, qué se hizo en su lugar.)

## Revisión final

Commits `[revisar]` (governance ALTO) y cosas que solo puede validar una persona.

- [revisar] 0f67bb3 (G1, Q4): CSP de estilos para xterm. Los scripts quedan restringidos a self.

- [revisar] 9ac2330 (G1, Q7): perfil Claude Edit/Write mediado por defecto. Validado con Claude Code real el 2026-12-02.
- [revisar] (G1, 2026-12-02): el perfil mediado de Claude suma la herramienta `Read` (lectura sin aprobación dentro del proyecto) con reglas `deny` para archivos de secretos, y el aviso del chat dice que el contenido de los archivos leídos va al proveedor. Aprobado por la persona responsable antes de implementarse. Revisar la lista de `deny` en `claude.go` (`baseReadDeny`).
- [revisar] (G1, PR #145, 2026-12-02): las reglas `Read` de `deny` de la persona (usuario, proyecto, local y política) se copian en línea al perfil mediado, con falla cerrada sin `Read` si no se pueden leer. Revisar `internal/gui/drivers/claude/deny.go` antes del merge.
- G4: el usuario aprobó la revisión visual 3 del sistema de diseño el 2026-12-02. Ver el [catálogo de componentes](../../design-system/components.html) y sus [capturas renovadas](../../design-system/previews).

### Revisión final de la fase (2026-12-02)

- **Alcance:** todos los goals aprobados (G0 a G6) cerrados; sin goal de implementación pendiente.
- **Línea completa, HEAD `98eb2bd`:** `go test ./internal/gui/... ./internal/app/...` verde (incluye `drivers/acp`, `drivers/claude`, `drivers/codex`, `preferences`, `providers`, `server`, `session`). `web/`: `npm run typecheck`, `npm test -- --run` (27 archivos, 160 pruebas) y `npm run build` verdes. Vite conserva el aviso de bundle (573,28 kB), ya documentado en cada goal.
- **App real:** compilada (`go build ./cmd/active-stack`) y levantada en el puerto 17555 con `HOME` descartable. Proyectos cargó con 0 errores y 0 warnings de consola. Servidor detenido y entorno temporal limpiado al terminar.
- **Commits `[revisar]` pendientes de aprobación de la persona responsable:** los tres listados arriba (CSP de xterm, perfil Claude mediado, y el agregado de `Read` con `deny` de secretos). Los tres ya fueron validados funcionalmente con Claude Code real (ver «Repetición con Claude Code real»); falta solo la aprobación formal de gobernanza antes de abrir el PR.
- **Pendiente de usuario, no bloqueante para el PR:** aprobar el hook de Impeccable en `/hooks` de Codex (Q14); pruebas en macOS, teléfono y mando físico.
- **Siguiente paso:** a pedido del usuario, abrir el PR de `ui-mejoras-UI` a `main-UI` con la plantilla `ui.md` (merge automático habilitado por Q1, tras checks y revisiones requeridos).
- PR [#145](https://github.com/Group-Active-IA/active-stack/pull/145) abierto y actualizado a este estado.

### Corrección de seguridad en el perfil mediado de Claude (2026-12-02, gobernanza ALTO)

- **Hallazgo:** `readDenyFile` (`internal/gui/drivers/claude/deny.go`) copiaba patrones de negación (`Read(!patrón)`) sin filtrarlos. Como el perfil mediado junta las reglas `Read` de todas las fuentes (usuario, proyecto, local y política gestionada) en una sola lista `deny` inline (`--setting-sources` vacío), una negación del proyecto podía alcanzar reglas de otra fuente y levantar una denegación del usuario o un bloqueo fijo del panel (`baseReadDeny`), en vez de limitarse a su propia fuente como indica la documentación de Claude Code sobre negación.
- **Arreglo mínimo:** `readDenyFile` descarta cualquier patrón `Read(!...)` importado; el perfil mediado aplica la política más restrictiva y nunca copia excepciones entre fuentes. Las denegaciones personalizadas ordinarias (sin `!`) siguen uniéndose a la lista fija.
- **Regresión:** `TestProjectNegationCannotLiftAUserDenialOrAFixedRule` (falla antes del arreglo, verde después) prueba que una negación de proyecto no levanta ni la denegación del usuario ni ninguna regla de `baseReadDeny`. `TestOrdinaryPersonalDenialStillJoinsTheInlineList` confirma que una denegación personal común sigue llegando a la lista.
- **Pruebas corridas:** `go test ./internal/gui/drivers/claude/...` (verde, incluye las dos nuevas), `go test ./internal/gui/...` (verde) y `go vet ./internal/gui/...` (sin salida).
- **Comprobación con Claude Code real (2026-12-02, satisfecha):** Claude Code 2.1.334 real, sesión de suscripción Pro ya iniciada. Proyecto descartable `C:\Users\espej\as-neg-fixture` (eliminado al cerrar) con `.claude/settings.json` (`deny: Read(fixture.txt)`) y `.claude/settings.local.json` (`deny: Read(!fixture.txt)`), reproduciendo justo el caso de dos fuentes de la ficha. En el chat del panel: pedido de editar `fixture.txt` → Claude Code rechazó la lectura («la lectura de fixture.txt fue rechazada porque tu configuración de permisos deniega el directorio donde está») y el archivo quedó con su contenido original; pedido de editar `allowed.txt` (sin regla en contra) → mostró el diff `- original` / `+ APROBADO`, y al aprobar el archivo quedó exactamente así. La negación importada del proyecto no logró levantar la denegación del usuario. Cero errores de consola durante el chat. Entorno de prueba y registro del proyecto fixture eliminados al cerrar.
- **Nota de reproducción:** sobreescribir `USERPROFILE` para aislar el perfil de usuario rompe la autenticación real de Claude Code (usa el mismo directorio para credenciales), así que la comprobación de negación se hizo con dos fuentes de **proyecto** (`settings.json` + `settings.local.json`), que no dependen del `HOME` del proceso y ya cubren el camino de fusión entre fuentes.

### Validaciones para el usuario

- Aprobar el hook de Impeccable en /hooks de Codex (Q14).
- Teléfono y dedos reales, y mando físico, si algún goal los toca.
- G1, Claude Code real al cierre (Q12). Con un proyecto temporal y una sesión de suscripción ya iniciada en la CLI, abrir una terminal nueva de Claude Code a 1440×900 y 390×844. Comprobar colores, columnas y cero errores CSP de la sesión. Abrir el chat, pedir editar un archivo de prueba y comprobar que se muestra el diff. Rechazar una vez y verificar que el archivo conserva su contenido. Aprobar un nuevo pedido y verificar que solo se aplica el diff mostrado.
- G1, Claude Code real: **satisfecha el 2026-12-02**. Ver «Repetición con Claude Code real». Terminal a 1440×900 y 390×844 con colores, filas alineadas y cero errores de consola o CSP, y diff, rechazo y aprobación sobre un archivo existente con Claude Code 2.1.334. Para lograrlo se añadió `Read` al perfil mediado.
- macOS (las pruebas previas fueron en Windows 11 y macOS por separado).
