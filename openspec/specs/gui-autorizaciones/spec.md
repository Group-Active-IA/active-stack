# gui-autorizaciones Specification

## Purpose

GUI-21 presenta el cambio solicitado y permite decidir una vez para cada autorización vigente.

## Requirements

### Requirement: Vista previa acotada a un cambio

El gestor MUST ofrecer autorizaciones sólo cuando el driver declara autorización y diff y da una creación o reemplazo de texto específico, con ruta relativa al proyecto y debajo de límites documentados.

#### Scenario: Autorización para edición en curso

- **WHEN** el texto original coincide una sola vez en un archivo ordinario del proyecto
- **THEN** el panel muestra la ruta y ambos textos antes de aceptar una decisión.

#### Scenario: Sin capacidad o ruta inválida

- **WHEN** el driver no media diffs o solicita un cambio no verificable
- **THEN** la GUI no ofrece botones de autorizar para esa solicitud.

### Requirement: Una decisión por solicitud

El gestor MUST consumir una solicitud vigente antes de enviar la decisión al driver y exponer su resultado.

#### Scenario: Rechazo y reintento

- **WHEN** la persona rechaza y la solicitud se repite
- **THEN** sólo se entrega el rechazo y la solicitud vieja ya no admite aprobación.

#### Scenario: Vencimiento o caída

- **WHEN** vence la solicitud o termina el proceso con una decisión pendiente
- **THEN** la GUI retira el permiso pendiente e informa el resultado.

#### Scenario: Permisos amplios

- **WHEN** el driver declara permisos amplios
- **THEN** el panel avisa que el agente puede escribir sin preguntar.
