# GUI-24 · Chat con OpenCode

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F7 (hito C) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: PR abierto a `main-UI`, pendiente de revisión agrupada ([PR #140](https://github.com/Group-Active-IA/active-stack/pull/140)). Chat y alternativa de terminal probados en navegador con un proceso simulado.
- Change de OpenSpec: `gui-driver-opencode`.
- Rama: `ui24-gui-driver-opencode-UI` desde `main-UI`, PR a `main-UI`.

## Campos de equipo

- **Resultado:** Chat con OpenCode.
- **Depende de:** GUI-23.
- **Zona:** `internal/gui/drivers/opencode/`.
- **Modo:** SDD
- **Responsable:** Matías Torres (`MatyAlts`)
- **Revisa:** Emiliano Caceres (`cachi001`)
- **Governance:** medio.

## Criterios de aceptación

- [ ] OpenCode usa el driver ACP si pasó la prueba 5.
- [ ] Ninguna pantalla cambia por nombre de agente.

Los proveedores y modelos salen de OpenCode. Si Claude Agent no funciona por ACP, se ofrece terminal para ese proveedor. La prueba usa OpenCode v2 y una cuenta conectada en la CLI oficial.

## Cómo retomar

1. Leé esta ficha, el [índice](../../docs/gui/index.md) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md). Compará con `git` antes de dar algo por hecho.
2. Confirmá que las dependencias estén fusionadas.
3. Creá la rama indicada arriba y proponé el change `gui-driver-opencode`.

## Uso y cierre

Evidencia de tiempo, tokens y costo: pendiente.
