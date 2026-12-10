## ADDED Requirements

### Requirement: Dictar texto editable en el compositor de Codex

El compositor de Codex MUST permitir iniciar, detener y cancelar el reconocimiento de voz cuando el navegador ofrece procesamiento local y el paquete de idioma está instalado. El texto MUST pasar al borrador editable y requerir una acción explícita para enviarlo.

#### Scenario: Finalizar un dictado

- **WHEN** la persona inicia el dictado y el navegador devuelve texto final
- **THEN** al terminar, el compositor agrega el texto al borrador actual con los límites de envío vigentes
- **AND** el texto se puede editar antes del envío

#### Scenario: Cancelar o perder acceso al micrófono

- **WHEN** la persona cancela, cambia de sesión, o el navegador deniega o pierde el acceso al micrófono
- **THEN** el compositor conserva el borrador y descarta la transcripción sin confirmar

#### Scenario: Dictado local no disponible

- **WHEN** el motor local o su idioma no está disponible
- **THEN** el compositor informa el estado, deja el borrador enfocado y no inicia el reconocimiento remoto ni descarga un paquete
