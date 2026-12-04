## MODIFIED Requirements

### Requirement: Permiso de una sola vez

El sistema SHALL enviar una autorización solo para un pedido reconocido, vigente y decidido explícitamente. En modos de escritura mediada, la edición SHALL permanecer deshabilitada en producción hasta verificar que toda escritura habilitada requiere aprobación. La escritura directa SHALL requerir un modo declarado por el driver y autorizado por su contrato específico.

#### Scenario: Rechazo del pedido

- **WHEN** la persona rechaza un pedido válido de un runtime mediado
- **THEN** el driver devuelve denegación y el runtime de prueba conserva el archivo.

#### Scenario: El pedido vence o se repite

- **WHEN** llega una aprobación con un ID vencido, resuelto o desconocido
- **THEN** el driver rechaza la decisión y no concede un permiso adicional.

#### Scenario: El perfil autoriza escritura directa confinada

- **WHEN** un contrato de driver permite escritura directa bajo una política de sandbox verificada para la sesión
- **THEN** el panel informa que las escrituras permitidas pueden ocurrir sin confirmación y no simula pedidos de aprobación para esas acciones.
