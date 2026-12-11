## 1. Diseño

- [x] 1.1 Identificar soporte de programación del protocolo y dependencias del gestor local.
- [x] 1.2 Especificar recurrencia, zonas horarias, exclusión, reinicios y política de permisos.

## 2. Implementación

- [x] Vista previa de calendario por proyecto desde Sesiones, con reloj de prueba, recurrencia civil y casos de cambios de hora.
- [ ] 2.1 Revisar la autorización de ejecución sin supervisión y su confinamiento con GUI-36.
- [ ] 2.2 Implementar definiciones, persistencia, reloj inyectable y reserva duradera de ocurrencias.
- [ ] 2.3 Implementar edición, pausa, cancelación e historial por proyecto.
- [ ] 2.4 Verificar con reloj de prueba huecos y repetición por DST, reinicio, ejecución duplicada y cambio de permisos.

## Workflow follow-up

- Verificar GUI-29 y la aprobación del perfil confinado desde `main-UI` antes de activar el planificador. Cubrir bypass, cambios de contexto, intervención humana, límite temporal, duplicados, solapamientos y reinicios.
