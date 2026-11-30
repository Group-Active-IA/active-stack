<!--
PR de la interfaz visual. La base es main-UI, nunca main.
Reglas: docs/reglas-para-trabajar-en-la-ui.md
-->

## Cambio

- Ficha:
- Change de OpenSpec:
- Rama (`uiNN-descripcion-UI`):
- Base: `main-UI`

## Qué se hizo

## Fuera de los paquetes de la UI

<!-- Va en su propio PR. Si tocás backup, filemerge, pipeline, install o uninstall, es governance ALTO. -->

- [ ] Este PR no toca paquetes fuera de la UI

## Evidencia de pruebas (Windows y Linux)

- [ ] `go test ./...`
- [ ] `go vet ./...`
- [ ] Build de la PWA (si ya existe)
- [ ] `openspec validate --strict` de los changes tocados

## Capturas de pantalla

## Antes de pedir revisión

- [ ] La rama tiene lo último de `main-UI`
- [ ] Un solo cambio en este PR
- [ ] Etiqueta `UI`
- [ ] Revisión pedida a alguien distinto del autor
