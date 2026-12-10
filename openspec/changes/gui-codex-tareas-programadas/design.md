## Context

La aplicación local tiene sesiones de proyecto pero no un registro de tareas recurrentes. El inventario JSON de Codex App Server 0.176.0-alpha.10 no presentó métodos de automatización o programación. Este diseño corresponde al scheduler del producto. GUI-29 aporta el ciclo de sesión guardada y GUI-36 debe ofrecer una política efectiva apta para correr sin supervisión.

## Decisions

- Guardar definiciones versionadas en almacenamiento de Active Stack vinculado al ID de proyecto. Guardar la zona IANA y la recurrencia civil original. La primera versión admite una vez, diaria y semanal. Al habilitar o modificar, mostrar hora local, zona, equivalente UTC y perfil efectivo.
- Mantener un registro duradero con clave única formada por ID de tarea e instante UTC. Reservar la ocurrencia antes de iniciar su turno. Ante reinicio, marcar como inciertas las reservas sin resultado y no reintentarlas automáticamente. Una ocurrencia que se pierde con el servicio apagado se registra como vencida. Un solapamiento se registra como omitido.
- Validar proyecto, carpeta efectiva y política en cada ejecución. Confirmar nuevamente un cambio de prompt, carpeta, agente o perfil. Arrancar solo con un perfil de proyecto confinable, con capacidades verificadas y sin diálogos que requieran revisión humana. Si el perfil dejó de estar disponible, pausar. Nunca sustituirlo por un perfil más amplio.
- Distinguir pausar la recurrencia, cancelar las próximas ocurrencias e interrumpir una ejecución mediante el control de sesión. Las tareas y su historial pertenecen al proyecto. Conservar tiempos y resultado final y dejar el texto de la sesión bajo el consentimiento de guardado correspondiente.
- Enviar el primer disparo solo con el servicio local activo. No instalar un servicio del sistema ni dejar agentes ejecutándose fuera de su ciclo de vida.
- Decision: no (project policy).

## Ciclo de una ocurrencia

```mermaid
stateDiagram-v2
  [*] --> Pendiente
  Pendiente --> Omitida: solapamiento o cancelación
  Pendiente --> Vencida: pasó la ventana
  Pendiente --> Reservada: autorización vigente
  Reservada --> Ejecutando: arranque confirmado
  Reservada --> Incierta: reinicio o arranque ambiguo
  Ejecutando --> Finalizada: resultado confirmado
  Ejecutando --> Incierta: reinicio sin resultado
```
