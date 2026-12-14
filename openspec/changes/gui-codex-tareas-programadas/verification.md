# Evidencia inicial

La enumeración JSON del App Server 0.176.0-alpha.10 no contiene endpoints de automatizaciones, scheduling o cron. El gestor de sesiones de Active Stack expone el ciclo de cada chat y el perfil nativo seleccionado, sin registro de ocurrencias. La parte publicada de GUI-36 en el PR #177 presenta resultados de comandos. El perfil apto para ejecutar una tarea desatendida sigue pendiente de revisión e implementación.

Queda especificado un scheduler local con reloj inyectable. El resultado inicial fue el diseño revisable. La persistencia de tareas y la ejecución del producto siguen pendientes.

## Cobertura requerida antes de implementar

La especificación incluye casos verificables para selección y pérdida de confinamiento, hooks y permisos recordados, preguntas y aprobaciones, límite de 15 minutos, inicio único, solapamiento y recuperación tras reinicio. El reloj inyectable permite verificar vencimientos y el cambio de hora sin lanzar una ejecución de usuario. La implementación del planificador y la aprobación del perfil confinado siguen pendientes.


## Línea base del seguimiento tras #192

En `main-UI` `932ff7a` se regeneró el esquema experimental de Codex App Server 0.176.0-alpha.10. No enumera métodos de programación, automatización ni cron.

Se ejercitó un prototipo temporal de resolución civil en Go con `time.ZoneBounds` y datos IANA. Pasaron cuatro casos:

| Zona | Fecha y hora civil | Resultado |
|---|---|---|
| America/New_York | 2026-03-08 02:30 | Hora inexistente. Se omite. |
| America/New_York | 2026-11-01 01:30 | Dos instantes. Se acepta primero 05:30 UTC. |
| Australia/Lord_Howe | 2026-04-05 01:45 | Transición de 30 minutos. Se acepta primero 14:45 UTC del día anterior. |
| America/Argentina/Mendoza | 2026-12-11 09:30 | Un instante, 12:30 UTC. |

El prototipo verificó la política de calendario. La integración de la vista previa se comprobó luego sobre el código de producto. Las pruebas de reserva persistente y la aprobación del perfil siguen pendientes.

### Reserva de ocurrencias

En una base SQLite descartable se probó el contrato transaccional con dos conexiones que intentaron reservar la misma clave al mismo tiempo. Solo una reservó. Una ocurrencia distinta quedó bloqueada mientras la primera estuvo reservada. Tras reabrir la base, la primera pasó a incierta y ambas claves siguieron bloqueadas. Luego de resolver manualmente la primera, solo la nueva clave se pudo reservar. Este experimento verifica los estados y restricciones propuestos. La elección del almacenamiento de producto sigue abierta.

## Vista previa en la aplicación

Se verificó el flujo sobre `origin/main-UI` `93fdc87` con la vista previa aplicada. En un proyecto registrado, abrir **Sesiones → Calendario de Codex** y elegir `Diaria`, `2027-03-14`, `02:30` y `America/New_York`. Antes de esa fecha el resultado salta el hueco de cambio de hora y muestra `2027-03-15 02:30` local, equivalente a `2027-03-15T06:30:00Z`. Con `Una vez` la regla queda sin próxima ocurrencia.

- El cálculo puro se comprobó con reloj fijo para las tres frecuencias, primera fecha elegible, día semanal, hora pasada, hueco de una hora, salto de un día civil, hora duplicada, transición de media hora de Lord Howe y desplazamiento histórico con segundos. Si ya pasó el primer instante de una hora duplicada, la segunda aparición no se usa.
- El manejador valida la regla y exige el ID de un proyecto registrado. En el aplicativo compilado se observó HTTP 401 sin sesión, 404 con un proyecto desconocido y 400 con zona inválida. El directorio de prueba se mantuvo vacío luego de calcular la vista previa.
- Se probó el formulario de Sesiones con el proyecto activo y su reinicio al cambiar de proyecto. Un cambio de campo descarta el resultado anterior. Chrome a 1440 × 900 y 390 × 844 reprodujo los escenarios de resultado, sin ocurrencia y zona inválida, con capturas del resultado en ambos tamaños.
- Persistencia, reserva, historial operativo y ejecución de turnos quedan pendientes. El experimento SQLite previo mantiene su alcance de prototipo.

## Persistencia e historial · continuación sobre #196

Base de integración: `main-UI` en `d3187ab`. Se compiló la aplicación y se usó Chrome con un perfil de Active Stack y dos proyectos descartables. Se verificó el alta desde Sesiones → Calendario de Codex, la lectura del historial y el aviso de ejecución desatendida deshabilitada a 1440×900 y 390×844. El calendario no desbordó el ancho disponible y no hubo errores de JavaScript en la página.

