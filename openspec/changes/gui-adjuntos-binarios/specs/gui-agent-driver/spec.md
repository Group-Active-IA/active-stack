## ADDED Requirements

### Requirement: Adjuntos binarios según lo que declara el agente
Un mensaje SHALL poder llevar imágenes y PDF como bytes cuando el agente declara el tipo. El servidor MUST validar tipo y tamaño por el contenido.

#### Scenario: Captura pegada
- **WHEN** la persona pega una imagen en el chat de Claude y envía
- **THEN** el agente recibe la imagen y la conversación muestra su nombre y tamaño

#### Scenario: Agente sin soporte
- **WHEN** un driver recibe un mensaje con archivos que no admite
- **THEN** rechaza el mensaje completo sin descartar los archivos en silencio

#### Scenario: Contenido que no coincide
- **WHEN** llega un archivo que no es una imagen ni un PDF admitido
- **THEN** el servidor rechaza el pedido
