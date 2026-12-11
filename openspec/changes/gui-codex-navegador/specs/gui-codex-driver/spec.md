## ADDED Requirements

### Requirement: Mostrar fuentes web que informa Codex

La GUI MUST correlacionar los resultados de búsqueda web con el ítem y el turno activo. Solo debe mostrar fuentes HTTP(S) validadas y abrirlas ante una acción explícita de la persona.

#### Scenario: El App Server informa fuentes

- **WHEN** Codex devuelve resultados estructurados o una página consultada con una URL admitida
- **THEN** la tarjeta muestra un enlace acotado con su dominio y no inicia una solicitud de red sin interacción

#### Scenario: La dirección de una fuente incluye parámetros o fragmentos

- **WHEN** Codex informa URLs admitidas cuyos parámetros o fragmentos podrían cambiar el destino o contener datos privados
- **THEN** la tarjeta conserva una entrada por dirección distinta y muestra el dominio y un aviso de privacidad, sin publicar ningún enlace para ella

#### Scenario: La búsqueda no expone fuentes admitidas

- **WHEN** Codex completa una búsqueda y el host solo informa la consulta o referencias no admitidas
- **THEN** la tarjeta indica que el host no informó fuentes disponibles y mantiene privada la consulta

#### Scenario: El App Server informa una falla MCP

- **WHEN** el App Server emite un resultado MCP con estado terminal de falla
- **THEN** la tarjeta de esa herramienta muestra el estado de falla sin reenviar el error libre

#### Scenario: Se recibe un resultado ajeno al turno

- **WHEN** llega un resultado de un hilo distinto o que pertenece a un turno ya reemplazado
- **THEN** el resultado no se agrega a la tarjeta del turno activo

### Requirement: Anotar capturas inline ya entregadas

El chat MUST permitir que la persona seleccione un área de una imagen PNG que pertenece a un resultado de la sesión y agregue una nota opcional. La anotación se prepara en el navegador y se incorpora al borrador mediante el flujo de adjuntos existente. Solo el envío del mensaje transmite el PNG anotado.

#### Scenario: Adjuntar una anotación

- **WHEN** la persona abre una captura disponible del chat, ajusta el área y elige adjuntar la anotación
- **THEN** el borrador muestra el nuevo PNG y permite retirarlo antes de enviar. El panel conserva el original.

#### Scenario: La captura venció durante la edición

- **WHEN** la captura ya no está disponible para esa sesión al adjuntar la anotación
- **THEN** el chat conserva la anotación editable, informa el problema y no agrega un archivo al borrador

#### Scenario: Una referencia de navegador no es un permiso

- **WHEN** una herramienta entrega una URL, una ruta de archivo o metadatos de una app del host
- **THEN** la anotación solo está disponible para bytes PNG ya admitidos por el visor de la sesión
