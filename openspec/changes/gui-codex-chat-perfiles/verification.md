# Verificación del chat de Codex

Windows con MXC, Codex CLI 0.173.0 y GPT-6.2 Sol autenticado. Se abrió la aplicación compilada en loopback y se probaron proyectos Git y recibos descartables por perfil desde el navegador. Se comprobó el archivo físico con marcadores sintéticos y los resultados del comando publicados por el driver.

| Perfil | Lectura y ejecución desde la GUI | Escritura |
|---|---|---|
| Estricto | Marcador devuelto y `git --version` con código 0 | Escritura por shell bloqueada. El panel mostró el diff y aplicó el cambio concreto al aprobar. |
| Balanceado | Marcador devuelto y Git con código 0 | Creación y lectura del archivo de prueba dentro del proyecto. |
| Bypass | Marcador devuelto y Git con código 0 | Creación y lectura dentro del proyecto, con cero eventos de solicitud de aprobación. Se mostró el aviso de escritura sin confirmación. |

En pruebas negativas desde la GUI, Estricto y Balanceado bloquearon la escritura exterior por ruta y junction y la conexión de loopback. En Bypass, un chat nuevo ejecutó una prueba de escritura por junction, devolvió el bloqueo y mantuvo cero solicitudes de aprobación. El test `TestLiveCommandSandbox` ejecutó directamente el mismo App Server de la GUI. En los tres perfiles constató lectura interior, bloqueo de lectura y escritura exterior, bloqueo de escritura por junction y bloqueo de conexión, además de la diferencia de escritura interior. En disco, las carpetas exteriores conservaron únicamente sus marcadores iniciales.

Al cambiar el recibo de prueba de Estricto a Bypass, el chat abierto siguió mostrando Estricto. Después de cerrar esa sesión, el primer arranque del chat nuevo devolvió un error de verificación de política. El reintento abrió en Bypass y completó la prueba negativa por junction.

Se inspeccionaron los estados a 1440 × 900 y 390 × 844. El navegador no registró errores de página durante los turnos con resultados. La revisión independiente comprobó los controles del backend y las capturas de Bypass. Los registros del arnés quedan en el caché local de Active Stack. La ejecución con Codex real y el sandbox dio salida 0 en las capturas `a5fdb4e71738efbd86839cc4fbb03f15` y `0ea4ca4e4094051b12e7fbfc362142b3`. La revisión independiente de los paquetes Go quedó en `215dd345a19cdb41358c216769c91394`. Tras incorporar los cambios recientes de `main-UI`, las capturas de pruebas web, types y build fueron `01a04b341f0cec186720e3458fd3d392`, `370580ed85ccdbfc8691ab474fef0b82` y `efe8412a4ad9192f49422247ddafb5af`. El código Go comparado con la versión usada en la GUI es idéntico.

## Límites observados

- Git para Windows devuelve `this operation must be run in a work tree` al ejecutar `git status` bajo Estricto en el entorno probado. En escritorio, la GUI mostró la salida de error y el código 1. Se verificaron lectura y comandos de solo lectura con alternativas como `git --version`. Balanceado y Bypass completaron `git status`.
- La mediación de diffs está habilitada en Windows. El directorio queda fijado contra sustituciones, y los tests comprueban preimagen desactualizada y rutas redirigidas. Un proceso ajeno aún puede sustituir el archivo final durante el breve intervalo entre la última comprobación y el reemplazo atómico. El runtime no depende de aprobar una reejecución fuera del sandbox.
- Codex 0.173.0 queda fijado para esta ruta porque se valida la semántica de su protocolo experimental. Los controles observados en esta ronda corresponden a Windows.

## Seguimiento

El registro de uso de cierre está pendiente de atribución completa de la sesión de coordinación, pruebas, revisores e integración. Los contadores disponibles de los chats de prueba se registran en sus capturas. Se inició el bloque de implementación el 2026-12-04 a las 13:00 UTC.
