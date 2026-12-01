# GUI-03 · Capa de aplicación común extraída de `headless`

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F1 (hito A) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: pendiente. Reparto aprobado el 2026-11-30.
- Change de OpenSpec: `gui-capa-compartida`, todavía sin crear.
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

- [ ] El comportamiento no cambia.
- [ ] Las pruebas de la TUI y del contrato de Windows siguen en verde.

## Antes de empezar

PR propio. Destino según a quién sirva: `(TBD)` al proponer el change.

## Cómo retomar

1. Leé esta ficha, el [índice](../../docs/gui/index.md) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md). Compará con `git` antes de dar algo por hecho.
2. Confirmá que las dependencias estén fusionadas.
3. Creá la rama indicada arriba y proponé el change `gui-capa-compartida`.

## Uso y cierre

Grupos 3-7 (subagentes constructor): ~874.871 tokens, ~51 min de cómputo. Grupos 0-2:
~30 min (sesión anterior, sin medición de tokens). Checkpoints 2.8 y 6.5: tiempo de
espera de la revisión de Emiliano Caceres, no cómputo. Costo en moneda: no calculado
(plan Claude Pro/Max del responsable, sin costo marginal por token en esta sesión).
Detalle completo: `openspec/changes/gui-capa-compartida/informes/apply-7-verificacion-final.md`.
