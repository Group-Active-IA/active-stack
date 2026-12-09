## ADDED Requirements

### Requirement: Modo inicial según el perfil de la persona
El chat de Claude SHALL arrancar en el `defaultMode` de la configuración de usuario o administrada. Un archivo del proyecto MUST NOT ampliar los permisos.

#### Scenario: Perfil sin preguntas
- **WHEN** la configuración de usuario fija `bypassPermissions` y se abre un chat
- **THEN** el chat arranca en ese modo y muestra un aviso permanente

#### Scenario: Un proyecto intenta ampliar
- **WHEN** solo el `settings.json` del proyecto fija `bypassPermissions`
- **THEN** el chat arranca en Manual

### Requirement: El modo activo decide si una escritura pregunta
En `acceptEdits`, `auto` y `bypassPermissions` el panel SHALL aprobar sin preguntar las escrituras dentro de la carpeta del proyecto.

#### Scenario: Escritura fuera del proyecto
- **WHEN** en `bypassPermissions` el agente pide editar un archivo fuera de la carpeta
- **THEN** el panel la rechaza

#### Scenario: Archivo que ejecuta código
- **WHEN** en `bypassPermissions` el agente pide editar `.github/workflows/ci.yml` o `.vscode/tasks.json`
- **THEN** el panel pregunta a la persona

#### Scenario: Credenciales o configuración del agente
- **WHEN** en cualquier modo el agente pide escribir `.env`, o dentro de `.ssh`, `.git` o `.claude`
- **THEN** el panel rechaza el cambio
