## Context

La aplicación local tiene sesiones de proyecto pero no un registro de tareas recurrentes. El inventario JSON de Codex App Server 0.176.0-alpha.10 no presentó métodos de automatización o programación. Este diseño corresponde al scheduler del producto. GUI-29 aporta el ciclo de sesión guardada y El perfil confinado para ejecución desatendida requiere una nueva revisión desde `main-UI`. GUI-36 integrada en #177 cubre metadatos observables.

## Decisions

- Guardar definiciones versionadas en almacenamiento de Active Stack vinculado al ID de proyecto. Guardar la zona IANA y la recurrencia civil original. La primera versión admite una vez, diaria y semanal. Al habilitar o modificar, mostrar hora local, zona, equivalente UTC y perfil efectivo.
- Mantener un registro duradero con clave única formada por ID de tarea e instante UTC. Reservar la ocurrencia antes de iniciar su turno. Ante reinicio, marcar como inciertas las reservas sin resultado y no reintentarlas automáticamente. Una ocurrencia que se pierde con el servicio apagado se registra como vencida. Un solapamiento se registra como omitido.
- Comparar la configuración efectiva, incluidos los ajustes y las reglas locales, con la confirmada antes de reservar. Verificar el perfil confinado, las raíces permitidas, la red deshabilitada y la exclusión de hooks y permisos recordados. Suspender ante una discrepancia o una comprobación incompleta.
- Limitar cada turno a 15 minutos. Interrumpir y cerrar la sesión si se alcanza el límite o se solicita intervención humana. Si el cierre es incierto, mantener ese estado y suspender nuevas ocurrencias hasta su resolución.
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
  Ejecutando --> Revisión: aprobación o pregunta
  Ejecutando --> Vencida: límite de ejecución
  Ejecutando --> Incierta: reinicio sin resultado
