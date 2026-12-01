# Proposal

## Why

La interfaz visual necesita un servidor local antes de mostrar cualquier dato, y ese servidor va a poder escribir configuración y abrir terminales: si queda expuesto, permite ejecutar comandos en la máquina. Las reglas de seguridad de la fase F1 tienen que existir y estar probadas desde el primer cambio, porque GUI-05 y las fichas siguientes se montan encima.

Ficha: [GUI-02](../../../knowledge-base/entrega/GUI-02.md). Contexto: [propuesta](../../../docs/gui/propuesta.md), secciones 3, 8 y 9.

## What Changes

- Comando nuevo `active-stack gui`, con `--port`, `--no-open` y `--lang es|en`.
- Servidor HTTP que escucha solo en `127.0.0.1`, en un puerto fijo. Si no puede usarlo, avisa y ofrece otro; nunca cambia de puerto sin confirmación.
- Acceso con un código de un solo uso y vencimiento corto, canjeado por una cookie de sesión `HttpOnly` y `SameSite=Strict` que muere con el proceso.
- Rechazo de pedidos sin sesión o con `Host`, `Origin` o procedencia del navegador ajenos. Sin CORS y con cabeceras de seguridad en todas las respuestas.
- Página mínima de acceso, sin estilos, que canjea el código. La reemplaza GUI-04.
- Una única ruta de datos protegida, `GET /api/v1/meta` (versión), para comprobar el acceso de punta a punta.
- Pruebas que demuestran que el servidor no puede leer credenciales de ningún agente.

Fuera de este cambio: aplicación web, navegación y componentes (GUI-04); catálogo, máquina y backups (GUI-05 en adelante); sesiones, terminal y eventos (F4).

No hay cambios **BREAKING**: ningún comando existente cambia.

## Capabilities

### New Capabilities

- `gui-local-server`: arranque, exposición de red, acceso y rechazo de pedidos del servidor local de la interfaz visual.

### Modified Capabilities

Ninguna.

## Impact

- **Nuevo:** `cmd/active-stack/gui.go` e `internal/gui/server/`.
- **Fuera de los paquetes de la UI** (hay que aprobarlo, ver `design.md`): un caso `gui` en `cmd/active-stack/main.go` y los textos del comando en `internal/i18n/`.
- **Dependencias:** solo la biblioteca estándar de Go.
- **Entrega:** rama `ui02-gui-servidor-seguro-UI`, PR a `main-UI`. Nunca a `main`.
- **Governance:** alto. No se escribe código hasta aprobar estos artefactos.
