# AGENTS.md — Active Stack (instalador del harness metodológico)

> Constitución operativa del proyecto. Versión **model-agnostic**.
> Espejo de `CLAUDE.md`: **si modificás uno, actualizás el otro.**
> Todo agente lee este archivo antes de cualquier acción no trivial.

---

## 0. Empezá acá

El trabajo activo es la **interfaz visual (GUI)** de Active Stack, en su **fase de mejoras** (rama `ui-mejoras-UI`, que sale de `main-UI`).

**Si alguien dice «continuar» (o pide seguir con las mejoras):** leé [docs/gui/Estado.md](docs/gui/Estado.md) y seguí lo que dice. No hay fichas ni hace falta decir un nombre. Ahí están las reglas de ejecución sin interrupciones, las preguntas iniciales (se hacen una sola vez, todas juntas), los goals en orden, el punto de reanudación y la verificación. Contrastá con `git` antes de dar algo por hecho. Si la rama actual no es `ui-mejoras-UI`, cambiá a ella (`git switch ui-mejoras-UI`) antes de empezar.

Qué se corrige y por qué: [informe unificado](docs/gui/informe-unificado-ui-2026-12-02.md) y [auditoría](docs/gui/auditoria-ui-2026-12-02.md). Contexto de la construcción original: [índice de la interfaz](docs/gui/index.md), [propuesta](docs/gui/propuesta.md) y [reglas para trabajar en la UI](docs/reglas-para-trabajar-en-la-ui.md).

Las pantallas se construyen con skills de diseño (Impeccable y emil-design-eng, instaladas por el agente en G0): ver «Skills de diseño» en `docs/gui/Estado.md`. El sistema de diseño aprobado (`design-system/`) manda sobre ellas.

Durante la fase de mejoras, `docs/gui/Estado.md` prevalece sobre las reglas de ramas y PR de la UI y sobre «NUNCA build después de cambios» (compilar para verificar está autorizado). No prevalece sobre la seguridad: lo governance ALTO sigue marcado `[revisar]`.

### Si el agente es Codex

- **Goal:** si existen `get_goal` y `create_goal`, usarlos. Con «continuar» en un chat nuevo, y una vez registradas las respuestas de la tanda inicial, consultar `get_goal`; si no hay objetivo activo, crear uno con el texto del goal actual de `docs/gui/Estado.md`. Esta línea deja autorizada esa creación. Si el chat ya tiene un objetivo activo, conservarlo. Sin esas herramientas, mostrar el bloque `/goal` listo para pegar como dice `Estado.md`.
- **Subagentes:** usar el mecanismo de subagentes de Codex, por área (Go y web), con las mismas reglas de `Estado.md`. Si no está disponible, trabajar por áreas en secuencia desde el orquestador.
- **Compactar:** recomendar `/compact` al cerrar cada goal, con el bloque de `Estado.md`.
- **Skills de diseño:** instalar Impeccable con `--providers=codex` (se invoca como `$impeccable init`). Su hook de diseño hay que aprobarlo en `/hooks`, y eso lo hace el usuario: anotarlo en «Validaciones para el usuario». Para `emil-design-eng` resolver el directorio de skills de Codex en vez de asumir `~/.claude/skills` `(TBD: verificar la ruta)`.
- **Memoria:** usar `mem_*` de Engram si está disponible.
- Este flujo se escribió pensando en Claude Code; con Codex no se probó. Lo que no encaje, anotarlo en «Bloqueos» y seguir.

El resto del trabajo sobre el instalador sigue las reglas generales de este archivo.

---

## 1. Stack y topología

- **Lenguaje**: Go 1.26.
- **TUI**: Bubbletea + Lipgloss.
- **Distribución**: binario único, cross-platform: Windows, macOS, Linux, WSL y Termux.
- **Entrypoint**: `cmd/active-stack/`.
- **Catálogo**: embebido en el binario vía `//go:embed` (`internal/catalog/harnesses.yaml`).

Qué es esto: un **instalador methodology-first**. Materializa el `MANUAL-METODOLOGICO.md`.
Un comando (`active-stack install`) instala y configura el sustrato (harnesses); un único
orquestador de fundación deja el proyecto listo para el ciclo OPSX
(`explore → propose → apply → verify → archive`).

**NO es** (fuera de scope, decisión firme, ver ARCHITECTURE.md §1):
GGA (code review en commit), themes/statusline/keybindings, persona como producto
de marketing, framing "supercharge any agent" ni relación con Gentleman.Dots.

### Estructura de paquetes

