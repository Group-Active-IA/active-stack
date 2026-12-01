# GUI-22 · Chat con Codex

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F7 (hito C) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: PR abierto a `main-UI`, pendiente de revisión agrupada ([PR #138](https://github.com/Group-Active-IA/active-stack/pull/138)). Chat con suscripción ChatGPT y sin API key probado con un permiso aprobado y uno rechazado.
- Change de OpenSpec: `gui-driver-codex`.
- Rama: `ui22-gui-driver-codex-UI` desde `main-UI`, PR a `main-UI`.

## Campos de equipo

- **Resultado:** Chat con Codex.
- **Depende de:** GUI-21.
- **Zona:** `internal/gui/drivers/codex/`.
- **Modo:** SDD
- **Responsable:** Matías Torres (`MatyAlts`)
- **Revisa:** Emiliano Caceres (`cachi001`)
- **Governance:** medio.

## Criterios de aceptación

- [ ] Prueba 2 resuelta y versiones probadas fijadas.
- [ ] Ninguna pantalla cambia por nombre de agente.

## Antes de empezar

La prueba 2 usa la sesión de ChatGPT en la CLI oficial mediante app-server, sin API key. La consulta de términos sigue pendiente para el eventual pase de main-UI a main. El chat puede desactivarse desde la interfaz.

## Cómo retomar

1. Leé esta ficha, el [índice](../../docs/gui/index.md) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md). Compará con `git` antes de dar algo por hecho.
2. Confirmá que las dependencias estén fusionadas.
3. Creá la rama indicada arriba y proponé el change `gui-driver-codex`.

## Uso y cierre

Evidencia de tiempo, tokens y costo: pendiente.
