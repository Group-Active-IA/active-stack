# G8 · Acciones de agentes y backups de «Esta máquina»

Contrato aprobado por el usuario el 2026-12-03 para implementar las operaciones de escritura **[revisar · ALTO]**. Usa el [sistema de diseño aprobado, revisión 3](../../design-system/README.md), en modo `system-only`.

## Alcance y fuentes

El segundo bloque del paso 6 cubre los hallazgos M-13, M-14, G-34, G-38 y E-M9 y propone una disposición para U-14. Agentes y Backups son los puntos de entrada contextuales. Se conserva `#/maquina/operaciones` como acceso secundario y compatible con marcadores según U-13. Comparte el flujo de revisión y confirmación. Configuración y Verificación siguen el contrato de G7. Borrar backups y ampliar preferencias por driver están fuera de G8. [Informe unificado](informe-unificado-ui-2026-12-02.md) · [Estado de la fase](Estado.md)

| Fuente en la línea base de G7 | Datos y capacidades |
|---|---|
| [`GET /api/v1/machine`](../../internal/gui/providers/machine.go) | Agentes por ID, nombre, detección del programa, sesión y configuración de Active Stack. Dependencias y backups con ID, fecha y cantidad de archivos. `backupsAvailable` distingue lectura fallida de lista vacía. |
| [`GET /api/v1/machine/operations?lang=…`](../../internal/gui/providers/machine_actions.go) | Agentes de la intersección entre registro de adapters y catálogo. Por agente expone `configured`, `permissionTiers` y componentes disponibles. El recibo es la fuente de la configuración registrada. |
| [`POST …/preview`, `…/apply`, `…/cancel`](../../internal/gui/providers/machine_actions.go) | Prepara y cancela sin aplicar. La vista previa devuelve ID, pasos, destinos y vencimiento. Una vista previa generada con éxito reemplaza a la pendiente, el ID confirma una vez y el plan vence a los cinco minutos. El servidor serializa las ejecuciones de esta vía. Si se cierra la conexión después de confirmar, el motor continúa y puede intentar recuperar el estado si la operación falla. |
| [Motor de backup](../../internal/backup/operations.go) y [manifiesto](../../internal/backup/manifest.go) | Lista snapshots de la GUI y las ranuras de instalación y desinstalación. Crea copias manuales, guarda una copia antes de restaurar y registra la operación. El motor usado por la TUI puede editar `Description`. La GUI no expone ese campo, la acción de edición ni el resultado detallado de recuperación. |

## Agentes y panel de instalación

La fila mantiene separados programa, sesión y gestión por Active Stack. Las opciones se cruzan por ID de agente. El contexto de acción queda fijado al activar el control y se muestra en el panel, la vista previa y el resultado. Si una capacidad no está disponible, indicar el motivo que informa la fuente o que falló su consulta. Mantener la lectura visible y permitir reintentar la consulta. Un estado desconocido del registro requiere recargar antes de ofrecer una acción dependiente de ese registro.

| Acción de fila [revisar · ALTO] | Disponibilidad y contrato propuesto |
|---|---|
| Instalar | Agente elegible sin gestión registrada. Abre «Instalación» para ese agente. Ofrece Lite, Full y Personalizado. Personalizado usa los componentes del catálogo para el agente. Las opciones de permisos aparecen si `permissionTiers` es verdadero, con Balanceado como valor inicial y aviso explícito al elegir Bypass. El alcance de la operación es configurar Active Stack para el agente seleccionado. |
| Reinstalar | Agente elegible y gestionado. Reutiliza la selección registrada de modo, componentes y permisos, incluidos los adicionales guardados. La vista previa identifica lo que se ejecutará a partir de ese recibo. |
| Desinstalar | Agente elegible y gestionado. Presenta el retiro selectivo que resulta del recibo y los archivos que afectará. La variante existente sin recibo queda en Operaciones con modo y componentes explícitos. |
| Cambiar permisos | Se ofrece cuando el agente admite niveles. Muestra el nivel solicitado y advierte sobre Bypass. Para un agente gestionado, se preserva la selección registrada del resto de la instalación. |

