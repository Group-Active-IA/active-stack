# Operaciones · GUI-10

Sistema de diseño revisión 2. Mockup aprobado por Matías Torres el 2026-12-01. Manifiesto del paquete: `db8e08792b820b7022a90decb524d324a4114df5898c8730b06376126602e824`.

Abrir [HTML aprobado](approved/index.html) o consultar las [capturas aprobadas](approved/previews/).

## Verificación

Chrome con Playwright, servidor y frontend embebido del ejecutable real. Para cada viewport se usó un HOME aislado con configuración ficticia y PATH sin proveedores. Se seleccionó Claude Code y Permisos estricto, se revisó el plan y se canceló. La cancelación devolvió 204 y no creó el recibo. Se revisó de nuevo y aplicó. La API devolvió 200 y el producto mostró el resultado; el recibo guardó el nivel estricto. No se invocó una instalación real ni se leyeron credenciales. Se cerraron servidores y navegador.

| Estado | 390 × 844 | 1440 × 900 |
|---|---|---|
| Formulario | [captura](verify/mobile-operacion.png) | [captura](verify/desktop-operacion.png) |
| Diálogo con el plan | [captura](verify/mobile-preview.png) | [captura](verify/desktop-preview.png) |
| Resultado | [captura](verify/mobile-resultado.png) | [captura](verify/desktop-resultado.png) |

No hubo desborde horizontal, excepciones JavaScript ni errores de las rutas de operaciones. Se observó el 404 de favicon del shell base y una navegación que canceló la solicitud de metadatos. El formulario y el resultado se capturaron en página completa.

Diferencias menores en ambos tamaños: el shell real conserva selector de idioma y navegación completa. Las filas, las opciones de permisos y las rutas se construyen con datos del equipo de prueba. El diálogo conserva etapas, destinos, cancelación y confirmación. La verificación en navegador cubre el cambio de permisos en ambos tamaños. Las variantes de respaldo y restauración y la recuperación ante un fallo se verificaron con pruebas de integración de Go.
