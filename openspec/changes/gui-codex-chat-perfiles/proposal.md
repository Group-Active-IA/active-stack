## Why

El chat de Codex inicia el App Server con el shell deshabilitado y un perfil fijo de solo lectura. En la prueba con Codex 0.173.0 sobre Windows, la edición mediada funcionó, `git --version` no se ejecutó y la alternativa de lectura falló al iniciar su proceso en el sandbox.

## What Changes

- Habilitar lectura y comandos dentro del sandbox desde el chat de Codex.
- Aplicar al abrir la sesión el perfil guardado por Active Stack y mostrar el perfil efectivo y la carpeta de trabajo. Estricto conserva solo lectura para el shell y edición puntual por diff. Balanceado habilita escritura confinada y conserva aprobaciones puntuales cuando puedan resolverse dentro del sandbox.
- Aplicar Bypass como escritura confinada, sin confirmaciones y sin red de herramientas. Acuerdo confirmado por el responsable el 2026-12-04. El alcance es el chat embebido y su configuración de sesión.
- Mostrar comandos, salida acotada, resultado y causa de bloqueo en la conversación. Cerrar el arranque con un diagnóstico si el sandbox efectivo no puede verificarse.

## Capabilities

### New Capabilities

Ninguna.

### Modified Capabilities

- `gui-codex-driver` — perfil efectivo por sesión, lectura y comandos confinados, y mediación puntual.
- `gui-agent-driver` — distinguir escritura permitida por la política verificada de escritura que requiere mediación.
- `gui-autorizaciones` — presentar y validar comandos elegibles sin perder las comprobaciones de diff, vigencia y decisión única.

## Impact

- Driver Codex, gestor de sesiones y contrato de eventos del chat, interfaz de Sesiones y pruebas en Windows. El recibo de instalación se consulta en lectura.
- Continuación funcional de GUI-22, cuyo change original está archivado. Gobernanza ALTO por la ejecución de procesos y los límites de escritura. La aprobación de Bypass corresponde al alcance de esta propuesta. La implementación queda para una revisión posterior.
