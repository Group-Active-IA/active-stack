## Contrato de origen

El esquema del App Server 0.176.0-alpha.10 diferencia `imageGeneration` con un resultado en línea o referencia a archivo. Cuando ambos campos aparecen, la referencia a archivo prevalece; una referencia por sí sola se presenta como no disponible. El esquema también admite `imageView` con una ruta y herramientas MCP y dinámicas con contenido estructurado. Se procesan cargas autocontenidas de notificaciones `item/completed` del hilo y turno actuales. El almacenamiento de imágenes de sesión existente conserva los bytes y entrega identificadores opacos. Los artefactos exitosos y las fallas de una llamada MCP se correlacionan con el mismo identificador de ítem y turno.

Los recursos MCP con texto plano, CSV, Markdown o JSON se muestran literalmente y se abren como texto plano en otra pestaña. Los nombres se obtienen del último segmento admitido de la URI y las URIs se usan exclusivamente para rotular. Se rechazan las URIs de archivo, las relativas, las inválidas y las que incluyen rutas protegidas por el driver. Imágenes con origen externo, referencias a archivos y apps MCP que necesitan el host tienen un estado de disponibilidad explícito.

| Formato | Ruta en esta entrega |
|---|---|
| PNG, JPEG, GIF | Vista y zoom para contenido en línea validado por MIME y bytes |
| PNG o JPEG de generación referenciado por archivo | Estado de disponibilidad cuando el App Server entrega solo la referencia |
| Captura por herramienta | Vista y zoom para contenido MCP o dinámico en línea. Una ruta no habilita lectura |
| TXT, CSV, Markdown y JSON embebidos | Vista literal y apertura como texto plano |
| WebP, PDF, documentos, hojas y presentaciones binarias | Estado de disponibilidad para recursos embebidos o enlaces identificados |
| Vistas interactivas y apps MCP | Estado de disponibilidad, requieren un host compatible |

## UI Mockups

Decision: no (project policy)

La generación nativa en línea admite imágenes de hasta 5 MiB. Las imágenes de herramientas MCP y dinámicas conservan su límite individual de 2 MiB. Las notificaciones de resultados conservan el límite general de 1 MiB, salvo la finalización nativa de `imageGeneration`, que reserva espacio para una imagen de 5 MiB codificada en Base64 y la envoltura. Al finalizar un turno o perder la conexión, las tarjetas de generación anunciadas que siguen sin resultado muestran el estado de artefacto no disponible. App Server puede truncar resultados MCP alrededor de 1 MiB antes de transmitirlos, por lo que la GUI no puede recuperar los bytes descartados. PNG, JPEG y GIF se limitan a 16 Mi de píxeles mediante sus cabeceras. El navegador informa si falla su decodificación. La vista monta las imágenes y genera los enlaces de texto al abrir el resultado y libera los blobs al plegarlo. El límite de texto por recurso es 16 KiB y se muestran hasta cuatro artefactos por resultado. El texto común de la herramienta no ocupa ese cupo. El visor reusa los controles de autenticación y alcance del chat existente.
