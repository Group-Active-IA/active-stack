# Revisión de seguridad de G11 · Selector nativo y cupo de Claude

Paso 9 del [informe unificado](informe-unificado-ui-2026-12-02.md#63-orden-único-propuesto-con-dependencias). Base `36ba8ff` de `main-UI`, con G10 integrado. GOV ALTO en ambos flujos. **Resultado de la revisión técnica: viable con los controles de abajo. Aprobación humana: otorgada por el usuario el 2026-12-03 para ambos flujos y sus controles.** Especificación visual con el sistema revisión 3 aprobado, modo `system-only`.

## U-3 · Selector nativo de carpeta

### Hallazgos de la revisión

- El explorador HTTP actual acepta rutas relativas a HOME y confina la búsqueda con `os.Root`. Quitar esa restricción a los endpoints generales daría acceso de exploración fuera de HOME a cualquier cliente con sesión válida del panel.
- El registro compara la carpeta y el almacén con `filepath.Rel`. En Windows una carpeta en otra unidad produce un error de relación aunque esté fuera del árbol protegido. Elegirla en un diálogo no alcanza: hay que distinguir volúmenes locales distintos de los errores de resolución y conservar el bloqueo de superposición con el almacén.
- El alta tiene tres operaciones. Abrir registra un directorio existente. Crear y clonar escriben en una carpeta nueva después de confirmar y utilizan las validaciones y el ejecutor Git existentes.

### Diseño propuesto

1. «Elegir carpeta del sistema» inicia un POST autenticado local sin recibir ruta, comando o ejecutable del navegador. Mantener Host permitido, Origin propio, cookie de sesión y token de la GUI. Un único diálogo abierto, plazo acotado y cancelación por cierre o desconexión. Windows usa el diálogo de carpeta del sistema en modo STA, macOS el selector nativo y Linux un diálogo gráfico de directorios cuando esté disponible. Usar comandos fijos, ejecutables confiables fuera del proyecto y resultados acotados como datos. Distinguir cancelación de error y de plataforma sin interfaz; el explorador ya existente dentro de HOME sigue disponible. [Windows Forms](https://learn.microsoft.com/en-us/dotnet/api/system.windows.forms.folderbrowserdialog.selectedpath) · [macOS Standard Additions](https://developer.apple.com/library/archive/documentation/LanguagesUtilities/Conceptual/MacAutomationScriptingGuide/PromptforaFileorFolder.html)
2. Validar la selección como directorio absoluto y canónico. En Windows admitir unidades locales, rechazar rutas UNC y de dispositivos, y evitar accesos a raíces y al almacén protegido. Canonicalizar primero y verificar superposición, cambios de identidad y enlaces o puntos de reanálisis que redirijan la carpeta antes de usarla.
3. Entregar un identificador aleatorio, opaco, con vencimiento y asociado al contexto autenticado, a la carpeta verificada y a la operación elegida. Conservar la ruta y la identidad real en memoria del servidor. Inspeccionar mediante POST con el identificador en el cuerpo y un `os.Root` dedicado. Expirar y revocar la autorización al abandonar el alta o cerrar el panel. La ruta mostrada es informativa. Los endpoints de exploración dentro de HOME conservan su validación.
4. Mantener el paso de confirmación antes de registrar, crear o clonar. Consumir el identificador una sola vez ante la operación confirmada, revalidar la identidad y reutilizar el flujo de registro. Crear y clonar siguen reservando una carpeta hija y pasando el nombre/remoto por sus controles existentes. Para destinos externos, comprobar que Git arranca en la carpeta reservada aunque alguien la sustituya antes de iniciar el proceso; la verificación posterior por sí sola no cierra esa carrera. Si la plataforma no puede garantizarlo, mantener la escritura confinada a HOME y explicar el estado en la GUI. Cancelar deja el registro y el disco sin cambios. No conservar el identificador fuera del flujo del alta.

## U-6 · Cupo de Claude Code

### Hallazgos de la revisión

- La statusline oficial recibe JSON por stdin y puede informar `rate_limits.five_hour` y `rate_limits.seven_day`. Cada ventana puede faltar y solo se informa después de la primera respuesta apta de una suscripción. `used_percentage` representa porcentaje consumido y `resets_at` son segundos Unix. El JSON también puede traer la ruta del transcript y del proyecto, que no hacen falta para mostrar el cupo. [Documentación de la statusline](https://code.claude.com/docs/en/statusline#available-data)
- `--settings` ofrece una superposición válida por sesión, respetando políticas gestionadas y confianza de la carpeta. Permite acotar esta primera entrega al terminal de Claude abierto desde el panel. La lectura dentro de terminales externas requeriría otra decisión de instalación y preservación de configuración. [Referencia de la CLI](https://code.claude.com/docs/en/cli-reference) · [Precedencia de configuración](https://code.claude.com/docs/en/settings#settings-precedence)

### Diseño propuesto

1. Ofrecer «Compartir cupo con el panel» desactivado por defecto al abrir una terminal de Claude. Explicar el alcance y que, al activarlo, la línea de estado de esa sesión se usa para compartir cupo. Usar solo el campo `statusLine` en la superposición de lanzamiento y conservar la selección de modelo y las restricciones del agente. No editar archivos de configuración de Claude, instalar hooks globales, reemplazar comandos configurados en disco ni automatizar el consentimiento de confianza.
2. Ejecutar exclusivamente un colector local provisto por Active Stack, por ruta y argumentos controlados, sin texto de proyecto ni del navegador en el comando. El colector acepta un JSON acotado por stdin, extrae como máximo los dos porcentajes y sus fechas de restablecimiento, añade hora de observación y descarta el resto. Sin tráfico de red, lectura de credenciales, lectura del archivo de conversación ni registro de JSON crudo. Verificar el tratamiento de rutas con espacios en Windows y Unix.
3. Guardar solo los datos normalizados, atómicamente, en un directorio privado controlado por el proceso del panel, separado del proyecto y fuera de la raíz pública. Limitar archivos temporales y concurrencia. Rechazar enlaces y rutas reemplazadas al leer. Descartar datos inválidos, vencidos o de un arranque anterior; el dato se identifica como una observación local de esa terminal y no acredita la identidad de una cuenta. Al cerrar la terminal se invalida el colector; la última muestra puede seguir visible hasta vencer.
4. En Uso, mostrar 5 h y 7 d cuando se informen, con el porcentaje restante calculado como `100 − usado` y el último momento de observación. Distinguir ausencia, muestra vencida y 0 % restante. Mostrar qué debe ocurrir para obtener una muestra; abrir Uso solo consulta datos locales y no inicia sesiones contra Claude. Sin cambios en el flujo de cupo de Codex.

## Límites de autorización

```mermaid
flowchart LR
    A[POST autenticado] --> B[Elegir carpeta en el sistema]
    B --> C[Autorización efímera y carpeta verificada]
    C --> D[Inspección de solo lectura]
    D --> E[Confirmación y consumo único]
    F[Terminal Claude con opt-in] --> G[Statusline de esa sesión]
    G --> H[Colector local de dos ventanas]
    H --> I[Uso muestra la última observación válida]
```

## Criterios para habilitar la entrega

| Área | Pruebas requeridas |
|---|---|
| Acceso al selector | Host u Origin ajeno, ausencia de uno de los factores de sesión, POST mal formado, doble apertura, cancelación y timeout deben dejar el disco y el registro intactos. |
| Autorización de carpeta | Carpeta real fuera de HOME, otro volumen local, identificador vencido o repetido, acción distinta, selección reemplazada o enlace redirigido, raíz y almacén protegido. Inspección nunca registra ni ejecuta Git. Crear y clonar usan confirmación y las protecciones existentes. |
| Datos de Claude | Sin opt-in, confianza ausente, configuración gestionada, JSON grande o inválido, estados con cero, una o dos ventanas y muestra vencida. Comprobar que no se persisten campos adicionales ni se escriben archivos de configuración de Claude. |
| Verificación | Tests Go/Web, app compilada a 390×844 y 1440×900 y diálogo real de Windows sobre un proyecto descartable. Verificar otros sistemas y una suscripción Claude real si están disponibles; registrar lo que cubre un fixture y las validaciones pendientes. |
| Entrega | Implementación aprobada en commits `[revisar]`, PR a `main-UI` con plantilla `ui.md`, etiqueta `UI`, revisión pedida y merge automático bajo la protección vigente. |

**Aprobación solicitada:** selector nativo según U-3 (incluidas las escrituras externas solo donde se pueda anclar la carpeta reservada) y lectura opt-in, limitada a terminales de Claude abiertas desde la GUI, según U-6. Cualquier instalación global de statusline o ampliación a otras fuentes requiere otra revisión.