```
cmd/active-stack/        entrypoint CLI; headless/ expone el contrato JSON del instalador de Windows
internal/
  system/                detección de SO, arquitectura y dependencias
  catalog/               parseo del harnesses.yaml embebido
  model/                 tipos de dominio (harness, agente, modo)
  planner/               grafo de dependencias, orden y revisión
  agents/                adapters por agente (claude, codex, opencode, antigravity)
  harness/               instalación por tipo: skill, config, external, command, hooks, proxyreg, autosync
  install/ uninstall/    planes de instalación y retiro
  update/ selfupdate/    actualización de lo instalado y del binario
  filemerge/ jsonedit/   merge por markers y edición de JSON
  backup/                snapshot y restore de configs
  pipeline/              ejecución por etapas y rollback
  verify/                health checks
  memory/ memoryproxy/   memoria de equipo
  i18n/                  textos es/en
  tui/                   interfaz de terminal
assets/                  skills, comandos y configs embebidas
installer/windows/       instalador de Windows (WiX + WPF)
eval/ e2e/               evaluaciones y pruebas de extremo a extremo
```

---

## 2. Modelo de dominio (resumen)

Detalle real en `internal/model/harness.go`. Tipos clave:

- **`Harness`**: módulo instalable o configurable. Campos: `ID`, `Name`, `Type`,
  `Source`, `External`, `Toggles`, `InstallModes`, `DependsOn`, `Agents`.
  Métodos: `InMode(mode)`, `SupportsAgent(agent)`.
- **`HarnessType`**: cómo se materializa.
  - `skill`: `SKILL.md` y assets copiados al directorio de skills del agente.
  - `config`: texto o archivos incluidos en el binario que configuran el agente.
  - `external`: binario o servicio de terceros que instalamos y configuramos.
  - `command`: slash-command incluido en el binario.
- **`InstallMode`**: `lite`, `full`, `custom`. Un harness Lite lista `[lite, full]`;
  uno exclusivo de Full lista `[full]`; Custom matchea todos.
- **`Agent`**: `claude`, `opencode`, `gemini`, `codex`, `cursor`, `vscode`, `windsurf`, `antigravity`.
- **Catálogo**: `catalog.Load()` parsea y valida el YAML; un catálogo malformado es error
  de release. Métodos: `ByID`, `ForMode`, `ForAgent`.

**`sdd-orchestrator`** es de tipo `config` y se compone con toggles (`tdd`, `engram`,
`model-routing`, `delegation`, `governance`). En Claude es la skill `/sdd-orchestrator` más
un bloque universal en `CLAUDE.md`; en Codex Machine, la skill administrada
`$sdd-orchestrator` más un bloque en `AGENTS.md`. El modo compartido
`ConfigDeliveryManagedSkill` selecciona instalador, verify y retiro por cliente; no
intercambia paquetes entre Claude y Codex.

Los toggles **no se exponen en la TUI ni en la GUI**; los harnesses sí. Por eso las
capacidades opt-in se entregan como harness propio. `design-mockups` se inyecta como
sección `active-stack:design-mockups`, registrada en `sectionFragments` y reconocida por
`isOwnedSection` para que el orquestador no la purgue.

---

## 3. Reglas críticas NO negociables

Violarlas invalida el trabajo.

- **NUNCA pisar config del usuario sin backup** → snapshot vía `internal/backup` antes de escribir.
- **SIEMPRE inyectar con markers idempotentes** → `internal/filemerge`; reinstalar no duplica bloques.
- **NUNCA hardcodear paths de agente** → resolver vía el adapter (`internal/agents`).
- **Cerrá cada objetivo de implementación autorizado con commits, PR y merge a `main` una vez verificado.** La autorización del responsable para completar el objetivo incluye estos pasos, salvo que pida una entrega diferente. Verificá el estado del PR y la integración antes de cerrar. Fuera de un objetivo autorizado, pedí autorización antes de commitear. Usá *conventional commits* y omití atribución de coautoría a la IA.
  - **Excepción, interfaz visual:** el código de la UI se entrega con un PR a `main-UI` y **nunca se mergea a `main`**. Un agente nunca abre ni mergea el PR de `main-UI` a `main`. Los documentos de seguimiento (índice, `CHANGES.md`, fichas, reparto y reglas de la interfaz) sí se publican en `main`.
- **NUNCA meter en el repo lo que se saca** → GGA, theme, statusline, keybindings, persona-marketing y el framing "supercharge any agent" NO van. La persona puede sobrevivir solo como harness `config` opcional.
- **SIEMPRE limpiar leftovers `gentle-ai` / `gentle-stack` / `Gentleman.Dots`** al portar código.
- **NUNCA instalar "repos"** → se instalan **harnesses**, y cada uno sabe cómo se materializa.
- **NUNCA editar `harnesses.yaml` sin validar con `catalog.Load()`** → un catálogo inválido rompe el release.
- **NUNCA build después de cambios** salvo pedido explícito.
- **SIEMPRE marcar `(TBD)`** cuando una decisión no está tomada; nunca inventar.

---

## 4. Governance por dominio

| Nivel | Dominios | Comportamiento del agente |
|---|---|---|
| **ALTO** | `backup`, `filemerge`, `pipeline`, `install`, `uninstall` | Propone y espera review. Pueden **destruir config del usuario**. |
| **MEDIO** | `agents`, `harness/*` | Implementa con checkpoints. |
| **BAJO** | `catalog`, `model`, `tui` | Autonomía completa si los tests pasan. |

