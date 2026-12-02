# gui-catalogo-local Specification

## Purpose

GUI-05 conecta la aplicación web de GUI-04 con el servidor local y muestra los arneses y starters del catálogo embebido. Cada entrada debe poder aparecer sin una modificación del frontend.

## Requirements

### Requirement: Proyección versionada del catálogo

El servidor SHALL entregar por una ruta autenticada todos los arneses y starters que contiene el catálogo validado. El JSON MUST explicitar la versión y los metadatos de presentación. La proyección SHALL excluir comandos y variables del entorno de instalación.

#### Scenario: Arnés nuevo en el catálogo
- **WHEN** el catálogo contiene un arnés válido sin implementación visual específica
- **THEN** la API lo incluye y el frontend lo presenta mediante el componente genérico según el tipo y la ranura

#### Scenario: Contrato de solo lectura
- **WHEN** una sesión válida solicita el catálogo
- **THEN** recibe un objeto con `schemaVersion`, `harnesses` y `starters`, incluyendo descripciones en español e inglés y listas vacías en vez de `null`

#### Scenario: Solicitud sin sesión
- **WHEN** una solicitud de catálogo carece de una sesión válida
- **THEN** el servidor la rechaza

### Requirement: Registro reservado a componentes específicos

La pantalla SHALL seleccionar una vista personalizada exclusivamente por el registro de componentes. Toda entrada MUST tener representación genérica y los registros de arneses deberán referir a IDs válidos del catálogo.

#### Scenario: Registro sin coincidencias
- **WHEN** no está registrada una vista específica para un arnés y una ranura
- **THEN** la pantalla elige la presentación genérica sin una condición sobre el nombre del arnés

#### Scenario: Registro obsoleto
- **WHEN** se elimina del catálogo una entrada todavía referenciada por un proveedor o componente
- **THEN** una prueba identifica la referencia obsoleta

### Requirement: El ejecutable sirve el frontend de release

Tras validar la sesión, el servidor SHALL entregar el frontend y los recursos embebidos del ejecutable sin acceder al directorio de compilación.

#### Scenario: Ejecución desde un directorio ajeno
- **WHEN** se ejecuta el artefacto de release desde un directorio sin `web/dist` y se realiza el canje
- **THEN** se entregan el `index.html` compilado y sus recursos desde el mismo origen

#### Scenario: Clon limpio sin salida generada
- **WHEN** se construye Go desde un clon sin `web/dist/index.html`
- **THEN** la compilación tiene éxito y el comando conserva la pantalla básica de acceso
