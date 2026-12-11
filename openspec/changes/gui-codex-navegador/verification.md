# Verificación de GUI-40

## App Server y navegador

App Server 0.176.0-alpha.10 con proveedor Responses local, configuración descartable y GUI empaquetada. El App Server emitió dos ítems reales `webSearch`: `search` sin referencias y `openPage` con una URL de prueba. El chat mostró dos tarjetas y solo la segunda incluyó un enlace. Se comprobó que ni la consulta privada ni el parámetro sintético llegaran al frame de chat.

Playwright comprobó que el enlace navegó solo después del clic explícito. La URL se interceptó con una respuesta sintética en su pestaña y sin encabezado `Referer`. No se requirió acceso al destino. Se inspeccionaron capturas de Chrome a 1440 × 900 y 390 × 844, sin errores de página.

## Contratos y alcance

| Vía | Evidencia | Controles |
|---|---|---|
| Búsqueda del App Server | Flujo real de notificaciones con proveedor local. Las fuentes del arreglo extensible se cubrieron con fixtures Go. | Respeta la configuración efectiva de Codex. La GUI no habilita ni dispara la búsqueda. |
| MCP | Fixture de resultado `failed` validó la etiqueta de falla sin reenviar el mensaje del proveedor. | El contrato de resultado MCP no distingue cuándo una falla fue una denegación. Las solicitudes de aprobación vigentes conservan su presentación independiente. |
| Playwright MCP y navegador embebido | La prueba usó Playwright solo como control externo de la GUI. Captura y anotación embebidas quedan pendientes. | La vista necesita su propio contrato de acceso revisado y la integración con las capacidades de GUI-37 y GUI-39. |

Las anotaciones URL de Responses no figuran en el `agentMessage` tipado del App Server instalado. Las URL presentes en la acción y las fuentes estructuradas son las únicas proyectadas. No se verificó la búsqueda remota del proveedor; el sitio de la prueba y el proveedor fueron sintéticos.

## Pruebas

- El driver valida dominios y esquemas, elimina datos de acceso de la URL, limita títulos y cantidad, e ignora notificaciones de otro hilo o turno.
- Go con detector de carreras para driver de Codex, gestor de sesiones y servidor.
- 374 pruebas web, comprobación de tipos, build web y compilación del binario. El fixture React distingue la etiqueta de falla de una decisión explícita de rechazo.
- Suite Go completa en un HOME descartable y `go vet ./...`.
- OpenSpec en modo estricto.

### Revisión de la PR 182

- Chrome con App Server 0.176.0-alpha.10 y un proveedor sintético mostró una búsqueda sin fuentes, una fuente con dirección omitida y una fuente navegable. La fuente con parámetros y fragmento mostró el dominio y el aviso, sin enlace. La dirección limpia se abrió solo al pulsarla y sin `Referer`. No se enviaron los parámetros al navegador ni hubo errores de página. Se comprobó a 1440×900 y 390×844.
- Go cubre variantes de `watch?v=…`, `item?id=…`, fragmentos y duplicados. Dos direcciones con distinto destino conservan entradas independientes. El mismo identificador correlaciona la falla MCP y los artefactos de GUI-37.
- Pasaron Go con detector de carreras en los drivers, sesiones y servidor, el chequeo de tipos, las 375 pruebas web y la validación estricta de OpenSpec.

## Anotación de capturas y revisión del navegador

Base `932ff7a` posterior a la PR #192. Se regeneraron los esquemas estándar y experimental del App Server 0.176.0-alpha.10 y se contrastaron con su versión del código abierto. Ambos describen `webSearch`, contenido MCP y `imageView` mediante ruta. Carecen de métodos específicos de navegación o anotación de Desktop. `agentMessage` carece de anotaciones URL tipadas. [Fuente de la versión instalada](https://github.com/openai/codex/tree/a70b253fec372be0f9669531f4c0ae2ea26b091d/codex-rs/app-server)

