## Contexto

El App Server v2 informa `webSearch` en `item/started` y `item/completed`. La acción `search` puede omitir referencias y declarar solo las consultas. `openPage` y `findInPage` contienen la página consultada. La búsqueda autónoma admite un arreglo opcional de resultados con JSON extensible. `agentMessage` no expone anotaciones URL tipadas. MCP expresa `failed` sin una variante propia para denegación de autorización. La falla y los artefactos de una llamada MCP usan el mismo identificador de ítem y turno. Solo el estado de falla se emite para una llamada fallida.

## Decisiones

- Reutilizar eventos `tool.used` y `tool.result` vinculados por identificador derivado del turno y del ítem. Aprovechar el panel de aprobaciones existente para las decisiones que el servidor sí presenta como aprobación.
- Validar las URLs como HTTP(S) y mostrar el dominio derivado. Excluir credenciales, nombres locales y puertos no estándar. Para direcciones con parámetros o fragmentos, mostrar solo el dominio con un aviso de privacidad. Cada dirección distinta conserva su entrada, incluso si comparte dominio y ruta con otra. Limitar títulos, enlaces y cantidad de fuentes. El navegador abre los enlaces mediante el componente externo existente con `noreferrer`.
- El término de búsqueda, patrones, resultados opacos y errores libres quedan en la capa del proveedor. Un resultado sin fuentes admitidas tiene un estado distinto de una falla de herramienta.
- Mantener la proyección de búsqueda independiente de GUI-37 (artefactos válidos en el visor) y GUI-39 (descubrimiento de herramientas). La aplicación no inicia herramientas, no navega automáticamente y no añade un proxy ni cambia CSP.

## UI Mockups

Decision: no (project policy).

## Flujo de fuentes

```mermaid
flowchart LR
  A["App Server: resultado del turno"] --> B["Driver: correlación y URL validada"]
  B --> C["Tarjeta de herramienta del chat"]
  C -->|La persona abre el enlace| D["Pestaña del navegador"]
  A -->|MCP informa failed| E["Estado de falla de la herramienta"]
```

## Vista compartida de capturas y piloto de navegación

