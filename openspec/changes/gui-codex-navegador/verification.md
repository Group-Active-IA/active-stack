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
| Navegador embebido | El diseño y su límite de red están pendientes de aprobación. | El laboratorio y la anotación de PNG existentes carecen de acceso embebido. |

Las pruebas del chat cubrieron la revalidación del mismo medio, el rechazo HTTP 404 tras vencer la captura y el hecho de que adjuntar al borrador no envía el mensaje. Las pruebas del driver y la sesión conservan la correlación y el alcance del medio. La navegación y la captura de Playwright MCP se probaron por separado y no constituyen una llamada nueva que la GUI pueda iniciar.

Después de actualizar la rama con la PR #191 en `93fdc87`, se repitió el recorrido de anotación con el binario recompilado y se inspeccionaron ambas vistas. Pasaron el chequeo de tipos, las 509 pruebas web, Go con detector de carreras para las pruebas de fuentes, medios y autenticación y OpenSpec estricto.
