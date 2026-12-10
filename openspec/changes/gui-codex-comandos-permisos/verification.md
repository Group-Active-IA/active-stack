# Verificación de GUI-36

## Revisión de la PR #164

En `main-UI` `f41cbbc`, la PR #164 sigue abierta con revisión aprobada y conflictos. Un merge de prueba con `git merge-tree` sobre su cabecera `d90ec70` detectó conflictos en el ciclo del driver, su protocolo, eventos del chat y el compositor.

La PR cubre el perfil persistido, el ejecutor útil bajo sandbox, la escritura mediada, los eventos `command.*` de su ejecutor y la verificación Windows. El antecedente distingue expresamente su Bypass confinado del preset nativo que hoy ofrece el chat. La evidencia Windows de esa PR mantiene pendiente `git status` en el worktree vinculado ordinario bajo Estricto. GUI-36 reutiliza las tarjetas existentes para mostrar eventos nativos y deja el ejecutor y las decisiones de autorización en esa revisión. La reconciliación debe preservar el ciclo de turnos de GUI-28 antes de repetir la matriz Windows. [PR #164](https://github.com/Group-Active-IA/active-stack/pull/164)

## Cobertura local

- El fixture del protocolo verificó correlación, código cero, rechazo sin código, descarte de resultados ajenos al hilo o turno y exclusión de una salida con credencial sintética. Los tres presets nativos se verificaron en el wire de prueba, incluido el preset con acceso total, que no se activó en la prueba real.
- Las suites de driver y sesión cubren el rechazo de escalación nativa, la expiración, la preimagen exacta y las solicitudes desactualizadas. La implementación de GUI-36 conserva esas reglas.
- El compositor mostró estado y código aun sin salida de consola.

## App Server y GUI compilada

- Codex App Server 0.176.0-alpha.10 autenticado completó la prueba de aprobación de archivo en un directorio descartable. El marcador permitido se creó y el rechazado quedó ausente.
- El App Server de esta instalación en macOS no anunció herramientas nativas de shell en este chat de solo lectura. El control con proveedor Responses local confirmó la ausencia en el manifiesto. El modelo autenticado respondió a la prueba sin generar eventos de ejecución. Queda pendiente comprobar ejecuciones y salidas reales con el ejecutor confinado de la PR #164.
- Playwright sobre la GUI compilada y el App Server instalado con notificaciones de ejecución sintéticas verificó los códigos 0 y 1, el rechazo sin código y la ausencia de la credencial sintética. Se inspeccionaron las pantallas a 1440 × 900 y 390 × 844. El fixture no registró errores de página.
- 374 pruebas web, comprobación de tipos, build web, Go con detector de carreras en driver, sesión y servidor, y validación estricta de OpenSpec pasaron.
