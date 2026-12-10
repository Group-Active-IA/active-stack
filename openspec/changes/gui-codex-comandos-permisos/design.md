## Context

`item/started` y `item/completed` contienen el tipo `commandExecution`. El contrato instalado informa código opcional, estado terminal y salida agregada. El chat ya correlaciona herramientas por ID.

## Decisions

- Reusar `tool.used` y `tool.result`, con una clave de comando que incluya el turno. Exponer estados del esquema y el código cuando exista, aun cuando sea cero.
- Limitar la proyección del comando nativo a su estado y código. Los argumentos, destinos y la salida libre pueden contener credenciales heredadas por el proceso. La salida textual corresponde al ejecutor confinado y validado de la PR #164.
- Mantener la observación separada del envío y la decisión de aprobación. La PR #164 implementa su propio ejecutor `active_stack_shell` con eventos de comando propios y sigue abierta. La política de sandbox, los perfiles, el registro de reglas y la escritura mediada se evalúan en esa PR. Antes de extender el alcance aprobado debe revisarse su diseño y su evidencia de Windows.
- Decision: no (project policy).
