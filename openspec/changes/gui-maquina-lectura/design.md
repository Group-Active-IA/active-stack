## Lectura local

El endpoint `GET /api/v1/machine` usa la misma autenticación que Catálogo. El servidor recibe una función de datos del comando y continúa sin acceso a archivos. Los agentes candidatos se derivan de las referencias del catálogo. Para agentes y dependencias se consulta PATH sin ejecutar programas. El resultado negativo solo indica que el programa no está en PATH. GUI-07 separará este dato de la sesión y de la configuración.

Los respaldos se consultan con `app.ListBackups`, que enumera los slots existentes del motor anterior y excluye copias temporales por arnés. Se proyectan ID, fecha y cantidad de archivos, sin publicar contenido, rutas ni descripciones. Un fallo de lectura se distingue de un almacén vacío. GUI-10 debe incluir también los respaldos manuales y previos a restaurar de GUI-09 mediante `backup.Operations.List` o la API de aplicación que lo envuelva. El alcance de GUI-06 no agrega esa dependencia de motor.

Las pestañas reutilizan el componente de teclado. La ruta de Backups abre directamente esa pestaña. Los estados vacíos y las detecciones negativas conservan la misma semántica en los dos idiomas.

## UI Mockups

- Design system revision: 2
- Decision: provided, 2026-12-01
- Mockups: [HTML aprobado y capturas](mockups/approved/index.html), basado en Fusión, propuesta p05 y p07
- Approval: approved (2026-12-01, by Matías Torres)
- Preview: rendered (2026-12-01, mockups/approved/previews/)
- Visual verify: differences (2026-12-01, mockups/verify/)
