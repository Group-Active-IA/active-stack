## Contrato para GUI-21, GUI-22 y GUI-23

El driver devuelve sus capacidades sin incurrir en red. El gestor valida el proyecto registrado y resuelve la carpeta antes de llamar `Start`. El contexto de `Start` controla la vida de la sesión. `Send` recibe mensajes de usuario y `Decide` recibe una sola acción para un ID pendiente. El driver conserva el input nativo de la herramienta. El cliente recibe el evento normalizado, con cursor asignado en el gestor. `Close` debe ser idempotente y cerrar el canal de eventos. Un driver ausente o que terminó conserva la alternativa interactiva de terminal, sin reenviar mensajes.

## Perfiles de Claude Code

| Perfil | Chat | Aprobaciones y diff | Uso | Cuota, esfuerzo, subagentes y reanudación |
| --- | --- | --- | --- | --- |
| Conversación, por defecto | Sí | Deshabilitados | Tokens informados por el resultado | Desconocidos o no implementados |
| Edición mediada, fixture | Sí | Edit de texto exacto y Write de archivo nuevo | Igual que conversación | Desconocidos o no implementados |

La CLI recibe NDJSON por stdin y devuelve NDJSON por stdout. Los mensajes se envían al proveedor configurado en la CLI. El servicio no abre archivos de credenciales ni ejecuta comandos de inicio de sesión. Los mensajes de error de la CLI y los eventos desconocidos no se envían ni se persisten. Con herramientas desactivadas, un pedido de autorización inesperado interrumpe la sesión. El perfil mediado limita herramientas y conexiones externas, fuerza `ask`, evita hooks y settings de proyecto, y mantiene un pedido pendiente con vencimiento. El gestor usa almacenamiento acotado en memoria.

## Prueba 1 con suscripción, NO VERIFICADA

La máquina no tiene `claude` en PATH. Los fixtures comprueban el transporte y la lógica local. Falta comprobar con la CLI oficial de la versión a soportar y una cuenta habilitada que una solicitud `Edit` y una solicitud `Write` pasan por una aprobación en todos los perfiles efectivos, que un rechazo conserva el archivo y qué datos de cuota devuelve la suscripción. Las aprobaciones por stdio dependen de la configuración efectiva de permisos de la CLI. Un runtime que omita el prompt puede escribir sin notificar al cliente, por lo que el perfil con herramientas permanece deshabilitado en producción.

Referencias: [CLI oficial](https://code.claude.com/docs/en/cli-reference), [permisos](https://code.claude.com/docs/en/permissions), [permisos del SDK](https://platform.claude.com/docs/en/agent-sdk/permissions).

## UI Mockups

- Design system revision: 2
- Decision: provided, 2026-12-01
- Mockups: [HTML aprobado](mockups/approved/index.html), SHA-256 HTML `6e251e4a75354f2bf47642408505b5b404948a352ea5ba95734f7ede04833910`
- Approval: approved (2026-12-01, by Matías Torres)
- Preview: rendered (2026-12-01, mockups/approved/previews/)
- Visual verify: differences (2026-12-01, [comparación y capturas](mockups/README.md))
