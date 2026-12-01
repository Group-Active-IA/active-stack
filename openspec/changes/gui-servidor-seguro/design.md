# Design

## Context

No existe `internal/gui/` ni ningún servidor HTTP en el repo. Los comandos se despachan con un `switch` en `cmd/active-stack/main.go`; los textos viven en `internal/i18n/` con una prueba de paridad entre español e inglés. El release publica Windows, Linux amd64 y macOS. Motivo y alcance: `proposal.md`. Comportamiento exigido: `specs/gui-local-server/spec.md`.

Entran en juego tres atacantes: otro equipo de la red, una página web abierta en el navegador (incluida una servida en otro puerto local) y otro proceso o usuario de la misma máquina.

## Goals / Non-Goals

**Goals:**

- Un servidor que GUI-04 y GUI-05 puedan ampliar sin volver a decidir la seguridad: toda ruta nueva queda protegida por defecto.
- Controles probables sin navegador, con pedidos HTTP.

**Non-Goals:**

- Defender contra un proceso malicioso que ya corre con el mismo usuario: puede leer sus archivos sin pasar por el panel.
- TLS, varios usuarios, varias sesiones o volver a entrar sin reiniciar el comando.
- Página que explique cómo iniciar el servidor cuando está apagado: sin PWA no hay qué la sirva. La pérdida de conexión la trata GUI-04.
- Frontend, eventos, WebSocket y rutas de datos más allá de `meta`.

## Decisions

### 1. Biblioteca estándar y una sola cadena de controles

`net/http` sin framework. Los controles envuelven al enrutador completo, en este orden: cabeceras de seguridad, `Host`, procedencia (`Origin` y `Sec-Fetch-Site`), sesión. Las rutas públicas son una lista cerrada: `GET /`, su script y `POST /api/v1/auth/exchange`.

*Alternativa:* proteger ruta por ruta. Se descarta: una ruta nueva quedaría abierta por olvido.

### 2. Puerto

Predeterminado: **7420** (fuera de los rangos efímeros de Windows y Linux). Ante cualquier error al escuchar, se reserva un puerto libre con `127.0.0.1:0`, se ofrece y se sirve sobre ese mismo listener si la persona confirma; una entrada cerrada cuenta como «no». Así no hay carrera entre ofrecer y usar, ni se depende de códigos de error distintos por sistema.

*Alternativa:* puerto siempre aleatorio. Se descarta: la propuesta pide puerto fijo.

### 3. Código de acceso

32 bytes de `crypto/rand` en base64url, vencimiento a los **2 minutos**, comparación en tiempo constante y consumo atómico. La dirección es `http://127.0.0.1:<puerto>/#code=<código>`: el fragmento no llega al servidor ni a sus registros. La página lo canjea por `POST` y lo borra de la barra y del historial. Un intento fallido no invalida el código, para que otro proceso no pueda bloquear el acceso.

*Alternativa:* `GET /auth?code=…` con redirección, sin JavaScript. Se descarta: deja el código en el historial y no coincide con `POST /auth/exchange` de la propuesta.

### 4. Sesión y cookie

Token aleatorio en memoria, uno por proceso. Cookie `active_stack_gui_<puerto>`, `HttpOnly`, `SameSite=Strict`, `Path=/`, sin vencimiento. Sin `Secure`, porque se sirve por HTTP en la interfaz local y no todos los navegadores la aceptarían.

Las cookies no se separan por puerto y `SameSite` considera «mismo sitio» a dos puertos de `127.0.0.1`. Por eso `SameSite` solo no alcanza: `Origin` se compara completo, con puerto, y se rechaza `Sec-Fetch-Site` distinto de `same-origin` o `none`.

### 5. Prueba de que no lee credenciales

- **Estructural:** analiza el código de `internal/gui/server` y de `cmd/active-stack/gui*.go`. Cada uno admite una lista cerrada de paquetes y, para los que pueden salir del proceso, de funciones: el servidor no usa `os`, `os/exec` ni `syscall`, solo escucha con `net`, solo sirve con `net/http` y solo crea registros propios con `log`. `gui.go` usa `os` y `syscall` para la terminal y la interrupción, y de los demás archivos del comando solo `preferredLang`, `buildVersion` y `openBrowser`. `gui_browser.go` es el único que ejecuta un programa: una sola llamada a `exec.Command` con lo que devuelve `browserCommand`. Un archivo `gui*.go` sin reglas hace fallar la prueba.
- **De comportamiento:** carpeta de usuario temporal con credenciales señuelo, contra el servidor solo y contra el comando con su cableado real; se busca su contenido en las respuestas y en la salida.

