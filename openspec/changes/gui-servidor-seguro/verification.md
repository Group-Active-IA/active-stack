# Verificación

2026-11-30 (hora local). Rama `ui02-gui-servidor-seguro-UI` sobre `main-UI` en `b2e49f8`; verificación hecha antes del commit. Windows 11 y WSL2 Ubuntu (kernel 6.6.87.2), Go 1.26.2.

Las pruebas corrieron con `HOME`, `USERPROFILE`, `LOCALAPPDATA` y `APPDATA` en una carpeta temporal. El binario instalado y `installation.json` quedaron sin cambios (SHA256 antes y después).

## Pruebas automáticas

Resultados del código con los arreglos de la revisión.

| Comando | Sistema | Resultado |
|---|---|---|
| `go test ./... -count=1` | Windows | 62 paquetes bien, sin fallos (nota 1) |
| `go test ./internal/gui/... -count=20` | Windows | Bien |
| `go test ./cmd/active-stack/ -run 'TestGUI\|TestBrowser' -count=10` | Windows | Bien |
| `go vet ./...` | Windows, y `GOOS=linux`, `GOOS=darwin` | Sin hallazgos |
| `go test ./...` compilado con `GOOS=linux` y ejecutado en WSL | Linux | 58 paquetes bien, 4 con fallos que también ocurren en la base (nota 2) |
| `go test ./cmd/active-stack/ -run 'TestGUI\|TestBrowser' -count=3` y `./internal/gui/... -count=3` | Linux | Bien |
| `openspec validate gui-servidor-seguro --strict` | Windows | Válido |
| `openspec validate --all --strict` | Windows | 36 de 36 |
| `gofmt -l` sobre los archivos nuevos | Windows | Sin diferencias |

1. `TestHookPreRead` (gancho de memoria, no tocado por este change) falló por su límite de tiempo en una corrida completa anterior a los arreglos; después pasó repetida y en la corrida final. Es intermitente bajo carga.
2. Fallan `cmd/active-stack`, `cmd/active-stack/headless`, `eval/baseline/fixture` e `internal/install`: 26 pruebas. Se comparó por nombre con una copia de `origin/main-UI` sin este change: ninguna falla solo en la rama. La copia no era un repositorio Git y tuvo fallos adicionales. La causa no se investigó; WSL no tiene Go instalado y los fuentes estaban en `/mnt/c`. Le sirve a GUI-01.

Prueba de las pruebas: sobre una copia se rompieron a propósito 21 controles, entre ellos las variantes de la revisión (leer con `syscall`, ejecutar un programa, usar un lector de otro archivo, enviar por red, registrar los secretos, aflojar la CSP). En los 21 casos falló alguna prueba. Por separado, `TestGUIServesNoAgentCredentials` detectó sola una lectura de credenciales agregada al cableado del comando.

## Binario real

Antes de los arreglos de la revisión:

| Comprobación | Resultado |
|---|---|
| Windows: `active-stack gui` abre el navegador predeterminado (Chrome) | La página canjeó el código: un canje posterior dio 401 y había una conexión de `chrome` al puerto. El fragmento no se pierde con `rundll32` |
| Windows: `netstat` | Única escucha en `127.0.0.1:7420`; la conexión por la IP de red fue rechazada |
| Windows: segunda instancia con la entrada cerrada | Avisa el motivo, ofrece otro puerto y termina con 1 |
| Navegador integrado (Chromium): apertura con `--no-open` | «Conectado»; la dirección queda sin fragmento; `document.cookie` vacío; `meta` 200; segundo canje 401 |
| Página en `127.0.0.1:7999` pidiendo `meta` (`fetch` y `script`) | Bloqueados, sin datos |
| Navegación desde esa página a `meta`, con la cookie válida | 403 del servidor |
| Navegación directa a `meta` | 200 |
| Linux: sin `xdg-open` | Avisa, conserva la dirección y sigue sirviendo |
| Linux: cabecera de la cookie | `Path=/; HttpOnly; SameSite=Strict` |
| Linux: `SIGINT` | Termina con 0, avisa y libera el puerto |

Repetido con los arreglos (Windows, navegador integrado):

