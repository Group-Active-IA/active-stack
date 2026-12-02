# Design

## Context

Ver `proposal.md` (motivo) y los dos specs de este change (requisitos). Lo que condiciona el enfoque:

- `release.yml` corre en `windows-latest`, no usa Node, construye el instalador con `installer/windows/build.ps1` (que hace su propio `go build`) y compila a mano los binarios de Windows, Linux y macOS (amd64 y arm64). El frontend tiene que estar listo antes de ambos pasos.
- El `.gitignore` de la raíz ignora todo directorio `dist/`.
- `go:embed` solo ve archivos dentro del directorio del paquete que lo declara y, sin el prefijo `all:`, no incluye archivos ocultos.
- Hoy no hay `web/` ni `design-system/`. La política decidida en GUI-00 es `system-and-mockups`, con Figma como base. El sistema lo aprueba Juan Cruz antes del primer cambio visual (criterio de GUI-04).
- Zonas de las fichas vecinas: GUI-02 `internal/gui/server/`, GUI-03 `internal/app/`, GUI-05 `web/src/generic/` y `web/src/screens/`. Este change no las toca.
- Regla del operador: no se compila después de cambios sin pedido explícito.

## Goals / Non-Goals

**Goals:**

- Dejar resuelta la prueba 4 con evidencia de una corrida real del workflow.
- Fijar la forma del frontend (carpetas, rutas, textos, estilos, componentes) para que GUI-05 y las siguientes agreguen pantallas sin rehacer la base.
- Que el costo para el resto del equipo sea cero: sin Node para compilar o probar Go.

**Non-Goals:**

- Cliente de la API, tipos generados desde Go, autenticación o manejo de errores de red (GUI-02, GUI-03 y GUI-05).
- Registro de componentes y los genéricos de tarjeta y fila: viven en `web/src/generic/` y son de GUI-05.
- Cambiar `build.sh`, `build.bat` o el instalador: quedan fuera de la zona.

## Decisions

**D1. Paquete Go `web/` con el embebido.** `web/embed.go` declara `//go:embed all:dist` y expone `Assets() (fs.FS, bool)`: el sistema de archivos con `dist` como raíz y si hay un `index.html`. Quien sirva el frontend lo consume sin conocer rutas. Alternativas: embeber desde `internal/gui/server` (imposible, `go:embed` no sube de directorio, y es zona de GUI-02); versionar `dist` (diffs enormes y salida vieja).

**D2. `dist` fuera de Git, con marcador.** `web/.gitignore` anula la regla `dist/` de la raíz (un `.gitignore` anidado tiene precedencia) e ignora el contenido salvo `dist/.gitkeep`. El `all:` hace que el marcador alcance para que el paquete compile en un clon limpio. Alternativa: editar el `.gitignore` de la raíz, fuera de la zona.

**D3. React, TypeScript y Vite, con npm.** Es lo que fija la propuesta. Se elige npm porque ya viene con Node y el pipeline no instala nada más. Versiones exactas en `package-lock.json`; la de Node en `web/.nvmrc`, que lee `setup-node`. La versión concreta se confirma al implementar (el desarrollo local usa Node 26.x) y debe ser una que `setup-node` soporte.

**D4. Rutas con hash (`#/maquina/backups`).** Recargar o abrir un enlace directo funciona sin que el servidor devuelva `index.html` para rutas desconocidas, así que GUI-02 no tiene que aceptar ese contrato. Alternativa: historial del navegador, más limpia pero con acoplamiento al servidor y con el código de acceso por URL. Cambiarlo después cuesta una línea del enrutador. La navegación y su estado actual no dependen de librerías de datos.

**D5. Textos con un diccionario propio y tipado.** `web/src/i18n/es.ts` y `en.ts`, con las claves tipadas desde el español, y un contexto de React para el idioma. Una prueba exige claves idénticas y valores no vacíos. Alternativa: i18next, con peso y funciones (plurales, carga diferida) que hoy no se usan. El idioma lo maneja el motor (D10, `~/.active-stack/config.json`); mientras no haya una API que lo exponga, el idioma inicial sale del navegador y el cambio dura la sesión. La interfaz no guarda nada en el navegador.

**D6. Estilos: CSS con variables y módulos CSS, sin librería de estilos.** `design-system/tokens.css` ya define variables CSS, así que el frontend lo importa directamente y no copia valores. Alternativas: Tailwind o CSS-in-JS (agregan un segundo sistema de tokens que mantener sincronizado). Una prueba recorre `web/src/**/*.css` y rechaza colores literales, familias de fuente y medidas en `px` o `rem` en espaciados y radios (salvo `0` y `1px`).

