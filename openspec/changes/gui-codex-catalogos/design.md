## Contexto

El App Server 0.176.0-alpha.10 anuncia `mcpServer/startupStatus/updated`, actualizaciones de ítems MCP, `skills/list` y `memory/status`. El chat ya presenta un diff local y recibe el estado, esfuerzo, modelo y modo de permisos por sondeo.

## Decisiones

- El compositor resuelve cuatro comandos de inspección. `/status` usa el frame de su sesión y `/review` abre el diff de revisión existente. La invocación del modelo para revisar código queda fuera de este comando.
- MCP se observa por notificaciones del hilo. El almacenamiento es acotado y admite solo nombres de servidor y herramienta que pasan validación, estados conocidos y un indicador de recorte. Las herramientas listadas corresponden a llamadas observadas. Los nombres de configuraciones que nunca notificaron estado pueden faltar.
- En una prueba con el binario instalado, `mcpServerStatus/list` con hilo y detalle de herramientas abrió un servidor stdio que se agregó al archivo de configuración descartable después del inicio. Leer las observaciones del hilo evita ese efecto. No se agregan operaciones de OAuth, registro, lectura de recursos o llamadas MCP. [Contrato nativo](https://github.com/openai/codex/blob/main/codex-rs/app-server/README.md#mcp)
- La ruta de catálogo usa la autenticación y comprobación proyecto/sesión que ya tiene el chat. Su consulta de memoria solo devuelve el contador y la preparación de la memoria nativa. Los fallos se reducen a un estado público, sin datos del proveedor.
- La interfaz reutiliza el menú de comandos, la revisión local y los controles del sistema de diseño vigente.

Decision: no (project policy)
