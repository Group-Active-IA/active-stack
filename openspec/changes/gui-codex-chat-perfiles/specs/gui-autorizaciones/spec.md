## MODIFIED Requirements

### Requirement: Vista previa acotada a un cambio

El gestor MUST ofrecer autorización solo para un pedido verificable y dentro de su capacidad declarada. Una edición MUST ser una creación o reemplazo de texto específico, con ruta relativa y dentro de los límites documentados. Un comando MUST identificar la invocación y la carpeta, con garantía de que la decisión no altera el sandbox.

#### Scenario: Autorización para edición en curso

- **WHEN** el texto original coincide una sola vez en un archivo ordinario del proyecto
- **THEN** el panel muestra la ruta y ambos textos antes de aceptar una decisión.

#### Scenario: Sin capacidad o ruta inválida

- **WHEN** el driver no declara la capacidad para el pedido o su alcance no es verificable
- **THEN** la GUI no ofrece botones de autorización para esa solicitud.

#### Scenario: Autorización para un comando en curso

- **WHEN** el driver declara mediación de comandos y entrega un pedido elegible y vigente
- **THEN** el panel muestra comando y carpeta y permite aprobar una vez o rechazar únicamente ese pedido.

#### Scenario: El pedido cambia antes de la decisión

- **WHEN** el comando, su carpeta o el contexto que identificaba el pedido cambia o deja de ser comprobable
- **THEN** el gestor invalida la solicitud y ninguna decisión posterior autoriza la ejecución.
