# GUI-20 · Chat con Claude Code

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F6 (hito C) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: PR abierto a `main-UI`, pendiente de revisión agrupada ([PR #135](https://github.com/Group-Active-IA/active-stack/pull/135)). Prueba de suscripción Claude NO VERIFICADA. Se verificó conversación y alternativa de terminal con un proceso simulado.
- Change de OpenSpec: `gui-driver-claude`.
- Rama: `ui20-gui-driver-claude-UI` desde `main-UI`, PR a `main-UI`.

## Campos de equipo

- **Resultado:** Chat con Claude Code.
- **Depende de:** GUI-16, GUI-17.
- **Zona:** `internal/gui/drivers/claude/`, `web/src/agents/`.
- **Modo:** SDD
- **Responsable:** Matías Torres (`MatyAlts`)
- **Revisa:** Giuliano Espejo Mezzabotta (`Giuliano-Espejo`)
- **Governance:** alto.

## Criterios de aceptación

- [ ] Prueba 1 resuelta.
- [ ] Contrato `AgentDriver` definido.
- [ ] Si el driver falla, se puede seguir en terminal.

## Antes de empezar

La prueba 1 usa Claude Code oficial con una suscripción y sin API key. Si el entorno de implementación carece de esa cuenta, la prueba real queda pendiente para una persona con suscripción. La consulta de términos sigue pendiente para el eventual pase de main-UI a main. El chat puede desactivarse desde la interfaz.

## Cómo retomar

1. Leé esta ficha, el [índice](../../docs/gui/index.md) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md). Compará con `git` antes de dar algo por hecho.
2. Confirmá que las dependencias estén fusionadas.
3. Creá la rama indicada arriba y proponé el change `gui-driver-claude`.

## Uso y cierre

Evidencia de tiempo, tokens y costo: pendiente.
