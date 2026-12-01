# Verificación visual de Catálogo

2026-12-01, Chromium sobre el binario darwin/amd64 compilado localmente. Código: `09e35a3`.

| Pantalla | Viewport | Mockup aprobado | Implementación | Resultado |
|---|---|---|---|---|
| Catálogo | 1440 × 900 | [Escritorio](../GUI-05/previews/desktop.png) | [Escritorio](desktop.png) | Tres columnas. Filtros y tarjetas en el orden visual aprobado. Sin desbordamiento horizontal. |
| Catálogo | 390 × 844 | [Móvil](../GUI-05/previews/mobile.png) | [Móvil](mobile.png) | Una columna, filtros en dos líneas y menú plegable. Sin desbordamiento horizontal. |

Reproducción: arrancar el ejecutable desde un directorio sin `web/dist`, abrir la URL de canje y navegar a Catálogo. El navegador cargó 60 entradas, aplicó el filtro Skill y no registró excepciones de ejecución. Los recursos del documento se cargaron del mismo origen.

Diferencias menores observadas en ambas medidas:

- Se conserva la navegación global de GUI-04, con selector de idioma, menú y estado local. El título usa la escala compartida del producto.
- La base de datos real determina el orden, los nombres, las descripciones, los tipos y la altura de las tarjetas. La pantalla omite la etiqueta de datos de ejemplo.
- Los nombres extensos pueden ocupar varias líneas. En móvil, el ajuste de los filtros cambia con el ancho útil y conserva acceso a todas las opciones.

Validación visual acotada a Catálogo. Los estados vacíos y la recuperación tras error se comprobaron mediante las pruebas web.
