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
- [ ] 2.5 Integrar la ejecución y verificar pérdida de autorización, arranque y cierre inciertos, y reinicio con el perfil aprobado.

## Workflow follow-up

- Verificar GUI-29 y la aprobación del perfil confinado desde `main-UI` antes de activar el planificador. GUI-36 verificó un turno nativo con proveedor sintético en macOS. El PR #200 documenta un turno autenticado con configuración aislada. Queda integrar el transporte de producto y repetir los casos del ejecutor interno con el perfil desatendido aprobado.
