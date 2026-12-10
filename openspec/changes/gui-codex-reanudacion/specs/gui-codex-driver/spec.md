## ADDED Requirements

### Requirement: Reanudar chats guardados de Codex

La GUI MUST mantener el guardado desactivado por defecto y solo permitir reanudar hilos de Codex guardados voluntariamente por la GUI y asociados al proyecto seleccionado.

#### Scenario: Reintegro después de reiniciar

- **WHEN** la persona reabre un hilo guardado después de detener el chat o reiniciar el panel
- **THEN** se conserva el hilo, su carpeta original y su contexto
- **AND** los mensajes recientes aparecen una sola vez y se aplican las restricciones del perfil

#### Scenario: Hilo efímero, ajeno o carpeta retirada

- **WHEN** la persona pide retomar un hilo que no se guardó, pertenece a otro proyecto o perdió su carpeta original
- **THEN** el panel informa que el hilo no está disponible y conserva la selección
