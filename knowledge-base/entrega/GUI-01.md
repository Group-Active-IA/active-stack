# GUI-01 · Los PR corren pruebas automáticas

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F1 (hito A) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: **fusionada** ([PR #108](https://github.com/Group-Active-IA/active-stack/pull/108)).
- Change de OpenSpec: [`ci-pr`](../../openspec/changes/ci-pr/proposal.md).
- Rama: `feat/ci-pr` desde `main`, PR a `main`.

## Campos de equipo

- **Resultado:** Los PR corren pruebas automáticas.
- **Depende de:** GUI-00.
- **Zona:** `.github/workflows/`.
- **Modo:** SDD
- **Responsable:** Matías Torres (`MatyAlts`)
- **Revisa:** Gianfranco Canciani (`Gianfranco05`)
- **Governance:** medio.

## Criterios de aceptación

- [ ] `go test ./...` y `go vet ./...` corren en Windows y Linux en cada PR a `main-UI` y a `main`.
- [ ] `openspec validate --strict` de los changes tocados corre en el PR.
- [ ] El check queda obligatorio en `main-UI`.

## Antes de empezar

Sirve a `main`: la rama sale de `main`, el PR va a `main` y llega a `main-UI` por la sincronización. Puede fallar al inicio por pruebas que dependen de la máquina.

## Cómo retomar

1. Leé esta ficha, el [índice](../../docs/gui/index.md) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md). Compará con `git` antes de dar algo por hecho.
2. Confirmá que las dependencias estén fusionadas.
3. Creá la rama indicada arriba y proponé el change `ci-pr`.

## Uso y cierre

Evidencia de tiempo, tokens y costo: pendiente.
