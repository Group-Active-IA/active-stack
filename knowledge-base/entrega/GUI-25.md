# GUI-25 · Consumo y evidencia de uso

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F7 (hito C) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: PR abierto a `main-UI`, pendiente de revisión agrupada ([PR #141](https://github.com/Group-Active-IA/active-stack/pull/141)). Contadores y cupo de Codex comprobados con el cliente oficial. La exportación se verificó con evidencia sintética y un PR histórico fusionado.
- Change de OpenSpec: `gui-uso-y-evidencia`.
- Rama: `ui25-gui-uso-y-evidencia-UI` desde `main-UI`, PR a `main-UI`.

## Campos de equipo

- **Resultado:** Consumo y evidencia de uso.
- **Depende de:** GUI-22, GUI-24.
- **Zona:** `internal/consumption/`, `web/src/screens/`.
- **Modo:** SDD
- **Responsable:** Matías Torres (`MatyAlts`)
- **Revisa:** Gianfranco Canciani (`Gianfranco05`)
- **Governance:** medio.

## Criterios de aceptación

- [ ] Sin fuente de cupo se lee «No disponible».
- [ ] La evidencia generada pasa el validador de `usage.py`.
- [ ] El costo con suscripción se rotula como equivalente de API.

## Cómo retomar

1. Leé esta ficha, el [índice](../../docs/gui/index.md) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md). Compará con `git` antes de dar algo por hecho.
2. Confirmá que las dependencias estén fusionadas.
3. Creá la rama indicada arriba y proponé el change `gui-uso-y-evidencia`.

## Uso y cierre

Evidencia de tiempo, tokens y costo: pendiente.
