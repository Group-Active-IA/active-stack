# Tasks

## 1. Contrato en active-orchestrator

- [x] 1.1 Escribir las pruebas de contrato de la fase: obligatoria, `none` válido, orden antes de `kb`, `ok` no la responde y sin proveedor recomendado. Verificar que fallan antes del cambio.
- [x] 1.2 Agregar `infrastructure` a la tabla de fases, los beneficios y `assets/phase-catalog.json`. Verificar con `test_phase_catalog_asset.py`.
- [x] 1.3 Escribir la sección de la fase: preguntas, plantillas locales, credenciales, repositorio público, registro y aviso de plataforma sin soporte. Verificar con las pruebas de 1.1.
- [x] 1.4 Actualizar el selector nativo y la lista numerada (D4). Verificar que las pruebas actuales de selección siguen pasando.
- [x] 1.5 Actualizar los ejemplos de estado y las reglas para retomar fundaciones terminadas y a medias. Verificar con una prueba por cada caso.
- [x] 1.6 Conectar `:devops` con la fase y con el flujo de evolución. Verificar con `test_standalone_actions_are_documented`.
- [x] 1.7 Actualizar el `README.md` de la skill, con un ejemplo del archivo local. Verificar que el JSON del ejemplo es válido.
- [ ] 1.8 Usar el texto «Ninguno por ahora» en el selector, la lista numerada y el `README.md` (D1). Verificar con las pruebas de contrato.
- [ ] 1.9 Documentar los campos obligatorios y opcionales del archivo de plantillas (D5). Verificar con pruebas de una plantilla incompleta, una con solo `id` y `name`, y un `id` repetido.

## 2. Comprobación en fundaciones de ensayo

- [x] 2.1 Recorrer en Claude Code, en carpetas temporales: «Ninguno», proveedor escrito a mano sin plantilla, y combinación habitual. Guardar el estado resultante de cada una como evidencia.
- [x] 2.2 Recorrer una fundación terminada y una a medias. Comprobar que no se repite ninguna fase completa.
- [x] 2.3 Repetir «Ninguno» y un proveedor con plantilla en Codex, con la lista numerada si no hay selector. Registrar lo observado o la razón por la que no se pudo.
- [x] 2.4 Comprobar con una plantilla de ejemplo que el roadmap incluye su incorporación y no vuelve a construir lo que resuelve.

## 3. Integración en Active Stack

- [ ] 3.1 Con el PR de `active-orchestrator` fusionado, actualizar `ref` en `harnesses.yaml` y en las dos pruebas que lo fijan. Verificar con `go test ./internal/catalog/...`.
- [ ] 3.2 Actualizar `README.md`, `CHANGES.md` y la descripción del catálogo en ambos idiomas. Verificar con `go test ./...`.

## 4. Interfaz visual, en `main-UI`

- [ ] 4.1 Actualizar en un mismo PR el `ref`, la copia de `phase-catalog.json` y `foundationCatalogPin`. Verificar con `go test ./internal/gui/...`.
- [ ] 4.2 Hacer que la decisión registrada valga como evidencia de `infrastructure`, y agregar su dependencia en `agents`. Verificar con pruebas de `none`, `configured` y sin decidir.
- [ ] 4.3 Agregar nombre, descripción y requisitos en `es.ts` y `en.ts`, y marcarla como decisión obligatoria. Verificar con las pruebas web y una captura en escritorio y celular.
