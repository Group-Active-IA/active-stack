# Propuesta M9: ciclo de vida de las sesiones

> **Estado (2026-12-04):** fases 1 y 2 **aprobadas e implementadas** (rutas `/sessions/stop`, `/sessions/forget` y `/chat/stop`, `/chat/forget`; `close` queda como alias; `startedAt` y `seq` por proyecto; la X detiene y luego olvida con confirmación). Fase 3 **aprobada e implementada en su parte necesaria** (ver «Resultado de la fase 3»). Fase 4 **aprobada solo para la terminal de Claude** (ver «Resultado de la fase 4»); el chat sigue efímero. Propuesta original `[revisar]`. **Governance ALTA**: toca el backend de sesiones y datos guardados en el equipo del usuario. **No se escribió código.** Cada fase se implementa solo cuando el responsable la apruebe. Lo no decidido lleva `(TBD)`.

## 1. Qué pasa hoy (verificado en el código)

| Hecho | Dónde |
|---|---|
| Las sesiones de terminal viven solo en memoria del servidor (`Manager.sessions`). Al cerrar la GUI, `Close()` mata todos los procesos y la lista se pierde. | `internal/gui/session/manager.go` (`Close`, `sessions`) |
| La lista se ordena por **ID**, no por orden de inicio: las pestañas no tienen un orden estable. | `manager.go`, `List` (`strings.Compare(a.ID, b.ID)`) |
| La **X** llama a `/api/v1/sessions/close`, que ejecuta `forget`: mata el proceso **y borra** el contenido guardado. No hay «detener» separado. | `http.go` (`POST /sessions/close`), `history_manager.go` (`forget`) |
| `Manager.Stop` existe pero no tiene endpoint y también quita la sesión de la memoria. | `manager.go` (`Stop`) |
| Una sesión terminada sigue en pantalla hasta cerrarla, y al cerrarla se **borra de inmediato** sin confirmar (la confirmación solo existe para las que están corriendo). | `web/src/screens/SesionesTerminal.tsx` (`pedirCierre`) |
| Los chats son otra estructura (`Manager.chats`) con su propio `close`; no se guardan. | `session/chat.go`, `chat_http.go` |
| Guardar contenido es **opt-in** por proyecto (`ContentStore`); sin eso no queda ningún registro de la sesión. | `session/content.go` |

**Consecuencia para quien usa la GUI:** cerrar una pestaña por error pierde todo; reiniciar la GUI pierde las sesiones; el orden de las pestañas puede cambiar; «Finalizada» y «Sesión anterior» no tienen salida clara.

## 2. Referencia profesional

