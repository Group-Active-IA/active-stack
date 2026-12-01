# GUI-04 · Aplicación web embebida, navegación y componentes base

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F1 (hito A) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: **fusionada** ([PR #111](https://github.com/Group-Active-IA/active-stack/pull/111), 2026-12-01). El archivo del change va en el [PR #119](https://github.com/Group-Active-IA/active-stack/pull/119) a `main-UI`.
- Change de OpenSpec: `gui-frontend-base`, archivado como `openspec/changes/archive/2026-12-01-gui-frontend-base/` en la rama `ui04-archivo-gui-frontend-base-UI`. Crea las especificaciones `gui-web-embedding` y `gui-web-shell`.
- Rama: `ui04-gui-frontend-base-UI` desde `main-UI`, [PR #111](https://github.com/Group-Active-IA/active-stack/pull/111) a `main-UI`, fusionado por Gianfranco Canciani (commit `160e0a3`).

## Campos de equipo

- **Resultado:** Aplicación web embebida, navegación y componentes base.
- **Depende de:** GUI-00.
- **Zona:** `web/`, `.github/workflows/release.yml`.
- **Modo:** SDD
- **Responsable:** Emiliano Caceres (`cachi001`)
- **Revisa:** Gianfranco Canciani (`Gianfranco05`), con una primera revisión de Matías Torres (`MatyAlts`)
- **Governance:** medio.

## Criterios de aceptación

- [x] Prueba 4 resuelta: `release.yml` compila y embebe el frontend. 2026-12-01: se puede, con este alcance. La [corrida 46570839147](https://github.com/Group-Active-IA/active-stack/actions/runs/46570839147), en verde y sin publicar (3 min 36 s), es del commit `deeda85`, anterior al frontend final: probó que el workflow compila el frontend y que el paquete lo embebe. **No probó un ejecutable que lo lleve**, porque ningún comando importa `web` todavía; esa comprobación sobre el ejecutable es un criterio de [GUI-05](GUI-05.md). La CI de cada PR vuelve a compilar el frontend final en Ubuntu y Windows. El frontend suma unos 220 kB por binario cuando se conecte; el tope lo decide Juan Cruz `(TBD)`. Detalle en `design.md` (D11) del change.
- [x] React, TypeScript y Vite, embebido con `go:embed`. 2026-12-01: paquete `web/`; `ACTIVE_STACK_REQUIRE_WEB=1 go test ./web/...` pasa sobre la salida real, sin scripts en línea, sin referencias a otro origen y sin imágenes ni fuentes en línea. GUI-05 conecta `web.Assets()` al comando local.
- [x] Navegación y tokens según el diseño oficial. 2026-12-01: mockups aprobados por Emiliano Caceres; 14 rutas (13 en el menú), español e inglés, barra lateral con íconos, solo íconos y menú plegable (D13), seis componentes base accesibles. Verificación visual en `mockups/verify/` del change: sin diferencias mayores.
- [x] `design-system/` creado desde Figma con `Mode: system-and-mockups` y aprobado por Juan Cruz antes del primer cambio visual. 2026-12-01: revisión 2 aprobada por Juan Cruz con los pendientes TBD anotados (logo definitivo, tema oscuro, radios, sombras, escala tipográfica y fuente monoespaciada).

## Qué se verificó

2026-12-01: `npm ci`, `npm run typecheck`, 84 pruebas de Vitest, `npm run build`, `go vet ./web/...`, `ACTIVE_STACK_REQUIRE_WEB=1 go test -count=1 ./web/...` y `openspec validate gui-frontend-base --strict`, todo en verde. Recorrido por teclado con Tab real y capturas a 1440x900, 1020x768 y 390x844.

En la revisión, Gianfranco Canciani detectó que Vite incrustaba el logo como una URL `data:image/` que la política de contenido de GUI-02 bloqueaba. Matías Torres lo corrigió en el PR #111 (`9d8ec82`): el build sirve el SVG como archivo local y la prueba del embebido rechaza imágenes o fuentes en línea en HTML, JS y CSS. En el mismo commit el menú móvil se cierra al elegir la ruta actual y el checkout de `release.yml` dejó de guardar credenciales. Gianfranco lo verificó con las cabeceras del servidor de GUI-02 y aprobó.

No se corrió `go test ./...` completo en la máquina del autor (varios paquetes escriben en la instalación real; lo cubre la CI), ni la compilación en Linux y macOS (la hace el workflow de release). El alto contraste de Windows se verificó solo en el CSS.

## Para otro cambio

Los revisores los dejaron fuera de esta ficha:

- **Altura del encabezado móvil.** En páginas cortas el encabezado oscuro ocupa cerca del 40 % de la pantalla, igual que en el mockup. Requiere aprobar antes un mockup nuevo. Responsable `(TBD)`.
- **`ci-pr` corre también `npm run typecheck` y `npm test`.** Hoy solo compila el frontend. Corresponde a la zona de [GUI-01](GUI-01.md). Responsable `(TBD)`.

## Cómo retomar

Frase de inicio: **«Soy Emiliano Caceres, quiero continuar con lo que me queda»**.

1. Leé esta ficha. Compará con `git` antes de dar algo por hecho: `git fetch origin` y el estado del [PR #119](https://github.com/Group-Active-IA/active-stack/pull/119).
2. Lo único que falta es la revisión y el merge de ese PR a `main-UI`. Después, la ficha queda cerrada.
3. El código no se mergea a `main`: esta ficha y `CHANGES.md` sí se publican en `main` con una rama `docs/gui-04-<tema>`.

## Uso y cierre

Evidencia validada con `usage.py` el 2026-12-01, en `openspec/changes/archive/2026-12-01-gui-frontend-base/usage/` (`evidencia.json` e `informe.json`):

- 433 solicitudes únicas a Claude (Sonnet 5.5, Opus 5.5 y Haiku 5.5) hasta el merge del PR #111.
- 7 h 13 min de actividad en 6 bloques; 17 h 14 min del primer bloque al merge.
- Equivalente a tarifas API: USD 24,98. Se pagó con suscripción, así que no es un cargo.

Se reconstruyó de los registros locales de sesión porque la telemetría no estaba activa. Cubre las sesiones del responsable; las revisiones se hicieron en las máquinas de quienes revisaron y no forman parte de este recuento. El detalle y los límites están en el README de esa carpeta.
