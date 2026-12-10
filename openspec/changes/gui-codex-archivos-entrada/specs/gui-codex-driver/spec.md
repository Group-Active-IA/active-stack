## ADDED Requirements

### Requirement: Adjuntar texto de un PDF al chat de Codex

El compositor MUST permitir adjuntar PDFs con texto seleccionable y enviar el texto extraído junto con el mensaje de la persona. Debe declarar qué parte del documento se envía.

#### Scenario: Adjuntar un PDF legible

- **WHEN** la persona adjunta un PDF local con texto seleccionable dentro de los límites del compositor
- **THEN** la GUI muestra el archivo en el borrador y Codex recibe su texto cuando se envía el mensaje

#### Scenario: Conservar el mensaje ante una extracción rechazada

- **WHEN** el PDF es ilegible, carece de texto seleccionable o excede un límite de tamaño, texto o páginas
- **THEN** la GUI informa la causa y conserva el borrador de la persona
