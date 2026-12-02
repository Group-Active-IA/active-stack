# Catálogo y registro de componentes

## Why

GUI-05 conecta la aplicación web de GUI-04 con el servidor local y muestra los arneses y starters del catálogo embebido. Cada entrada debe poder aparecer sin una modificación del frontend.

## What Changes

- Proyectar metadatos de solo lectura del catálogo validado en un contrato JSON versionado.
- Renderizar entradas nuevas mediante un componente genérico y resolver componentes específicos por ranura y por registro.
- Servir el frontend compilado y sus recursos embebidos después del canje y la validación de la sesión. Mantener compilaciones Go con un clon limpio.
- Completar la prueba 4 con el ejecutable de release, fuera del checkout.

## Capabilities

### New Capabilities

- `gui-catalogo-local`: entrega el catálogo versionado, su visualización genérica o registrada y el frontend desde el ejecutable local.

### Modified Capabilities

Ninguna.

## Impact

`cmd/active-stack/gui.go`, `internal/gui/providers/`, `internal/gui/server/`, `web/` y verificación del workflow de release. Se mantiene la API existente de acceso y metadatos.
