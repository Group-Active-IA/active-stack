# Paridad de la interfaz: Claude Code, Codex y OpenCode

Fecha: 2026-12-14. Estado: **borrador sin aprobar**. Contrasta las PR 208 a 211 con la documentación y el código oficial de OpenCode 1.18.32 y con `main-UI` (`36579ff9`).

## Objetivo

La interfaz ofrece tres agentes (Claude Code, Codex y OpenCode) y se usa igual con los tres. Cuando un agente no puede hacer algo, la pantalla lo dice; no promete una protección o un dato que no tiene.

## Cómo se comprobó

- **Reproducido:** sondeos de `opencode acp` contra un modelo falso en `127.0.0.1`, con perfil aislado.
- **Fuente:** leído en `anomalyco/opencode`, etiqueta `v1.18.32`, o en nuestro código.
- **Sin comprobar:** inferencia o dato que todavía falta verificar.

No se probó con un modelo real, ni en el panel, ni con configuración administrada.

## 1. Fallas que ya están en `main-UI`

No dependen de ninguna PR nueva. Van primero.

| # | Falla | Evidencia |
|---|---|---|
| A1 | El chat de OpenCode ofrece «Pedir permiso para editar» y «Solo leer», pero con la configuración por defecto OpenCode no consulta nada: edita y ejecuta igual. | Reproducido |
| A2 | El agente `sdd-orchestrator` que escribe **nuestro instalador** declara `edit` y `bash` en `true` (`internal/harness/config/primary_agent.go`). Con ese agente no pregunta aunque se fuerce `ask`. | Reproducido |
| A3 | Si un subagente pide permiso, ACP descarta el pedido y el turno queda colgado. | Reproducido |
| A4 | Crear un archivo nuevo se rechaza: OpenCode manda `oldText: ""` y nuestro driver exige `null` (`internal/gui/drivers/acp/protocol.go`). | Reproducido (el mensaje) y fuente (el rechazo) |

## 2. Veredicto por PR

| PR | Qué es | Veredicto |
|---|---|---|
| 208 | Paridad del chat | **No aprobar como está.** La parte de permisos no se sostiene. |
| 209 | Comando de Fundación | Se puede aprobar. «Abrir en chat» sigue sin funcionar hasta que el chat acepte «/». |
| 210 | `active-delivery` en OpenCode (a `main`) | Pedir cambios. |
| 211 | Terminal, configuración y máquina | Pedir cambios; va después de la 208. |
| 207 | Retirar el Calendario de Codex | **No la revisé a fondo** (solo descripción y archivos). Toca `SesionesTerminal.tsx` y `session/manager.go`: conviene integrarla antes que las demás. |

### PR 208: cambios pedidos