La terminal de VS Code distingue **detener un proceso** de **recordar la terminal**: con la persistencia activa, al reiniciar «el contenido de la terminal se restaura y el proceso se relanza con su entorno original» (*process revive*), y esto se puede desactivar por configuración. Los PTY pertenecen a un **proceso aparte** (pty host), por eso sobreviven a recargar la ventana. Fuentes: [Terminal avanzada de VS Code](https://code.visualstudio.com/docs/terminal/advanced), [Persistent terminal sessions in VS Code](https://medium.com/@joaomoreno/8fc469ed6b41).

Lo que se traduce a Active Stack:
- **Relanzar** una sesión (revive) con su contexto es posible; **mantener vivo** el proceso al cerrar la GUI exigiría un anfitrión separado. **Eso queda fuera de alcance** (sería otra propuesta ALTA).
- La persistencia debe poder **desactivarse**.

No pude confirmar con fuentes oficiales la diferencia «kill» frente a «dispose» de VS Code, ni los flags de reanudación de Claude Code; lo de reanudar se apoya en la verificación previa de la guía (Claude 2.1.335: `--session-id` y `--resume`) y **se repite antes de implementar**.

## 3. Propuesta, por fases

Cada fase se puede aprobar, probar y revertir por separado. El orden reduce el riesgo: primero lo que no guarda nada nuevo.

### Fase 1: separar detener de olvidar y ordenar (backend, sin datos nuevos en disco)
- Campo `startedAt` en la sesión; `List` ordena por él.
- Endpoint `POST /api/v1/sessions/stop`: termina el proceso, **conserva** la sesión como detenida mientras la GUI siga abierta.
- `POST /sessions/forget`: lo que hoy hace `close` (matar y borrar contenido). **`/sessions/close` se mantiene** como alias de `forget` para no romper pruebas ni clientes.
- Equivalente para chats (`stop` aparte de `close`).
- **Riesgo:** bajo. No agrega almacenamiento. **Prueba:** unitarias de `Manager` (stop deja la sesión, forget la borra, `close` equivale a `forget`, orden estable) y de los endpoints.

### Fase 2: semántica de la X en la interfaz
- Activa: la X abre **«Detener»** (la sesión queda como «Detenida», con su historial a la vista).
- Detenida: la X abre **«Olvidar»** con confirmación (irreversible) y dice qué se borra.
- Nombre estable de la pestaña (ficha o agente + rama), no por posición. **Esto retira el número `· 2` que hoy depende del orden** y cambia las pruebas que lo usan.
- **Riesgo:** bajo (solo interfaz, sobre la fase 1). **Prueba:** web, por rol y nombre.

### Fase 3: recordar sesiones entre reinicios de la GUI (datos guardados) `[revisar]`
- Extender el registro `<id>.json` que ya crea `ContentStore` (`~/.active-stack/gui/session-history/<proyecto>/`) con `kind`, `status`, `startedAt`, `agentSessionId`, `title`.
- Al arrancar, todo registro «activo» que no esté en memoria pasa a «detenido» (*reconcile*). `Close()` marca «detenido» antes de matar.
- **Decisión de privacidad (D1):** hoy guardar es opt-in. Propuesta: **guardar solo metadatos** (id del agente, rama, ficha, fechas) siempre, y el **contenido** solo con la captura activa. Si no se aprueba, esta fase no se hace.
- **Riesgos:** escribir en el equipo del usuario; compatibilidad con registros existentes (campos nuevos opcionales, sin migración destructiva); registros huérfanos. **Pruebas:** lectura de registros viejos, reconcile, límite de tamaño, `forget` borra todo.

### Fase 4: reanudar `[revisar]`
- **Terminal Claude:** lanzar con `--session-id <uuid>` y reanudar con `--resume` (relanza el proceso, no lo mantiene). Claude indexa por carpeta de trabajo: reanudar desde otro directorio o worktree no encuentra la sesión.
- **Terminal Codex:** existe `codex resume`, pero el id no se puede fijar al lanzar; hay que descubrirlo `(TBD)`.
- **Chats:** requieren quitar `--no-session-persistence` y persistir transcripciones. Es una **decisión de privacidad aparte y se propone por separado** (no entra en M9).
- **Riesgo:** medio-alto, depende del comportamiento del agente. **Prueba:** spike manual con el binario real antes de escribir.

## 4. Lo que M9 no hace
- No mantiene procesos vivos al cerrar la GUI.
- No persiste conversaciones de chat (propuesta aparte).
- No toca `internal/backup`, `filemerge`, `pipeline`, `install` ni `uninstall`.
- No lee ni guarda credenciales de agentes.

## 5. Decisiones que necesito de vos

| | Decisión | Mi recomendación |
|---|---|---|
| D1 | ¿Guardar siempre los **metadatos** de la sesión (sin contenido)? | Sí, con opción de desactivar. |
| D2 | ¿Aprobar las fases 1 y 2 ya? | Sí: no guardan nada nuevo y resuelven el problema más visible. |
| D3 | ¿Aprobar la fase 3? | Después de D1. |
| D4 | ¿Fase 4 con spike previo? | Sí, y solo Claude primero. |
| D5 | ¿Proponer aparte la persistencia de chats? | Sí, más adelante. |

Hasta recibir D2, **no escribo código de M9**.

## 6. Resultado de la fase 3 (2026-12-04)

Al leer el código para implementarla apareció que **la premisa de D1 era parcialmente incorrecta**: `Manager.start` ya llama a `ContentStore.Record` siempre (`manager.go`), así que los **metadatos de cada sesión ya se guardan sin opt-in** en `~/.active-stack/gui/session-history/<proyecto>/<id>.json`. Solo el **contenido** (`.tty`) depende de la captura. Y al leerlos, todo registro se marca archivado y no corriendo (`readHistoryRecord`), de modo que el *reconcile* propuesto ya ocurre por construcción: tras reiniciar la GUI nada figura como activo.

Por eso la fase 3 se redujo a lo que de verdad faltaba, sin campos ni formatos nuevos:
- `startedAt` y `seq` ya se persisten en ese mismo registro (campos opcionales; los registros viejos siguen cargando).
- Al primer inicio de un proyecto en una ejecución nueva, `seq` **continúa después del mayor guardado**, para no repetir números con sesiones anteriores (prueba `TestSeqContinuesAfterRecordsFromEarlierRuns`).
- No se agregaron `status`, `title` ni `agentSessionId`: `status` no aporta (siempre es «detenida» al leer) y `agentSessionId` pertenece a la fase 4.

Queda como decisión del responsable (D1 revisada): hoy los metadatos se guardan siempre y no hay forma de desactivarlo salvo olvidar cada sesión. **(TBD)** si se quiere un interruptor.

## 7. Resultado de la fase 4 (2026-12-04): reanudar la terminal de Claude

**Spike con el binario real (Claude Code 2.1.335, `--print`):** `--session-id <uuid>` fija el id al lanzar; `--resume <uuid>` recuerda la conversación (devolvió el dato de la primera llamada), también desde una subcarpeta. El comportamiento en la terminal interactiva se cubre por la misma bandera pero **no se probó a mano** (TBD, verificación manual).

**Implementado.** Toda terminal de Claude se lanza con `--session-id` y el id queda en el registro (`agentSessionId`, no es una credencial). `POST /api/v1/sessions/resume` relanza `claude --resume <id>` (con el modelo guardado) **solo** si la sesión está detenida, es de Claude y tiene id válido, y la carpeta es la del proyecto o el worktree que esta aplicación creó para esa sesión. La pestaña vieja se reemplaza y conserva su número. No mantiene procesos vivos al cerrar la GUI. **Fuera de alcance:** Codex (el id no se puede fijar al lanzar, `codex resume` queda TBD) y el chat (persistir conversaciones es una decisión de privacidad aparte).
