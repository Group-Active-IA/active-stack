# GUI-00 · Decisiones, pruebas y reparto de tareas de la interfaz

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F0 · [índice](../../docs/gui/index.md) · [CHANGES.md](../../CHANGES.md)
- Estado: ficha actual, sin empezar. La preparación del repo se integró con [PR #97](https://github.com/Group-Active-IA/active-stack/pull/97).
- Modo: `(TBD)`. Recomendado SDD (decisión D7).
- Change de OpenSpec sugerido: `gui-decisiones-y-pruebas`, todavía sin crear.

## Campos de equipo

- **Resultado:** decisiones cerradas, pruebas con resultado escrito y tareas repartidas.
- **Depende de:** preparación del repo integrada.
- **Zona:** `docs/gui/`, `docs/reglas-para-trabajar-en-la-ui.md`, `knowledge-base/entrega/`, `CHANGES.md`.
- **Requiere:** permisos de administrador del repositorio, acceso a ClickUp y cuentas de los agentes para las pruebas.
- **Modo:** `(TBD)`
- **Responsable:** Juan Cruz Robledo (`JuanCruzRobledo`)

## Alcance y aceptación

1. Confirmar o corregir las decisiones D1 a D16 de la propuesta (sección 11).
2. Resolver los choques y pendientes de abajo y actualizar las reglas.
3. Consultar por escrito a Anthropic y OpenAI los términos de uso.
4. Correr las seis pruebas de la fase F0, con tope de gasto aprobado antes de cada una.
5. Definir la política de sistema de diseño antes del primer cambio visual.
6. Registrar en `ARCHITECTURE.md` que la interfaz amplía el alcance del producto.
7. **Dividir las tareas:** fichas con resultado, dependencias, zona, modo, responsable y criterios, en `CHANGES.md`.
8. Publicar las fichas en ClickUp con vista previa y confirmación.
9. Crear la etiqueta `UI`, el workflow de CI y la protección de ramas. `main-UI` se creó al cerrar la preparación.

No incluye código de producto de la interfaz.

Está lista cuando cada decisión está tomada, cada prueba tiene comando, salida y conclusión, y cada ficha tiene responsable. Si una prueba falla, se cambia el plan en esta ficha.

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

## Trabajo y contexto de Git

- Rama de la preparación: `docs/gui-preparacion`, desde `main` en `aac414d`.
- Inicio del trabajo de preparación: 2026-11-30T14:36:01Z. Cierre previo al merge: 2026-11-30T14:47:27Z.
- [PR #97](https://github.com/Group-Active-IA/active-stack/pull/97) hacia `main`, con los commits `c8acedf` (archivo y limpieza) y `5813ed1` (documentos de la interfaz).
- Quedan abiertos en OpenSpec: `v0-9-2-delivery` (completo, sin archivar por falta de métricas finales), `opsx-baseline` (10/16) y `opsx-model-cache-pilots` (8/12).

## Verificación

Preparación del repo, 2026-11-30, en Windows, sobre la rama antes de commitear:

- `go test ./...`: 61 paquetes aprobados, sin fallos.
- `openspec validate --all --strict`: 34 de 34.
- Enlaces relativos de los documentos nuevos o modificados: 120 revisados, ninguno roto.
- Sin verificar: cómo se ven los diagramas en `propuesta.html` y en GitHub.
- `go vet ./...`: sin hallazgos.
- Sin correr: Linux y macOS.

## Uso y cierre

Evidencia de tiempo, tokens y costo: pendiente.
