# Verificación visual · GUI-14

2026-12-01. Binario compilado desde `85f1522` con frontend embebido, ejecutado desde una carpeta temporal con HOME descartable. Chrome accedió con la sesión del comando, registró el proyecto de prueba y comprobó el árbol de archivos, el progreso, el diagrama SVG y la vista previa del destino antes de navegar. Sin desborde horizontal, errores JavaScript ni solicitudes fallidas visibles en las cuatro capturas.

| Estado | 390 × 844 | 1440 × 900 |
|---|---|---|
| Árbol, tareas y diagrama | [Captura](mobile-progress-diagram.png) | [Captura](desktop-progress-diagram.png) |
| Vista previa del enlace | [Captura](mobile-external-link-preview.png) | [Captura](desktop-external-link-preview.png) |

Respecto del [mockup aprobado](../GUI-14/index.html), se mantiene el árbol junto al documento en escritorio y apilado en móvil, con progreso, diagrama y diálogo del enlace. Diferencias menores: el árbol expone los niveles reales de la carpeta, el progreso precede al contenido Markdown y el diálogo incorpora una acción explícita para abrir. La ubicación dentro del proyecto y la fuente del diagrama son visibles. El enlace externo de prueba quedó en el diálogo.

## Cobertura del renderizador

Las pruebas renderizan el flujo de dependencias de `CHANGES.md`, la secuencia y los estados de `docs/gui/propuesta.md` y el grafo Git de `docs/reglas-para-trabajar-en-la-ui.md`. Otros tipos, diagramas demasiado grandes o errores de sintaxis muestran la fuente Markdown editable. Se omiten estilos, contenido activo, enlaces y referencias de recursos externos en el SVG generado, y se aplica el tema mediante CSS empaquetado. La salida no abre enlaces configurados dentro del diagrama.

El ZIP embebido completo de esta rama pesa 361726 bytes. La primera alternativa con ELK generaba un ZIP de 723942 bytes antes del merge de GUI-10. El renderizador definitivo se carga cuando aparece un diagrama.