| Comprobación | Resultado |
|---|---|
| Apertura con `--no-open` | «Conectado»; dirección sin fragmento; `document.cookie` vacío; `meta` 200; segundo canje 401 |
| `POST /api/v1/auth%2Fexchange` sin cookie | 401 |
| Forma absoluta con `Host` ajeno (`curl`) | 403 |
| 200 KB de cookies ajenas (`curl`) | 200 |

No se repitieron la apertura del navegador predeterminado (el lanzador cambió de archivo, sin cambios en su código), la página en otro puerto ni el binario en Linux.

## Criterios de la ficha GUI-02

| Criterio | Evidencia |
|---|---|
| Escucha solo en `127.0.0.1`; si el puerto está ocupado, avisa y ofrece otro | `TestListenBindsOnlyLoopback`, `TestNewRejectsNonLoopbackListener`, `TestGUIBusyPortAccepted`, `TestGUIBusyPortNotAccepted`; `netstat` y segunda instancia |
| Código de un solo uso canjeado por cookie `HttpOnly` y `SameSite` estricto | `TestExchangeDeliversTheSessionCookie`, `TestCodeWorksOnce`, `TestCodeExpires`, `TestWrongCodeDoesNotBurnTheCode`, `TestSimultaneousExchangesYieldOneSession`; navegador real |
| Rechaza pedidos sin acceso o con `Host` u `Origin` ajenos | `TestEverythingElseNeedsASession`, `TestWildcardRouteStaysProtected`, `TestHostCheck`, `TestRejectsAbsoluteForm`, `TestOriginCheck`, `TestWritesRequireOrigin`, `TestFetchSiteCheck`, `TestNoRequestSkipsTheChecks`; página en otro puerto |
| Una prueba demuestra que no lee credenciales de ningún agente | `TestServerCannotReadFiles`, `TestCommandCannotReadFiles`, `TestBrowserLauncherRunsOneProgram`, `TestFileAccessIsDetected`, `TestNoResponseContainsAgentCredentials`, `TestGUIServesNoAgentCredentials` |

La prueba estructural cierra, con listas de paquetes y funciones permitidas, lo que usan `internal/gui/server`, `gui.go` y `gui_browser.go`; desde otros archivos del comando solo admite `preferredLang`, `buildVersion` y `openBrowser`. No cubre lo que hacen `preferredLang` (lee `~/.active-stack/config.json`, que no es una credencial) y `buildVersion`, ni lo que `main()` ejecuta antes de despachar: de eso se ocupa la prueba de punta a punta con señuelos. Es una barrera contra cambios por descuido y obliga a ampliar las listas a la vista del revisor; no frena a quien las modifique a propósito.

## Revisión independiente de seguridad

2026-11-30. Un subagente sin el contexto del autor revisó el diff sin commitear, con pruebas de concepto y mutaciones sobre una copia y la carpeta de usuario aislada. Los archivos del repo quedaron iguales (SHA256 de los 27 antes y después). Sin hallazgos bloqueantes y sin forma de saltear los controles con las rutas actuales. «Repetido» indica que el autor reprodujo el hallazgo en otra copia.

