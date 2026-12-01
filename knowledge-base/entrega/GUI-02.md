# GUI-02 · `active-stack gui` levanta un servidor local seguro

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F1 (hito A) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: **fusionada** ([PR #107](https://github.com/Group-Active-IA/active-stack/pull/107)).
- Change de OpenSpec: `gui-servidor-seguro`, todavía sin crear.
- Rama: `ui02-gui-servidor-seguro-UI` desde `main-UI`, PR a `main-UI`.

## Campos de equipo

- **Resultado:** `active-stack gui` levanta un servidor local seguro.
- **Depende de:** GUI-00.
- **Zona:** `cmd/active-stack/gui.go`, `internal/gui/server/`.
- **Modo:** SDD
- **Responsable:** Gianfranco Canciani (`Gianfranco05`)
- **Revisa:** Giuliano Espejo Mezzabotta (`Giuliano-Espejo`)
- **Governance:** alto.

## Criterios de aceptación

- [ ] Escucha solo en `127.0.0.1`; si el puerto está ocupado, avisa y ofrece otro.
- [ ] Acceso con código de un solo uso canjeado por cookie `HttpOnly` y `SameSite` estricto.
- [ ] Rechaza pedidos sin acceso o con `Host` u `Origin` ajenos.
- [ ] Una prueba demuestra que no lee credenciales de ningún agente.

## Cómo retomar

1. Leé esta ficha, el [índice](../../docs/gui/index.md) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md). Compará con `git` antes de dar algo por hecho.
2. Confirmá que las dependencias estén fusionadas.
3. Creá la rama indicada arriba y proponé el change `gui-servidor-seguro`.

## Uso y cierre

Evidencia de tiempo, tokens y costo: pendiente.
