# GUI-23 · Driver común ACP

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F7 (hito C) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: PR abierto a `main-UI`, pendiente de revisión agrupada ([PR #137](https://github.com/Group-Active-IA/active-stack/pull/137)). Arranque y cierre de ACP comprobados con OpenCode real. La prueba con Claude Agent por suscripción sigue NO VERIFICADA.
- Change de OpenSpec: `gui-driver-acp`.
- Rama: `ui23-gui-driver-acp-UI` desde `main-UI`, PR a `main-UI`.

## Campos de equipo

- **Resultado:** Driver común ACP.
- **Depende de:** GUI-21.
- **Zona:** `internal/gui/drivers/acp/`.
- **Modo:** SDD
- **Responsable:** Matías Torres (`MatyAlts`)
- **Revisa:** Emiliano Caceres (`cachi001`)
- **Governance:** medio.

## Criterios de aceptación

- [ ] Prueba 5 resuelta: sesión de OpenCode por ACP con permiso y diff.
- [ ] `AgentDriver` no cambia.

## Antes de empezar

La prueba 5 usa OpenCode v2 y Claude Agent a través de ACP, sin API key. Verifica mensaje, respuesta, diff, un permiso aprobado y otro rechazado. Registrar la salida real. Si solo Claude Agent queda fuera de ACP, ese proveedor se ofrece en terminal.

## Cómo retomar

1. Leé esta ficha, el [índice](../../docs/gui/index.md) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md). Compará con `git` antes de dar algo por hecho.
2. Confirmá que las dependencias estén fusionadas.
3. Creá la rama indicada arriba y proponé el change `gui-driver-acp`.

## Uso y cierre

Evidencia de tiempo, tokens y costo: pendiente.