En la API autenticada se verificó que un reintento del alta solo guarda una definición, que dos ediciones con la misma revisión generan una actualización y un conflicto, y que una tarea conserva su estado al editarla pausada y después de cancelarla. Un reinicio del proceso conservó la definición cancelada y su historial vacío. Un segundo proyecto no pudo consultar el historial del primero. Ambos directorios de proyecto siguieron vacíos. La ruta rechazó una acción de inicio de turno y la lista siguió indicando `unattendedEnabled: false`.

El alta guardada es una definición local. Al guardar, editar, pausar o cancelar se registra el estado de la tarea. El historial de ocurrencias mantiene los resultados que existan y no inventa ejecuciones para las tareas guardadas.

Las pruebas Go de sesión y servidor comprobaron la reserva única entre procesos, la conservación de claves terminales, el solapamiento omitido, el vencimiento sin arranque retroactivo y la aceptación de la primera aparición en un cambio de hora repetido. También cubrieron revisiones obsoletas, pausa de una tarea con ocurrencia activa, recuperación únicamente cuando el dueño anterior está confirmado como detenido y el historial persistido tras reabrir el archivo. El detector de carreras pasó en los casos de tareas programadas. Se compiló el binario de pruebas de sesión para Windows amd64.

Pasaron las 522 pruebas web, el chequeo de TypeScript, el build web, Go vet para GUI y CLI y OpenSpec estricto. La corrida completa de Go falló en `launchcontrol.TestAcquireSerializesProfile` al abrir `instance.lock`. El mismo fallo se reprodujo en `595bd11` y ese paquete está idéntico en esta rama. No se modificó el control de arranque del panel.

La aplicación aún no instala un autorizador de reserva ni procesa ocurrencias en segundo plano. Quedan pendientes la autenticación oficial en un perfil aislado y la verificación del confinamiento de producto antes de habilitar corridas.

### Evidencia de autenticación oficial

