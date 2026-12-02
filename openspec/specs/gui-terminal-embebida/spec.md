# gui-terminal-embebida Specification

## Purpose

GUI-15 permite trabajar con una CLI oficial de un agente desde un proyecto registrado y mantiene la sesión bajo control de la interfaz.

## Requirements

### Requirement: Terminal local autorizada por proyecto

La GUI SHALL permitir abrir una CLI interactiva detectada y catalogada, por identificador de proyecto registrado y con el modo de trabajo elegido. El servidor MUST exigir la sesión local autenticada para operar la terminal.

#### Scenario: Crear una terminal
- **WHEN** la persona elige una CLI soportada y un proyecto registrado
- **THEN** el servidor crea un pseudoterminal en esa carpeta y permite enviar entrada, recibir bytes de salida y ajustar el tamaño

#### Scenario: Cerrar la interfaz
- **WHEN** la persona cierra la terminal, se invalida la sesión de interfaz o termina el servidor
- **THEN** el gestor termina y espera el proceso asignado, cerrando sus descriptores

#### Scenario: Plataforma sin soporte
- **WHEN** no hay backend nativo soportado para la plataforma
- **THEN** la interfaz informa la falta de soporte y deshabilita el inicio

### Requirement: Contexto de modo de trabajo

La interfaz SHALL distinguir SDD y ODD a partir del modo de su sesión y mostrar información aplicable.

#### Scenario: Sesión ODD
- **WHEN** se abre una sesión ODD
- **THEN** la interfaz no muestra el panel OpenSpec de SDD
