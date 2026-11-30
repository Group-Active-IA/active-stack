# GUI-10 · Instalar, reinstalar, desinstalar y permisos desde la interfaz

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F2 (hito A) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: pendiente. Reparto aprobado el 2026-11-30.
- Change de OpenSpec: `gui-maquina-acciones`, todavía sin crear.
- Rama: `ui10-gui-maquina-acciones-UI` desde `main-UI`, PR a `main-UI`.

## Campos de equipo

- **Resultado:** Instalar, reinstalar, desinstalar y permisos desde la interfaz.
- **Depende de:** GUI-07, GUI-08, GUI-09.
- **Zona:** `internal/gui/`, `web/src/screens/`.
- **Modo:** SDD
- **Responsable:** Giuliano Espejo Mezzabotta (`Giuliano-Espejo`)
- **Revisa:** Emiliano Caceres (`cachi001`)
- **Governance:** alto.

## Criterios de aceptación

- [ ] Toda escritura muestra vista previa y crea backup.
- [ ] Un fallo provocado a mitad de instalación deja todo restaurado.
- [ ] La interfaz y la TUI producen el mismo `installation.json`.

## Cómo retomar

1. Leé esta ficha, el [índice](../../docs/gui/index.md) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md). Compará con `git` antes de dar algo por hecho.
2. Confirmá que las dependencias estén fusionadas.
3. Creá la rama indicada arriba y proponé el change `gui-maquina-acciones`.

## Uso y cierre

Evidencia de tiempo, tokens y costo: pendiente.
