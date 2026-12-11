## 1. Diseño

- [x] 1.1 Identificar soporte de programación del protocolo y dependencias del gestor local.
- [x] 1.2 Especificar recurrencia, zonas horarias, exclusión, reinicios y política de permisos.

## 2. Implementación

- [x] Vista previa de calendario por proyecto desde Sesiones, con reloj de prueba, recurrencia civil y casos de cambios de hora.
- [ ] 2.1 Revisar la autorización de ejecución sin supervisión y su confinamiento con GUI-36.
- [x] 2.2 Implementar definiciones, persistencia, reloj inyectable y reserva duradera de ocurrencias.
- [x] 2.3 Implementar edición, pausa, cancelación e historial por proyecto.
- [x] 2.4 Verificar calendario civil, reservas duplicadas y solapadas, revisiones concurrentes e historial recuperado con reloj de prueba.
- [ ] 2.5 Integrar la ejecución y verificar pérdida de autorización, arranque y cierre inciertos, y reinicio con el perfil aprobado.

## Workflow follow-up

- Verificar GUI-29 y la aprobación del perfil confinado desde `main-UI` antes de activar el planificador. GUI-36 verificó comandos dentro de un turno nativo con proveedor sintético en macOS. Quedan la autenticación oficial con configuración aislada, el confinamiento efectivo del entorno de producto y los casos de intervención humana, cambio de autorización, límite temporal y reinicio.
