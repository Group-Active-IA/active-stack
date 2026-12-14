# GUI-28 · Pendientes del chat

- Referencia: pendientes de [#191](https://github.com/Group-Active-IA/active-stack/pull/191) (`gui-pendientes-chat`, mergeado en `main-UI`) · [Estado](../../docs/gui/Estado.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: en revisión, PR [#204](https://github.com/Group-Active-IA/active-stack/pull/204) a `main-UI`. Ficha creada el 2026-12-11.
- Modo: ODD con esta ficha, sin change de OpenSpec, como [#174](https://github.com/Group-Active-IA/active-stack/pull/174).
- Rama: `ui49-chat-pendientes-UI` desde `main-UI` (`062b4a5c`), PR a `main-UI`.

## Campos de equipo

- **Resultado:** el chat de Claude lee PDF de cualquier tamaño admitido sin perderlos y un chat nuevo muestra el modelo de la configuración.
- **Zona:** `internal/gui/drivers`, `internal/gui/drivers/claude`, `internal/gui/session`, `web/src/agents`, `web/src/i18n`.
- **Responsable:** Emiliano Caceres (`cachi001`)
- **Revisa:** (TBD)
- **Governance:** alto en la subida a disco, el permiso de lectura y la descarga de Poppler `[revisar]`; medio en el resto.

## Problema (medido con Claude real el 11/12)

- Claude Code 2.1.319, antes de cada pedido, suma el base64 de todas las imágenes y documentos de la conversación, también los que devuelven las herramientas. Con cuenta de Anthropic el tope es 24 MiB (por flags remotos, Anthropic puede cambiarlo sin actualizar Claude Code). Al pasarse saca los más viejos sin avisar, hasta bajar a 14 MiB.
- Un PDF solo pasa hasta 18.874.368 bytes. Con 3 bytes más se pierde y Claude dice «no veo ningún PDF». El aviso de #191 no salta.
- Dos PDF de 10 MB en mensajes seguidos: el segundo borra al primero.
- 7 imágenes de 3,1 MB: Claude Code las recomprime (~0,65 MB cada una) y las ve todas.
- El tope de 30 MB de #191 no se probó con Claude real: salió de la documentación (32 MB por pedido) y de un Claude de prueba.
- Read de Claude Code (constantes del binario 2.1.319, leídas el 11/12):
  - Sin `pages`, lee el PDF entero (texto e imagen de cada página) solo si tiene hasta 10 páginas (`ESt`) y 20 MiB (`pFr`). Cuenta las páginas con `pdfinfo` (Poppler); sin él las estima por tamaño (100 KB por página).
  - Con más de 10 páginas exige `pages`: hasta 20 páginas por lectura (`JJ`), cada una como imagen JPEG hecha con `pdftoppm`.
  - Tope de archivo para leer por páginas: 100 MiB (`f2n`). Más grande, Read lo rechaza.
  - Sin `pdftoppm`, Read falla con «pdftoppm is not installed» y Claude improvisa con `pdftotext` si lo encuentra (el de Git en esta máquina): solo texto.
  - Probado: PDF de 25 MB por su ruta, leído como texto; con Poppler en el PATH, la página 7 llegó como imagen.
- Claude Desktop sube el archivo a una máquina de Anthropic y usa la misma herramienta Read con `pages`. Esa máquina tiene `pdftoppm`. Leyó 18, 25 y 35 MB y dos PDF seguidos.
- Modelo (verificado el 11/12 con Claude Code 2.1.319): `initialize` informa que «default» es Opus 5.5 aunque el proyecto tenga `"model": "haiku"` en `.claude/settings.local.json`; el primer mensaje salió con `claude-haiku-5-5`. `Details()` en `internal/gui/drivers/claude/configure.go` muestra el «default» de `initialize` hasta que llega el `init` del primer turno, y el esfuerzo se calcula para ese modelo equivocado. Por eso el modelo y el esfuerzo cambian después del primer mensaje. En el panel del 11/12 un chat nuevo mostró «Opus 5.5 · Medio» antes del primer mensaje: coincide porque hoy el predeterminado de la cuenta es Opus, igual que el `"model": "opus"` del usuario; el día que mostró Sonnet, el predeterminado de la cuenta era otro. `ANTHROPIC_MODEL` nunca se leyó en el panel (se pasa a Claude sin filtrar) y no está definida en esta máquina: no es la causa, pero el arreglo la contempla.

## Decisiones

- PDF del clip, arrastrados o pegados: el panel los guarda en una carpeta temporal del chat fuera del proyecto (`~/.active-stack/adjuntos/<chat>/`) y Claude recibe la ruta y los abre con Read. Si se descartan por el tope de la conversación, el archivo sigue en disco y Claude puede volver a abrirlo. (Usuario, 11/12.)
- PDF dentro del proyecto: se nombran con `@`, sin copia. Ya funciona en el chat de Claude.
- Las imágenes siguen dentro del mensaje.
- Lo que no cumple un tope se rechaza al adjuntar, con el motivo; no se deja cargar.
- `pdftoppm` (y `pdfinfo`): lo descarga el panel una sola vez a `~/.active-stack/` y lo antepone al PATH solo del Claude que lanza, en Windows, macOS y Linux. En Windows, Poppler 26.09.0-0 (paquete MIT de `oschwartz10612/poppler-windows`, 44 MB) con sha256 verificado; probado. Sin internet: solo texto, con aviso y botón «Reintentar». Pensado para personas que no tienen que hacer nada. (Usuario, 11/12.)
- Licencia: Poppler se descarga aparte, no va en el binario; no afecta la licencia MIT de Active Stack. (Usuario, 11/12.)
- La descarga la hace el panel; sumarla al instalador queda como propuesta posterior al grupo. (Usuario, 11/12.)
- Descartado: subir o bajar topes como arreglo, partir el PDF dentro del mensaje, mandar siempre solo el texto, el clip con la ventana nativa «Abrir archivo».
- `@`: por ahora solo en el chat de Claude, donde ya funciona. Codex tiene búsqueda de archivos propia (`fuzzyFileSearch` con `query` y `roots`, y entrada `mention` con `name` y `path` en el protocolo de `codex app-server` 0.177.0); sin probar en vivo. (Usuario, 11/12.)
- Pendiente de decidir:
  - Tope máximo de subida: propuesta 100 MiB, el mismo de Read de Claude Code.
- Páginas (usuario, 11/12): una sola regla para cualquier modelo. Hasta 100 páginas Claude recibe solo el PDF y lo lee con imágenes; con más de 100, el panel extrae el texto completo a un `.txt` con Poppler y le pasa a Claude el texto y el PDF, para que mire como imagen solo las páginas que necesite. El 100 sale del tope de Claude Code de 100 imágenes y documentos por conversación (`yta`). Sin `pdftoppm`: solo texto, con aviso y «Reintentar».
  - De dónde sale `pdftoppm` en macOS y Linux `(TBD)`.

## Criterios de aceptación

Validaciones previas con Claude real (estimar costo y pedir OK antes de cada una):

- [x] V1 En modo Manual, Claude lee un PDF de la carpeta temporal sin pedir permiso y no puede leer otras carpetas fuera del proyecto.
- [x] V2 Un PDF leído entero y descartado por el tope: Claude ve «[media removed]» y lo vuelve a abrir desde la ruta.
- [x] V3 Imágenes: PDF e imágenes en el mismo mensaje (3 imágenes de 2,5 MB + PDF, probado real el 12/12). Una sola de 10 MB queda sin probar.
- [x] V4 Páginas: PDF de 10 páginas leído entero, de 11 por páginas, y uno de más de 100 donde Claude busca en el `.txt` y abre como imagen solo las páginas que necesita.
- [x] V6 (Linux probado en Docker el 12/12; macOS sin probar) Fuente de `pdftoppm` para macOS y Linux sin permisos de administrador. Avance 11/12: `micromamba` 2.10.0 (un solo binario) resuelve `poppler` 26.12.0 de conda-forge con sha256 por paquete: macOS arm64 51 paquetes / 42 MB, macOS x64 51 / 43 MB, Linux x64 72 / 56 MB, Linux arm64 72 / 57 MB (simulado con `--platform` y `CONDA_OVERRIDE_OSX=12.0`, `CONDA_OVERRIDE_GLIBC=2.28`). Propuesta: lista fija de paquetes con sha256 por plataforma (`--file` explícito) instalada en `~/.active-stack/poppler/`. Probado en Linux real (Ubuntu en WSL, usuario común, sin sudo): instaló `pdftoppm`, `pdfinfo` y `pdftotext` 26.12.0, ocupa 233 MB instalado. El paquete de `micromamba` viene en `.tar.bz2` y Ubuntu no traía `bzip2`: el panel lo descomprime en Go. Falta una Mac.
- [x] I6 verificado en vivo con Claude Code 2.1.319: `ANTHROPIC_MODEL=haiku` con `"model":"sonnet"` en el proyecto → el turno salió con `claude-haiku-5-5`.
- [ ] V5 (opcional) Claude Desktop: PDF de 15 MB entero y de 25 MB por páginas.

Implementación:

- [x] I1 Pedido de subida propio que escribe en disco sin pasar por el mensaje JSON en base64, autenticado y con tope.
- [x] I2 Carpeta temporal por chat; se borra al cerrar el chat y las huérfanas se limpian al arrancar el panel.
- [x] I3 Claude recibe la ruta del PDF y permiso de lectura solo sobre esa carpeta en cualquier modo de permisos.
- [x] I4 Rechazo al adjuntar con el motivo para todo lo que no cumpla un tope.
- [x] I5 (Windows y Linux probados el 12/12, Linux en Docker x64 y ARM; macOS implementado sin probar) Descarga de Poppler con versión fija y sha256 en Windows, macOS y Linux, PATH solo del Claude lanzado. Si falta (sin conexión, descarga fallida o borrado), al adjuntar un PDF el chat avisa que Claude solo va a leer el texto y que, para ver imágenes, gráficos y PDF escaneados, hace falta instalar el complemento; el aviso trae el botón para instalarlo o reintentar y muestra el progreso y el resultado. El PDF se puede mandar igual como texto. El estado del complemento también se ve, con la misma opción, fuera del chat `(TBD: dónde, por ejemplo «Esta máquina»)`.
- [x] I8 Fundación: el botón para ocultar el recorrido se ve mal y el chat no se expande al espacio que deja (por reproducir).
- [x] I9 Sesión: scroll por debajo de la pestaña visible. Descartado por el usuario el 12/12 (no se reproduce).
- [x] I10 El navegador deja de decidir «solo texto» por más de 600 páginas para Claude; el aviso de páginas y tokens aproximados explica que se lee entero hasta 10 páginas y por partes si tiene más.
- [x] I11 Al cerrar: `docs/gui/Estado.md` con la sección de GUI-28, memoria y descripción del PR con lo marcado `[revisar]`.
- [x] I12 (revisión del PR #204, 14/12) Guardar las preferencias al pasar a Claude desde otro agente no borra el `model` de `~/.claude/settings.json`: solo «Predeterminado» elegido con el valor a la vista (el agente guardado ya era Claude) lo quita. Prueba: `TestSwitchingToClaudeKeepsItsModelUntilThePersonChoosesDefault` con `opus` y `opusplan` (falla sin el arreglo).
- [x] I13 (revisión del PR #204, 14/12) Poppler no se descarga al arrancar el panel: el chat propone instalarlo en cuanto se adjunta un PDF y la descarga empieza solo con «Instalar» (`POST /chat/pdf-support`). Se quitó `StartPDFTools`.

## Contrato entre el servidor y la web (11/12)

- `GET /api/v1/chat/pdf-support` → `{state, progress?, reason?}`, con `state` en `ready`, `downloading`, `missing`, `failed` o `unsupported` (sistema sin descarga todavía). `POST` al mismo pedido inicia la descarga o la reintenta y devuelve el estado. El panel no la inicia solo: la inicia el botón «Instalar» del aviso que sale al adjuntar un PDF (decisión del 14/12, tras la revisión del PR #204).
- `POST /api/v1/chat/upload?projectId=…&id=…&name=…&kind=pdf|text`, cuerpo binario (`application/octet-stream`), autenticado como el resto. `pdf`: empieza con `%PDF-`, hasta 100 MiB. `text`: texto UTF-8 sin NUL extraído por el navegador, hasta 8 MiB. Guarda en `~/.active-stack/adjuntos/<chat>/` con nombre generado por el servidor y devuelve `{fileId, name, bytes}`. Errores: 413 `{code:"too_large", limit}`, 400 inválido, 404 chat inexistente, 409 `{code:"unsupported"}` si el chat no puede leer archivos (no es Claude o no tiene Read).
- `POST /api/v1/chat/send` suma `uploads: [{fileId, textFileId?, pages}]`. Las imágenes siguen en `attachments` en base64. El servidor resuelve cada id a una ruta dentro de la carpeta del chat; una ruta nunca llega desde el navegador.
- El driver recibe los archivos locales aparte de los adjuntos y Claude recibe un bloque de texto con el nombre, las páginas y la ruta del PDF, y la del `.txt` si lo hay, con la indicación de leerlos con Read. La conversación muestra `📎 nombre (KB)`.
- Claude se lanza con `--add-dir` de la carpeta del chat y con `Library/bin` de Poppler al principio del PATH si está listo.
- La carpeta del chat se borra al cerrar u olvidar el chat; al arrancar, el panel borra las que quedaron.
- El navegador cuenta las páginas y extrae el texto con su lector de PDF cuando el PDF tiene más de 100 páginas o el complemento no está listo, y sube ese texto como `kind=text`.
- Codex y OpenCode no cambian: Codex sigue recibiendo el texto del PDF extraído en el navegador.

## Plan de ejecución

Orquestador con Opus; subagentes con Sonnet, cada uno con archivos propios. El orquestador revisa cada entrega antes de seguir.

1. Contrato (orquestador): pedido `POST /api/v1/chat/upload` (cuerpo binario, autenticado, tope 100 MiB, devuelve un id y el nombre), envío con `/api/v1/chat/send` por ese id en vez del base64, y estado de `pdftoppm` (`listo`, `descargando`, `sin conexión`) con un pedido para reintentar.
2. En paralelo:
   - Go modelo (I6): `internal/gui/drivers/claude/defaults.go`, `configure.go` y pruebas.
   - Go PDF (I1 a I5, I7 en Go): `internal/gui/session` (subida, carpeta, limpieza), `internal/gui/drivers` y `drivers/claude` (ruta para Read, permiso de lectura, PATH), paquete nuevo para la descarga de Poppler.
   - Web (I4, I5 aviso, I7 en web, I10): `web/src/agents/adjuntos.ts`, `chatApi.ts`, `ChatAgente.tsx`, i18n y pruebas.
3. Después: lo visual (I8, I9) reproducido con el navegador, porque toca las mismas pantallas que la parte web.
4. Validaciones con Claude real (V1 a V4) y pruebas finales (P1 a P6) en el panel, con OK de costo.
- [x] I6 Modelo por defecto desde la configuración (`ANTHROPIC_MODEL` > local > proyecto > usuario), resuelto con `aliasOf`; alias desconocido cae al de la cuenta.
- [x] I7 Corregir los 30/32 MB: `internal/gui/drivers/attachment.go`, `web/src/agents/adjuntos.ts`, `web/src/i18n/es.ts` y `en.ts`, `web/src/agents/adjuntos.test.ts`, comentario de `internal/gui/session/transcripts.go`, `openspec/changes/gui-pendientes-chat/` (design, spec, proposal, tasks 1.2, verification), `docs/gui/Estado.md` y descripción del PR #191.

Prueba final en el panel con Claude real:

- [x] P1 PDF de 25 y de 35 MB con imágenes.
- [x] P2 Dos PDF seguidos: Claude ve los dos.
- [x] P3 Imágenes y PDF juntos.
- [x] P4 Sin conexión: aviso de `pdftoppm` y lectura como texto.
- [x] P5 Chat nuevo con `"model": "opus"` en la configuración: muestra Opus antes del primer mensaje.
- [x] P6 Go con detector de carreras donde se pueda, pruebas web, typecheck, build y CI en verde (cierra la tarea 7.1 de `gui-pendientes-chat`).

## Otros pendientes del panel (fuera de esta ficha, para no perderlos)

- Pruebas a mano: sonido de aviso (`gui-avisos-chat` 1.3); arranque con «Omitir permisos» y salir y volver (`gui-permisos-chat-perfil` 1.6); macOS real (`gui-lanzador-local` 2.6); variantes de apertura ES/EN (`gui-lanzador-local` 3.3).
- #174: probar en vivo streaming, imágenes de herramientas, interrumpir, «permitir siempre», plan mode, retomar, hooks y Engram, ToolSearch con MCP; skill sin pedir permiso en Manual.
- Sin implementar en el chat de Claude: modo rápido, binarios en adjuntos, dictado, herramientas del host, enmascarar secretos en la salida de herramientas.
- A decidir con el equipo: la `@` no ejecuta los hooks `PreToolUse`; reabrir pestañas al reiniciar; «Guardar» activado por defecto; volver a medir el `medium` por defecto de 5.x.
- Codex (de Matías): `gui-codex-verificacion-paridad` 3/6, `gui-codex-tareas-programadas` 6/8, `gui-codex-navegador` 6/7, `gui-codex-comandos-permisos` 4/5; PR #198 a #203 abiertos.

## Contexto Git

- Rama `ui49-chat-pendientes-UI`, HEAD `062b4a5c` al crear la ficha, sin cambios propios. Sin upstream: el primer push crea su propia rama.
- La rama vacía `ui49-modelo-configurado-UI` queda local hasta que el responsable apruebe borrarla.
- Archivos sueltos sin seguimiento en la raíz del repo (informes, capturas, PDF): son previos y no son de esta ficha.

## Verificación

- 11/12, rama sin commits: `go vet` y `go test ./internal/gui/... ./cmd/active-stack/` en verde; web `typecheck`, `vitest` (63 archivos, 530 pruebas) y `build` en verde. `-race` no corre en esta máquina (sin cgo).
- Panel de prueba (puerto 7421) con Claude Code 2.1.319 y Haiku 5.5, en vivo:
  - (Hasta el 11/12 el panel lo bajaba al arrancar; desde el 14/12 solo al pulsar «Instalar».) El panel descargó Poppler y quedó en `~/.active-stack/poppler/26.09.0-0/`.
  - V1/P1: PDF de 25 MB en modo Manual, sin pedido de permiso: Read sobre la carpeta del chat, respondió PESO-07 y describió el ruido de la página (la vio como imagen). ~96 mil tokens.
  - P2/V2: PDF A y luego PDF B de 10 MB en mensajes seguidos: respondió BBB-02 y AAA-02 volviendo a abrir el A desde el disco. El pedido incluía «si no lo tenés a la vista, volvé a abrirlo»: repetir sin esa ayuda. Claude agregó una «corrección» innecesaria porque Claude Code le quitó el PDF viejo. ~365 mil tokens acumulados.
  - Rechazo al adjuntar el PDF de 120 MB: «máximo 100 MB por PDF».
  - Detener el chat borró su carpeta de adjuntos.
  - V4: PDF de 700 páginas: Grep en el `.txt` y Read de esa página como imagen, PAG-0523. ~145 mil tokens acumulados.
  - PDF de 35 MB: PESO-09.
  - P5: proyecto con `"model":"sonnet"` (cuenta en Opus): «Predeterminado (Sonnet 5.5) · Medio» antes y después del primer mensaje.
- Hallazgos a corregir: el aviso dice «Claude lo lee entero» para PDF de más de 20 MB con 10 páginas o menos (lo lee por partes); con más de 100 páginas muestra «unos 977.117 tokens» del texto completo, que Claude no lee entero (busca en él).
- I8 corregido y mirado a 1440×900: «Ocultar» pasó de enlace subrayado a botón de ícono (el mismo de la barra lateral, con tooltip «Ocultar recorrido»); plegado, el recorrido deja «Mostrar recorrido · N de M» en la cabecera junto al título y el chat usa todo el ancho, sin columna vacía. I9 no reproducido: el usuario dice que pasa en chat y en terminal; faltan sus capturas. Ancho de las respuestas: pedido de capturas.
- P5 repetido con Haiku (distinto del predeterminado de la cuenta, Opus, y del Sonnet que el usuario había visto): proyecto con `"model":"haiku"` → «Predeterminado (Haiku 5.5) · Medio» antes y después del primer mensaje, y Claude Code informó Haiku 5.5.

## Cómo retomar

1. Leé esta ficha y compará con `git` (`git log main-UI..ui49-chat-pendientes-UI`).
2. Seguí por la primera casilla sin marcar de «Criterios de aceptación».
3. Commit y PR solo con OK del responsable.

## Uso y cierre

Evidencia de tiempo, tokens y costo: pendiente; empieza con la primera sesión de implementación.

## Pendiente al 11/12 (después del `/compact`)

Detalle completo y orden en la memoria `gui-28-pendientes-chat-estado`. Resumen:

- [x] U1 Comprobar que aparece el botón «Instalar» del complemento de PDF sin internet y cómo se ve (panel de prueba offline 7421; Poppler guardado en el scratchpad `poppler-resguardo`: restaurarlo a `~/.active-stack/poppler` al terminar).
- [x] U2 Chips del compositor del chat: el chevrón de permisos pisa el texto y «modelo · Predeterminado» / «esfuerzo · Predeterminado» estiran y rompen la fila.
- [x] U3 Selector de modelo del chat: nombre en minúsculas y lista distinta/hardcodeada; usar el catálogo del CLI.
- [x] U4 Avisos de PDF (más de 20 MB «por partes»; más de 100 páginas sin la cifra de tokens engañosa).
- [x] U5 Capturas de scroll y ancho de respuestas: descartado por el usuario el 12/12.
- [x] U6 PDF de 125 páginas; dos PDF seguidos sin ayuda; P4; V3 imágenes (Mac queda pendiente).
- [x] U7 Cierre: 30/32 MB en `gui-pendientes-chat`, `Estado.md`, PR #191, tarea 7.1, CHANGES.md.
- [ ] U8 Commit, push y PR a `main-UI` (sin Co-Authored-By), verificar número con `gh pr view`.

## Revisión del PR #204 (Giuliano-Espejo, 14/12, sobre `1399c70`)

- Corregido: punto 1 (I12) y descarga de Poppler al arrancar (I13).
- Conocido y aceptado, sin cambio: la carpeta de adjuntos se borra al detener el chat, así que al retomar la conversación no se puede volver al PDF (se conserva lo ya leído); un segundo panel lanzado a mano en otro puerto borra los adjuntos del primero (`[revisar]` en el código); con una regla `deny` sobre la carpeta o sin `Read`, ese chat no admite PDF (antes iban dentro del mensaje) y el chat lo avisa.
- La web decide el flujo de PDF por carpeta con la capacidad `localFiles` del perfil del chat, ya no por el nombre del agente, y los avisos de PDF usan el nombre del agente («Claude Code»). Un Claude lanzado sin edición (`ACTIVE_STACK_CLAUDE_VERIFY_PERMISSIONS=0`) ya no intenta subir el PDF para recibir un 409: va por el texto extraído.
- Codex no recibe PDF (decisión del 14/12, verificado con el esquema real de `codex app-server` 0.177.0): el panel lo lanza con `--disable shell_tool` y rechaza toda ejecución de comandos, así que no tiene cómo abrir un archivo por su ruta ni correr `pdftoppm`; los ítems de entrada solo admiten texto, imagen, audio, skill y mención. Declarar `LocalFiles` aceptaría subidas que Codex nunca puede leer. Lo fija `TestCodexRefusesLocalFilesBecauseItCannotReadByPath`. Alternativas para un change aparte: habilitar comandos con aprobación en el panel (governance alto `[revisar]`) o que el servidor convierta las páginas en imágenes y las mande como `localImage`.
- `TestIsolatedScheduledIgnoresPersonalConfigurationOutsideProject` fallaba en máquinas cuyo `TEMP` está dentro del perfil y ese perfil tiene `.codex/` o `.agents/skills/` reales: el test dependía del entorno, el código está bien. Ahora comprueba el rechazo en ese caso y el caso positivo en el resto (CI).
- Verificado en navegador real (panel en un HOME temporal, Playwright): al arrancar no se descarga Poppler (`pdf-support` = `missing`); el `POST` que usa «Instalar» lo baja (`downloading` → `ready` en ~12 s). El aviso con «Instalar» al adjuntar un PDF queda cubierto por `ChatAgente.pdf.test.tsx`: en el navegador real no se pudo abrir un chat de Claude sin sesión iniciada.
- Sin revisar por el revisor: interfaz del chat, hashes de macOS y Linux, prueba en vivo. Falla `markdownSeguro.test.tsx`, que ya fallaba antes de este PR en la máquina del revisor.
