# GUI-03 · Capa de aplicación común extraída de `headless`

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F1 (hito A) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: en revisión. PR [#113](https://github.com/Group-Active-IA/active-stack/pull/113) abierto hacia `main-UI`, revisión pedida a Emiliano Caceres.
- Change de OpenSpec: `gui-capa-compartida`, activo, con archivo pendiente tras la integración.
- Rama: `ui03-gui-capa-compartida-UI` desde `main-UI`, PR a `main-UI`.

## Campos de equipo

- **Resultado:** Capa de aplicación común extraída de `headless`.
- **Depende de:** GUI-00.
- **Zona:** `internal/app/`, `cmd/active-stack/headless/`.
- **Modo:** SDD
- **Responsable:** Giuliano Espejo Mezzabotta (`Giuliano-Espejo`)
- **Revisa:** Emiliano Caceres (`cachi001`)
- **Governance:** medio.

## Criterios de aceptación

- [x] El comportamiento no cambia.
- [x] Las pruebas de la TUI y del contrato de Windows siguen en verde.

## Antes de empezar

PR propio. Destino: `main-UI` (decisión del responsable, 2026-11-30).

## Cómo retomar

1. Leé esta ficha, el [índice](../../docs/gui/index.md) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md). Compará con `git` antes de dar algo por hecho.
2. Si el PR [#113](https://github.com/Group-Active-IA/active-stack/pull/113) todavía no se fusionó, seguí la revisión de Emiliano Caceres.
3. Pendiente aparte, en `main`: el defecto de `windows uninstall --strategy restore` y el buffer `plain` sin uso, derivados a un change propio (decisión del responsable, 2026-11-30); su fusión actualiza los goldens de `windows_contract_flows_golden_test.go` en la siguiente sincronización de `main-UI`.

## Uso y cierre

Grupos 3-7 (subagentes constructor): ~874.871 tokens, ~51 min de cómputo. Grupos 0-2:
~30 min (sesión anterior, sin medición de tokens). Checkpoints 2.8 y 6.5: tiempo de
espera de la revisión de Emiliano Caceres, no cómputo. Costo en moneda: no calculado
(plan Claude Pro/Max del responsable, sin costo marginal por token en esta sesión).
Detalle completo: `openspec/changes/gui-capa-compartida/informes/apply-7-verificacion-final.md`.
