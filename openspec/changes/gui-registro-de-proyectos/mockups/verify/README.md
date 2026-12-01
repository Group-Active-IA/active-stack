# Verificación visual · GUI-12

2026-12-01. Binario compilado desde el commit de producto `72c907a`, servido por el comando local desde un directorio temporal, con HOME descartable, acceso canjeado y el frontend embebido. Chrome completó el selector de carpetas, la inspección de marcadores y ambos diálogos de confirmación. El script comprobó ausencia de desborde horizontal, excepciones de JavaScript y fallos de red de la aplicación.

| Estado | 390 × 844 | 1440 × 900 |
|---|---|---|
| Abrir e inspeccionar | [Captura](mobile-open.png) | [Captura](desktop-open.png) |
| Crear, confirmación | [Captura](mobile-create-confirm.png) | [Captura](desktop-create-confirm.png) |
| Clonar, confirmación | [Captura](mobile-clone-confirm.png) | [Captura](desktop-clone-confirm.png) |

Comparación con la [revisión aprobada](../GUI-12/index.html). Se mantiene el orden de los tres orígenes, el panel de inspección y la acción primaria. Diferencias menores: se usa la navegación de producción, la ruta absoluta se trunca visualmente en el campo móvil y la confirmación explica las consecuencias reales. El selector enumera directorios visibles dentro del HOME. La inspección solo detecta marcadores; un archivo de fundación ausente se presenta como «Sin detectar».

La creación con Git se ejercitó en pruebas aisladas. Un probe aparte clonó un repositorio público de prueba por HTTPS en HOME temporal y leyó su README a través del ID inscrito. Clonación SSH y autenticación en repositorios privados quedan sin verificación real.
