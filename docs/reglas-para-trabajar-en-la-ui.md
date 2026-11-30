# Reglas para trabajar en la UI

> **Estado:** borrador. Tiene puntos sin acordar (al final) y choques con la propuesta que se resuelven en la ficha [GUI-00](../knowledge-base/entrega/GUI-00.md). Mientras no se resuelvan, valen estas reglas. Contexto general en el [índice de la interfaz](gui/index.md).

Estas reglas aplican a todo el trabajo de la interfaz visual (GUI PWA) de Active Stack.

## 1. Ramas

- **`main`** es la rama principal de Active Stack. **Ningún cambio de la UI se integra directo en `main`.**
- **`main-UI`** es la rama de integración de la UI. Sale de `main` y reúne todo el trabajo de la interfaz hasta que esté terminado.
- **Cada cambio tiene su propia rama**, creada desde `main-UI`, con el sufijo `-UI` al final del nombre.
- **Cada cambio nuevo necesita una rama nueva.** No se reutiliza la rama de un cambio anterior, aunque esté mergeada.
- **Excepción (2026-11-30, Juan Cruz):** los documentos de seguimiento (índice de la interfaz, `CHANGES.md`, fichas y reparto de tareas) se publican en `main` con ramas `docs/gui-NN-<tema>`, para que quien clone el repo los vea. `main-UI` los recibe en la sincronización. El código de la interfaz no entra en esta excepción.

```mermaid
gitGraph
  commit id: "main"
  branch main-UI
  checkout main-UI
  commit id: "inicio UI"
  branch ui01-pantalla-agentes-UI
  checkout ui01-pantalla-agentes-UI
  commit id: "cambio 01"
  checkout main-UI
  merge ui01-pantalla-agentes-UI id: "PR cambio 01"
  checkout main
  commit id: "arreglo en main"
  checkout main-UI
  merge main id: "sincronización"
  branch ui02-sesiones-chat-UI
  checkout ui02-sesiones-chat-UI
  commit id: "cambio 02"
  checkout main-UI
  merge ui02-sesiones-chat-UI id: "PR cambio 02"
  checkout main
  merge main-UI id: "PR main-UI (aprueba Juan Cruz)"
```

### Nombres de rama

- Formato único, en minúsculas: `uiNN-descripcion-UI`. Ejemplo: `ui03-pantalla-agentes-UI`.
- `NN` es el número del cambio de la UI. No se confunde con los números del roadmap de `main` (por ejemplo `change01`).
- Si el cambio es un change de OpenSpec, la descripción es el nombre del change: `ui03-gui-agentes-UI` para el change `gui-agentes`.

### Vida de las ramas

- Las ramas de cambio son cortas: idealmente pocos días de trabajo.
- Se borran al mergear el PR.
- `main-UI` no se borra hasta que la UI esté integrada en `main`.

## 2. Pull requests

- **Los PR de las ramas `-UI` van a `main-UI`**, nunca a `main`.
- Antes de abrir el PR, la rama del cambio se actualiza con lo último de `main-UI`.
- Un PR por cambio: no se mezclan dos cambios en la misma rama ni en el mismo PR.
- Cada PR a `main-UI` necesita **al menos una aprobación de alguien distinto del autor**.
- Se usa la plantilla de PR de la UI, que ya marca la base `main-UI` y pide la evidencia de pruebas.

## 3. Qué puede tocar una rama de la UI

- Paquetes de la UI: `cmd/active-stack/gui/`, `internal/gui/` y `web/`. (TBD: confirmar las rutas al crear la estructura.)
- Un cambio fuera de esos paquetes va **en su propio PR**, separado del trabajo visual.
- Si toca `internal/backup`, `internal/filemerge`, `internal/pipeline`, `internal/install` o `internal/uninstall` (governance ALTO), se revisa como cualquier cambio de riesgo alto: propone, espera revisión y lleva pruebas de regresión.
- Si es un arreglo que `main` también necesita, se hace en `main` por el flujo normal y llega a la UI por la sincronización. No se arregla solo en `main-UI`.

## 4. Cambios en `main` que no son de la UI

Un arreglo de `main` (seguridad, bug, cambio del roadmap) no espera a la UI: sigue el flujo normal de `main`. La UI lo recibe en la siguiente sincronización.

## 5. Mantener `main-UI` al día con `main`

