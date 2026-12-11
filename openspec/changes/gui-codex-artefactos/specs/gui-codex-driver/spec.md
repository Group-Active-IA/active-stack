## ADDED Requirements

### Requirement: Artefactos autocontenidos de herramientas de Codex

El chat MUST mostrar imágenes PNG, JPEG o GIF válidas y recursos de texto admitidos que el App Server entregue completos en el turno activo. Las imágenes se obtienen con las credenciales y el identificador opaco de la sesión. Los recursos de texto se presentan como texto literal y se pueden abrir como texto plano.

#### Scenario: Resultado de herramienta con imagen en línea

- **WHEN** Codex entrega bytes con un formato admitido y dentro de los límites
- **THEN** el resultado de la herramienta presenta una imagen que se puede ampliar y reducir

#### Scenario: Recurso de texto embebido

- **WHEN** un resultado MCP contiene un recurso de texto admitido dentro del límite
- **THEN** el chat presenta una vista previa literal y permite abrir el texto

#### Scenario: Referencia fuera de las capacidades admitidas

- **WHEN** el resultado contiene una referencia remota, una ruta local, contenido no válido o un formato que el panel no puede abrir
- **THEN** el chat informa que el artefacto no está disponible y conserva el resto del resultado sin acceder a la referencia

#### Scenario: Generación que supera el límite de transporte

- **WHEN** una generación anunciada no recibe su resultado porque el transporte supera el límite y el turno termina
- **THEN** la tarjeta correspondiente muestra que el artefacto no está disponible y se conservan las imágenes recibidas de otras generaciones

#### Scenario: Texto común después de cuatro artefactos

- **WHEN** un resultado contiene cuatro artefactos admitidos seguidos de texto común de la herramienta
- **THEN** el texto no ocupa el cupo de artefactos ni genera un aviso por artefactos omitidos
