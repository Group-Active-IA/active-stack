# Diseño

## Context

La selección de proyecto proviene del registro de GUI-12. La UI conserva el shell y las rutas protegidas mediante los controles existentes de Host, origen y doble prueba de sesión.

## Goals / Non-Goals

- Interactividad, ajuste de tamaño y cierre del proceso.
- Salida acotada en memoria. Guardado, reconexión avanzada y worktrees pertenecen a fichas posteriores.
- Soporte nativo para macOS, Linux y Windows con ConPTY. Termux se declara sin soporte integrado para esta revisión.

## Decisions

- El gestor limita el número de sesiones y el tamaño de cada bloque. El navegador consulta por id y cursor y no puede indicar un ejecutable, argumentos o una ruta.
- Una CLI se resuelve por agente compatible del catálogo y PATH. La interfaz no procesa credenciales.
- Unix inicia una sesión con creack/pty y termina su grupo de procesos al cerrar. Windows usa ConPTY y asigna el proceso suspendido a un Job Object con cierre controlado.
- Se reutiliza la API autenticada para la entrada y salida. La salida queda en memoria hasta que se cierra la terminal. La revocación termina las sesiones del gestor.
- xterm.js interpreta la salida del pseudoterminal. El modo se guarda en la sesión y ODD omite OpenSpec.

## Risks / Trade-offs

- Los agentes que solo tienen un launcher de escritorio no se anuncian como CLI interactiva.
- El perfil Termux necesita una prueba en el entorno nativo. No se habilita por equivalencia con Linux.
- El backend retiene el control de sus procesos mientras se cambia de vista o se recarga la página. El botón de cierre y el apagado del servidor finalizan la sesión.

## UI Mockups

Design system revision: 2.
Decision: yes (2026-12-01).
Mockups: [HTML y capturas](mockups/README.md).
Approval: approved (2026-12-01, by Matías Torres).
Preview: rendered (2026-12-01, 390 × 844 y 1440 × 900).
Visual verify: differences (2026-12-01, [comparación](mockups/verify/README.md)).