> No hay dominios CRÍTICO. El máximo es ALTO porque destruir la config del usuario es
> el peor daño posible del instalador.

---

## 5. Interfaz visual

El método completo está en las [reglas](docs/reglas-para-trabajar-en-la-ui.md). Lo esencial:

- La rama de integración es `main-UI`; cada cambio usa una rama `uiNN-descripcion-UI` y un PR con al menos una aprobación de otra persona.
- **No se escribe código de producto de la UI** hasta que se cierre la ficha [GUI-00](knowledge-base/entrega/GUI-00.md).
- Antes del primer cambio visual se define la política de sistema de diseño en GUI-00.
- **Sesiones y arneses:** cada arnés es un módulo independiente y desacoplado (registro, contrato, capas y reglas de calidad de interacción) según [arquitectura y calidad de la UI](docs/gui/arquitectura-y-calidad-ui.md). Se lee antes de implementar cualquier módulo de Sesiones. **Cada módulo se resuelve con una referencia profesional investigada y probada (VS Code u otra herramienta real), y se registra allí; no se improvisa.**

Reglas técnicas propuestas, a confirmar en GUI-00:

- **NUNCA leer, guardar ni reenviar credenciales de un agente** → el inicio de sesión ocurre dentro del agente oficial.
- El servidor local escucha solo en `127.0.0.1`, autentica cada pedido y valida `Origin` y `Host`. Tratalo como governance ALTO.
- Las pantallas no preguntan por nombres de agente ni de arnés: los datos salen del catálogo.
- Ningún dato se muestra sin una fuente real.

---

## 6. Mapa de navegación ("Necesito X → Leer Y")

| Necesito… | Leer / mirar |
|---|---|
| En qué ficha estamos en la interfaz | [docs/gui/index.md](docs/gui/index.md) |
| La propuesta de la interfaz | [docs/gui/propuesta.md](docs/gui/propuesta.md) |
| El blueprint del instalador (fuente de verdad) | `ARCHITECTURE.md` |
| La metodología (etapas, governance, flujo) | `../MANUAL-METODOLOGICO.md` |
| Roadmap vigente | [CHANGES.md](CHANGES.md) |
| Qué harnesses existen y de qué tipo | `internal/catalog/harnesses.yaml` |
| Los tipos de dominio | `internal/model/harness.go` |
| Configs incluidas en el binario | `assets/`, `internal/harness/config/assets/` |
| Estado real de los changes | CLI `openspec` (`openspec list`, `openspec status`) |
| Decisiones y trabajo ya cerrado | [docs/archive/](docs/archive/) |

---

## 7. Notas

- Trabajo en equipo y memoria compartida (fichas R-xx): solo si alguien nombra una ficha R-xx, las pruebas pendientes, o dice «soy <nombre>, quiero implementar lo mío» o «continuar» dentro de ese trabajo, seguí la [guía de implementación en equipo](docs/guia-implementacion-equipo.md). Quedan [pruebas pendientes](docs/pruebas-pendientes.md).
- En Claude, la coordinación SDD, la delegación y el model-routing se entregan con la skill `/sdd-orchestrator`. Este archivo no los duplica; ver `internal/harness/config/assets/` y `openspec/matriz-reglas-opsx.md`.
- `openspec/` se versiona en Git. Compartí la rama de propuesta con sus artefactos para revisión.
- Antes de crear una rama, consultá [CHANGES.md](CHANGES.md) y usá la ficha y la propuesta como fuente de alcance y criterios de aceptación.
- Trabajá cada ficha en una rama y, cuando haya trabajo simultáneo, en un worktree separado. Delegá encargos acotados con alcance, rutas y verificación definidos.
- Al cerrar cada ficha, verificá los criterios y registrá la evidencia. Con la autorización del responsable, commit, push, PR y fusión en la rama que corresponda tras los checks y revisiones.
- Guardá continuidad en Engram. Dejá rama, PR, SHA, pruebas, decisiones y próximo paso verificable.

---

## Adaptación para Claude Code

Estas reglas prevalecen sobre este archivo cuando el agente es Claude Code (`CLAUDE.md` es espejo de `AGENTS.md` salvo esta sección).

- **Objetivo (goal):** `get_goal` y `create_goal` no existen aquí. El goal se fija con el comando `/goal`, que solo puede escribir el usuario. Claude no puede ejecutarlo: muestra una sola vez, en una línea, el texto del goal actual de `docs/gui/Estado.md` listo para pegar, y sigue trabajando.
- **Delegación:** usar la herramienta Agent para los subagentes (Go y web por separado). Trabajos pequeños y acotados pueden hacerse directamente en el orquestador.
- **Memoria:** usar las herramientas `mem_*` de Engram al cerrar un goal o antes de compactar.
- **Compactar:** al cerrar cada goal, sobrescribir el «Punto de reanudación» de `Estado.md`, commitear y recomendar `/compact`. Después de compactar, «continuar» retoma desde `Estado.md`.
- **Fuera de alcance de Claude:** probar con teléfono y mando físico, aprobar su propio PR y mergear a `main-UI` o `main`.
