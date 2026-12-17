# diseno-movil · Diseño de teléfono en design-system y design-mockups

- **Modo:** ODD
- **Rama:** `feat/diseno-movil-arneses` (base `7641bb27`)
- **Plan aprobado:** 2026-12-17, por Juan Cruz Robledo, en la sesión.

## Alcance y aceptación

- `design-system` pregunta una vez por el uso en teléfono y lo guarda.
- Guía móvil y plantilla base en `assets/skills/design-system/references/`.
- Compuertas móviles en `design-mockups.md`; la guía manda sobre `design-taste-frontend-v1`.
- Sin arnés `mobile-native`. Sin prototipo único de la app. Escritorio sin cambios.
- Verificación: `go test ./...` y comparación de capturas (reglas viejas y nuevas) en subagentes limpios, juzgada por el usuario.

## Tiempo y consumo

- Sesión Claude Code `57cd20bc-ebcb-4817-800b-74093857ab8e` (subagentes incluidos).
- 2026-12-17T05:04:40Z · inicio de la implementación. Exploración y plan previos en la misma sesión.
- 2026-12-17T05:29:56Z · fin del bloque de implementación y comparación.
- Subagentes (total de tokens que informó el cliente, sin desglose): verificación de fuentes 235.375; comparación 169.027 (reglas anteriores) y 193.366 (nuevas). El desglose de la sesión principal está `(TBD)`.

## Estado y evidencia (2026-12-17)

- `go test ./...` sin fallas.
- Comparación en subagentes limpios con el mismo pedido funcional (app para una veterinaria), una corrida por variante: a 390×844, los inicios de recepción y veterinario tenían 9 y 5 controles menores a 44 px con las reglas anteriores y 0 con las nuevas; sin desborde horizontal en ninguna. Capturas en el scratchpad de la sesión (temporal).
- Límite: los subagentes heredan las instrucciones globales del usuario, que incluyen el fragmento anterior.
- Sin probar: teléfono real, Codex, OpenCode, Antigravity y la viñeta del botón flotante (agregada después de la comparación).
- Observado en la corrida nueva: el título de iOS no pasa a la barra al desplazar. Revisado el 2026-12-17 en la plantilla `mobile-shell.html` (navegador interno, servidor local): con una lista que desborda, la clase `scrolled` aparece pasados 36 px y el título de la barra pasa de oculto a visible, y vuelve a ocultarse al regresar arriba; con pocos datos no hay desplazamiento y no cambia nada. La guía suma esa comprobación a la autorrevisión. No se reprodujo el defecto de la corrida.
- **PR:** https://github.com/Group-Active-IA/active-stack/pull/218 (abierto, sin fusionar).
- **Próximo paso:** revisión y fusión cuando el usuario lo pida. Antes de cerrar, validar tiempo y consumo.

## Correcciones tras la revisión (2026-12-17)

- Cuál manda si `visual_design.mobile` y `Mobile:` difieren: ninguno; se frena y se reconcilia con la persona, igual que con el modo de la política. En `design-system/SKILL.md` y en el fragmento `design-mockups.md` (+62 B: 10.055 B; con marcadores, 10.130 B).
- Medidas: confirmadas 48×48 dp con 8 dp de separación (Material 3, accesibilidad), indicador de 56×32 dp y barra de 64 dp (80 dp la alta de la base) en los tokens de componentes de Material 3 (versión 41.1.19), y 17 pt por defecto y 11 pt mínimo en iOS (HIG, Tipografía). Sigue `(unconfirmed)`: cuerpo de 16 sp en Android; las demás alturas de barra de la plantilla son punto de partida. No se pudo leer la tabla de medidas de la página de Material (se carga con imágenes).
- Spec `design-mockups-harness`: nuevo requisito «Phone use is asked once and governs phone mockups», con cinco escenarios. `openspec validate --strict` pasa. Se editó la spec directamente porque el trabajo es ODD; no hay change de OpenSpec.
- Sin verificar: la viñeta del botón flotante es solo guía; la plantilla no tiene botón flotante, así que no hay nada que medir.
- Pruebas: `internal/harness/config`, `internal/install`, `internal/catalog`, `assets` y `eval/...` sin fallas, con los golden regenerados (`inventory_sources.golden`, `no_team_install.golden.json`, `docs/inventario-contexto.md`).

