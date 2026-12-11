## Context

Ver proposal.md. Datos verificados el 11/12/2026 con Claude Code 2.1.319 en `main-UI` `8904bc2`:

- El chat manda el PDF entero como bloque `document` (`drivers/claude/attachments.go`). Claude Code no controla páginas ni tamaño de ese bloque: un PDF de 120 páginas y otro de 25 MB enviados por stream-json pasaron directo a la API (prueba con la API desconectada). Su aviso «PDF too large (max 100 pages, 20MB)» es para la lectura de archivos de la carpeta.
- Límites de la API ([PDF support](https://platform.claude.com/docs/en/build-with-claude/pdf-support), [Context windows](https://platform.claude.com/docs/en/build-with-claude/context-windows)): 100 páginas con modelos de 200.000 tokens (Haiku 4.5), 600 con los de 1.000.000 (Opus 5.5, Sonnet 5.5, Haiku 5.5, Fable). Tamaño de pedido: la documentación indica 32 MB y 128 MB en páginas distintas.
- Costo medido: el PDF de 45 páginas de V31 sumó ~90.000 tokens en el chat y 91.429 en Claude Code normal; texto más imagen por página.
- Claude no informa antes de enviar el contexto de cada modelo ni el esfuerzo que aplicará; sí informa el modelo efectivo en el evento `init` y, en `initialize`, `supportsEffort` y `supportedEffortLevels` por modelo (Haiku 4.5 sin niveles).
- El historial guardado de Claude escribe el mensaje con el PDF en una línea de 8 MB; el panel descarta líneas de más de 4 MiB (`session/transcripts.go:25`).
- El contador del chat suma entrada y salida (`ChatAgente.tsx:654`); el evento de uso ya trae los tokens de caché.

## Goals / Non-Goals

**Goals:** comportarse como Claude Code y Claude Desktop en lo que la persona ve y gasta, sin ampliar permisos.

**Non-Goals:** reabrir pestañas solas al reiniciar el panel (un proceso por pestaña); activar el guardado por defecto (decisión de privacidad del equipo); tocar el driver de Codex o los archivos de PR abiertas de Codex.

## Decisions

1. **Tope de PDF 30 MB, completo hasta 600 páginas.** 30 MB queda por debajo del menor tamaño de pedido documentado (32 MB). No se aplica el corte de 100 páginas de la app de Claude: el chat usa Claude Code y la API, que con modelos de 1M aceptan 600. Alternativa descartada: recortar a 100 como la app, que pierde imágenes que el modelo sí puede leer.
2. **Solo texto como documento de texto plano.** Con más de 600 páginas, o cuando la persona elige «Enviar solo el texto» tras un rechazo, el navegador extrae el texto con la biblioteca ya usada para Codex y se envía como bloque `document` de texto plano, no dentro del mensaje (que tiene un tope de 64 KiB). Requiere verificar que Claude Code acepte ese bloque.
3. **Aviso de páginas y tokens, sin confirmación.** Estimación de 2.000 tokens por página, según lo medido. Claude Desktop no pide confirmación y la persona tampoco la quiere.
4. **Historial leído por partes.** Al retomar, cada línea se lee en tramos y se descarta el contenido de bloques `document` e `image` sin acumularlo, conservando su texto y una marca de adjunto. Alternativa descartada: subir el tope de línea a ~48 MiB, por memoria.
5. **Modelo al retomar desde el historial.** Se toma el modelo del último mensaje de Claude en el historial y se pasa al retomar, como ya hace la terminal. Antes se verifica si Claude Code lo recupera solo.
6. **«Predeterminado (X)».** El modelo sale del evento `init`; el esfuerzo, de `~/.claude/settings.json` en solo lectura con la precedencia de Claude (valor del modelo en `modelSettings`, después `effortLevel`). Sin valor configurado, solo «Predeterminado».
7. **Niveles por modelo** desde `initialize`. Volver a «Predeterminado» requiere verificar cómo borra Claude Code el esfuerzo con la sesión abierta; si no puede, aplica al próximo chat y se avisa.
8. **Motivo del fallo** a partir del resultado con error de Claude Code, con textos propios para contexto excedido, cupo y PDF rechazado.
9. **Compactar** solo si Claude Code acepta `/compact` por stream-json; se verifica antes.

## Risks / Trade-offs

- [Un PDF completo de cientos de páginas consume cientos de miles de tokens] → el aviso de páginas y tokens antes de enviar.
- [El límite de 600 páginas y el de tamaño son de la documentación, no medidos] → el rechazo de Claude se traduce y ofrece el texto.
- [Leer `settings.json` puede quedar desfasado si Claude cambia la precedencia] → solo lectura, solo para mostrar; Claude decide igual.
- [Choques con PR abiertas que tocan `chat_http.go`, `transcripts.go`, `ChatAgente.tsx`, `SesionesTerminal.tsx` e i18n] → actualizar la rama con `main-UI` cuando se mergeen.
