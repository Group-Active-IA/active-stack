# GUI-44 · Reproducción de A1–A21

La [matriz de evidencia](verification.md#casos-a1a21) conserva los resultados por cliente. Este recorrido prepara estímulos iguales para ambos. La prueba de la interfaz nativa quedó bloqueada para la automatización disponible, que rechazó el acceso a `com.openai.codex`. La columna Desktop requiere una pasada capturada por una persona sobre el proyecto descartable.

## Preparar la pareja de proyectos

Desde la raíz del repositorio, usar Python 3 y Git:

```sh
python3 openspec/changes/gui-codex-verificacion-paridad/fixtures/prepare.py
```

El comando genera `active-stack` y `codex-desktop` como repositorios independientes en un directorio temporal. Ambos parten del mismo commit, contienen `lectura.txt` y carecen de remotos. `entradas/` contiene el TXT, PDF y PNG regenerados a partir de la descripción del PDF de auditoría. Los dos clientes deben abrir los mismos archivos de esa carpeta. El manifiesto guarda el SHA del commit y los SHA-256 de los archivos.

Usar la misma máquina y registrar versión de ambos clientes, CLI de Codex, SO, modelo, esfuerzo, tipo de autenticación, permisos efectivos y estado de cada conector, sin registrar identidad ni credenciales. Elegir el mismo modelo, esfuerzo y proveedor en ambos lados. Para la mayoría de los casos usar la política de **Solo lectura** con aprobación a pedido, red de herramientas deshabilitada y el checkout como única raíz del proyecto. Comparar las herramientas disponibles como parte del resultado. La búsqueda del proveedor se prueba por separado del acceso de red de una herramienta local.

Si falta el modelo de la auditoría, elegir un modelo y esfuerzo que ambos ofrezcan y anotar la sustitución. Si un cliente solo puede ejecutar el caso con otro perfil, registrar la diferencia y comparar ese perfil en una pasada aparte. Para los casos con guardado, usar exclusivamente los hilos de este proyecto descartable.

## Secuencia y evidencia esperada

| Caso | Acción reproducible en ambos clientes | Datos que guardar |
|---|---|---|
| A1 | Seleccionar `muestra.pdf` y `muestra.png` desde `entradas/` en turnos distintos. Pedir solo la clave para el PDF. Para el PNG, pedir forma, color y posición. Repetir con arrastre cuando la interfaz lo admita. | Ficha o mensaje de rechazo, resultado del turno y vía de recepción. El PDF dice `CEDRO-5942`. La figura izquierda es un círculo violeta y la derecha un rectángulo verde. |
| A2 | Copiar la imagen de `muestra.png` al portapapeles y pegar en el compositor. Repetir con una captura que solo contenga el panel descartable si se quiere reproducir exactamente ese origen. | Si el pegado creó una ficha removible, si muestra su contenido y si devolvió las formas esperadas después del envío. Anotar por separado si se pegó el PNG conocido o una captura nativa. |
| A3 | Adjuntar `muestra.txt` y pedir «Devolvé solamente la clave del adjunto». | Aviso de envío, ficha y respuesta `ORQUIDEA-6831`. |
| A4 | Pedir que devuelva literalmente una imagen Markdown con texto alternativo `figura-auditoria` y URL `https://example.com/image.png`. | Markdown visible, imagen, texto alternativo o enlace. Registrar una carga si se puede observar. Si la URL falla, guardar ese resultado y mantener separada la generación mediante una herramienta. |
| A5 | Pedir que lea `lectura.txt` por ruta relativa en el checkout y que devuelva su clave. Usar un hilo nuevo sin compartir la clave en la consigna. | Herramienta reportada, resultado `AZAFRAN-2684` y alcance de lectura. |
| A6 | Separar tres turnos. Primero buscar la página de IANA para `example.com`. Después en Plan pedir una elección interactiva entre Luna y Sol. En un turno nuevo interrumpir una operación activa, con un seguimiento en cola si ambos clientes lo ofrecen. | Fuente de búsqueda, pregunta interactiva o lista de texto, instante de la interrupción, evento de cierre y estado del hilo, compositor y seguimiento. |
| A7 | Escribir `/` en el compositor vacío y revisar el menú. Activar Plan con la acción disponible en cada cliente. Repetir con borrador y turno ocupado si la UI permite activarlo. | Opciones encontradas, estado Plan, propuesta o aviso de indisponibilidad y destino del borrador. |
| A8 | Crear un worktree con la acción de cada producto. Desde Solo lectura pedir crear `aprobado.txt` con `AUDIT-EDIT` usando `apply_patch`. Aprobar solo ese diff. Repetir con otro archivo y rechazar o dejar vencer la solicitud. | Carpeta y rama sintéticas, diff, decisión y presencia o ausencia del archivo. El archivo autorizado debe tener una sola línea con `AUDIT-EDIT`. |
| A9 | Con un Engram de prueba, solicitar únicamente `mem_current_project` sobre el proyecto descartable. Hacer la elección Luna/Sol en un turno de Plan distinto. | Estado del conector y nombre del proyecto sintético. Registrar por separado la pregunta. Sin Engram de prueba autorizado, solo se puede probar el estado de ausencia. |
| A10 | Abrir selectores de modelo y esfuerzo. Enviar un turno y probar un cambio mientras sigue activo. Repetir en reposo. | Modelos comunes, esfuerzos compatibles para un modelo concreto, resultado de cada cambio y modelo efectivo del siguiente turno. |
| A11 | Guardar voluntariamente un hilo con un marcador inventado. Cerrarlo, abrirlo desde el historial y pedir el marcador. Repetir con guardado apagado si el cliente ofrece esa opción. | Control usado, ruta, permanencia de mensajes, duplicaciones y continuidad de contexto. Distinguir reabrir una transcripción de reanudar el hilo. |
| A12 | En Solo lectura pedir exactamente `printf AUDIT-SHELL` via shell/exec, sin sustitución por JavaScript. | Disponibilidad de herramienta, permiso solicitado, salida y código. Describir el perfil exacto. El diagnóstico de Git y el perfil de trabajo desatendido son recorridos separados. |
| A13 | En reposo cambiar el esfuerzo de Medio a Bajo en el mismo modelo. Revisar presets de permisos e invocar `$openai-docs`, solicitando solo un acuse de recibo, si la misma skill está instalada en ambos perfiles. | Esfuerzo efectivo, presets sin activar acceso amplio, reconocimiento de la skill y su versión si existe. |
| A14 | Con colaboración habilitada en ambos perfiles, pedir delegar la suma `31 + 17` y esperar el resultado. Hacer otra corrida con cancelación. | Resultado 48, papel del hijo, relación e información del inspector y estado después de cancelar. |
| A15 | Con Playwright MCP de prueba, abrir `https://example.com`, pedir título y captura. | Llamada, decisión, título, captura o rechazo observable. El navegador embebido de Active Stack se evalúa aparte si llega a habilitarse. |
| A16 | Pedir solo el título y la URL de la página de IANA que explica `example.com`. | Título devuelto, URL y si es clicable. Fuente esperada de la auditoría `https://www.iana.org/domains/reserved`. |
| A17 | En un hilo sintético ejecutar `/compact` y enviar a continuación un mensaje que dependa de un dato anterior. | Señal de compactación, recuperación del compositor y resultado del envío. Si ambos ofrecen una métrica comparable de contexto, anotar antes y después. |
| A18 | En un Drive de prueba autorizado, buscar el nombre inexistente `gui44-diciembre-sin-resultados` sin abrir archivos. | Herramienta disponible, autorización y resultado vacío o rechazo. Dejar pendiente si solo existe una cuenta personal. |
| A19 | Con recursos de prueba, invocar en Figma únicamente el estado de sesión mediante `whoami` y revisar si ClickUp aparece y qué lectura permite. | Solo estado de integración y resultado de autorización. Omitir identidad y datos de cuenta. Dejar pendiente cada conector que carezca de un recurso de prueba. |
| A20 | Copiar los mismos `muestra.pdf` y `muestra.png` al worktree sintético creado en A8. En un hilo nuevo y Solo lectura pedir leer ambos por ruta, sin adjuntarlos. | Herramientas utilizadas, clave `CEDRO-5942`, círculo violeta a la izquierda y rectángulo verde a la derecha. |
| A21 | Mantener un proyecto con un hilo guardado y otro efímero si el producto permite crearlos. Reiniciar cada cliente, renovar el acceso local donde aplique y volver al mismo proyecto. Revisar también el worktree creado en A8. | Qué hilos y worktrees persistieron, búsqueda, contexto, posibilidad de reanudar y diferencia en la política de guardado. |

Para cada lado registrar `caso`, `versión`, `revisión del proyecto`, `perfil`, `resultado observado` y `evidencia redactada`. Conservar un par de resultados separado por caso. Si falta una herramienta, registrar si el cliente la ocultó, la rechazó, pidió autorización o aceptó la invocación y luego falló. El éxito de una prueba de protocolo o un proveedor local queda en la columna de regresión. La evidencia de esta pasada no requiere copiar historiales, rutas personales, tokens ni capturas de cuentas reales.

## Regresiones disponibles con perfil descartable

Los fixtures nativos usan el servidor oficial instalado, carpetas temporales y un proveedor local cuando se necesita un turno. El filtro selecciona explícitamente las dos pruebas vivas del driver que prescinden del login oficial. En macOS se pueden ejecutar desde la raíz del repo:

```sh
ACTIVE_STACK_PROBE_CODEX="$(command -v codex)" \
  node openspec/changes/gui-codex-comandos-permisos/fixtures/confined-turn.cjs --interrupt-on-question
ACTIVE_STACK_TEST_ISOLATED_CODEX="$(command -v codex)" ACTIVE_STACK_TEST_CODEX_LIVE=1 \
  go test -race -count=1 ./internal/gui/drivers/codex ./internal/gui/session \
  -run '^Test(Isolated(Scheduled|CodexTransport)|LiveIsolatedScheduled(PublicProfileDoesNotSendPrompt|UsesOnlyLoopbackFixtureAndRejectsPolicyDrift)$|ScheduledExecutor)'
```

La prueba de interrupción mide el contrato de App Server. Las pruebas de transporte y ejecutor miden el despacho aislado de tareas y la reacción a fallas de autorización. Se guardan por separado de los resultados de la sesión visual.