En G7 el formulario central presentaba estas acciones. G8 comparte el formulario y la confirmación con selección fija al llegar desde una fila. La detección del programa y la gestión por Active Stack se muestran por separado cuando el programa no se encuentra y el recibo sigue presente. [Pantallas](../../web/src/screens/Maquina.tsx) · [Formulario](../../web/src/screens/FormularioOperacion.tsx) · [Rutas](../../web/src/shell/rutas.ts)

## Backups

Mostrar fecha, cantidad de archivos y un nombre legible. Usar el ID para identificar el backup y como nombre cuando la descripción esté vacía. «Crear backup ahora» se muestra también cuando la lista válida está vacía. Si la lectura falla, se muestra su estado específico y se permite reintentar. La elegibilidad de cada acción se resuelve en el servidor.

| Acción [revisar · ALTO] | Vista previa, confirmación y resultado propuestos |
|---|---|
| Crear backup ahora | Elegir explícitamente un agente de las opciones disponibles. La operación existente incluye el recibo de Active Stack y las rutas de configuración e instrucciones que devuelve el adapter, sin duplicados. Mostrar las rutas previstas y el alcance de la copia. Tras confirmar, usar el ID devuelto para identificar la copia en la lista recargada. Hoy la creación usa la descripción `Active Stack GUI` y la respuesta de la GUI omite el ID creado. |
| Renombrar | Abrir desde una fila y mostrar nombre anterior y nuevo. Propuesta inicial para copias manuales de la GUI. Los respaldos automáticos conservan su identificación y explican por qué esa acción no está disponible. El servidor valida un nombre no vacío tras recortar espacios, sin caracteres de control. El nombre se trata como metadato de presentación, con el mismo ID, ubicación y contenido. Confirmar una actualización atómica del manifiesto bajo el bloqueo del almacén y rechazar una versión que cambió desde la revisión. Requiere exponer descripción y elegibilidad y agregar la operación a la GUI. |
| Restaurar | Fijar el ID de la fila. Identificar origen y destinos que se reemplazarían o retirarían según el manifiesto y advertir que se guardará una copia del estado actual antes de modificar los destinos. Si falla la copia previa, detenerse antes de aplicar. Si el fallo ocurre a mitad de restauración, informar si se recuperó el estado o si quedó pendiente la recuperación, con el ID de la copia previa cuando exista. Refrescar y mostrar esa copia en la lista. Este resultado requiere proyectar información que hoy queda dentro del motor. |

## Revisión, ejecución y errores

La revisión muestra acción, entidad, alcance, pasos y destinos concretos. Usa nombres legibles para las operaciones y permite inspeccionar las rutas sin exponer contenidos de archivos, credenciales o secretos. Cancelar descarta el plan. El cambio de selección obliga a revisar de nuevo. Una confirmación es válida para el plan revisado y un solo intento. Si vence, se reemplaza o cambia una fuente o destino revisado, mostrar el motivo que el servidor pueda confirmar y pedir una nueva vista previa. Para restaurar, la fuente revisada incluye el manifiesto y el archivo comprimido o los archivos sueltos que corresponden al backup. Las escrituras conservan las validaciones de rutas, el bloqueo del almacén y los controles del servidor local de sesión, `Origin` y `Host`. Las rutas de backup se resuelven en el motor a partir del ID y de las fuentes aprobadas. Deben estar dentro del perfil, sin enlaces simbólicos ni archivos especiales. Los destinos de restauración quedan fuera del propio almacén. Instalación, reinstalación, retiro y permisos conservan el backup y la recuperación del plan del motor.

Durante la ejecución, mostrar un estado en curso y evitar envíos duplicados. Distinguir éxito, instalación degradada, dependencias faltantes, plan desactualizado, indisponibilidad, fallo con recuperación confirmada, fallo de recuperación y resultado indeterminado. Si se pierde la respuesta o falla el registro final, actualizar la lectura y consultar un resultado correlacionado cuando esté disponible. Si no hay evidencia suficiente, informar el estado indeterminado y mantener bloqueada la repetición automática. El resultado de la restauración y la correlación tras desconexión necesitan revisión de contrato con el motor. [Proveedor de operaciones](../../internal/gui/providers/machine_actions.go) · [Registro de backups](../../internal/backup/operations.go) · [Controles locales](../../internal/gui/server/server.go)

