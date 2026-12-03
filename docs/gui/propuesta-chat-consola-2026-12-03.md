# Propuesta: consola de Claude, layout del chat y aviso de datos

Fecha: 2026-12-03. Base: `main-UI` en `6e82e5c`. Esto es una **propuesta**, no hay código tocado todavía. Modo de diseño del proyecto: `system-only` (`design-system/README.md`) — no hace falta mockup estático por cambio, pero sí seguir los tokens ya aprobados y verificar en la app real a 390×844 y 1440×900, como ya hace cada goal de [Estado.md](Estado.md).

## 1. Ocultar la consola vacía de Claude (y del mismo bug en Codex)

**Diagnóstico** (ya confirmado, ver conversación): `gui --detach` arranca el panel con `DETACHED_PROCESS` (`internal/gui/launchproc/detach_windows.go:12`), así que el panel no tiene consola propia. Cuando el panel lanza el binario `claude` real (`internal/gui/drivers/claude/claude.go:113`) sin ningún `SysProcAttr`, Windows le crea una consola nueva porque no tiene ninguna heredada — esa ventana queda vacía porque el `stdin`/`stdout` reales van por *pipes* internos, no a esa consola. El mismo patrón (`exec.CommandContext` sin `SysProcAttr`) está en `internal/gui/drivers/codex/driver.go:57`.

**Arreglo propuesto:** mismo flag que ya usa `projects_native_windows.go:51` para el mismo problema (`windows.CREATE_NO_WINDOW`), aplicado a los dos procesos hijos reales de agente.

**Sketch de implementación** (archivos nuevos, por SO, igual que `internal/gui/launchproc/detach_unix.go` / `detach_windows.go`):

```go
// internal/gui/drivers/claude/exec_windows.go
//go:build windows

package claude

import (
    "os/exec"
    "syscall"

    "golang.org/x/sys/windows"
)

func hideConsole(cmd *exec.Cmd) {
    cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
}
```

```go
// internal/gui/drivers/claude/exec_other.go
//go:build !windows

package claude

import "os/exec"

func hideConsole(cmd *exec.Cmd) {}
```

Y en `claude.go`, después de `cmd := exec.CommandContext(...)`:

```go
cmd := exec.CommandContext(ctx, path, arguments(d.edit, model, personalDeny, read)...)
hideConsole(cmd)
```

Mismo patrón para `auth := exec.CommandContext(authCtx, path, "auth", "status")` (línea 118) y para el `exec.CommandContext` de `internal/gui/drivers/codex/driver.go:57`, reusando el mismo `hideConsole` si se pone en un paquete compartido (por ejemplo `internal/gui/drivers/winexec`) en vez de duplicarlo en `claude` y `codex`.

**Riesgo:** ninguno funcional — el flag solo le dice a Windows que no asigne consola; no cambia stdin/stdout/stderr, que ya van por pipes. En Linux/macOS/WSL/Termux no hay cambio (archivo `!windows` vacío).

**Governance:** MEDIO (`internal/gui/drivers/*`). Verificación: con Claude Code real en Windows, abrir un chat con el panel lanzado vía `gui --detach` y confirmar que no aparece ninguna ventana de consola nueva.

---

## 2. Layout del chat: la conversación manda, el resto se achica y todo se ajusta solo

**Estado actual** (`web/src/agents/ChatAgente.module.css`):

```css
.columns {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);  /* ya es 2:1, pero fijo */
  ...
}
.messages {
  --messages-min: clamp(8rem, 24dvh, 14rem);
  --messages-max: clamp(12rem, 43dvh, 32rem);            /* techo bajo, no usa el alto real disponible */
  ...
}
```

La conversación ya es más ancha que el panel lateral (`PanelSesion`, pestañas «Acción»/«Detalles»), pero el alto de los mensajes está acotado por un `clamp()` conservador (máximo 32rem en desktop), y el ancho del panel lateral es una fracción fija (`1fr`) en vez de ajustarse a lo que realmente necesita mostrar.

El proyecto ya tiene, en otra pantalla, exactamente el patrón que esto necesita — la terminal real (`web/src/screens/SesionesTerminal.module.css:110-116`):

```css
.terminal {
  --terminal-chrome: 260px;
  height: calc(100vh - var(--terminal-chrome));
  height: calc(100dvh - var(--terminal-chrome));  /* usa todo el alto de ventana que sobra, siempre */
}
```

**Propuesta:** aplicar el mismo criterio al chat. Dos cambios en `ChatAgente.module.css`:

1. **Alto fluido en vez de techo fijo.** Reemplazar el `clamp()` de `.messages` por el alto real disponible, descontando la cabecera, el compositor y el panel de datos (mismo truco que `--terminal-chrome`):

```css
.panel { grid-template-rows: auto 1fr auto; } /* cabecera / mensajes / compositor */
.messages {
  --chat-chrome: 320px; /* cabecera + compositor + aviso de datos + márgenes, medido en la app real */
  min-height: clamp(8rem, 24dvh, 14rem);
  height: calc(100dvh - var(--chat-chrome));
  max-height: none;
  overflow: auto;
}
```

   El número exacto de `--chat-chrome` hay que medirlo en la app real (no es un valor de diseño, es geometría) — se ajusta en la primera pasada de verificación, igual que se hizo con `--terminal-chrome`.

2. **El panel lateral se achica a su contenido, no a una fracción fija.** Cambiar la columna lateral de `minmax(0, 1fr)` a algo acotado por su propio contenido:

