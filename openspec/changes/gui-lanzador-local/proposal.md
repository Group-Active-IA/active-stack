## Why

La GUI se entrega embebida y `active-stack gui` ya abre el navegador. Hace falta un contrato estable de arranque y apagado para invocarla desde terminal o desde un agente, incluso con el puerto ocupado o el panel ya abierto.

## What Changes

- Agregar `active-stack gui --detach`, `--status` y `--stop` para el panel administrado por el lanzador. Esos modos admiten `--json` con estado y metadatos operativos.
- Abrir el navegador desde el binario al arrancar. Las invocaciones repetidas informan que el panel ya está abierto y conservan sus sesiones. Recuperar el acceso mediante reinicio exige una acción explícita.
- Explicar cómo obtener un binario con GUI cuando falte el frontend embebido. El modo desacoplado podrá elegir un puerto libre si falla el puerto predeterminado. Un puerto explícito sigue siendo obligatorio para esa invocación.
- Empaquetar la skill bilingüe `active-ui` para Claude y Codex, y comandos para Claude y OpenCode. Implementar y verificar la distribución de los accesos para instalaciones nuevas y existentes mediante el flujo de instalación administrado.
- Dejar el menú TUI, el acceso directo de Windows, cambios en los scripts de build y otros clientes para entregas posteriores.

## Capabilities

### New Capabilities

- `gui-managed-launcher` — Arranque, estado, cierre y recuperación explícita del panel local administrado.
- `gui-agent-entrypoints` — Acceso a ese lanzador mediante frases y comandos de clientes compatibles.

### Modified Capabilities

Ninguna especificación publicada cambia. Los requisitos de acceso existentes en `gui-local-server` y la actualización oficial en `gui-machine-maintenance` actúan como restricciones del diseño.

## Impact

- CLI `gui`, manejo local del ciclo de vida y mensajes en español e inglés.
- Catálogo, paquetes de skill y comando, instalación administrada y verificación en clientes compatibles.
- El ciclo de vida y las escrituras de instalación requieren revisión humana previa. La entrega de accesos va en un PR separado del lanzador.