| Vía | Resultado comprobado | Alcance |
|---|---|---|
| Fuente de App Server en el chat | El binario actual mostró una búsqueda vacía, una dirección con parámetros omitida y una dirección limpia. Chrome interceptó una sola navegación después del clic y sin `Referer`. | App Server instalado con proveedor sintético. La GUI conservó la búsqueda y el enlace externo de la PR #182. |
| Playwright MCP 0.0.83 por stdio | Abrió una página sintética en Chrome aislado y produjo un PNG inline de 1280 × 720. El sitio recibió un GET sin cookies ni autorización. El catálogo declaró `browser_navigate` con `readOnlyHint=false` y `browser_take_screenshot` con `readOnlyHint=true`. Carece de una operación de anotación. | Laboratorio independiente. Se omitió el nombre de archivo de la captura. La prueba de laboratorio no demuestra el aislamiento de un eventual piloto en producción. |
| Anotación en la GUI | Una herramienta MCP sintética de solo lectura entregó un PNG a través del App Server instalado. Se seleccionó un área con ratón y teclado, se editó una nota, se descartó y se volvió a abrir. El PNG anotado quedó en el borrador. El envío explícito devolvió HTTP 204 y transportó un PNG diferente del original, con las mismas dimensiones. | Chrome a 1440 × 900 y 390 × 844. Se inspeccionaron ambas capturas. La reapertura del chat no recupera la edición local. |
| Navegador embebido | El alcance fue aprobado el 2026-12-11. El piloto sigue deshabilitado mientras se verifica un renderizador compatible con el aislamiento exigido. | El laboratorio y la anotación de PNG existentes carecen de acceso embebido. |

Las pruebas del chat cubrieron la revalidación del mismo medio, el rechazo HTTP 404 tras vencer la captura y el hecho de que adjuntar al borrador no envía el mensaje. Las pruebas del driver y la sesión conservan la correlación y el alcance del medio. La navegación y la captura de Playwright MCP se probaron por separado y no constituyen una llamada nueva que la GUI pueda iniciar.

Después de actualizar la rama con la PR #191 en `93fdc87`, se repitió el recorrido de anotación con el binario recompilado y se inspeccionaron ambas vistas. Pasaron el chequeo de tipos, las 509 pruebas web, Go con detector de carreras para las pruebas de fuentes, medios y autenticación y OpenSpec estricto.

## Aislamiento del piloto aprobado

El usuario aprobó el 2026-12-11 un piloto deshabilitado por defecto, para una página HTTPS de un origen público exacto confirmado al abrir. El proceso y sus credenciales deben estar aislados y el control externo de red debe rechazar los destinos privados y las redirecciones fuera del origen. La aprobación permite verificar candidatos con datos sintéticos.

