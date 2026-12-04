# Verificación del chat de Codex

Windows con MXC, Codex CLI 0.173.0 y GPT-6.2 Sol autenticado. Se abrió la aplicación compilada en loopback y se probaron proyectos Git y recibos descartables por perfil desde el navegador. Se comprobó el archivo físico con marcadores sintéticos y los resultados del comando publicados por el driver.

| Perfil | Lectura y ejecución desde la GUI | Escritura |
|---|---|---|
| Estricto | Marcador devuelto y `git --version` con código 0 | Escritura por shell bloqueada. El panel mostró el diff y aplicó el cambio concreto al aprobar. |
| Balanceado | Marcador devuelto y Git con código 0 | Creación y lectura del archivo de prueba dentro del proyecto. |
| Bypass | Marcador devuelto y Git con código 0 | Creación y lectura dentro del proyecto, con cero eventos de solicitud de aprobación. Se mostró el aviso de escritura sin confirmación. |

En pruebas negativas desde la GUI, Estricto y Balanceado bloquearon la escritura exterior por ruta y junction y la conexión de loopback. En Bypass, un chat nuevo ejecutó una prueba de escritura por junction, devolvió el bloqueo y mantuvo cero solicitudes de aprobación. El test `TestLiveCommandSandbox` ejecutó directamente el mismo App Server de la GUI. En los tres perfiles constató lectura interior, bloqueo de lectura y escritura exterior, bloqueo de escritura por junction y bloqueo de conexión, además de la diferencia de escritura interior. En disco, las carpetas exteriores conservaron únicamente sus marcadores iniciales.

Al cambiar el recibo de prueba de Estricto a Bypass, el chat abierto siguió mostrando Estricto. Después de cerrar esa sesión, el primer arranque del chat nuevo devolvió un error de verificación de política. El reintento abrió en Bypass y completó la prueba negativa por junction.

Se inspeccionaron los estados a 1440 × 900 y 390 × 844. El navegador no registró errores de página durante los turnos con resultados. La revisión independiente comprobó los controles del backend y las capturas de Bypass. Los registros del arnés quedan en el caché local de Active Stack. La ejecución con Codex real y el sandbox dio salida 0 en las capturas `a5fdb4e71738efbd86839cc4fbb03f15` y `0ea4ca4e4094051b12e7fbfc362142b3`. La revisión independiente de los paquetes Go quedó en `215dd345a19cdb41358c216769c91394`. Tras incorporar los cambios recientes de `main-UI`, las capturas de pruebas web, types y build fueron `01a04b341f0cec186720e3458fd3d392`, `370580ed85ccdbfc8691ab474fef0b82` y `efe8412a4ad9192f49422247ddafb5af`. El código Go comparado con la versión usada en la GUI es idéntico.

## Límites observados

- Git para Windows devuelve `this operation must be run in a work tree` al ejecutar `git status` bajo Estricto en el entorno probado. En escritorio, la GUI mostró la salida de error y el código 1. Se verificaron lectura y comandos de solo lectura con alternativas como `git --version`. Balanceado y Bypass completaron `git status`.
- La primera implementación de diffs dejaba una ventana entre la última comprobación del archivo y el reemplazo atómico. El seguimiento del PR la cierra con el bloqueo transaccional descrito abajo.
- Codex 0.173.0 queda fijado para esta ruta porque se valida la semántica de su protocolo experimental. Los controles observados en esta ronda corresponden a Windows.

## Seguimiento del PR 164 en worktrees vinculados

La aplicación compilada creó tres worktrees desde **Crear un worktree separado**. Git confirmó en el anfitrión que cada uno estaba registrado en su repositorio sintético y apuntaba a su propia rama. En los tres, Codex 0.173.0 leyó el marcador y ejecutó `git --version` con código 0 desde el chat. Estricto aplicó una edición de archivo existente después de mostrar y aprobar el diff. Balanceado y Bypass crearon un archivo en el worktree. Bypass también ejecutó desde la GUI un intento a través de una junction hacia el checkout original y el comando informó que quedó bloqueado. Bypass emitió cero solicitudes de aprobación. Los archivos originales del checkout principal permanecieron intactos.

La prueba del ejecutor real se ejecutó sobre un worktree vinculado para los tres perfiles. Comprobó los bloqueos de lectura y escritura exterior, escritura mediante junction, red y lectura directa de la metadata Git compartida. El gestor conservó el worktree registrado, su rama y sus archivos tras un fallo de arranque por política. Recibos `384ec175180da99b90ae105c03e63e83`, `5d706f4ed25ec75dd104f39dd1146419` y `c4ffb4988de8ccbec68f17408c2ae6fe` (revisión independiente).

### Bloqueo de git status en Windows

El diagnóstico Win32 bajo MXC y el perfil de lectura exacto confirmó que el cambio al directorio absoluto con barras invertidas funciona, mientras que la misma ruta con barras normales y el destino `.` devuelven error 5. Git para Windows 2.56.1 convierte las barras invertidas antes de llamar a `_wchdir`. Además, el `.git` de un worktree enlazado apunta a metadata compartida fuera del directorio de sesión. Conceder lectura temporal solo a la metadata de un fixture permitió reconocer el worktree, pero Estricto siguió fallando al cambiar de directorio. La configuración de producto conserva los perfiles y las raíces existentes. La prueba Win32 quedó en el recibo `c7100dc8d48aa2cf785e2d8dabf9f8b3`. [Código de Git para Windows](https://github.com/git-for-windows/git/blob/v2.56.1.windows.1/compat/mingw.c#L1118-L1141) · [Reproducción upstream](https://github.com/openai/codex/issues/55032)

### Reemplazo mediado bajo concurrencia

Una transacción NTFS bloquea el archivo existente desde la comprobación final de su identidad y bytes hasta la publicación. Se comprobaron intentos paralelos de renombrar, borrar y abrir para escribir, además de cambios de contenido y sustitución por un archivo con bytes idénticos. Se mantiene intacto el contenido accesible por un enlace duro al archivo reemplazado. La GUI aplicó una edición aprobada con Codex real sobre el worktree y se verificó el contenido exacto en disco. Si el volumen o el sistema no admite TxF, se rechaza la edición mediada de un archivo existente. Las creaciones siguen sin sobrescribir un destino existente. [Disponibilidad de TxF](https://learn.microsoft.com/en-us/windows/win32/fileio/deprecation-of-txf)

## Seguimiento

El registro de uso de cierre está pendiente de atribución completa de la sesión de coordinación, pruebas, revisores e integración. Los contadores disponibles de los chats de prueba se registran en sus capturas. Se inició el bloque de implementación el 2026-12-04 a las 13:00 UTC.
