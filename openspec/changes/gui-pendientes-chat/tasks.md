## 1. PDF grandes en Claude `[revisar]`

- [x] 1.1 Verificar sin gastar tokens que Claude Code acepta un bloque `document` de texto plano por stream-json (API desconectada); registrar el resultado en verification.md.
- [x] 1.2 Subir el tope de PDF a 30 MB en navegador, HTTP del chat y validación del servidor, con el total de adjuntos acorde. Pruebas Go y web de los límites. **Reemplazado por GUI-28 (12/12):** el PDF de Claude ya no viaja dentro del mensaje: se sube a una carpeta temporal del chat (`~/.active-stack/adjuntos/<chat>/`, tope 100 MB) y Claude lo lee con la herramienta Read; los 30/32 MB quedan sin efecto.
- [x] 1.3 Contar páginas en el navegador y mostrar páginas, tokens aproximados y que se relee en cada mensaje. Más de 600 páginas: solo texto con aviso. Prueba web.
- [x] 1.4 Traducir el rechazo de un PDF por el modelo y ofrecer «Enviar solo el texto». Prueba con la API simulada.
- [x] 1.5 Prueba en vivo: PDF de 12 MB y 43 páginas con Haiku 4.5 o Haiku 5.5; captura en escritorio y celular.

## 2. Retomar en Claude `[revisar]`

- [x] 2.1 Leer el historial por partes sin acumular bloques de adjuntos y marcar el adjunto. Prueba Go con una línea de 10 MB.
- [x] 2.2 Verificar si Claude Code recupera el modelo al retomar; si no, pasarlo desde el historial. Prueba Go.
- [x] 2.3 Lista para retomar visible sin activar «Guardar». Prueba web.
- [x] 2.4 Prueba en vivo: retomar el chat del PDF; captura del historial y del modelo.

## 3. Modelo y esfuerzo

- [x] 3.1 Leer `supportsEffort` y `supportedEffortLevels` de `initialize`; ocultar el esfuerzo sin niveles. Pruebas Go y web.
- [x] 3.2 Mostrar «Predeterminado (modelo)» desde `init` y «Predeterminado (esfuerzo)» desde la configuración en solo lectura. Pruebas.
- [x] 3.3 Opción para volver a «Predeterminado»; verificar antes cómo lo acepta Claude Code. Prueba.
- [x] 3.4 Los botones del selector entran en una línea a 1440 px y 390 px; capturas.

## 4. Motivo de fallo, uso y compactar

- [x] 4.1 Motivo de un turno fallido con texto propio para contexto excedido y cupo. Prueba con la API simulada.
- [x] 4.2 Contador de tokens con caché. Prueba web y verificación contra el historial de Claude.
- [x] 4.3 Verificar si Claude Code acepta `/compact` por stream-json; si lo acepta, botón «Compactar». Si no, registrarlo y no implementarlo.

## 5. Limpieza

- [x] 5.1 Corregir el comentario de `permission_mode.go` y documentar que las fases SDD aceptan solo alias.

## 6. Etapa 2: Codex, solo navegador (sin driver de Codex ni archivos de PR abiertas)

- [x] 6.1 Corregir `textoPdf.ts` para que superar el tope dé «supera el máximo» y no «No se pudo leer». Prueba web.
- [x] 6.2 Tope de texto de Codex en 64 KiB, separado del de OpenCode. Prueba web.
- [x] 6.3 Menú de skills con `$` en cualquier posición del mensaje. Prueba web.
- [x] 6.4 Selector de esfuerzo de Codex visible al abrir. Verificar antes el costo de pedir el catálogo al abrir.

## 7. Cierre

- [x] 7.1 Go con detector de carreras donde se pueda, tests web, typecheck, build, OpenSpec estricto y CI en verde. Cerrada en GUI-28 (12/12): `go vet` y `go test ./internal/gui/...`, 544 pruebas web, typecheck y build en verde; el detector de carreras corre en la CI (en Windows local no hay cgo).
- [x] 7.2 Registrar en `docs/gui/Estado.md` la sección de la rama con los objetivos y lo pendiente.

## 8. Sumado durante la rama

- [x] 8.1 Aviso cuando Claude Code quita un PDF (`media_removed`) con «Enviar solo el texto».
- [x] 8.2 Destino «Anthropic» en el aviso de adjuntos.
- [x] 8.3 Correcciones de la revisión (compactar, esfuerzo al cambiar de modelo, «Predeterminado» solo en Claude, configuración de proyecto, adjuntos retenidos, accesibilidad, textos) y aviso de contexto (B15).
- [x] 8.4 Correcciones de las pruebas en vivo (esfuerzo en modelos no informados, ubicación del aviso, tokens por página según modelo, título de «Contexto», modelo al retomar, compactación en el historial).
- [x] 8.5 Menú `@` de archivos hacia adentro (B10) `[revisar]`.
- [x] 8.6 Recorrido del proyecto, costo de Codex por modelo (H8) y nota de alias (H12).
