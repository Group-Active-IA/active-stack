# Verificación de GUI-39

## Alcance de la comprobación

- La GUI compilada corrió en Chrome con Codex App Server 0.176.0-alpha.10 y `CODEX_HOME` descartable. Los servidores stdio sintéticos llamados Engram y Figma informaron disponibilidad. El adaptador sintético llamado Drive informó un fallo. El servidor ClickUp sintético fue deshabilitado en la configuración de prueba y no emitió notificaciones de startup. El inventario pasivo dejó ese servidor fuera. No se consultaron cuentas, recursos ni conectores de producción.
- `/mcp` abrió el panel y actualizó el estado tras terminar el arranque. Una consulta a otro proyecto devolvió 404. `/status` mostró el permiso aplicado. `/review` abrió la revisión local de solo lectura. `/memories` mostró la preparación y el contador del App Server. El menú `$` mostró la descripción de una skill sintética. La traza no incluyó `turn/start` ni `mcpServerStatus/list` por los cuatro comandos.
- Los fixtures Go cubren asociación por hilo, desconexión, reautenticación requerida, fallo, límites, nombres de herramientas observadas y método no soportado. La ruta rechaza otros proyectos y operaciones desconocidas. El fixture web comprueba los cuatro comandos y el retorno de foco al compositor. La regresión existente cubre `/compact` y la invocación de skills.
- Se revisaron escritorio 1440 × 900 y móvil 390 × 844. No hubo errores de página.
- El protocolo instalado se contrastó con la documentación de App Server. [Contrato de MCP en Codex](https://github.com/openai/codex/blob/main/codex-rs/app-server/README.md#mcp)

## Pendientes por entorno

- Queda por verificar la autorización oficial y el catálogo completo con Engram, Figma, Drive y ClickUp reales. Esta ficha muestra lo que ya informó el hilo y no inicia esos flujos de conexión.
- `/review` reutiliza el diff local. Las revisiones generadas por el agente son otra operación.

## Cambios de revisión

Se inicializó el App Server nativo y se consultó un método sintético inexistente. Respondió con `-32600` y un error de variante desconocida. El fixture de memoria cubre ese formato, el código estándar `-32601` y una solicitud inválida de otro tipo. El panel identifica los datos de preparación de memoria v2. La activación de la función se configura aparte.
