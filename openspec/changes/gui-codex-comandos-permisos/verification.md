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