```mermaid
flowchart TD
    A[Acción en una fila o creación de backup] --> P[Preparar vista previa]
    P -->|Cancelar| C[Descartar plan y devolver foco]
    P -->|Confirmar| V{Plan vigente y fuentes revisadas}
    V -->|Cambió o venció| P
    V -->|Restaurar| B[Guardar copia previa]
    B -->|Falla| E[Informar fallo]
    B -->|Copia guardada| R[Aplicar restauración]
    V -->|Otra acción válida| O[Ejecutar operación revisada]
    R -->|Fallo parcial| S[Intentar recuperación con la copia previa]
    R -->|Éxito| F[Informar resultado y actualizar lectura]
    O --> F
    S --> F
```

## Criterios de aceptación para implementación

1. **Agentes.** Con dos filas elegibles, iniciar cada acción desde la segunda fila conserva su ID en la vista previa y la confirmación. Los casos programa ausente con recibo, programa presente sin recibo, registro desconocido y agente sin niveles de permiso muestran estados y acciones coherentes. La URL de Operaciones sigue funcionando. El panel carga Lite, Full, Personalizado y los niveles que correspondan al agente. Reinstalar usa el preset y los adicionales guardados, cambiar el nivel conserva el resto de la selección, y desinstalar modifica únicamente la configuración prevista para el agente elegido.
2. **Backups.** Con un perfil descartable, una lista vacía permite crear una copia del agente elegido y la distingue de un almacén indisponible. Renombrar una copia manual preserva ID, fecha y número de archivos tras recargar. Cancelar, usar un nombre inválido y confirmar una vista previa cuyo manifiesto cambió dejan intacto el respaldo. La fila explica la indisponibilidad de renombrar un respaldo automático.
3. **Restauración y recuperación.** Comprobar el caso exitoso, la imposibilidad de guardar la copia previa, un fallo parcial con recuperación y un fallo de recuperación mediante fallos inducidos en un perfil descartable. Cambiar un destino o la fuente entre revisión y confirmación invalida el plan. Se conservan archivos ajenos al respaldo y se informa el ID de recuperación cuando exista.
4. **Control de operaciones.** Crear y cancelar una vista previa, dejarla vencer o confirmar un plan reemplazado producen cero escrituras. Repetir una confirmación aceptada produce una sola ejecución en total. Ejercitar conflicto concurrente, acceso sin sesión válida y pérdida de respuesta después de confirmar. Se preservan los límites de ruta y se evita el reenvío automático ante resultados ambiguos.
5. **Interacción.** Usar `Boton`, `Campo`, `Aviso`, estados de carga y vacíos y tokens de la revisión 3. Operar con Tab, Enter y Espacio, cancelar con Escape antes de aplicar y devolver el foco al control de origen o al encabezado si desapareció. La confirmación tiene nombre accesible, el foco inicial va a la opción segura y los estados se anuncian. Verificar en la app compilada a 390×844 y 1440×900 con capturas, recorrido por teclado, sin desborde horizontal y con revisión de consola. [Componentes y tokens](../../design-system/README.md)

## Evidencia y alcance de la revisión

La base ya tenía pruebas de cancelar sin escribir, caducidad, confirmación repetida, reinstalación con extras, creación y restauración, guardia de la fuente y recuperación. G8 agrega evidencia de renombrado controlado, consulta del resultado y respaldo previo obligatorio. El motor prueba el bloqueo entre procesos y la preservación de archivos ajenos. [Pruebas del proveedor](../../internal/gui/providers/machine_actions_test.go) · [Pruebas del motor](../../internal/backup/operations_test.go) · [Bloqueo](../../internal/backup/operations_lock_test.go) · [Pruebas web](../../web/src/screens/OperacionesMaquina.test.tsx)

La aprobación explícita registrada en [Estado.md](Estado.md) cubre las acciones por agente, los tres flujos de backup y las extensiones del contrato de máquina que los habilitan. Los commits con escrituras autorizadas llevan `[revisar]`.

G8 expone `description` y `renameAvailable` para las copias manuales y muestra el ID en las automáticas. `GET /api/v1/machine/operations/result?id=…` permite consultar un resultado reciente en el mismo proceso del servidor. Tras reiniciar el servidor o si el resultado ya no está disponible, se muestra un estado indeterminado y se vuelve a leer la máquina. Los resultados de la app compilada y las capturas están en [Estado.md](Estado.md#verificación-de-g8-en-la-app-compilada).
