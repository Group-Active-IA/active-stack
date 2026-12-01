# Diseño

El proveedor toma una vista acotada del proyecto registrado y usa los scripts embebidos de Active Delivery en un directorio temporal. El comando JSON utiliza `delivery.identity` y determina las fichas asignadas a la identidad confirmada. La confirmación de la cuenta sugerida se guarda en el navegador por pestaña y proyecto, y se contrasta otra vez con la sugerencia de Active Delivery.

GitHub CLI recibe el destino explícito derivado de origin, limitado a GitHub.com, y una consulta de solicitudes de revisión de PR abiertos para su cuenta. La vista de ClickUp usa observaciones fechadas que ya están en el proyecto. Las fuentes se muestran en pantalla y las llamadas se limitan a lecturas.

## UI Mockups

- Design system revision: 2
- Decision: yes (2026-12-01)
- Mockups: [Trabajo](mockups/README.md), Fusión, marco Trabajo.
- Approval: approved (2026-12-01, by Matías Torres).
- Preview: rendered (2026-12-01, [desktop](mockups/GUI-18/previews/desktop.png), [mobile](mockups/GUI-18/previews/mobile.png)).
- Visual verify: differences (2026-12-01), [capturas y evaluación](verificacion.md).

## Metadatos Git enlazados

Trabajo reconoce un gitfile regular en el proyecto y explica el límite para consultar revisiones. El origen de GitHub se toma únicamente del directorio Git dentro del proyecto registrado. La identificación con GitHub CLI sigue disponible por separado.
