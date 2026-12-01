# GUI-05 · Catálogo completo y registro de componentes

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F1 (hito A) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: PR abierto a `main-UI`, pendiente de revisión agrupada ([PR #121](https://github.com/Group-Active-IA/active-stack/pull/121)).
- Change de OpenSpec: `gui-catalogo-y-registro`.
- Rama: `ui05-gui-catalogo-y-registro-UI` desde `main-UI`, PR a `main-UI`.

## Campos de equipo

- **Resultado:** Catálogo completo y registro de componentes.
- **Depende de:** GUI-02, GUI-03, GUI-04.
- **Zona:** `internal/gui/providers/`, `web/src/generic/`, `web/src/screens/`.
- **Modo:** SDD
- **Responsable:** Matías Torres (`MatyAlts`)
- **Revisa:** Emiliano Caceres (`cachi001`)
- **Governance:** medio.

## Criterios de aceptación

- [ ] Un arnés de prueba agregado al catálogo aparece sin tocar el frontend.
- [ ] El esquema JSON de la salida queda fijado por pruebas.
- [ ] El ejecutable generado por `release.yml` incluye el frontend. Verificar que `active-stack gui`, ejecutado desde el artefacto de release, sirve el `index.html` compilado y sus recursos embebidos sin depender de `web/dist` en disco. Registrar la corrida y el resultado. Esta comprobación completa la prueba 4 iniciada en [GUI-04](GUI-04.md).

## Cómo retomar

1. Leé esta ficha, el [índice](../../docs/gui/index.md) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md). Compará con `git` antes de dar algo por hecho.
2. Confirmá que las dependencias estén fusionadas.
3. Creá la rama indicada arriba y proponé el change `gui-catalogo-y-registro`.

## Uso y cierre

Evidencia de tiempo, tokens y costo: pendiente.
