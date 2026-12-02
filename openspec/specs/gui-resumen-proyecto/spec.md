# gui-resumen-proyecto Specification

## Purpose

GUI-13 permite entender el estado de un proyecto registrado: su rama, sus worktrees, la fundación y los arneses respaldados por el proyecto o por el registro de Active Stack.

## Requirements

### Requirement: El resumen se limita al proyecto registrado

La interfaz SHALL solicitar el resumen por identificador registrado. El proveedor MUST confinar los accesos a sus archivos y entregar metadatos seleccionados, no el contenido de los archivos ni depósitos de credenciales.

#### Scenario: Proyecto válido
- **WHEN** se abre el resumen de un repositorio registrado
- **THEN** la rama y el conteo de worktrees coinciden con Git cuando sus metadatos residen en el proyecto, y la página muestra solo datos disponibles

#### Scenario: Lectura fuera de la raíz
- **WHEN** se envía una ruta en lugar de un identificador o un enlace intenta acceder a archivos ajenos a la raíz
- **THEN** el servidor rechaza la solicitud o muestra el dato como no disponible

#### Scenario: Estado sin soporte
- **WHEN** el archivo de fundación registra una versión incompatible
- **THEN** Resumen informa la incompatibilidad sin atribuir progreso a las fases

### Requirement: Los arneses muestran su procedencia

La interfaz SHALL separar los arneses con evidencia en el proyecto de los heredados según el registro de instalación de Active Stack. Las descripciones deben salir del catálogo.

#### Scenario: Un arnés tiene evidencia en ambos ámbitos
- **WHEN** un arnés aparece tanto en la carpeta como en el registro de la máquina
- **THEN** se muestra una sola vez como propio del proyecto
