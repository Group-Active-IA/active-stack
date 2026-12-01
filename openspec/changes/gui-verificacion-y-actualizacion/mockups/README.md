# Actualizaciones · GUI-11

Sistema de diseño revisión 2. Aprobación de Matías Torres, 2026-12-01. Manifiesto del paquete `db8e08792b820b7022a90decb524d324a4114df5898c8730b06376126602e824`.

Abrir [HTML aprobado](approved/index.html) o consultar las [capturas aprobadas](approved/previews/).

## Verificación del producto

Chrome con Playwright, ejecutable real y HOME temporal. Se abrió la ruta Actualizaciones, se consultaron el resumen y el informe JSON autenticados y se verificaron las respuestas 200. La oferta de versión usada para capturar el diálogo fue simulada en el navegador. Se canceló la confirmación sin invocar el endpoint de aplicación. El ciclo de procesos y la recuperación del binario se comprueban por separado con archivos y procesos descartables.

| Estado | 390 × 844 | 1440 × 900 |
|---|---|---|
| Verificación | [captura](verify/mobile-verificar.png) | [captura](verify/desktop-verificar.png) |
| Confirmación | [captura](verify/mobile-preview.png) | [captura](verify/desktop-preview.png) |

Sin desborde horizontal ni excepciones JavaScript. Se observaron el 404 de favicon heredado y la cancelación de metadatos durante el canje.

Diferencias menores en ambos tamaños: el shell real mantiene navegación, selector de idioma e indicador local. El historial vacío usa el componente común y la vista añade acceso al JSON y a la versión exacta revisada. Se verificaron el resumen, la verificación y la confirmación en móvil y escritorio.
