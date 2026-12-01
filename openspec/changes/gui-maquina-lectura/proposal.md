## Why

GUI-06 incorpora datos comprobables sobre los agentes, las dependencias y los respaldos de esta máquina. El panel debe poder consultarlos sin cambiar la instalación.

## What Changes

- Proyectar datos de solo lectura en el endpoint autenticado de máquina.
- Reemplazar los marcadores de Agentes y Backups con paneles en español e inglés, incluido un panel de Dependencias.
- Mostrar fallos de lectura y estados vacíos por separado.

## Capabilities

### New Capabilities

- `gui-machine-read`: inventario local de agentes, dependencias y respaldos existentes.

### Modified Capabilities

Ninguna.

## Impact

Servidor GUI, proveedor, catálogo, inventario de dependencias y navegación de la aplicación web. GUI-07 amplía el estado de agentes. GUI-10 extiende el origen de respaldos cuando incorpore el motor de GUI-09.
