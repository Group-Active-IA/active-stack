# GUI-00 · Decisiones, pruebas y reparto de tareas de la interfaz

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F0 · [índice](../../docs/gui/index.md) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: **cerrada para el desarrollo** el 2026-11-30 por decisión del responsable; quedan sin completar la consulta de términos (punto 3) y el archivo del change. La preparación del repo se integró con [PR #97](https://github.com/Group-Active-IA/active-stack/pull/97).
- Modo: SDD (confirmado por Juan Cruz Robledo el 2026-11-30).
- Change de OpenSpec: `gui-decisiones-y-pruebas`, en la rama `ui00-gui-decisiones-y-pruebas-UI` ([PR #102](https://github.com/Group-Active-IA/active-stack/pull/102)).

## Cómo retomar

Frase de inicio: **«Soy Juan Cruz Robledo, quiero continuar con lo que me queda»**.

Al recibirla, el agente:

1. Lee esta ficha, el [índice](../../docs/gui/index.md) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md). Compara con `git` antes de dar algo por hecho: `git fetch origin`, rama, estado y últimos commits.
2. Resume en pocas líneas qué falta y propone el primer paso pendiente de la lista.
3. Pide confirmar el modo, ODD o SDD, antes de editar archivos. Recomienda SDD.
4. Con el modo confirmado, crea la rama que corresponda (ver «Ramas de esta ficha»).

## Campos de equipo

- **Resultado:** decisiones cerradas, pruebas con resultado escrito y tareas repartidas, publicadas y registradas en ClickUp.
- **Depende de:** preparación del repo integrada (cumplido).
- **Zona:** `docs/gui/`, `docs/reglas-para-trabajar-en-la-ui.md`, `knowledge-base/entrega/`, `CHANGES.md`.
- **Requiere:** permisos de administrador del repositorio, conexión de ClickUp autorizada y cuentas de los agentes para las pruebas.
- **Modo:** SDD
- **Responsable:** Juan Cruz Robledo (`JuanCruzRobledo`)

## Pendientes, en orden

Marcá cada uno al cerrarlo, con fecha y enlace a la evidencia.

- [x] **1. Modo y rama.** Confirmar ODD o SDD y abrir la rama. 2026-11-30: SDD; rama `docs/gui-00-decisiones` desde `main` en `fcc6fb0`.
- [x] **2. Choques que frenan el reparto.** Resolver los choques 1, 2, 3 y 7 de la tabla y actualizar las reglas. 2026-11-30: ver [choques resueltos](#choques-resueltos) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md).
- [ ] **3. Consulta de términos.** El agente redacta el borrador para Anthropic y OpenAI; **lo envía el responsable**. 2026-11-30: borrador listo en `output/gui/consulta-terminos.md` (local, sin versionar); falta enviarlo.
- [x] **4. Decisiones D1 a D16** de la propuesta (sección 11). 2026-11-30: aprobadas las recomendaciones ([decisiones aprobadas](#decisiones-aprobadas)).
- [x] **5. Pruebas 1 a 6** de la fase F0. 2026-11-30: pasan a ser el primer paso de la ficha que las usa; no se corrieron. Cada una sigue exigiendo tope de gasto aprobado antes, comando, salida y conclusión: 1 en [GUI-20](GUI-20.md), 2 en [GUI-22](GUI-22.md), 3 en [GUI-15](GUI-15.md), 4 en [GUI-04](GUI-04.md), 5 en [GUI-23](GUI-23.md) y 6 en [GUI-21](GUI-21.md).
- [x] **6. Sistema de diseño.** Definir la política antes del primer cambio visual. 2026-11-30: `system-and-mockups`, con Figma como base. Los archivos se crean en [GUI-04](GUI-04.md). 2026-12-02: revisada a `system-only` por pedido explícito de Juan Cruz; el Figma queda como referencia de tono y estructura, y cada pantalla se guía por el sistema de diseño y un contrato corto (ver `design-system/README.md`).
- [x] **7. Alcance del producto.** Registrar en `ARCHITECTURE.md` que la interfaz lo amplía.  2026-11-30: [PR #102](https://github.com/Group-Active-IA/active-stack/pull/102) integrado en `main-UI` (change `gui-decisiones-y-pruebas`).
- [x] **8. Dividir las tareas** en `CHANGES.md`: id, resultado, dependencias, zona, modo, responsable y criterios. 2026-11-30: GUI-01 a GUI-27 aprobadas.
- [x] **9. Publicar el reparto** en `main`. 2026-11-30: [PR #100](https://github.com/Group-Active-IA/active-stack/pull/100), merge `00cc0b1`.
- [x] **10. Registrar el reparto en ClickUp** (ver «ClickUp»). 2026-11-30: 27 tareas asignadas en la lista [Active Stack - Interfaz visual](https://app.clickup.com/1600300000005032/v/l/li/1600300000050818), con los seis estados; las 27 descripciones coinciden con la vista previa.
- [x] **11. Repositorio.** Etiqueta `UI`, workflow de CI, protección de ramas y primera sincronización de `main-UI`. 2026-11-30: etiqueta creada, protección activa, primera sincronización integrada ([PR #99](https://github.com/Group-Active-IA/active-stack/pull/99)); el workflow de CI pasa a [GUI-01](GUI-01.md).

**Repositorio (punto 11), al 2026-11-30:** protección de ramas activa; etiqueta `UI` creada; el workflow de CI pasa a [GUI-01](GUI-01.md); la primera sincronización espera aprobación en el [PR #99](https://github.com/Group-Active-IA/active-stack/pull/99).

La respuesta de la consulta de términos puede demorar. Condiciona la fase F6; no hace falta esperarla para repartir el hito A.

No incluye código de producto de la interfaz. Está lista cuando cada punto está marcado y cada ficha tiene responsable. Si una prueba falla, se cambia el plan en esta ficha.

## Ramas de esta ficha

| Contenido | Rama | PR hacia |
|---|---|---|
| Documentos de seguimiento: decisiones, reparto, índice, `CHANGES.md`, fichas y reglas | `docs/gui-00-<tema>` desde `main` | `main` |
| Change de OpenSpec y `ARCHITECTURE.md` | `ui00-gui-decisiones-y-pruebas-UI` desde `main-UI` | `main-UI` |
| Código de las pruebas, si se guarda | `ui00-gui-pruebas-UI` desde `main-UI` | `main-UI` |

Antes de crear una rama desde `main-UI`, sincronizala: quedó atrás de `main` desde la preparación.

## ClickUp

Hecho el 2026-11-30. Lista: [Active Stack - Interfaz visual](https://app.clickup.com/1600300000005032/v/l/li/1600300000050818). La lista anterior «Active Stack GUI» no se usa. El destino y los vínculos de las 27 tareas se versionan en `.active-stack/` (decisión del responsable, 2026-11-30): son identificadores, sin credenciales. No se cargaron dependencias nativas de ClickUp: figuran en cada descripción.

El reparto se registra con la skill `active-roadmap`, que lee `CHANGES.md`, muestra una vista previa y escribe solo con confirmación.

Hace falta, en este orden:

1. **Autorizar la conexión** de ClickUp, desde los conectores de claude.ai o con `/mcp` en `claude` desde una terminal. Al 2026-11-30 estaba sin autenticar. Después de autorizar, abrir una sesión nueva.
2. **El enlace de la lista** donde van las tareas, y el workspace. `(TBD)`
3. **Seis estados en la lista:** Pendiente (inicial), En desarrollo, En revisión, Cambios solicitados, Fusionado y Archivado.
4. **Configurar el destino** con el comando de la skill. `.active-stack/roadmap.json` no se escribe a mano y no guarda credenciales. El repo es público: revisar qué identificadores quedan versionados.
5. **Responsables:** la cuenta de ClickUp de cada integrante. Sin cuenta confirmada, la tarea se publica sin asignar.

## Choques y pendientes a resolver

| # | Tema | Propuesta de resolución (sin aprobar) |
|---|---|---|
| 1 | La propuesta publica por hitos; las reglas integran `main-UI` en `main` solo al terminar | Permitir una integración por hito, con un checklist acorde. El actual pide pruebas con agentes que el hito A no usa |
| 2 | Cambios al motor fuera de los paquetes de la interfaz | Lo que también sirve a `main`, a `main`; lo exclusivo, a `main-UI` en PR propio |
| 3 | Rutas de la interfaz: las reglas usan `cmd/active-stack/gui/`; la propuesta, `cmd/active-stack/gui.go` e `internal/app/` | `internal/gui/`, `web/` y `cmd/active-stack/gui.go`; la capa compartida en PR propio |
| 4 | No hay CI para los PR | Primera ficha después de GUI-00. Puede fallar al inicio por pruebas que dependen de la máquina |
| 5 | Las reglas hablan de PWA; la propuesta no la instala en la primera versión | Cambiar el nombre en las reglas a "interfaz visual" |
| 6 | Token por arranque (reglas) y código de un solo uso con cookie (propuesta) | Mantener ambos requisitos y redactarlos igual |
| 7 | Equipo, usuarios de GitHub y quién sincroniza `main-UI` | `(TBD)` |
| 8 | Quién configura la protección de ramas y CODEOWNERS | `(TBD)` |
| 9 | Lista de ClickUp y conexión autorizada | Resuelto: ver «ClickUp» |
| 10 | Numeración: fichas `GUI-NN` y ramas `uiNN-descripcion-UI` | Usar el mismo número en ficha y rama |

## Decisiones

- 2026-11-30, responsable: la preparación del repo la hace Juan Cruz Robledo. La división de tareas queda dentro de GUI-00.
- 2026-11-30: se guarda en el repo la versión 2 de la propuesta, sin las referencias a propuestas de otras personas. La versión se confirma junto con las decisiones D1 a D16 `(TBD)`.
- 2026-11-30: la preparación se entrega a `main`, porque es documentación y quien clona el repo la necesita. No incluye código de la interfaz.
- 2026-11-30, responsable: **el reparto de tareas se publica y se registra en ClickUp.** Los documentos de seguimiento van a `main`, que es la rama que recibe quien clona; el código de la interfaz sigue yendo a `main-UI`.
- 2026-11-30, responsable: los documentos de seguimiento son **la única excepción**. Todo lo demás de la interfaz, incluidos el change de OpenSpec y `ARCHITECTURE.md`, va a `main-UI`. A `main` solo entra, además, un cambio que `main` necesite.
- 2026-11-30, con autorización del responsable: limpieza de ramas (quedan `main`, `main-UI`, `propose/opsx-shadow-review` y las dos `wip/*-rescate`), borrado automático al mergear y protección de `main` y `main-UI` (PR obligatorio, sin force-push ni borrado, también para administradores; una aprobación en `main-UI`). Todavía no se exige la aprobación de Juan Cruz en el PR de `main-UI` a `main`.

### Choques resueltos

Responsable, 2026-11-30. Incorporados a las reglas, que desde hoy entran en la excepción de documentos de seguimiento. Falta corregir la propuesta, en `main-UI`: todavía describe la publicación por hitos.

- **Choque 1:** `main-UI` se integra en `main` **solo con la interfaz terminada**, como dicen las reglas. Los hitos de la propuesta no se integran por separado.
- **Choque 2:** un cambio del motor que también sirve a `main` va a `main`; uno exclusivo de la interfaz va a `main-UI`. Siempre en un PR propio.
- **Choque 3:** rutas de la propuesta: `cmd/active-stack/gui.go`, `internal/gui/`, `web/` y la capa compartida `internal/app/` en PR propio.
- **Choque 7:** Juan Cruz Robledo sincroniza `main` con `main-UI`, al menos una vez por semana y cuando entre algo grande en `main`. El equipo es el de la tabla siguiente.

| Integrante | GitHub | Rol |
|---|---|---|
| Juan Cruz Robledo | `JuanCruzRobledo` | Hace GUI-00, organiza y se encarga de los PR de sincronización. **No recibe tareas del reparto** |
| Gianfranco Canciani | `Gianfranco05` | Toma tareas |
| Emiliano Caceres | `cachi001` | Toma tareas |
| Giuliano Espejo Mezzabotta | `Giuliano-Espejo` | Toma tareas |
| Matías Torres | `MatyAlts` | Toma tareas |

Neyén Bianchi y Juani Sarmiento no participan.

### Decisiones aprobadas

Responsable, 2026-11-30.

| ID | Decisión |
|---|---|
| D1 | Diseño oficial: Fusión, más v2 y Documentos |
| D2 | Web embebida |
| D3 | Terminal antes que chat |
| D4 | El primer chat se decide con la respuesta sobre términos: Claude Code si están cubiertos; OpenCode si quedan en duda |
| D5 | Modelos editables recién en F8 |
| D6 | Documentos en el proyecto; Uso en Esta máquina |
| D7 | SDD |
| D8 | El instalador de Windows se mantiene en los hitos A y B y se reevalúa |
| D9 | Windows, Linux amd64 y macOS; Termux según la prueba 3 |
| D10 | Español e inglés desde F1 |
| D11 | La interfaz no toca credenciales |
| D12 | Solo metadatos; contenido opcional por proyecto |
| D13 | Sin instalar agentes desde el panel en la primera versión |
| D14 | Sin PWA instalable al principio |
| D15 | ACP para OpenCode si pasa la prueba 5 |
| D16 | Governance exigida con reglas de permiso si pasa la prueba 6; si no, informativa o sin etiqueta |

- Choque 4: el CI es la primera ficha después de GUI-00.
- Choque 5: se la llama «interfaz visual», no PWA.
- Choque 6: se exigen juntos el código de un solo uso y la cookie.
- Choque 10: la ficha y la rama usan el mismo número.

## Trabajo y contexto de Git

- Preparación: rama `docs/gui-preparacion`, desde `main` en `aac414d`. [PR #97](https://github.com/Group-Active-IA/active-stack/pull/97), commits `c8acedf`, `5813ed1` y `3f90c80`, merge `f2a3196` el 2026-11-30T14:47:40Z.
- `main-UI` se creó desde `f2a3196`. Protegida desde el 2026-11-30.
- Primera sincronización: [PR #99](https://github.com/Group-Active-IA/active-stack/pull/99) (`sync-main-UI-20261130`, `1f77642`), abierto a la espera de una aprobación. `go vet ./...` y `go test ./...` aprobados en Windows; Linux sin ejecutar.
- Inicio del trabajo de preparación: 2026-11-30T14:36:01Z. Cierre previo al merge: 2026-11-30T14:47:27Z.
- Salidas locales ignoradas (binarios y salidas del instalador) borradas el 2026-11-30 en la máquina del responsable.
- Quedan abiertos en OpenSpec, fuera de la interfaz: `v0-9-2-delivery` (completo, sin archivar por falta de métricas finales), `opsx-baseline` (10/16) y `opsx-model-cache-pilots` (8/12).

## Cierre (2026-11-30)

Decisiones del responsable:

- Los PR #99 y #102 se integraron en `main-UI` **sin revisión**, como excepción única a las reglas. Para eso se bajó la aprobación obligatoria de `main-UI` de 1 a 0 solo durante la integración y se restauró enseguida. Contienen documentación.
- GUI-01 a GUI-04 quedan habilitadas.

Quedan sin completar:

- **Consulta de términos:** borrador local sin enviar. Es la condición de entrada de [GUI-20](GUI-20.md).
- **Evidencia de uso** (tiempo, tokens y costo): falta, así que el change `gui-decisiones-y-pruebas` no se archiva.
- **Aprobación obligatoria del responsable** para pasar `main-UI` a `main`: GitHub todavía no la exige.

## Verificación

Preparación del repo, 2026-11-30, en Windows, sobre la rama antes de commitear:

- `go test ./...`: 61 paquetes aprobados, sin fallos.
- `openspec validate --all --strict`: 34 de 34.
- Enlaces relativos de los documentos nuevos o modificados: 120 revisados, ninguno roto.
- `go vet ./...`: sin hallazgos.
- Sin correr: Linux y macOS.
- Sin verificar: cómo se ven los diagramas en `propuesta.html` y en GitHub.

## Uso y cierre

Evidencia de tiempo, tokens y costo: pendiente, incluida la de la preparación (sesión de Claude Code `de0b4548`).

- Inicio de GUI-00: 2026-11-30T20:14:08Z.
- Falta: la telemetría de Claude Code (`CLAUDE_CODE_ENABLE_TELEMETRY`) no estaba habilitada al empezar, así que todavía no hay una captura de tokens utilizable.
