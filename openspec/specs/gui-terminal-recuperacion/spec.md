# gui-terminal-recuperacion Specification

## Purpose

GUI-16 recupera la sesión en el navegador después de una recarga o interrupción y permite elegir si se conserva la salida en disco.

## Requirements

### Requirement: Continuidad visual de la sesión

La GUI SHALL recuperar la selección por proyecto al recargar y ofrecer reconectar una terminal tras una interrupción. La salida se solicita por un cursor monotónico y la UI MUST indicar cuando el búfer perdió datos antiguos.

#### Scenario: Recarga
- **WHEN** la página se recarga con una sesión previamente seleccionada
- **THEN** se abre esa misma sesión y se reconstruye la salida disponible sin lanzar otro proceso

#### Scenario: Desconexión
- **WHEN** se interrumpe la lectura
- **THEN** queda visible el estado y Reconectar pide los siguientes bytes desde el último cursor confirmado

#### Scenario: Proceso terminado
- **WHEN** termina el proceso
- **THEN** la sesión queda visible como terminada y puede abrirse una nueva

### Requirement: Consentimiento y borrado de salida

La copia de salida SHALL estar desactivada por defecto, ser opt-in por proyecto y permanecer aislada en el perfil local. La GUI MUST permitir su eliminación sin eliminar metadata.

#### Scenario: Guardado desactivado
- **WHEN** el proyecto no habilitó guardar copia
- **THEN** la salida solo reside en memoria y los registros persistidos contienen metadata

#### Scenario: Borrado de copia
- **WHEN** se confirma borrar la copia
- **THEN** se desactiva el guardado, se eliminan los archivos de salida y se mantienen los metadatos de sesión
