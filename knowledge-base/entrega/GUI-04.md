# GUI-04 · Aplicación web embebida, navegación y componentes base

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F1 (hito A) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: **en revisión**. Implementada el 2026-12-01 (25 de 25 tareas del change); [PR #111](https://github.com/Group-Active-IA/active-stack/pull/111) a `main-UI`. Matías Torres pidió dos cambios el 2026-12-01 (foco en las pestañas y alcance de la prueba 4); ya están resueltos y la revisión actual es de Gianfranco Canciani. Reparto aprobado el 2026-11-30.
- Change de OpenSpec: `gui-frontend-base`, creado y válido (`openspec validate --strict`). Sin archivar: se archiva después del merge, con la evidencia de uso.
- Rama: `ui04-gui-frontend-base-UI` desde `main-UI`, [PR #111](https://github.com/Group-Active-IA/active-stack/pull/111) a `main-UI`.

## Campos de equipo

- **Resultado:** Aplicación web embebida, navegación y componentes base.
- **Depende de:** GUI-00.
- **Zona:** `web/`, `.github/workflows/release.yml`.
- **Modo:** SDD
- **Responsable:** Emiliano Caceres (`cachi001`)
- **Revisa:** Gianfranco Canciani (`Gianfranco05`)
- **Governance:** medio.

## Criterios de aceptación

- [x] Prueba 4 resuelta: `release.yml` compila y embebe el frontend. 2026-12-01: se puede, con este alcance. La [corrida 46570839147](https://github.com/Group-Active-IA/active-stack/actions/runs/46570839147), en verde y sin publicar (3 min 36 s), es del commit `deeda85`, anterior al frontend final: probó que el workflow compila el frontend y que el paquete lo embebe. **No probó un ejecutable que lo lleve**, porque ningún comando importa `web` todavía; esa comprobación sobre el ejecutable se hace en **GUI-05** (acordado tras la revisión de Matías Torres; el spec del change lo dice). La CI de cada PR vuelve a compilar el frontend final en Ubuntu y Windows. El frontend suma unos 220 kB por binario cuando se conecte; el tope lo decide Juan Cruz `(TBD)`. Detalle en `design.md` (D11) del change.
- [x] React, TypeScript y Vite, embebido con `go:embed`. 2026-12-01: paquete `web/`; `ACTIVE_STACK_REQUIRE_WEB=1 go test ./web/...` pasa sobre la salida real, sin scripts en línea ni referencias a otro origen. GUI-05 conectará `web.Assets()` al comando local.
- [x] Navegación y tokens según el diseño oficial. 2026-12-01: mockups aprobados por Emiliano Caceres; 13 rutas, español e inglés, barra lateral con íconos, solo íconos y menú plegable (D13), seis componentes base accesibles. Verificación visual en `mockups/verify/` del change: sin diferencias mayores.
- [x] `design-system/` creado desde Figma con `Mode: system-and-mockups` y aprobado por Juan Cruz antes del primer cambio visual. 2026-12-01: revisión 2 aprobada por Juan Cruz con los pendientes TBD anotados (logo definitivo, tema oscuro, radios, sombras, escala tipográfica y fuente monoespaciada).

## Qué se verificó

2026-12-01: `npm ci`, `npm run typecheck`, 84 pruebas de Vitest, `npm run build`, `go vet ./web/...`, `ACTIVE_STACK_REQUIRE_WEB=1 go test -count=1 ./web/...` y `openspec validate gui-frontend-base --strict`, todo en verde. Recorrido por teclado con Tab real y capturas a 1440x900, 1020x768 y 390x844.

Gianfranco detectó que Vite incrustaba el logo como una URL `data:image/` que la política de contenido de GUI-02 bloqueaba. Corregido en el PR #111, pendiente de nueva revisión. El build sirve el SVG como archivo local. La prueba del embebido rechaza imágenes o fuentes en línea en HTML, JS y CSS. Se verificó el logo en Chrome a 390 × 844 y 1440 × 900 con la cabecera de GUI-02 y sin violaciones de la política.

No se corrió `go test ./...` completo en la máquina del autor (varios paquetes escriben en la instalación real; lo cubre la CI al abrir el PR), ni la compilación en Linux y macOS (la hace el workflow de release). El alto contraste de Windows se verificó solo en el CSS.

## Cómo retomar

Frase de inicio: **«Soy Emiliano Caceres, quiero continuar con lo que me queda»**.

1. Leé esta ficha, el [índice](../../docs/gui/index.md) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md). Compará con `git` antes de dar algo por hecho: `git fetch origin`, la rama `ui04-gui-frontend-base-UI` y si ya tiene PR.
2. Lo que falta, en orden:
   - Nueva revisión de Gianfranco Canciani en el [PR #111](https://github.com/Group-Active-IA/active-stack/pull/111); merge a `main-UI`.
   - Avisarle a Giuliano Espejo Mezzabotta que el [PR #112](https://github.com/Group-Active-IA/active-stack/pull/112) agrega a la ficha de [GUI-05](GUI-05.md) el criterio de verificar el frontend embebido en el ejecutable de release.
   - Actualizar esta ficha con el enlace del PR y el estado «fusionada», y la fila de [CHANGES.md](../../CHANGES.md).
   - Registrar la evidencia de tiempo, tokens y costo y archivar el change `gui-frontend-base`.
3. El código no se mergea a `main`: esta ficha y `CHANGES.md` sí se publican en `main` con una rama `docs/gui-04-<tema>`.

## Uso y cierre

Evidencia de tiempo, tokens y costo: **borrador reconstruido** el 2026-12-01 en `openspec/changes/gui-frontend-base/usage/` (rama `ui04-gui-frontend-base-UI`): 374 solicitudes únicas y 365 minutos de actividad en 5 bloques, con el mismo formato que GUI-02. Se reconstruyó de los registros locales de sesión porque la telemetría no estaba activa; el detalle y los límites están en el README de esa carpeta.

Falta para archivar: tarifas con fuente y fecha, el tiempo y los tokens de la revisión y las correcciones, los datos del PR mergeado y la validación con `usage.py`. El archivo del change queda pendiente hasta tenerlo.
