## Decisions

- **Solo la persona o la política administrada amplían permisos.** Los `settings.json` y `settings.local.json` del proyecto solo pueden restringir (`plan`, `manual`, `disableBypassPermissionsMode`), para que un repositorio ajeno no apague las preguntas.
- **Se conserva la regla `ask` de Edit/Write.** Evita que una regla `allow` cargada saltee la revisión en Manual. En `acceptEdits`, `auto` y `bypassPermissions` el driver contesta `allow`.
- **Límite que se mantiene:** las escrituras automáticas quedan dentro de la carpeta del proyecto, sin enlaces que salgan; `.git`, `.claude` y `.mcp.json` siguen preguntando. Una regla `ask` propia sobre Edit o Write gana sobre el modo.

## Risks / Trade-offs

- En «Omitir permisos», `Bash` ejecuta sin preguntar y no está limitado a la carpeta; solo lo frenan las reglas de bloqueo.
- No se reprodujo el reporte «al salir y volver queda en Manual»: el servidor conserva el modo del chat abierto. El modo elegido a mano no se guarda para chats nuevos, que arrancan con el del perfil.