**D7. Estructura de `web/src/`.** `shell/` (distribución, navegación y tabla de rutas), `ui/` (componentes base), `i18n/`, `styles/`, según la estructura de carpetas de la propuesta. No se crean `generic/`, `screens/`, `harnesses/` ni `agents/`: pertenecen a fichas posteriores. La tabla de rutas es una lista de datos (ruta, clave del texto, sección, elemento); cada pantalla futura reemplaza una línea del marcador provisorio. La tarjeta y la fila no forman parte de los componentes base: son los genéricos de GUI-05.

**D8. Fuentes e íconos dentro del paquete.** Fuentes en `woff2` importadas desde el CSS, e íconos como componentes SVG exportados de Figma. Nada viene de una CDN. La familia de fuente sale del sistema de diseño (tarea 2.2).

**D9. Pruebas.** Vitest y Testing Library para componentes y navegación, más una comprobación automática de accesibilidad sobre los componentes base (axe). `npm run typecheck` aparte. Complementos manuales: recorrido con teclado y capturas a 390x844 y 1440x900. La verificación visual usa Playwright MCP cuando está, con lista manual si no.

**D10. Cambios en `release.yml`.** Antes de "Build instalador Windows": `setup-node` con `node-version-file: web/.nvmrc` y caché de npm, `npm ci` y `npm run build` en `web/`, y `go test ./web/...` con `ACTIVE_STACK_REQUIRE_WEB=1`. Esa prueba compila el paquete con la salida real y falla si `Assets()` no encuentra un `index.html` o si ese archivo trae un script en línea o una URL externa. Así el embebido del paquete queda probado sin ejecutar los binarios cruzados, que en un runner de Windows no se pueden correr. Go solo enlaza los paquetes importados: los binarios llevan el frontend cuando el comando que sirve la interfaz importe `web`, conexión que hace GUI-05 con `web.Assets()`. El resto del archivo no cambia.

**D11. Cómo se cierra la prueba 4.** Con `workflow_dispatch` sobre la rama de este change, que no publica nada. Se registra en la ficha GUI-04: comando, URL de la corrida, duración, tamaño de cada binario y una conclusión "se puede / no se puede". Tope de 3 corridas, aprobado por el responsable de la ficha el 2026-11-30. Si falla, se redefine la fase afectada en GUI-00, como indican las reglas.

**Resultado de la prueba 4 (2026-12-01): se puede.**

