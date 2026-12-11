## Context

`item/started` y `item/completed` contienen el tipo `commandExecution`. El contrato instalado informa código opcional, estado terminal y salida agregada. El chat ya correlaciona herramientas por ID.

## Decisions

- Reusar `tool.used` y `tool.result`, con una clave de comando que incluya el turno. Exponer estados del esquema y el código cuando exista, aun cuando sea cero.
- Limitar la proyección del comando nativo a su estado y código. Los argumentos, destinos y la salida libre pueden contener credenciales heredadas por el proceso. La salida textual requiere un ejecutor confinado y validado.
- Mantener la observación separada del envío y la decisión de aprobación. La política de sandbox, los perfiles, el registro de reglas y la escritura mediada requieren una revisión nueva desde `main-UI` con evidencia actualizada de Windows.
- Decision: no (project policy).


## Seguimiento · confinamiento y salida

Base comprobada: `main-UI` en `932ff7a`, con #177 y #192 integrados. Comenzar por una ejecución interactiva de diagnóstico, solicitada y confirmada por la persona en el proyecto abierto. El primer caso es un resumen de los cambios preparados de Git para un checkout o worktree administrado registrado. Se compara el índice con HEAD y se excluyen los cambios sin preparar. Se usa el binario Git resuelto por la aplicación con argv fijo, sin shell ni entrada del chat como argumento. El resultado visible se genera desde la salida estructurada y contiene conteos, estado y código. Los nombres, rutas, argumentos y stdout/stderr libres quedan fuera del chat, el historial y los logs.

Usar el mecanismo de confinamiento del App Server solo si demuestra la política del caso. El esquema instalado distingue `command/exec` (argv, sandbox, límites de tiempo/salida) de `thread/shellCommand` (shell fuera del confinamiento). El segundo método queda fuera del diseño. El catálogo experimental de perfiles informa el identificador y si se permite seleccionarlo. Esto no prueba las raíces efectivas ni la exclusión de herramientas heredadas.

### Contrato interactivo propuesto

- La confirmación corresponde a una sola ejecución y queda vinculada al ID de proyecto, la ruta canónica, la revisión de los metadatos del worktree, la operación fija y el perfil efectivo. Volver a comprobarlos justo antes de ejecutar. Un cambio invalida la confirmación.
- Leer el checkout seleccionado y los metadatos Git estrictamente necesarios para la operación. Un enlace a metadatos fuera de los repositorios registrados, un tipo de entrada no identificable o una plataforma sin aislamiento comprobado devuelven «no disponible». El proceso diagnóstico requiere solo lectura, red deshabilitada, sin configuraciones, extensiones ni hooks del usuario. Verificar Git con configuración aislada y sin escrituras opcionales. Mantener fuera del diagnóstico la escritura mediada.
- Consultar el perfil aplicado y aceptar solo capacidades verificadas para esa plataforma. El plan debe conservar la misma decisión para solicitud permitida, rechazo, expiración y cambios de alcance. Si el backend no puede garantizar las capacidades, cerrar antes de lanzar el proceso. No degradar a ejecución directa.
- Acotar a 5 segundos y 4 KiB en la primera operación. Mostrar solo el resumen generado localmente y los estados completo, rechazado, no disponible o vencido. Validar la salida antes de contar y descartar fragmentos incompletos. Cancelar el proceso al cerrar la sesión.
- Antes de extender este alcance a escritura mediada o más operaciones, especificar las raíces, la preimagen, la revisión por operación, el fallo parcial y la evidencia independiente. Los tres presets existentes siguen disponibles para sus flujos interactivos con sus reglas vigentes.

### Dependencia del planificador (GUI-42)

El diagnóstico interactivo prueba una operación puntual. Antes de habilitar tareas programadas, hace falta un perfil distinto, comprobable para todo el turno, con raíces explícitas de lectura y escritura, red de herramientas deshabilitada y sin hooks, plugins ni permisos recordados. El perfil debe rechazar pérdida de aislamiento antes de reservar o arrancar. El esquema público consultado no permite expresar raíces de lectura en las variantes antiguas `readOnly` o `workspaceWrite`. La metadata experimental de perfil y de raíces de workspace no acredita por sí sola las restricciones en tiempo de ejecución. Mantener los disparos desactivados hasta demostrar el contrato en cada plataforma habilitada.

### Aceptación para la revisión

| Caso | Evidencia requerida |
|---|---|
| Checkout y worktree Git vinculado | Resumen correcto en Windows y macOS, con los metadatos Git estrictamente necesarios. |
| Escapes de escritura y red | Un fixture con archivos y red sintéticos acredita rechazo y ausencia de efectos. |
| Rechazo, expiración o cambio de identidad | El proceso no inicia. |
| Salida excesiva o sensible | Se conserva como máximo el límite configurado. El navegador recibe solo proyección estructurada. |
| Plataforma sin confinamiento | Acción no disponible antes de confirmar o lanzar. |
| Turno desatendido | Evidencia separada para configuración heredada, raíces, herramientas, reconciliación tras reinicio y cancelación. |

Aprobación para aplicar el diagnóstico interactivo confinado: aprobada por el usuario el 2026-12-11. La escritura mediada y el perfil desatendido conservan su revisión pendiente. En esta ronda la ejecución se habilita solo en macOS, con App Server compatible y con perfil experimental de solo lectura y comprobación del aislamiento a cada inicio.
