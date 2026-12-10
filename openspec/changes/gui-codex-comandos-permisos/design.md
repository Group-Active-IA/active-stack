## Context

`item/started` y `item/completed` contienen el tipo `commandExecution`. El contrato instalado informa código opcional, estado terminal y salida agregada. El chat ya correlaciona herramientas por ID.

## Decisions

- Reusar `tool.used` y `tool.result`, con una clave de comando que incluya el turno. Exponer estados del esquema y el código cuando exista, aun cuando sea cero.
- Limitar la proyección del comando nativo a su estado y código. Los argumentos, destinos y la salida libre pueden contener credenciales heredadas por el proceso. La salida textual requiere un ejecutor confinado y validado.
- Mantener la observación separada del envío y la decisión de aprobación. La política de sandbox, los perfiles, el registro de reglas y la escritura mediada requieren una revisión nueva desde `main-UI` con evidencia actualizada de Windows.
- Decision: no (project policy).