| Id | Severidad | Hallazgo | Comprobación | Arreglo | Estado |
|---|---|---|---|---|---|
| A1 | Alta | La prueba de «no lee credenciales» no impide que `gui.go` lea con `syscall`, `os/exec` o una función de otro archivo de `package main`. Tampoco cubre que el servidor transmita por `net` o por el cliente de `net/http` | Repetido (`syscall` y función de otro archivo). El resto, según la revisión | Listas de funciones permitidas, `openBrowser` en `gui_browser.go` con su propia prueba y una prueba de punta a punta con señuelos en el comando | Corregido |
| M1 | Media | Una ruta protegida futura con comodín quedaría abierta sin sesión: `POST /api/v1/auth%2Fexchange` coincide con la lista pública. Hoy no es explotable | Repetido: 200 sin cookie con una ruta de prueba; 401 con el arreglo | Comparar `r.URL.EscapedPath()`, con su prueba | Corregido |
| M2 | Media (bloquea F2) | La cookie robada por otro puerto local funciona fuera del navegador | Reutilización según la revisión; envío por el navegador, razonado | Propuesto: segundo secreto en cabecera para `/api/*` | Abierto: resolver antes de F2 |
| M3 | Media (bloquea F2 en equipos compartidos) | Quien lea el código en los argumentos del proceso puede canjearlo antes; la terminal no avisa | Falta de aviso confirmada en el código; lectura por otro usuario, razonada | Propuesto: avisar en la terminal al canjear y revocar la sesión si el código consumido vuelve a llegar | Abierto: resolver antes de F2 |
| M4 | Media | Hay pruebas que pasan con su control roto: secreto vacío en el canje, secretos registrados con `log`, CSP aflojada, script, límites del servidor, métodos por `Origin` | Repetido (secreto vacío y `log`). El resto, según la revisión | Casos nuevos para cada mutación; `log` limitado a `New` y sin `print` | Corregido, salvo quitar el candado de `access`, que sin `-race` puede no detectarse |
| B1 | Baja | Cookies de otros servidores locales que superen unos 64 KB dejan el panel respondiendo 431 | Repetido con 80 KB | `MaxHeaderBytes` de 1 MiB, más de lo que Chrome guarda para un host; no hace falta cambiar mensajes | Corregido |
| B2 | Baja | En Windows y macOS, un proceso que escuche en todas las interfaces podría no provocar el aviso de puerto ocupado | Sin confirmar | Probarlo; si se confirma, comprobar la conexión antes de escuchar | Abierto, sin confirmar |
| I1 | Informativa | Un pedido en forma absoluta con `Host` ajeno recibe 200; un navegador no lo envía así | Repetido | Rechazar `r.URL.Host != ""` | Corregido |
| I2 | Informativa | Respuestas 400, 417, 501 y 431 de `net/http` sin cabeceras de seguridad | Repetido el 431 | Ninguno: ya está en «Diferencias con la especificación» | Anotado |
| I3 | Informativa | Sin límite de conexiones ni `WriteTimeout`; 3000 ociosas en Windows no bloquearon un pedido legítimo | Según la revisión | Ninguno por ahora | Anotado |
| I4 | Informativa | El historial del navegador podría conservar la dirección con el código, que ya está usado o vence | Sin comprobar | Verificarlo o corregir `design.md` | Anotado |
| I5 | Informativa | `rundll32` se busca en el `PATH`; uno plantado en la carpeta actual no se ejecuta | Según la revisión | Opcional: ruta absoluta de System32 | Anotado |
| I6 | Informativa | El canje acepta `CODE` y texto posterior al JSON, sin impacto | Según la revisión | Ninguno | Anotado |

Además: el único flujo de GitHub Actions es `release.yml` y no corre pruebas, así que ninguna de estas se ejecuta sola en el PR.

## Repaso de seguridad del autor

Anterior a la revisión independiente.

| Hallazgo | Estado |
|---|---|
| `net/http` respondía `OPTIONS *` por su cuenta, sin controles ni cabeceras | Corregido (`DisableGeneralOptionsHandler`), con prueba que falló antes |
| Otro servidor local que la persona visite recibe la cookie y, desde fuera del navegador, puede usarla mientras dure la sesión | Abierto, riesgo aceptado en `design.md`. Resolverlo antes de agregar escrituras (F2) |
| Las rutas `GET` no deben modificar nada: un navegador sin `Sec-Fetch-Site` las pide desde otro puerto sin `Origin` | Regla para GUI-05 en adelante |
| Un futuro WebSocket es un `GET`: deberá exigir `Origin` | Regla para GUI-16 |
| Los errores internos del servidor no se registran en ningún lado | Aceptado en esta versión |

## Diferencias con la especificación

- Los pedidos mal formados que `net/http` rechaza antes de procesarlos (por ejemplo, cabeceras demasiado grandes) no llevan las cabeceras de seguridad. No contienen datos.
- En el puerto 80 se aceptan `Host` y `Origin` sin puerto, porque los navegadores lo omiten.

## Sin verificar

- Detector de carreras (`-race`): no hay compilador de C en Windows ni Go en WSL.
- Las pruebas no corren solas en el PR: ningún flujo de GitHub las ejecuta.
- Firefox y Safari.
- macOS en ejecución (solo `go vet`).
- `Ctrl+C` en una consola real de Windows (la interrupción está probada en unitarias y con `SIGINT` en Linux).
- Ataques entre usuarios de la misma máquina, acceso desde otro equipo y el caso B2.