```


## Secuencia de implementación desde main-UI

1. **Calendario y vista previa.** Construir un cálculo puro con reloj inyectable, que pueda consumir el manejador del proyecto sin crear tareas ni iniciar sesiones. Interpretar una regla civil con fecha de inicio, hora, zona IANA y frecuencia. La vista previa recibe la regla en cada consulta. Una vez, diaria y semanal avanzan por fecha de calendario. Convertir la hora civil a instantes UTC válidos usando los offsets de los tramos de la zona y comprobación de vuelta a la hora original. Si la hora es inexistente, omitirla. Si se repite, elegir el primer instante, incluso si ya pasó al hacer la consulta. La segunda aparición no crea una ocurrencia adicional. La UI la muestra en Sesiones y la consulta por GET autenticado para un proyecto registrado. El resultado indica la hora civil y el instante equivalente en UTC.
2. **Persistencia y reserva.** Al implementar el almacenamiento, usar una transacción que valide la revisión de la tarea, inserte de forma única `(taskID, instanteUTC)` y establezca la única ejecución activa de la tarea. Arrancar desde el servidor local solo después de la confirmación de esa transacción. Tras una respuesta ambigua, conservar la ocurrencia incierta. Ante apagado, al recuperar una reserva sin desenlace, registrarla como incierta y suspender la tarea. Guardar la hora planificada, la revisión de la definición y el estado terminal. Mantener las credenciales fuera de definiciones e historial.
3. **Integración de sesiones.** Desde una tarea habilitada por una persona, revalidar autorización y confinamiento antes de reservar y de iniciar. Para registrar una incidencia de ejecución, usar el estado terminal del turno confirmado por el gestor. Preservar el límite de 15 minutos y el cierre al pedir intervención. Un cambio de permisos lleva la tarea a revisión. El diagnóstico interactivo de GUI-36 no alcanza para habilitar este paso. La política se verifica para un turno completo.
4. **Controles de proyecto.** Consumir el calendario y el registro con el mismo control de pertenencia de proyecto para listado, vista previa, edición, pausa e historial. Reutilizar el control del chat para detener un turno que esté activo. La revisión del contexto de ejecución precede el control de habilitación.

El cálculo y el historial se prueban con reloj simulado, sin lanzar Codex. Los escenarios de concurrencia deben cubrir dos reservas simultáneas, la edición entre reserva y arranque, pausa durante un turno, reinicio con una reserva incierta y una clave que ya pasó por estado terminal. La activación y el inicio real dependen de un perfil desatendido validado para la plataforma. Las definiciones se pueden guardar como borradores locales antes de esa validación.


## Entrega de persistencia con ejecución desactivada

- El estado pertenece al perfil local de Active Stack. Cada proyecto registrado tiene un documento versionado en `.active-stack/gui/scheduled-tasks/<projectID>/state.json`. Las definiciones y las ocurrencias se guardan juntas para que el resultado de cada operación sea coherente ante reintentos y concurrencia. La escritura usa exclusión por proyecto entre procesos y reemplazo de una copia previamente sincronizada.
- El calendario conserva su vista previa de solo lectura. Se pueden crear borradores con título, consigna y recurrencia, editarlos, pausarlos, cancelarlos y consultar su historial. Una edición conserva el estado pausado. La cancelación es terminal y conserva el historial. Las mutaciones comparan la revisión que la persona leyó. Al reintentar un alta con la misma definición, se conserva un identificador por proyecto para evitar un borrador duplicado tras una respuesta perdida. La interfaz explica el conflicto y permite actualizar la vista sin descartar un borrador en edición.
- La lista de tareas responde `unattendedEnabled: false`. La API de tareas comprueba el registro del proyecto para cada solicitud. Solo permite guardar, pausar y cancelar. La consigna se guarda en el perfil local y no se envía al proveedor en esta entrega.
- La reserva usa conjuntamente el ID de tarea, la revisión autorizada y el instante UTC correspondiente a la regla civil. El registro de una clave es único. El servicio verificará la ventana de despacho, y una ocurrencia anterior a esa ventana solo se registra como vencida. El inicio vuelve a comprobar la misma revisión, ventana y autorización. Si hay una ocurrencia irresuelta, se conserva y la nueva se registra como omitida. Las reservas sin finalización se pueden pasar a inciertas cuando el servicio tiene evidencia de que su dueño anterior ya no está activo. El reinicio del panel por sí solo no se toma como prueba de esa condición.
- El código de reserva requiere autorización confiable y no tiene un autorizador de producción en esta entrega. No hay disparador HTTP, bucle en segundo plano ni lanzamiento de Codex. Los casos temporales, de concurrencia y de recuperación se prueban con fixtures locales.

## Validación del ciclo del ejecutor

El ejecutor interno toma una ocurrencia reservada y separa la apertura de sesión del envío de la consigna. Comprueba la autorización, la revisión, el dueño y la ventana de inicio antes de enviar. Durante el turno utiliza puntos de control del transporte para volver a evaluar la autorización y el límite de tiempo. El panel no lo instancia ni expone una operación de ejecución.

- Una pérdida de autorización impide el envío o interrumpe un turno iniciado. Al confirmar el cierre, se registra la incidencia y se pausa la tarea para revisión.
- Ante una pregunta o una aprobación, el ejecutor interrumpe y cierra la sesión. El transporte de validación no ofrece un método para responder ni para conceder permisos.
- Un cierre ambiguo conserva la ocurrencia como incierta. La recuperación solo procede cuando la autoridad confirma que el dueño anterior se detuvo. El reinicio no vuelve a ejecutar esa clave.
- La validación usa un transporte y una autoridad de prueba, con reloj controlado. Las comprobaciones de la sesión nativa aislada son evidencia separada. Para habilitar corridas, todavía hace falta conectar y verificar un transporte de producción que aplique el perfil autorizado.

## Transporte aislado de GUI-42

Se agrega un transporte de una sola ocurrencia para el ejecutor interno. Resuelve el checkout por el identificador del proyecto registrado. El driver crea un perfil descartable propio y verifica el confinamiento para ese checkout. Antes de entregar la consigna al driver, el adaptador verifica otra vez que el proyecto registrado sigue apuntando al mismo directorio y el ejecutor revalida la autorización de esa revisión.

El perfil excluye la configuración del chat interactivo y de la cuenta local. Una apertura rechazada sin proceso activo deja la tarea para revisión. Si queda un proceso cuyo cierre no se puede comprobar, se conserva la ocurrencia incierta. Una solicitud de aprobación o una pregunta se traduce en una interrupción del turno y una pausa para revisión.

El transporte admite macOS y rechaza otras plataformas hasta contar con una prueba nativa equivalente. También rechaza proyectos o equipos con capas de configuración que no puede excluir con garantías. El perfil permite operaciones dentro del checkout seleccionado y bloquea la red de herramientas. La prueba de red de herramientas es independiente de la conexión que usa App Server para llegar al proveedor.

El panel mantiene el calendario y el historial, con `unattendedEnabled: false`. La incorporación de un perfil autenticado dedicado y la autorización para arrancar automáticamente siguen siendo requisitos de una activación posterior.

## Inicio de sesión dedicado

La sesión descartable permite un inicio de sesión interactivo explícito con el navegador oficial que anuncia App Server. La aplicación acepta solo la URL HTTPS de autorización de OpenAI y entrega esa URL al llamador para que la persona continúe. Codex guarda y administra la sesión de la cuenta dentro del perfil descartable. La aplicación no recibe ni copia credenciales.

La confirmación debe corresponder al identificador de la solicitud activa. Luego el driver verifica una cuenta de tipo ChatGPT y vuelve a inspeccionar las fuentes de configuración. Antes del turno repite la comprobación de cuenta y del aislamiento, y exige que el hilo confirme el proveedor oficial. Cancelar el inicio deja el perfil sin autorización para enviar la consigna. El panel sigue sin construir ni iniciar el ejecutor.