La versión instalada `codex-cli 0.176.0-alpha.10` expone búsqueda web y llamadas MCP genéricas. No anuncia operaciones nativas para abrir la vista de Desktop, manejar sus pestañas, capturar o anotar. El código de esa versión trata el navegador y la API web de anotación como capacidades controladas por requisitos de Desktop. El conector `connector_openai_browser` pertenece al host y pasa por el entorno de Node REPL. Los campos `mcpAppUi` y `mcpAppResourceUri` describen una presentación y no constituyen autorización para leerla ni montar su HTML. [App Server de la versión instalada](https://github.com/openai/codex/blob/a70b253fec372be0f9669531f4c0ae2ea26b091d/codex-rs/app-server/README.md#mcp-app-ui) · [Capacidades del host](https://github.com/openai/codex/blob/a70b253fec372be0f9669531f4c0ae2ea26b091d/codex-rs/features/src/lib.rs#L372-L380) · [Conector de navegador](https://github.com/openai/codex/blob/a70b253fec372be0f9669531f4c0ae2ea26b091d/codex-rs/protocol/src/mcp.rs#L42-L50)

### Anotaciones locales sobre capturas existentes

La persona abre un PNG en línea que un turno ya entregó y que GUI-37 admite. El panel permite seleccionar una región por arrastre o teclado y añadir una nota opcional corta. Al adjuntar exige que el ID opaco siga disponible para la misma sesión y que el chat admita PNG. Rasteriza la región y la nota en una copia que queda en el compositor. Usa el recorrido de adjuntos existente, con su aviso de envío y opción de quitar el archivo. Plegar el resultado descarta la edición que todavía no se adjuntó. La captura anotada saldrá hacia Codex al enviar y puede formar parte del historial de un hilo guardado.

Para ofrecer el control se exige una captura en línea del turno, un ID recibido de la sesión actual y un tipo raster admitido. El nombre de una herramienta y `readOnlyHint` se consideran metadatos descriptivos. Si la captura se expulsó del almacén, proviene de otra sesión o depende de una referencia de archivo u origen que el visor no admite, el control informa la causa y conserva el borrador. La vista monta solo los píxeles y las anotaciones de la persona. Las dimensiones se comprueban antes de rasterizar. La capa de interacción usa los componentes y tokens de Active Stack.

### Alcance aprobado para el piloto de navegación embebida

La propuesta para un piloto de apertura y captura es un proceso de renderizado aislado por sesión y separado del servidor de la GUI. Presenta una captura estática del área visible. Cada navegación requiere que la persona confirme una dirección HTTPS de un origen público exacto previamente aprobado. Solo admite una página y solicitudes de lectura del origen. Usa un perfil sin credenciales y carece de acceso a descargas, archivos locales, ejecución arbitraria de código, páginas del usuario o navegación iniciada por el modelo. El servidor del panel conserva sus controles de Host, procedencia, autenticación y CSP.

El límite de red debe aplicarse fuera del navegador. Debe validar DNS y destino de conexión, bloquear direcciones no públicas y rechazar destinos no aprobados en redirecciones y subrecursos. El proceso tiene un límite de recursos, tiempo y captura y se cierra al descartar la vista, cerrar la sesión o vencer el plazo. El piloto solo se habilita en plataformas capaces de imponer estas condiciones. Debe probarse primero con resolución y red de laboratorio descartables. [Alcance de la lista de orígenes de Playwright MCP](https://playwright.dev/mcp/configuration/options#access-control)

```mermaid
flowchart LR
  A["Turno autorizado entrega un PNG en línea"] --> C["Visor de captura de la sesión"]
  C --> B["La persona selecciona una región y escribe una nota"]
  B --> D["Vista previa en el borrador"]
  D -->|La persona envía| E["Adjunto PNG del turno de Codex"]
  F["La persona confirma un origen aprobado"] --> G["Proceso aislado de una página · piloto aparte"]
  G -->|PNG del área visible| C
```

**Alcance aprobado el 2026-12-11.** El piloto comienza deshabilitado. La persona confirma una única página de un origen HTTPS público exacto previamente aprobado. El renderizador se ejecuta en un proceso separado con perfil descartable. El límite que rechaza redes privadas y redirecciones fuera del origen debe aplicarse fuera del navegador. La apertura manual de fuentes en pestaña externa está cubierta por la PR #182.

**Disponibilidad del piloto.** La GUI conserva el estado deshabilitado mientras no haya un renderizador compatible que pase las comprobaciones de aislamiento y captura. En el laboratorio se comprobó que el perfil del App Server bloquea un archivo sintético ajeno y la salida a loopback. Chrome no logró renderizar bajo ese perfil. Un perfil descartable por sí solo no acredita aislamiento de archivos ni de red. [Resultados de los ensayos](verification.md#aislamiento-del-piloto-aprobado)

La primera implementación puede separar la descarga y la captura. Un componente limitado al origen aprobado obtiene el documento directamente con verificación TLS y valida la dirección de destino de cada conexión. El renderizador recibe contenido acotado y funciona sin salida de red. Esa opción puede presentar una captura estática si ambos componentes demuestran los límites por separado y en conjunto. Las pruebas deben cubrir destinos no públicos, redirecciones fuera del origen, aislamiento de credenciales y cierre del proceso. Se excluyen páginas que requieren sesión, red adicional o interacción dinámica.

### Laboratorio Linux sin salida de red

Los dos renderizadores alternativos de macOS fallaron dentro del perfil vigente. Chrome Headless Shell no completó la inicialización de AppKit y el importador HTML de Foundation no pudo contactar su servicio de TextKit. [Ensayos de renderizado estático](verification.md#evaluación-de-renderizadores-estáticos-en-macos)

El laboratorio descartable de Linux amd64 produjo una captura sintética con Podman sin privilegios y el sandbox de Chromium activo. El renderizador recibió el HTML por entrada estándar y devolvió el PNG acotado por salida estándar. Las comprobaciones del contenedor cubrieron usuario no root, solo lectura, red aislada y ausencia de los marcadores sintéticos y sockets del host. El límite de CPU del laboratorio fue por proceso y el plazo máximo fue de 45 segundos. Un despliegue debe verificar su política de recursos y aplicar el mismo límite externo de red. [Resultado del laboratorio](verification.md#captura-sintética-en-linux-oci). [Red aislada de OCI](https://docs.docker.com/engine/network/drivers/none) · [Runtime sin privilegios](https://docs.docker.com/engine/security/rootless/)

La prueba pendiente conecta esa captura al componente de descarga HTTPS. El componente comprueba el origen exacto confirmado, la resolución pública, el destino real de conexión, TLS y cada redirección. Los recursos necesarios para la captura siguen la misma política o se omiten. El renderer se mantiene fuera de la red en todas las pruebas. El laboratorio no habilita el piloto mientras falte evidencia conjunta de captura, política de origen y cierre de sesión.