- Comando: `gh workflow run release.yml --ref ui04-gui-frontend-base-UI -f version=0.9.3` sobre el commit `deeda85`. Corrida 1 de 3: [46570839147](https://github.com/Group-Active-IA/active-stack/actions/runs/46570839147), en verde, sin publicar.
- Duración total: 3 min 36 s. Node: 8 s; compilar el frontend: 12 s; verificar el embebido: 21 s.
- Salida: `dist/index.html` 0,32 kB y `dist/assets/index-*.js` 219,64 kB (68,63 kB comprimido). La verificación del embebido pasó sobre esa salida: sin scripts en línea ni referencias a otro origen.
- Tamaño de los binarios: igual al de v0.9.3 (Windows amd64 15.328.768 bytes). El archivo del frontend no aparece en ninguno porque todavía nada importa `web`. Costo esperado cuando se conecte: unos 220 kB por binario con esta base.
- Alcance (aclarado tras la revisión de Matías Torres, 2026-12-01): la corrida es del commit `deeda85`, anterior al frontend final. Probó que el workflow compila el frontend y que el paquete lo embebe; no probó un ejecutable que lo lleve, porque ningún comando importa `web` todavía. Esa comprobación sobre el ejecutable se hace en GUI-05. La CI de cada PR (`ci-pr`) vuelve a compilar el frontend final en Ubuntu y Windows.
- Conclusión: el pipeline compila el frontend y el paquete lo embebe. Los binarios lo llevan cuando GUI-05 lo conecte; no hace falta redefinir la fase.

**D12. Orden de trabajo y puertas de diseño.** Se resuelve primero lo que no es visual (embebido y pipeline, prueba 4), porque si falla cambia el plan. Después se crea el sistema de diseño desde Figma y, solo con su aprobación y la de los mockups de la navegación, se escribe la interfaz. La skill `design-system` es la dueña de ese flujo y de dónde registra el modo; este change no crea a mano ningún archivo de estado.

**D13. Barra lateral.** La propuesta pide unificar la barra lateral (texto en Fusión, íconos en v2) antes de F1. Decisión del responsable de la ficha, 2026-11-30: íconos con texto en escritorio, que se pliega a solo íconos en anchos medios y a un menú en el móvil. Toma lo que funciona de cada versión y no pierde entradas en ningún ancho. El mockup la muestra así; si la aprobación del sistema de diseño la contradice, se vuelve a decidir ahí.

**D14. Fuente del diseño y aprobaciones.** La base es el archivo de Figma "Interfaz Active Stack" del equipo, sección Fusión, más v2 y Documentos (D1). El enlace no se versiona porque el repositorio es público; se pide a quien coordina, como indica el índice de la interfaz. Juan Cruz aprueba el sistema de diseño (criterio de la ficha) y Emiliano Caceres aprueba los mockups de este change (decisión del 2026-11-30).

## Risks / Trade-offs

- **Rutas fuera de la zona declarada.** Este change crea `design-system/`, que la zona de la ficha no lista. La zona es orientativa y no bloquea, y ninguna otra ficha declara esa ruta. Se aclara en el PR que la exige el criterio de aceptación.
- **`release.yml` está dentro de la carpeta que declara GUI-01**, pero su ficha (CI de PR) no lo necesita → si `main` lo cambia igual, el conflicto se resuelve en el PR de sincronización; los pasos nuevos van agrupados para que sea fácil.
- **`web.Assets()` es la entrada para quien sirva el frontend** → lo usa GUI-05, que depende de esta ficha y empieza con ella integrada; se documenta en `web/README.md`.
- **La ruta de release con tag no se ejercita**: la prueba 4 usa `workflow_dispatch`, que comparte todos los pasos salvo el último → la parte que publica ya funciona hoy y no se toca; queda como riesgo residual hasta el primer release real.
- **Conector de Figma sin autenticar** frena el sistema de diseño → se autentica antes de la tarea 2.1. Un HTML local solo se usa como respaldo si Figma falla o limita los pedidos.
- **Crecimiento del binario** → se mide en la prueba 4 y se informa; no hay tope aprobado `(TBD)`.
- **`build.ps1`, `build.sh` y `build.bat` locales no compilan el frontend**: producen un binario sin interfaz que lo avisa → se documenta en el README de `web/`. Cambiar esos scripts queda para quien tenga esa zona.
- **Node 26 es reciente** → se confirma contra `setup-node` y la lista de versiones LTS antes de fijarla.

## Migration Plan

Todo es aditivo: ni el binario ni la TUI cambian de comportamiento hasta que alguien consuma `web.Assets()`. Marcha atrás: revertir los pasos de `release.yml`; `web/` y `design-system/` pueden quedar sin efecto.

## Open Questions

- Familia tipográfica y tokens finales: salen del sistema de diseño en la tarea 2.2, no cambian el enfoque.
- Tope de crecimiento del binario: se mide en la prueba 4 y lo decide Juan Cruz con ese dato `(TBD)`.

## UI Mockups

- Design system revision: 2 (`design-system/README.md`, aprobada el 2026-12-01 por Juan Cruz, con sus correcciones aplicadas).
- Decision: yes (2026-11-30). Política del proyecto `system-and-mockups`, decidida en GUI-00.
- Mockups: `openspec/changes/archive/2026-12-01-gui-frontend-base/mockups/` (navegación y componentes base, en móvil y escritorio). Fuente: Figma "Interfaz Active Stack" (D14).
- Approval: approved (2026-12-01, by Emiliano Caceres)
- Preview: rendered (2026-12-01, openspec/changes/archive/2026-12-01-gui-frontend-base/mockups/previews/)
- Visual verify: passed (2026-12-01, `mockups/verify/`; diferencias menores en `mockups/verify/README.md`)

### Brief del diseño

- **Audiencia:** quien instala y usa Active Stack en su máquina (equipos de desarrollo), con la interfaz abierta en el navegador local.
- **Tarea:** moverse por toda la interfaz sin perderse. Cada entrada de la navegación abre una pantalla provisoria hasta que una ficha posterior la construya.
- **Pantallas y estados:**
  - Navegación completa: Proyectos (con Agregar o crear), Catálogo, Esta máquina (Agentes, Actualizaciones, Backups, Configuración, Uso) y, dentro de un proyecto, Resumen, Trabajo, Sesiones, Fundación, Arneses y Documentos.
  - Pantalla provisoria (título, aviso de que todavía no está disponible) y ruta inexistente (aviso y enlace al inicio).
  - Cambio de idioma ES/EN sin recargar.
  - Componentes base y sus estados: botón (normal, foco, deshabilitado, en curso), insignia de estado, pestañas, aviso, estado vacío y estado de carga.
- **Tamaños:** 1440x900 y 390x844, más el ancho medio de la barra de íconos. Sin scroll horizontal.
- **Barra lateral (D13):** íconos con texto en escritorio; solo íconos en anchos medios; menú plegable en móvil. No se pierde ninguna entrada en ningún ancho.
- **Tokens y marca:** solo `design-system/tokens.css` y `brand.js` (revisión 2). Logo provisorio.
- **Restricciones:** nada se guarda en el navegador; todo texto en español e inglés; datos de ejemplo marcados como tales; sin fuentes ni íconos remotos.
- **Cobertura del spec `gui-web-shell`:** navegación y rutas, recarga con la misma pantalla (rutas con `#`), idiomas, estilos desde tokens, componentes accesibles y 390/1440 sin desborde.
