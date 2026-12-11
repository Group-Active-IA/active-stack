## ADDED Requirements

### Requirement: Buscar y leer el historial de Codex por proyecto

La GUI MUST permitir buscar chats de Codex guardados por la GUI por contenido de conversación o rama del proyecto seleccionado. Los resultados se paginan y cada hilo se comprueba de nuevo al abrirlo. La coincidencia textual se busca dentro de cada página de historial. Una consulta cuyo texto queda dividido entre dos páginas puede no coincidir.

#### Scenario: Buscar y abrir un resultado

- **WHEN** la persona busca texto presente en un mensaje o el nombre de una rama
- **THEN** puede recorrer las coincidencias, abrir el historial y retomar el hilo en su carpeta original

#### Scenario: Resultado vacío y chat retirado

- **WHEN** la búsqueda no tiene coincidencias o el hilo seleccionado ya no está disponible
- **THEN** la GUI muestra estados diferenciados
- **AND** solo se muestran hilos guardados del proyecto seleccionado
