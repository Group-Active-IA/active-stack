## ADDED Requirements

### Requirement: PDF grandes en el chat de Claude

El chat de Claude SHALL aceptar un PDF de hasta 30 MB y MUST informar antes de enviar cuántas páginas tiene y cuántos tokens consume aproximadamente, y que se vuelve a leer en cada mensaje. Hasta 600 páginas el PDF SHALL enviarse completo. Con más de 600 páginas SHALL enviarse solo su texto, avisándolo. Si Claude rechaza el PDF por el modelo elegido, el chat MUST explicar el motivo y ofrecer enviar solo el texto.

#### Scenario: PDF dentro de lo que acepta Claude

- **WHEN** la persona adjunta un PDF de 12 MB y 43 páginas al chat de Claude
- **THEN** el panel muestra las páginas y los tokens aproximados y, al enviar, Claude recibe el PDF completo

#### Scenario: PDF que el modelo no acepta

- **WHEN** Claude rechaza un PDF porque el modelo elegido no admite esa cantidad de páginas o de tokens
- **THEN** el chat explica el motivo en el idioma del panel y ofrece enviar solo el texto del PDF

#### Scenario: PDF de más de 600 páginas

- **WHEN** la persona adjunta un PDF de más de 600 páginas
- **THEN** el panel avisa que se enviará solo el texto y Claude recibe el texto sin las imágenes

### Requirement: Retomar sin perder mensajes ni el modelo

Al retomar una conversación guardada de Claude, el chat SHALL mostrar todos los mensajes recientes, incluidos los que llevaban adjuntos de cualquier tamaño, indicando que había un adjunto sin cargar su contenido. La conversación MUST continuar con el modelo que se usó. La lista para retomar SHALL estar disponible sin activar antes el guardado.

#### Scenario: Conversación con un PDF grande

- **WHEN** la persona retoma una conversación cuyo primer mensaje llevaba un PDF de 6 MB
- **THEN** el historial muestra ese mensaje con su texto y la indicación del adjunto, y el selector muestra el modelo que se usó

### Requirement: Modelo y esfuerzo por defecto visibles

Cuando la persona no eligió modelo o esfuerzo, el selector MUST mostrar «Predeterminado» junto al modelo y al esfuerzo que Claude va a usar, tomados de Claude y de la configuración de la persona sin modificarla. El selector de esfuerzo SHALL ofrecer solo los niveles que Claude declara para el modelo, MUST ocultarse si el modelo no admite niveles y SHALL permitir volver a «Predeterminado».

#### Scenario: Chat sin elección

- **WHEN** la persona abre un chat de Claude sin elegir modelo ni esfuerzo y su configuración indica Opus y esfuerzo medio
- **THEN** el selector muestra «Predeterminado (Opus 5.5)» y «Predeterminado (medio)»

#### Scenario: Modelo sin niveles de esfuerzo

- **WHEN** el modelo del chat es Haiku 4.5
- **THEN** no se muestra el selector de esfuerzo

### Requirement: Motivo de un turno fallido

Cuando un turno de Claude termina con error, el chat MUST mostrar el motivo en el idioma del panel y qué puede hacer la persona.

#### Scenario: Contexto excedido

- **WHEN** Claude responde que el pedido supera el contexto del modelo
- **THEN** el chat dice que el mensaje no entra en el modelo y sugiere un modelo de mayor contexto, un adjunto más chico o compactar

### Requirement: Uso con caché

El contador de tokens del chat MUST incluir los tokens de entrada nuevos, los escritos y leídos en caché y los de salida.

#### Scenario: Turno con caché

- **WHEN** un turno procesa 10 tokens nuevos, 122.955 escritos en caché y 168 de salida
- **THEN** el contador muestra un total que incluye los tokens escritos en caché