La segunda sola no demuestra que no se lee; la primera sí quita el medio para hacerlo por descuido. No frena a quien modifique las listas a propósito. Quien agregue lectura de datos (GUI-05) tendrá que ampliarlas a la vista del revisor.

### 6. Reparto de responsabilidades

`internal/gui/server` recibe un listener, la versión y el idioma, y expone dirección de acceso y apagado. `cmd/active-stack/gui.go` lee flags, resuelve idioma y puerto, abre el navegador (`rundll32`, `open`, `xdg-open`), atiende la interrupción y escribe los mensajes. El servidor fija límites de tiempo de lectura, tamaño de cabeceras y de cuerpo.

### 7. Dos toques fuera de los paquetes de la UI

El caso `gui` en `main.go` y las claves en `internal/i18n/`. La sección 3 de las reglas pide PR aparte para cambios fuera de la UI, pero uno separado dejaría un comando sin implementación. **Decisión:** van en este PR, declarados en la plantilla.

*Alternativa:* dos PR, o textos propios dentro de `internal/gui/` (duplica el mecanismo de idiomas; el `main.go` habría que tocarlo igual).

## Ajustes surgidos al implementar

- `net/http` responde `OPTIONS *` por su cuenta, antes de la cadena de la decisión 1. Se activa `DisableGeneralOptionsHandler` para que ese pedido pase por los controles; `TestNoRequestSkipsTheChecks` lo cubre.
- Un pedido en forma absoluta reemplaza el `Host` con el de la dirección pedida: se rechaza con 403.
- La lista de rutas públicas se compara con la ruta tal como llegó (`EscapedPath`), que es la que separa el enrutador; con la ruta decodificada, una futura ruta con comodín podía abrirse sin sesión.
- El límite de cabeceras es de 1 MiB: las cookies de otros servidores locales llegan al panel y 64 KB no alcanzaban.
- El lanzador del navegador vive en `cmd/active-stack/gui_browser.go`, aparte del resto del comando.
- En el puerto 80 los navegadores omiten el puerto en `Host` y `Origin`: esa forma se acepta solo cuando el panel sirve en el 80.
- Los pedidos mal formados que `net/http` rechaza antes de procesarlos no llevan las cabeceras de seguridad y no contienen datos. Se acepta esa diferencia con la especificación.

## UI Mockups

- Design system revision: no existe todavía (GUI-04 lo crea).
- Decision: no (2026-11-30, Gianfranco pide omitir el mockup solo en este change; la política `system-and-mockups` de GUI-00 no cambia). La página de acceso es texto plano sin estilos y GUI-04 la reemplaza.

## Aprobación

2026-11-30, Gianfranco Canciani: aprobados la propuesta, la especificación, este diseño y las tareas, con puerto 7420, código de un solo uso con 2 minutos de vencimiento, los cambios de la decisión 7 en este PR y sin mockup. Autoriza empezar a programar. Falta la revisión de Giuliano en el PR.

## Risks / Trade-offs

- [El navegador envía la cookie a otro servidor local en otro puerto si la persona lo visita, y ese servidor puede usarla desde fuera del navegador] → Aceptado mientras el panel solo lea la versión; la sesión muere con el proceso. Alcanza a un servidor de otro usuario o aislado. **Resolver antes de las funciones de escritura (F2)**, por ejemplo con un segundo secreto en cabecera (hallazgo M2).
- [La dirección con el código queda en los argumentos del proceso que abre el navegador, visible en Linux para otros usuarios] → Un solo uso y 2 minutos. Si alguien lo canjea antes, la página de la persona muestra que no hay acceso, pero la terminal no avisa y quien lo canjeó conserva la sesión hasta Ctrl+C. **Resolver antes de F2** en equipos compartidos (hallazgo M3).
- [Cerrar el navegador obliga a reiniciar el comando] → Aceptado en esta versión; el mensaje de rechazo lo explica.
- [Abrir el navegador puede fallar en WSL, SSH o Termux] → La dirección siempre se muestra.
- [Windows podría perder el fragmento al abrir la dirección] → Comprobado en Windows 11 con Chrome: el fragmento se conserva (`verification.md`).

## Migration Plan

Comando nuevo, sin datos ni configuración que migrar. Para revertir, se revierte el merge en `main-UI`.