```css
.columns {
  grid-template-columns: minmax(0, 1fr) minmax(min(100%, 18rem), max-content);
}
```

   Esto hace que la conversación tome *todo* el espacio que sobra (`1fr`) y el panel lateral solo lo que necesita su contenido más angosto (pestañas, `dl` de detalles), con un piso de `18rem` para no aplastarse. El resultado se "ajusta constantemente" porque son unidades fluidas (`fr`, `dvh`, `max-content`), no breakpoints fijos — crece y achica solo al cambiar el alto o ancho de la ventana, sin paradas intermedias.

   En móvil ya apila a una columna (`@media (--as-movil) { .columns { grid-template-columns: minmax(0, 1fr); } }`): ahí no aplica "lo más chico", porque no hay dos columnas; se mantiene como está.

3. **El botón «Ampliar conversación» puede dejar de hacer falta** (o pasar a ser un atajo opcional): si los mensajes ya usan el alto disponible por defecto, el toggle `ampliada`/`expanded` pierde su razón de ser como está hoy. Propongo conservarlo pero redefinirlo como "ocultar el panel lateral por completo" (ya que `.expanded` hoy colapsa `grid-template-columns` a una sola columna) en vez de "agrandar los mensajes", para no duplicar lo que el nuevo layout ya hace solo.

**Riesgo:** bajo, es solo CSS de una pantalla ya cubierta por pruebas de layout existentes (`ChatAgente.test.tsx`, `SesionesTerminal.chat.test.tsx`). El punto que sí necesita cuidado es medir `--chat-chrome` con contenido real (mensajes largos, código, tablas) para que no tape el compositor en pantallas bajas (390×844 con teclado virtual, por ejemplo) — por eso el bucle de diseño de dos vueltas con capturas reales.

**Governance:** BAJO (CSS de pantalla, sin tocar seguridad ni contratos).

---

## 3. Botón «x» para cerrar «Qué datos recibe el agente»

**Estado actual** (`web/src/agents/ChatAgente.tsx:151-161`): la sección `.datos` (role `region`, con el título `chat.datosTitulo`) se muestra siempre que la sesión está corriendo, sin forma de ocultarla.

**Propuesta:** un estado local `datosVisible` (arranca en `true` por sesión) y un botón «x» de 44×44 px en la esquina, reusando el mismo patrón que ya cierra pestañas de sesión (`web/src/screens/SesionesTerminal.tsx:341-343`, `<Boton variante="fantasma" icono={<Icono nombre="cerrar" />}>`):

```tsx
const [datosVisible, setDatosVisible] = useState(true);
...
{datosVisible ? <section className={styles.datos} aria-labelledby={datosTituloId}>
  <header className={styles.datosCabecera}>
    <h3 id={datosTituloId}>{t("chat.datosTitulo")}</h3>
    <Boton variante="fantasma" tamano="sm" icono={<Icono nombre="cerrar" />}
      aria-label={t("chat.datosCerrar")} title={t("chat.datosCerrar")}
      onClick={() => setDatosVisible(false)} />
  </header>
  <dl>...</dl>
  <p id={datosEnvioId}>{t("chat.datosEnvio")}</p>
  <p>{t("chat.datosAcceso")}</p>
</section>
: <Boton variante="enlace" tamano="sm" onClick={() => setDatosVisible(true)}>{t("chat.datosMostrar")}</Boton>}
```

CSS nuevo en `ChatAgente.module.css`:

```css
.datosCabecera { display: flex; justify-content: space-between; align-items: center; gap: var(--as-space-2); }
```

Dos textos nuevos en `i18n/es.ts` e `i18n/en.ts`: `chat.datosCerrar` ("Ocultar qué datos recibe el agente" / "Hide what data the agent receives") y `chat.datosMostrar` ("Qué datos recibe el agente" / "What data the agent receives", como enlace para reabrirlo).

**Por qué dejar un enlace para reabrir y no borrarlo del todo:** es un aviso de privacidad (qué contenido va al proveedor del agente), no un aviso decorativo — cerrarlo no debería ser la única forma de volver a verlo dentro de la misma sesión. El estado es local al componente (no persiste entre sesiones ni recargas): cada chat nuevo lo vuelve a mostrar por defecto.

**Governance:** BAJO. Requiere actualizar `ChatAgente.test.tsx` y `SesionesTerminal.chat.test.tsx` (ya buscan la región por rol/nombre; hay que agregar un caso que cierre y reabra).

---

## Roadmap

| Paso | Qué | Dónde | Governance | Depende de |
|---|---|---|---|---|
| 1 | `hideConsole` para el proceso de Claude (chat y `auth status`) | `internal/gui/drivers/claude/` | MEDIO | — |
| 2 | Mismo arreglo para Codex | `internal/gui/drivers/codex/driver.go` | MEDIO | Paso 1 (mismo helper, si se comparte) |
| 3 | Botón «x» en «Qué datos recibe el agente» | `web/src/agents/ChatAgente.tsx`, i18n | BAJO | — |
| 4 | Layout fluido: alto de mensajes por `dvh`, panel lateral por contenido | `web/src/agents/ChatAgente.module.css` | BAJO | Paso 3 (el aviso de datos entra en la medición de `--chat-chrome`) |
| 5 | Redefinir «Ampliar conversación» a «ocultar panel lateral» (o retirarlo si sobra) | `web/src/agents/ChatAgente.tsx` | BAJO | Paso 4 |
| 6 | Verificación conjunta: app real compilada, capturas 390×844 y 1440×900 del chat con Claude y con un agente de solo lectura, cero errores de consola, `go test`/`npm test`/`typecheck`/`build` verdes | — | — | Pasos 1-5 |

Los pasos 1-2 son independientes de los pasos 3-5 (no comparten archivos) y se pueden hacer en paralelo. Dentro de 3-5 conviene el orden de la tabla porque el botón de cierre cambia la altura real del panel de datos, que es justo lo que el layout fluido del paso 4 tiene que medir.

Decime si avanzamos con todo el roadmap o arrancamos por alguno de los pasos.
