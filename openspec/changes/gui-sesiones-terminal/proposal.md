# Sesiones en terminal embebida

## Why

GUI-15 permite trabajar con una CLI oficial de un agente desde un proyecto registrado y mantiene la sesión bajo control de la interfaz.

## What Changes

- Abrir un pseudoterminal nativo para CLI conocidas y permitir entrada, salida y cambios de tamaño.
- Cerrar los procesos de la interfaz al terminar la sesión, revocar el acceso o apagar el servidor.
- Ofrecer un contexto de trabajo que distingue SDD de ODD.

## Capabilities

### New Capabilities

- `gui-terminal-embebida`: ejecución y visualización local de terminales nativas para los agentes disponibles.

### Modified Capabilities

Ninguna.

## Impact

Nuevas rutas autenticadas, gestor de sesiones y vista Sesiones. Agrega creack/pty para Unix y xterm.js para el navegador. Windows usa ConPTY y un Job Object.