Codex App Server 0.177.0-alpha.2.1 completó un turno con autenticación oficial de ChatGPT y aislamiento aplicado en macOS. Se probó desde un perfil descartable con los controles de lectura, escritura, enlaces, red de herramientas y configuración heredada descritos en [GUI-36](../gui-codex-comandos-permisos/verification.md#turno-con-autenticación-oficial-y-perfil-aislado). Esta verificación usó App Server directamente. Sigue pendiente verificar el mismo contrato con el ejecutor de GUI-42 y los escenarios de autorización, intervención humana y reinicio. Las corridas desatendidas siguen deshabilitadas.

## Ciclo del ejecutor interno

Se usaron el almacenamiento persistente de GUI-42, un reloj controlado y un transporte de prueba sobre `main-UI` en `062b4a5`.

| Caso | Resultado observado |
|---|---|
| Autorización denegada o revocada antes del envío | La consigna no sale. La incidencia se registra para revisión y la tarea queda pausada. |
| Revocación durante el turno | Se solicita la interrupción y se verifica el cierre. La tarea queda pausada. |
| Pregunta o solicitud de aprobación | El turno se interrumpe y la tarea queda pausada para revisión. El transporte de prueba no responde ni concede permisos. |
| Inicio o cierre sin confirmación | La ocurrencia queda incierta y su clave no se vuelve a ejecutar. |
| Reinicio con ocurrencia reservada o en curso | La ocurrencia solo pasa a incierta cuando se confirma que el dueño anterior se detuvo. Reabrir los datos no vuelve a lanzar esa clave. |
| Límite de 15 minutos | El reloj de prueba venció el turno. Tras confirmar el cierre, la ocurrencia se registró como vencida. |

Las pruebas de sesión y servidor pasaron con el detector de carreras. También pasaron `go vet` para GUI y CLI, la compilación de las pruebas de sesión para Windows amd64 y OpenSpec en modo estricto.

Por separado, el App Server nativo en macOS con proveedor sintético devolvió `interrupted` al pedir intervención humana. El PR #200 documenta el turno autenticado que se verificó de forma interactiva. La API del panel mantiene `unattendedEnabled: false` y rechaza la acción `run`. Para habilitar corridas queda verificar el perfil desatendido con el transporte de producción.

### Contraste con el transporte de producción

El driver publicado para el chat interactivo solicita `readOnly` y `on-request`, y arranca App Server con el entorno del proceso después de filtrar un conjunto de variables. Sus pruebas de protocolo confirmaron la política de arranque y el rechazo de una sesión que declara una política incompatible. El ejecutor programado solo se construye con un transporte de prueba. El perfil de producción para GUI-42 sigue pendiente.

Una prueba directa con el arranque y la apertura de sesión del driver de producción abrió el App Server nativo de macOS con un `CODEX_HOME` descartable que declaraba un MCP sintético. Se omitió únicamente la comprobación de suscripción para prescindir de credenciales. El App Server confirmó la política interactiva y arrancó el MCP configurado, que creó el único marcador esperado. El arranque interactivo no satisface el aislamiento requerido por GUI-42.

En macOS, App Server 0.177.0-alpha.2.1 con un perfil descartable y proveedor sintético permitió las operaciones dentro del checkout y bloqueó lectura externa, escritura externa, acceso por enlace y conexión de la herramienta al listener. Al agregar un MCP sintético a la configuración del perfil, este sí arrancó pese al override `mcp_servers={}`. Este control confirma que un adaptador para GUI-42 necesita un perfil propio sin configuración heredada y una verificación del aislamiento antes del despacho. La API mantiene las corridas desatendidas deshabilitadas.

### Verificación del transporte aislado

El adaptador del ejecutor volvió a resolver el proyecto inmediatamente antes de entregar la consigna. Las pruebas verificaron que un cambio de checkout, una denegación del perfil o un proyecto desconocido impiden el despacho. Una pregunta o una aprobación interrumpe la sesión y deja la tarea en revisión.

En macOS arm64, el ejecutor abrió el App Server 0.177.0-alpha.2.1 con un perfil propio y realizó las comprobaciones de confinamiento. El perfil carecía de una cuenta dedicada y el arranque devolvió el error de suscripción antes de recibir la consigna. La tarea quedó pausada para revisión. Esta prueba no necesita la cuenta interactiva.

Con un proveedor sintético de loopback, la misma implementación completó un turno y envió exactamente una consigna autorizada. Las sondas permitieron lectura y escritura dentro del checkout, bloquearon lectura y escritura externas, lectura por un enlace simbólico y conexión de la herramienta al listener, y eliminaron las marcas de prueba. El proveedor no recibió el marcador de instrucciones del proyecto. Cuando se añadió una raíz al perfil después de abrir la sesión o durante la admisión, el transporte rechazó el arranque y el proveedor no recibió una solicitud adicional. Se comprobó el cierre del proceso y la eliminación del perfil temporal.

Pasaron las pruebas del driver, la sesión y el servidor con el detector de carreras, `go vet`, la compilación de las pruebas de sesión para Windows amd64 y OpenSpec estricto. La compilación en Windows no acredita el confinamiento en esa plataforma.

En la revisión de #202, una prueba nativa abrió un checkout bajo un HOME descartable con un MCP configurado en el perfil personal. El transporte abrió la sesión aislada y el MCP personal no se inició. Un archivo `.codex/config.toml` en un ancestro del proyecto distinto del HOME siguió bloqueando la apertura. El perfil sin cuenta se detuvo antes de crear las marcas de prueba en el checkout.

### Inicio de sesión del perfil dedicado

En macOS, App Server 0.177.0-alpha.2.1 devolvió la URL oficial para el perfil descartable. Se rechazó la apertura del navegador dos veces. El driver canceló cada solicitud y no entregó la consigna, incluso después de recibir las notificaciones de cancelación. La prueba de URL y la de identificadores también rechazan destinos y notificaciones de otra solicitud.

La prueba nativa completa requiere que una persona autorice el perfil descartable. Se puede ejecutar en macOS con `ACTIVE_STACK_TEST_ISOLATED_CODEX` apuntando al binario oficial y `ACTIVE_STACK_TEST_ISOLATED_BROWSER_LOGIN=1 go test -v -timeout 14m ./internal/gui/drivers/codex -run '^TestLiveIsolatedScheduledAuthenticatedTurn$'`. La prueba llama a `SignIn`, cuyo plazo de 10 minutos coincide con el de App Server. En intentos previos, dos corridas agotaron el antiguo plazo de cinco minutos y una tercera terminó a los 600 segundos. Ninguna inició un turno. Safari mostró un error de conexión al puerto local tras autorizar en uno de los intentos vencidos. La prueba usa un perfil nuevo, admite una consigna sintética al confirmarse la cuenta y solicita el cierre del perfil al terminar. La API de tareas mantiene `unattendedEnabled: false`. [Límite de App Server](https://github.com/openai/codex/blob/rust-v0.177.0-alpha.2.1/codex-rs/app-server/src/request_processors/account_processor.rs#L688-L741)

La suite de CI simula App Server para comprobar el login exitoso, el rechazo de una cuenta API, la cancelación y el vencimiento con reloj simulado. Un intento de `Start` sin sesión autenticada devuelve el error de suscripción y permite iniciar sesión después.

### Prueba nativa en Windows

Se ejecutó el App Server oficial 0.177.0-alpha.2.1 y 0.177.1 en Windows Server 2025, build 26100, con una cuenta y archivos descartables del runner, sin credenciales de Codex. Ambas versiones confirmaron el perfil nombrado, una sola raíz de proyecto, aprobación `never`, red deshabilitada en la política declarada y ausencia de MCP.

La primera lectura permitida falló con `native MXC is unavailable on this executor` en modo MXC. En modo elevado, la preparación del sandbox terminó con código 0 y la lectura falló con `elevated Windows sandbox requires effective :root read access`. El modo no elevado rechazó la prueba porque el token restringido no puede imponer las raíces de lectura separadas. Los tres resultados se reprodujeron en ambas versiones, con la política de acceso restringida al checkout. La lectura, escritura y denegación de red efectivas quedaron sin acreditar. No se inició ningún turno. [Ejecución de Windows](https://github.com/Group-Active-IA/active-stack/actions/runs/48849660267)
