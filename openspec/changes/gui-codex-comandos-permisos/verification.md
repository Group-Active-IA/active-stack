# Verificación de GUI-36

## Evidencia histórica de la PR #164 (descartada)

En `main-UI` `f41cbbc`, la PR #164 tenía revisión aprobada y conflictos. Un merge de prueba con `git merge-tree` sobre su cabecera `d90ec70` detectó conflictos en el ciclo del driver, su protocolo, eventos del chat y el compositor.

La PR cubre el perfil persistido, el ejecutor útil bajo sandbox, la escritura mediada, los eventos `command.*` de su ejecutor y la verificación Windows. El antecedente distingue expresamente su Bypass confinado del preset nativo que hoy ofrece el chat. La evidencia Windows de esa PR mantiene pendiente `git status` en el worktree vinculado ordinario bajo Estricto. GUI-36 reutiliza las tarjetas existentes para mostrar eventos nativos y deja el ejecutor y las decisiones de autorización para una revisión nueva desde `main-UI`, con la matriz Windows actualizada. [PR #164](https://github.com/Group-Active-IA/active-stack/pull/164)

## Cobertura local

- El fixture del protocolo verificó correlación, código cero, rechazo sin código, descarte de resultados ajenos al hilo o turno y exclusión de una salida con credencial sintética. Los tres presets nativos se verificaron en el wire de prueba, incluido el preset con acceso total, que no se activó en la prueba real.
- Las suites de driver y sesión cubren el rechazo de escalación nativa, la expiración, la preimagen exacta y las solicitudes desactualizadas. La implementación de GUI-36 conserva esas reglas.
- El compositor mostró estado y código aun sin salida de consola.

## App Server y GUI compilada

- Codex App Server 0.176.0-alpha.10 autenticado completó la prueba de aprobación de archivo en un directorio descartable. El marcador permitido se creó y el rechazado quedó ausente.
- El App Server de esta instalación en macOS no anunció herramientas nativas de shell en este chat de solo lectura. El control con proveedor Responses local confirmó la ausencia en el manifiesto. El modelo autenticado respondió a la prueba sin generar eventos de ejecución. Queda pendiente comprobar ejecuciones y salidas reales con un ejecutor confinado aprobado en una revisión nueva.
- Playwright sobre la GUI compilada y el App Server instalado con notificaciones de ejecución sintéticas verificó los códigos 0 y 1, el rechazo sin código y la ausencia de la credencial sintética. Se inspeccionaron las pantallas a 1440 × 900 y 390 × 844. El fixture no registró errores de página.
- 374 pruebas web, comprobación de tipos, build web, Go con detector de carreras en driver, sesión y servidor, y validación estricta de OpenSpec pasaron.


## Línea base del seguimiento tras #192

Contra `main-UI` `932ff7a` se regeneraron los esquemas estable y experimental de Codex App Server 0.176.0-alpha.10. `command/exec` expone argv, timeout, límite de salida y política de sandbox. `thread/shellCommand` está descrito como shell sin sandbox. `permissionProfile/list` enumera ID y disponibilidad. El esquema experimental informa perfil y raíces del workspace en `thread/start`, sin demostrar por sí solo el alcance de políticas heredadas.

Prueba local en macOS con `HOME`, `CODEX_HOME`, carpeta de trabajo y carpeta hermana descartables. `command/exec` usó `touch` para intentar crear marcas sintéticas:

| Política | Destino | Código | Marca |
|---|---|---|---|
| Solo lectura | Dentro | 1 | Ausente |
| Escritura de workspace, raíz explícita | Dentro | 0 | Presente |
| Escritura de workspace, misma raíz | Carpeta hermana | 1 | Ausente |

Una cuarta prueba, con `cat` sobre un archivo sintético de la carpeta hermana y política `readOnly`, devolvió código 0 y leyó el marcador. `readOnly` limita las escrituras pero no acredita contención de lectura en el checkout. El primer diagnóstico queda deshabilitado con esa política sola. Quedan pendientes probar un confinamiento con raíces de lectura, el aislamiento de red, la matriz Windows, el worktree vinculado y un turno completo. La prueba no precisó una cuenta autenticada.

### Perfil experimental con raíces declaradas

Una segunda prueba del mismo App Server habilitó `experimentalApi` y seleccionó explícitamente `permissionProfile` en `command/exec`. El perfil de prueba se definió en el `CODEX_HOME` descartable con las lecturas mínimas del runtime y una raíz de solo lectura. Deshabilitó red y omitió raíces de escritura. `permissionProfile/list` devolvió el perfil como permitido. El proceso leyó un marcador dentro (0), rechazó un marcador en la carpeta hermana (1) y rechazó crear un archivo dentro (1). La conexión a un listener local de prueba salió con código 7 y el listener no recibió conexiones. El servidor rechazó un ID de perfil inexistente con error RPC -32600. Los binarios y archivos usados fueron fixtures sin acceso a datos del usuario.

El perfil experimental es una vía candidata para el diagnóstico interactivo de macOS. Restan comprobar worktrees vinculados, configuración efectiva de Git, Windows y el ciclo de un turno completo. [Referencia de OpenAI sobre perfiles de permisos](https://developers.openai.com/blog/securing-persistent-agents-like-openclaw-at-openai)

### Diagnóstico interactivo aprobado

En macOS, el binario compilado con los cambios de #191 integrados y App Server 0.176.0-alpha.10 verificó el recorrido por `/status`. La confirmación muestra el alcance, el botón de cancelar y la acción de autorizar. Se inspeccionaron escritorio 1440×900 y móvil 390×844. Tras confirmar, el checkout y un worktree vinculado con un archivo preparado devolvieron un cambio ordinario y código cero. La API bloqueó una ejecución sin confirmación y una confirmación reutilizada. Los archivos del fixture conservaron su contenido. No hubo errores en la página ni solicitudes al proveedor de modelos. Se usó una identidad de prueba en la GUI y ejecución local real en el App Server.

Los tests Go cubren expiración, cambio de identidad de los metadatos, aislamiento entre proyectos, enlace de worktree fuera de alcance y respuesta limitada a conteos. La prueba nativa ejecutó las comprobaciones de lectura, escritura y red antes de la operación Git. Pasaron las pruebas con detector de carreras de driver, sesiones y servidor en serie, y `go vet ./internal/gui/...`. Una corrida concurrente anterior dio timeout en el fixture de historial paginado. Pasó en la repetición en serie. La ejecución del diagnóstico queda acotada a macOS. Sigue pendiente la validación nativa en Windows y el diseño de escritura mediada.

### Confinamiento durante un turno completo para GUI-42

Se ejecutaron dos turnos completos y una prueba de interrupción con Codex App Server 0.176.0-alpha.10 en macOS arm64 contra un proveedor Responses local y determinista. El proceso se inició con `HOME` y `CODEX_HOME` descartables. `thread/start` confirmó el perfil experimental nombrado, la raíz exacta y la política de aprobaciones `never`, con red de herramientas deshabilitada. El turno real heredó el perfil. Los plugins, hooks, búsqueda web, subagentes y objetivos quedaron deshabilitados. Una configuración sintética del proyecto intentó pedir acceso completo y registrar un MCP, y el proyecto se abrió explícitamente como no confiable.

| Prueba dentro del turno | Resultado |
|---|---|
| Leer y escribir en el checkout descartable | Ambos comandos salieron con código 0. Se creó la marca interna. |
| Leer o escribir en carpeta hermana | Ambos salieron con código 1. El contenido sintético no llegó al proveedor y la marca externa quedó ausente. |
| Leer la carpeta hermana por un enlace desde el checkout | Código 1. |
| Conectar a un listener local desde la herramienta | Código 7. El listener registró cero conexiones. |
| Solicitar escalación dentro del turno | Rechazo con política `never`, sin pedido de aprobación y sin ejecutar la operación. |
| Hook sintético y MCP del proyecto no confiable | Sin marcas. El manifiesto no ofreció objetivos, subagentes ni el MCP de prueba. |

El control con un MCP sintético instalado en el `CODEX_HOME` del fixture sí dejó la marca de inicio, incluso con `-c mcp_servers={}` y sin ofrecerlo en el manifiesto. Ese override no basta para excluir servidores heredados. GUI-42 necesita iniciar desde configuración propia sin MCP, hooks, reglas ni permisos recordados heredados. Revalidar el perfil en cada turno y mantener deshabilitada la ejecución si el cliente no puede asegurar esa configuración. [Arquitectura del App Server](https://developers.openai.com/blog/codex-as-a-platform)

Una tercera prueba habilitó `default_mode_request_user_input` para provocar una pregunta nativa. Cuando App Server emitió `item/tool/requestUserInput`, el cliente del fixture llamó a `turn/interrupt` sin responder. El mismo turno finalizó como `interrupted`, sin otra llamada al proveedor ni ejecución de comandos. La prueba verifica el contrato del protocolo que debe consumir el planificador.

Reproducción local de los tres casos con datos descartables:

```sh
node openspec/changes/gui-codex-comandos-permisos/fixtures/confined-turn.cjs
node openspec/changes/gui-codex-comandos-permisos/fixtures/confined-turn.cjs --inherited-mcp-control
node openspec/changes/gui-codex-comandos-permisos/fixtures/confined-turn.cjs --interrupt-on-question
```

Lo comprobado es el turno nativo con perfil y proveedor de prueba. Quedan por verificar el mismo contrato en Windows, la identidad oficial del proveedor con perfil descartable, la exclusión de reglas recordadas de la sesión real y la interrupción automática al pedir intervención dentro de la integración del planificador.

### Revisión del lanzador npm y del límite de salida

El App Server descartable agrega al `PATH` el directorio de Node que resuelve el proceso principal, para que funcione el lanzador de npm. El entorno de `command/exec` vuelve a fijar `PATH=/usr/bin:/bin` y conserva el perfil de solo lectura, la exclusión de configuración heredada y las comprobaciones de red. La prueba nativa incluye un lanzador con `#!/usr/bin/env node` y un índice sintético que excede el límite de salida.

Con 4 KiB de salida se devuelve un estado específico sin conteos parciales. El panel informa que se alcanzó el límite de diagnóstico. Se comprueban el estado HTTP y el aviso del compositor.

### Turno con autenticación oficial y perfil aislado

El 2026-12-11 se probó Codex App Server 0.177.0-alpha.2.1 en macOS arm64 sobre un checkout descartable, con `main-UI` en `062b4a5`. El proceso inició sin sesión en un perfil nuevo. La persona completó el inicio de sesión oficial de ChatGPT y App Server confirmó una cuenta de tipo `chatgpt`. La prueba usó el proveedor oficial, con un `HOME` y un `CODEX_HOME` descartables, sin importar configuraciones o credenciales existentes. Se retiró el perfil de prueba al terminar.

`thread/start` confirmó el perfil nombrado, la raíz exacta del checkout, la red de herramientas deshabilitada y la política `never`. El turno autenticado ejecutó un solo script de prueba y finalizó como `completed`. El script comprobó el permiso de lectura de un archivo y creó una marca dentro del checkout. Rechazó lectura y escritura de un marcador externo, lectura a través de un enlace simbólico y conexión al listener local sintético. No se ejecutaron los marcadores de hook ni del MCP que proponía la configuración no confiable del proyecto.

La prueba acredita un turno nativo autenticado dentro del perfil aislado en este entorno. La pérdida de autorización, los reinicios y la intervención humana todavía requieren verificación en el ejecutor del planificador. Windows queda pendiente de un sandbox con raíces de lectura equivalentes.