1. **Permisos (decisión 7).** `OPENCODE_PERMISSION` no alcanza: un permiso por agente en el proyecto lo anula, y también un `"*": "allow"` en la configuración global (reproducido). En su lugar, pasar por `OPENCODE_CONFIG_CONTENT` un agente primario propio, de nombre único por arranque, con `"*": "ask"` y `task: deny`, como `default_agent`, sin ofrecer otros modos en ese nivel. En el sondeo ese agente preguntó aun con `allow` en global y proyecto.
2. **Lecturas y reglas de la persona.** Las reglas del agente se aplican después de las de la persona: un `read: allow` nuestro puede levantar su `deny`, y también la consulta por defecto de archivos `.env`. Copiar sus `deny` y la lista de secretos que usa Claude (ver `drivers/claude/deny.go`). Sin comprobar: verificarlo antes de implementar.
3. **«/» ejecuta comandos sin permiso.** Un comando o skill con ``!`cmd` `` corre el shell sin preguntar, incluso si el texto viene en los argumentos (reproducido). Rechazar ``!` `` en los argumentos y marcar o filtrar los comandos del proyecto que lo usen.
4. **Límite del `ask` en bash.** En Windows, `"x" > r.txt` escribió sin preguntar (reproducido). La pantalla no puede prometer que todo comando pide permiso.
5. **«En esta sesión» (decisión 5).** `allow_always` vale para todo el proceso, incluidas sesiones nuevas, y en ediciones cubre cualquier archivo (reproducido). Responder siempre `allow_once`; si se quiere recordar, que lo haga el driver con el comando exacto.
6. **Comandos.** `/compact` funciona pero no se anuncia, así que la decisión 4 lo rechazaría. `/undo` y `/redo` no existen por ACP.
7. **Esfuerzo.** ACP lo informa en modelos con variantes (fuente; el modelo falso no tiene variantes). Sacarlo de «fuera de alcance» tras verificarlo con un modelo real.
8. **Versión.** La v2 ignora `OPENCODE_PERMISSION` según el issue 36990 (sin comprobar). Si la versión no está verificada, no ofrecer «pedir permiso».
9. **Retomar chats.** El cuelgue de la propuesta no se reprodujo: `session/load` respondió, incluso tras matar el proceso con un permiso pendiente. Puede depender de cargar con otra carpeta.

### PR 210: cambios pedidos

1. OpenCode carga **un solo** archivo global: `~/.config/opencode/AGENTS.md` y, si no existe, `~/.claude/CLAUDE.md`. Crear el primero oculta el segundo (fuente). Detectarlo y avisar, o conservar ese contenido.
2. En un proyecto se busca `AGENTS.md` en el árbol, no `.opencode/AGENTS.md` (fuente). Esto responde la tarea 1.2.

### PR 211: cambios pedidos

Salen de la auditoría contra la fuente; no los reproduje.

1. «Una sola conversación nueva» no prueba identidad: un chat del panel también crea una. Crear la conversación antes y abrir con `--session`.
2. `auth list` no ve las claves puestas en `opencode.json`: informar «desconocido», nunca «sin proveedor».
3. `session list` mezcla worktrees y corta en 100: filtrar por carpeta y avisar el tope.

## 3. Cómo se logra «igual para los tres»

### 3.1 Solo tres agentes en la interfaz

Quitar Gemini CLI, Cursor, VS Code, Windsurf y Antigravity de `providers/machine.go`, `providers/terminal_programs.go` y `providers/foundation.go`. **Decisión propuesta:** solo la interfaz; el instalador y el catálogo no cambian. `(TBD: confirmar)`

### 3.2 La pantalla decide por capacidades

Hoy `ChatAgente.tsx`, `SesionesTerminal.tsx` y otras preguntan `agente === "claude"` o `"codex"` en más de veinte lugares, contra la regla del proyecto. Cada uno pasa a ser una capacidad que informa el driver. Sin esto, cada función nueva vuelve a separar a los agentes.

### 3.3 Matriz objetivo

| Función | Claude hoy | Codex hoy | OpenCode hoy | Meta para OpenCode |
|---|---|---|---|---|
| Modelo y esfuerzo | Sí | Sí | No | Sí |
| Permisos honestos | Modos propios | Modos propios | **No** | «Preguntar» y «Solo leer» reales, con sus límites a la vista |
| Actividad en vivo | Sí | Sí | No | Sí |
| Adjuntos | Sí | Imágenes y texto de PDF | No | Imágenes y texto de PDF |
| Retomar | Sí | Sí | No | Sí |
| Lista de tareas | Sí | No en el inspector | No | Sí |
| Uso y costo | Sí | Sí | No | Contexto y costo |
| Cupo de cuenta | Sí, opcional | Sí | No | Se informa que no hay fuente |
| Preguntas del agente | Sí | Sí | No | Depende del transporte (3.4) |
| Terminal: retomar | Sí | No | No | Sí |

Las columnas de Claude y Codex salen de las capacidades declaradas y de las condiciones de la web; no las probé una por una.

### 3.4 Decidir el transporte antes de construir la 208

`opencode serve` expone por HTTP sesiones hijas, permisos, preguntas y revertir, que por ACP faltan o fallan. **Recomendación:** una prueba acotada que responda tres preguntas con el mismo modelo falso: ¿llegan los permisos de subagentes?, ¿se puede forzar `ask` sin que el proyecto lo anule?, ¿cómo se autentica el servidor local? Si las tres dan bien, se usa `serve`; si no, ACP con `task: deny`.

## 4. Orden propuesto

1. **Ahora, en `main-UI`:** A1 a A4. Como mínimo, dejar de ofrecer «Pedir permiso» y «Solo leer» en OpenCode hasta que sean reales.
2. Prueba de transporte (3.4).
3. Contrato de capacidades y recorte a tres agentes (3.1 a 3.3).
4. PR 208 corregida.
5. PR 211 corregida.

La 209 puede entrar ya. La 210 va por su cuenta a `main`.

## Gobierno

Permisos y ejecución de comandos son dominio **crítico**: ningún código sin aprobación explícita.
