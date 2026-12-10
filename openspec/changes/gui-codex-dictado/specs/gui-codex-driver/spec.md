## ADDED Requirements

### Requirement: Dictar texto editable en el compositor de Codex

El compositor de Codex MUST permitir iniciar, detener y cancelar el reconocimiento de voz cuando el navegador confirma que el idioma está disponible en el dispositivo. El texto MUST pasar al borrador editable y requerir una acción explícita para enviarlo. El audio MUST permanecer en el motor local del navegador.

#### Scenario: Finalizar un dictado

- **WHEN** la persona inicia el dictado y el navegador devuelve texto final
- **THEN** al terminar, el compositor agrega el texto al borrador actual con los límites de envío vigentes
- **AND** el texto se puede editar antes del envío

#### Scenario: Cancelar el dictado o abandonar la sesión

- **WHEN** la persona cancela, presiona Escape en cualquier parte de la aplicación, o cambia de sesión
- **THEN** el compositor conserva el borrador, descarta la transcripción pendiente y detiene el micrófono
- **AND** la misma pulsación de Escape no interrumpe el turno de Codex

#### Scenario: Falla del motor de voz

- **WHEN** el motor devuelve un error al iniciar, escuchar o terminar el dictado
- **THEN** el compositor informa el error y conserva el borrador
- **AND** incorpora los resultados finales ya reconocidos cuando caben dentro de los límites vigentes

#### Scenario: Preparar el paquete local de idioma

- **WHEN** el navegador indica que el paquete se puede descargar o que hay una descarga en curso y ofrece la API de instalación
- **THEN** el compositor ofrece un control explícito e informa que el navegador puede descargar el paquete de idioma
- **AND** solo solicita la instalación local tras activar ese control
- **AND** iniciar el micrófono requiere volver a elegir Dictar después de preparar el paquete

#### Scenario: Dictado local no disponible

- **WHEN** el motor o el idioma no admite reconocimiento local
- **THEN** el compositor informa el estado, devuelve el foco al borrador y explica que el dictado del teclado del sistema puede usar la nube según su configuración
- **AND** el compositor no inicia reconocimiento remoto
