## Decisions

- **Solo la persona o la política administrada amplían permisos.** Los `settings.json` y `settings.local.json` del proyecto solo pueden restringir (`plan`, `manual`, `disableBypassPermissionsMode`), para que un repositorio ajeno no apague las preguntas.
- **Se conserva la regla `ask` de Edit/Write.** Evita que una regla `allow` cargada saltee la revisión en Manual. En `acceptEdits`, `auto` y `bypassPermissions` el driver contesta `allow`.
- **Límite que se mantiene:** las escrituras automáticas quedan dentro de la carpeta del proyecto, sin enlaces que salgan. Una regla `ask` propia sobre Edit o Write gana sobre el modo.
- **Una sola lista de archivos protegidos** (`internal/gui/drivers/paths.go`) para la revisión manual y la automática. La auditoría del 08/12 encontró que el modo automático aprobaba `.env` o `.ssh`, que la revisión manual rechaza.
  - Nunca se cambian, ni con aprobación: `.git`, `.ssh`, `.gnupg`, `.claude`, `.codex`, `.opencode`, `.env` y `.env.*`, `.netrc`, `.npmrc`, `.pypirc`.
  - Siempre pasan por la persona, porque configuran herramientas o ejecutan código: `.mcp.json`, `.vscode`, `.github`, `.husky`, `.githooks`, `.devcontainer`, `.agents`, `.envrc`.
- **Un archivo del proyecto solo endurece.** Se toma siempre el modo más estricto entre el del perfil y el del proyecto (orden: `plan`, `manual`, `acceptEdits`, `auto`, `bypassPermissions`). Un `default` del proyecto o un archivo roto nunca pasan un `plan` a `manual` (observación de la revisión del 08/12).

## Risks / Trade-offs

- En «Omitir permisos», `Bash` ejecuta sin preguntar y no está limitado a la carpeta; solo lo frenan las reglas de bloqueo.
- No se reprodujo el reporte «al salir y volver queda en Manual»: el servidor conserva el modo del chat abierto. El modo elegido a mano no se guarda para chats nuevos, que arrancan con el del perfil.
