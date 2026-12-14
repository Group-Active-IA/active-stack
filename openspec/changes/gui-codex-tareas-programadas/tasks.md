## 1. Diseño

- [x] 1.1 Identificar soporte de programación del protocolo y dependencias del gestor local.
- [x] 1.2 Especificar recurrencia, zonas horarias, exclusión, reinicios y política de permisos.

## 2. Implementación

- [x] Vista previa de calendario por proyecto desde Sesiones, con reloj de prueba, recurrencia civil y casos de cambios de hora.
- [ ] 2.1 Revisar la autorización de ejecución sin supervisión y su confinamiento con GUI-36.
- [x] 2.2 Implementar definiciones, persistencia, reloj inyectable y reserva duradera de ocurrencias.
- [x] 2.3 Implementar edición, pausa, cancelación e historial por proyecto.
- [x] 2.4 Verificar calendario civil, reservas duplicadas y solapadas, revisiones concurrentes e historial recuperado con reloj de prueba.
- [x] Validar el ejecutor interno con transporte de prueba ante revocación de autorización, intervención humana, vencimiento y reinicio.
- [x] Preparar un transporte aislado de una ocurrencia, verificar el perfil efectivo antes de admitir la consigna y mantener desactivado el planificador.
- [x] Incorporar el inicio de sesión interactivo oficial del perfil descartable y verificar que la cancelación impida el turno.
- [ ] Completar un turno con una cuenta real en ese perfil dedicado.
- [ ] Antes de conectar el transporte al producto, eliminar el archivo de autenticación del perfil dedicado tras la salida de App Server, informar fallos de borrado y verificar la recuperación de perfiles huérfanos al arrancar sin afectar sesiones activas.
- [ ] 2.5 Integrar la ejecución y verificar pérdida de autorización, arranque y cierre inciertos, y reinicio con el perfil aprobado.

## Workflow follow-up

- Verificar GUI-29 y la aprobación del perfil confinado desde `main-UI` antes de activar el planificador. El PR #200 documenta un turno autenticado directo con configuración aislada. El nuevo transporte pasó en macOS con proveedor sintético. Queda realizar el turno con una cuenta real en el perfil dedicado y repetir los casos del ejecutor interno con el perfil desatendido aprobado. La matriz nativa en Windows sigue bloqueada con el perfil restringido al checkout.