- Se trae `main` a `main-UI` **al menos una vez por semana** y además cada vez que se integra algo grande en `main`.
- Se hace con un PR propio de sincronización (`sync-main-UI-AAAAMMDD`) hacia `main-UI`, con **merge, no rebase**, porque `main-UI` es compartida.
- Responsable de la sincronización: (TBD).
- Si la sincronización trae conflictos, se resuelven en ese PR y se avisa a quienes tengan ramas abiertas contra `main-UI`.

## 6. Integración continua en `main-UI`

Cada PR hacia `main-UI` y hacia `main` debe pasar, en Windows y en Linux:

- `go test ./...` y `go vet ./...`.
- El build de la PWA.
- `openspec validate --strict` de los changes tocados.

Hasta que el workflow exista, el autor del PR pega la evidencia de esos comandos en la descripción. (TBD: crear el workflow de CI.)

## 7. Protección de ramas en GitHub

Para que estas reglas las haga cumplir GitHub y no la memoria del equipo:

- `main` y `main-UI`: sin push directo, PR obligatorio, sin force-push y sin borrado.
- `main-UI`: al menos una aprobación y los checks de CI en verde.
- `main`: el PR desde `main-UI` exige la aprobación de **Juan Cruz** (CODEOWNERS o regla de la rama con revisor obligatorio).

Configurarlo requiere permisos de administrador del repositorio. (TBD: quién lo configura.)

## 8. Integrar la UI en `main`

- `main-UI` se integra en `main` solo cuando la UI tenga una **versión limpia y terminada**.
- Esa integración se hace con un PR de `main-UI` hacia `main` y **requiere sí o sí la aprobación de Juan Cruz**. Sin esa aprobación no se mergea.

### Qué es una versión limpia y terminada

El PR de `main-UI` a `main` incluye este checklist completo:

- [ ] Todos los changes de la UI están archivados en OpenSpec.
- [ ] CI en verde en Windows y Linux sobre el último commit de `main-UI`.
- [ ] `main-UI` está sincronizada con el `main` actual, sin conflictos.
- [ ] Pruebas reales con Claude Code y al menos un segundo agente, con versiones y sistemas registrados.
- [ ] La decisión de credenciales y términos de uso (Anthropic y OpenAI) está cerrada y documentada.
- [ ] Seguridad del backend local revisada: escucha solo en `127.0.0.1`, token por arranque, chequeo de `Origin` y `Host`, y la terminal abre solo el agente en la carpeta del proyecto.
- [ ] Notas de la versión escritas.
- [ ] No quedan `(TBD)` que bloqueen el uso.

## 9. Reglas para los agentes

- `CLAUDE.md` y `AGENTS.md` incluyen la excepción: **el código de la UI se entrega con un PR a `main-UI` y nunca se mergea a `main`**, aunque la regla general diga cerrar cada objetivo con merge a `main`. Los documentos de seguimiento siguen la excepción de la sección 1.
- Un agente nunca abre ni mergea el PR de `main-UI` a `main`.
- Si el trabajo sigue el flujo OPSX, las tareas del change indican la rama `-UI` y la base `main-UI`.

## 10. Seguimiento

- Etiqueta `UI` en GitHub para todos los PR e issues de la interfaz.
- Tablero en ClickUp con las fichas de la interfaz y su estado (decidido el 2026-11-30). El reparto se publica en `CHANGES.md` y se registra en ClickUp.
- Plantilla de PR de la UI en `.github/PULL_REQUEST_TEMPLATE/ui.md`, con base `main-UI`, cambio de OpenSpec, evidencia de pruebas y capturas de pantalla.

## Cómo empezar un cambio

```bash
git fetch origin
git switch main-UI
git pull --ff-only
git switch -c ui03-pantalla-agentes-UI
# ...trabajo, commits...
git fetch origin
git merge origin/main-UI        # actualizar antes del PR
git push -u origin ui03-pantalla-agentes-UI
# abrir el PR con base main-UI y la plantilla de la UI
```

## Pendiente de acordar (TBD)

- Rutas exactas de los paquetes de la UI.
- Responsable de sincronizar `main` con `main-UI`.
- Quién configura la protección de ramas y CODEOWNERS.
- Crear el workflow de CI.
- La lista de ClickUp y sus responsables (GUI-00).
