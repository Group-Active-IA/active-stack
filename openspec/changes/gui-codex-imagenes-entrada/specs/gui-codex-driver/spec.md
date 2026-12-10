## ADDED Requirements

### Requirement: Adjuntar imágenes al chat de Codex

La GUI MUST permitir adjuntar imágenes PNG y JPEG al chat de Codex y mostrar el archivo y el aviso de envío al proveedor antes de enviarlo.

#### Scenario: Enviar una imagen seleccionada

- **WHEN** la persona selecciona, arrastra o pega una imagen válida y envía el mensaje
- **THEN** el App Server recibe la imagen con ese turno

#### Scenario: Conservar el borrador al rechazar un archivo

- **WHEN** una imagen es ilegible o supera un límite admitido
- **THEN** el envío se rechaza y el borrador sigue disponible
