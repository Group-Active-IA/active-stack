# GUI-00 · Decisiones, pruebas y reparto de tareas de la interfaz

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F0 · [índice](../../docs/gui/index.md) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: ficha actual, sin empezar. La preparación del repo se integró con [PR #97](https://github.com/Group-Active-IA/active-stack/pull/97).
- Modo: `(TBD)`. Recomendado SDD (decisión D7).
- Change de OpenSpec sugerido: `gui-decisiones-y-pruebas`, todavía sin crear.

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
- **Modo:** `(TBD)`
- **Responsable:** Juan Cruz Robledo (`JuanCruzRobledo`)

## Pendientes, en orden

Marcá cada uno al cerrarlo, con fecha y enlace a la evidencia.

- [ ] **1. Modo y rama.** Confirmar ODD o SDD y abrir la rama.
- [ ] **2. Choques que frenan el reparto.** Resolver los choques 1, 2, 3 y 7 de la tabla y actualizar las reglas.
- [ ] **3. Consulta de términos.** El agente redacta el borrador para Anthropic y OpenAI; **lo envía el responsable**.
- [ ] **4. Decisiones D1 a D16** de la propuesta (sección 11).
- [ ] **5. Pruebas 1 a 6** de la fase F0, cada una con tope de gasto aprobado antes, comando, salida y conclusión.
- [ ] **6. Sistema de diseño.** Definir la política antes del primer cambio visual.
- [ ] **7. Alcance del producto.** Registrar en `ARCHITECTURE.md` que la interfaz lo amplía.
- [ ] **8. Dividir las tareas** en `CHANGES.md`: id, resultado, dependencias, zona, modo, responsable y criterios.
- [ ] **9. Publicar el reparto** en `main`.
- [ ] **10. Registrar el reparto en ClickUp** (ver «ClickUp»).
- [ ] **11. Repositorio.** Etiqueta `UI`, workflow de CI, protección de ramas y primera sincronización de `main-UI`.

La respuesta de la consulta de términos puede demorar. Condiciona la fase F6; no hace falta esperarla para repartir el hito A.

No incluye código de producto de la interfaz. Está lista cuando cada punto está marcado y cada ficha tiene responsable. Si una prueba falla, se cambia el plan en esta ficha.

## Ramas de esta ficha

| Contenido | Rama | PR hacia |
|---|---|---|
| Documentos de seguimiento: decisiones, reparto, índice, `CHANGES.md` y fichas | `docs/gui-00-<tema>` desde `main` | `main` |
| Código de las pruebas, si se guarda | `ui00-gui-pruebas-UI` desde `main-UI` | `main-UI` |

Antes de crear una rama desde `main-UI`, sincronizala: quedó atrás de `main` desde la preparación.

## ClickUp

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
| 9 | Lista de ClickUp y conexión autorizada | `(TBD)` |
| 10 | Numeración: fichas `GUI-NN` y ramas `uiNN-descripcion-UI` | Usar el mismo número en ficha y rama |

## Decisiones

- 2026-11-30, responsable: la preparación del repo la hace Juan Cruz Robledo. La división de tareas queda dentro de GUI-00.
- 2026-11-30: se guarda en el repo la versión 2 de la propuesta, sin las referencias a propuestas de otras personas. La versión se confirma junto con las decisiones D1 a D16 `(TBD)`.
- 2026-11-30: la preparación se entrega a `main`, porque es documentación y quien clona el repo la necesita. No incluye código de la interfaz.
- 2026-11-30, responsable: **el reparto de tareas se publica y se registra en ClickUp.** Los documentos de seguimiento van a `main`, que es la rama que recibe quien clona; el código de la interfaz sigue yendo a `main-UI`.

## Trabajo y contexto de Git

- Preparación: rama `docs/gui-preparacion`, desde `main` en `aac414d`. [PR #97](https://github.com/Group-Active-IA/active-stack/pull/97), commits `c8acedf`, `5813ed1` y `3f90c80`, merge `f2a3196` el 2026-11-30T14:47:40Z.
- `main-UI` se creó desde `f2a3196`. Sin protección configurada.
- Inicio del trabajo de preparación: 2026-11-30T14:36:01Z. Cierre previo al merge: 2026-11-30T14:47:27Z.
- Salidas locales ignoradas (binarios y salidas del instalador) borradas el 2026-11-30 en la máquina del responsable.
- Quedan abiertos en OpenSpec, fuera de la interfaz: `v0-9-2-delivery` (completo, sin archivar por falta de métricas finales), `opsx-baseline` (10/16) y `opsx-model-cache-pilots` (8/12).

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
