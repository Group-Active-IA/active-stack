# GUI-21 · Aprobar y rechazar viendo el cambio

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F6 (hito C) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: PR abierto a `main-UI`, pendiente de revisión agrupada ([PR #136](https://github.com/Group-Active-IA/active-stack/pull/136)). Vista de diff, decisión única y rechazo comprobados con un proceso simulado. El control con agentes reales sigue NO VERIFICADO.
- Change de OpenSpec: `gui-autorizaciones`.
- Rama: `ui21-gui-autorizaciones-UI` desde `main-UI`, PR a `main-UI`.

## Campos de equipo

- **Resultado:** Aprobar y rechazar viendo el cambio.
- **Depende de:** GUI-20.
- **Zona:** `internal/gui/session/`, `web/src/screens/`.
- **Modo:** SDD
- **Responsable:** Matías Torres (`MatyAlts`)
- **Revisa:** Giuliano Espejo Mezzabotta (`Giuliano-Espejo`)
- **Governance:** alto.

## Criterios de aceptación

- [ ] Prueba 6 resuelta: se exige por ruta, o la etiqueta pasa a informativa o se quita.
- [ ] Rechazar deja el archivo intacto.
- [ ] Con permisos amplios se avisa que habrá escrituras sin preguntar.
- [ ] Aprobación vencida, evento repetido y proceso caído tienen prueba automática.

## Antes de empezar

Primer paso: prueba 6.

## Cómo retomar

1. Leé esta ficha, el [índice](../../docs/gui/index.md) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md). Compará con `git` antes de dar algo por hecho.
2. Confirmá que las dependencias estén fusionadas.
3. Creá la rama indicada arriba y proponé el change `gui-autorizaciones`.

## Uso y cierre

Evidencia de tiempo, tokens y costo: pendiente.
