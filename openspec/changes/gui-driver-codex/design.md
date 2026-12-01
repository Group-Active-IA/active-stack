## Transporte y perfil verificado

Probado y habilitado para `codex-cli 0.171.0-alpha.13.2`. Arranca la CLI oficial por stdio, sin credenciales de API en el entorno del proceso. `account/read` verifica únicamente el tipo ChatGPT con `refreshToken: false`. La CLI conserva su propio inicio de sesión y la GUI no consulta archivos de credenciales. La respuesta de inicialización de hilo debe confirmar carpeta, modo de solo lectura, revisor humano y red de herramientas deshabilitada. Se solicita hilo efímero y se deshabilitan hooks, plugins, shell y MCP configurados. Se conserva la alternativa interactiva de terminal si falla el driver o la versión difiere.

El navegador usa los mismos componentes para cualquier agente. El nombre viene del catálogo y la capacidad de chat, escritura mediatizada y diff vienen del registro de drivers. Los eventos y las vistas previas mantienen los límites y la autenticación de GUI-21. Los contadores de tokens del hilo se entregan normalizados si están presentes. La consulta de cupo corresponde a GUI-25.

## Correlación y permisos

El esquema de la CLI declara el diff en `item/started` y el pedido separado en `item/fileChange/requestApproval`. Se correlacionan hilo, turno e ítem dentro de la sesión. Un archivo nuevo debe estar ausente y su texto se muestra completo. Una edición admite un solo hunk de texto, con preimagen única en la línea indicada y verificada antes de responder. Se rechazan rutas sensibles o externas, enlaces en directorios intermedios, preimagen desactualizada, cambios múltiples, borrados, movimientos, ampliaciones, comandos, solicitudes repetidas y cambios no interpretables. La respuesta es `accept` o `decline` una sola vez, con vencimiento y sin aprobación de sesión.

Fuentes: [Codex App Server](https://learn.chatgpt.com/docs/app-server) y JSON Schema generado por la versión fijada.

## UI Mockups

- Design system revision: 2
- Decision: provided, 2026-12-01
- Mockups: [HTML aprobado](mockups/approved/index.html) y [capturas aprobadas](mockups/approved/previews/)
- Approval: approved (2026-12-01, by Matías Torres)
- Preview: rendered (2026-12-01, mockups/approved/previews/)
- Visual verify: differences (2026-12-01, [comparación y capturas](mockups/README.md))