| Ensayo local | Resultado | Capacidad acreditada |
|---|---|---|
| Inventario en macOS ARM64 (Darwin 27.2.0) | Chrome 159.0.8154.59 instalado. Se consultaron las herramientas Docker, Podman, Apple Container, Lima, Colima, OrbStack y LXC. No se encontró un motor instalado. La consulta de estado a PF devolvió permiso denegado. | No se pudo verificar un ejecutor de captura con política propia desde el entorno ni desde el empaquetado de Active Stack. |
| Proceso sintético con política del SO de denegación total de red | El control sin restricciones leyó su archivo sintético y estableció una conexión a un servicio descartable de loopback. El mismo proceso con el perfil de prueba recibió `EPERM` en ambos casos. El listener contó solo la conexión del control. | La denegación para el proceso y los dos accesos de prueba funciona en el laboratorio. No se ensayaron credenciales reales. |
| Chrome con sandbox habilitado y perfil del SO de denegación total de red | El proceso terminó al inicializar `ProcessSingleton`, antes de capturar. El servicio sintético no recibió solicitudes. | Esta combinación no produjo una captura. La página de manual de `sandbox-exec` indica que está obsoleto. |
| Chrome desde App Server 0.176.0-alpha.10 con un perfil de laboratorio | App Server reconoció el perfil con lectura mínima, lectura del paquete Chrome, escritura limitada al directorio descartable y red deshabilitada. La lectura de un archivo sintético fuera del directorio de escritura acabó con código 1 y la consulta a loopback con código 7. Chrome terminó con código 134, sin PNG y sin solicitudes al servicio sintético. | El perfil reprodujo dos rechazos. El arranque del renderizador y la captura dentro de ese perfil siguen sin acreditarse. |
| Control por origen de Playwright MCP | La documentación advierte que las listas de orígenes no constituyen un límite de aislamiento. [Control de acceso](https://playwright.dev/mcp/configuration/options#access-control) | Los controles de Playwright sirven en el laboratorio. Se requiere un límite de red fuera del navegador para el piloto. |

La prueba se ejecutó con directorios descartables, sin abrir destinos públicos ni usar el perfil real de Chrome o credenciales. El piloto sigue deshabilitado en el producto. La habilitación depende de demostrar una captura con aislamiento de archivos, credenciales y red en un runtime soportado, incluida la prueba de redirección fuera del origen.

## Revisión del borrador de anotaciones en la PR #196

Sobre `main-UI` en `7815288`, se retuvo la respuesta del medio mientras el compositor cambiaba. Si se quitó un adjunto y se añadió otro, al terminar se conservaron el nuevo adjunto y la anotación. Si se envió el borrador, la anotación quedó en un borrador nuevo sin recuperar el adjunto enviado. Escape canceló la anotación durante un turno activo y no envió una interrupción. El límite por imagen se anunció en el editor. Pasaron las 514 pruebas web, el chequeo de tipos y OpenSpec estricto.

### Evaluación de renderizadores estáticos en macOS

Base `062b4a5` de `main-UI`. Se probó con App Server 0.177.0-alpha.2.1 en un entorno descartable, un perfil de lectura mínima, lectura del ejecutable y sus bibliotecas, escritura en el directorio de trabajo y red deshabilitada. Ambos ensayos comprobaron que el proceso no podía leer un archivo sintético fuera del directorio autorizado (código 1) ni contactar un listener de loopback (código 7 y cero solicitudes). Se usó HTML sintético.

| Candidato | Resultado |
|---|---|
| Chrome Headless Shell 155.0.8059.12, arm64 | El binario independiente conserva el sandbox de Chromium y se descargó a un directorio temporal. Terminó con código 133 al inicializar la apariencia del sistema en AppKit. No generó el PNG. [Chrome Headless Shell](https://developer.chrome.com/docs/automation-and-testing/headless-chrome-shell) |
| Importador HTML de Apple y Core Text, arm64 | El helper compilado terminó con código 133. El perfil rechazó la conexión al servicio de TextKit (`NSCocoaErrorDomain 4099`). No generó el PNG. El importador preserva un conjunto de estilos de texto y Apple lo describe como una alternativa para contenido parecido a Markdown. [Importación de HTML en Foundation](https://developer.apple.com/documentation/foundation/nsattributedstring/init%28fileurl%3Aoptions%3Adocumentattributes%3A%29) |

El alcance de los perfiles se preservó durante las pruebas. El piloto sigue deshabilitado porque no se acreditaron captura y aislamiento en un mismo runtime.

### Captura sintética en Linux OCI

Base del laboratorio `3f47a49` de `main-UI`. En Ubuntu 22.04 amd64, Podman 3.4.4 confirmó el modo rootless. La imagen Playwright 1.66.0 se fijó por digest `sha256:34fd38488e4367bb217f88795119f8f07eb2822ee8684d7f24d3430945319bbe`. Chromium 160.0.8195.19 creó un PNG de 480 × 270 y 7.261 bytes. El proceso corrió como UID 1001 y el informe interno de Chromium confirmó que su sandbox estaba activo. El fixture entró por stdin, el PNG salió por stdout y las pruebas verificaron su tamaño y un píxel esperado. [Ejecución de laboratorio](https://github.com/Group-Active-IA/active-stack/actions/runs/48896416665) · [Configuración del ensayo](https://github.com/Group-Active-IA/active-stack/tree/1e4d874cdd1f71f32ac8dcf47fd853a7e9a4f43b/.github/gui40-oci-lab)

- Red del contenedor con solo loopback. El listener sintético del host registró una única solicitud del control positivo del runner. La solicitud de Chromium a ese mismo destino falló. No se consultaron sitios públicos.
- Raíz de solo lectura, capacidades efectivas en cero, seccomp activo y prohibición de elevar privilegios. El archivo y la variable sintéticos del host, los sockets examinados del runtime y las variables de proxy quedaron fuera del contenedor. El runtime eliminó el contenedor al terminar.
- El perfil seccomp conserva las restricciones del contenedor y permite la llamada `chroot` que necesita el sandbox de Chromium. Sin ese ajuste, el proceso de Chromium abortó antes de renderizar. El controlador de cuota agregada de CPU no estaba delegado en el runner. Se usó un límite POSIX de 30 segundos de CPU por proceso y 45 segundos de plazo, además de 1 GiB de memoria y 256 procesos. [Primer ensayo](https://github.com/Group-Active-IA/active-stack/actions/runs/48895755202) · [Ensayo antes del ajuste de seccomp](https://github.com/Group-Active-IA/active-stack/actions/runs/48896180815)

El resultado acredita el renderizado de un documento sintético en el laboratorio. Queda pendiente verificar el flujo de descarga desde el origen HTTPS confirmado, DNS y destino de conexión, rechazo de redirecciones y cierre de la sesión en el producto. El piloto permanece deshabilitado.
