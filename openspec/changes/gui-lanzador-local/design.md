## Context

`cmd/active-stack/gui.go` escucha en loopback, abre el navegador con un código de un solo uso y conserva el proceso en primer plano. El puerto ocupado se resuelve con una pregunta. El reinicio desde una actualización ya tiene prueba de disponibilidad y restauración de la versión anterior. El workflow de release embebe el frontend.

## Goals / Non-Goals

- Limitar los cambios al lanzador y a los accesos administrados. La GUI existente y el servidor HTTP conservan sus contratos de acceso. No hay cambios visuales.
- Concentrar el manejo de procesos, estado e identidad en la capa local del CLI. El servidor HTTP conserva su frontera de imports y no recibe comandos de administración.
- Distinguir el panel administrado nuevo de los procesos arrancados en primer plano con versiones anteriores. `--stop` actúa sobre la instancia administrada del mismo perfil.

## Decisions

### Arranque y respuesta

El proceso invocador usa una confirmación privada de disponibilidad del hijo y un plazo acotado. El hijo abre el listener, construye el servidor y confirma la disponibilidad antes de que el invocador devuelva éxito. El arranque desacoplado no depende del stdin, stdout ni vida de la terminal que lo invoca. Usar el mismo ejecutable evita distribuir un supervisor adicional. El mensaje al navegador se origina en el hijo y se excluye de los logs y del canal de disponibilidad.

`--detach`, `--status` y `--stop` son mutuamente excluyentes. `--json` acompaña uno de esos modos y escribe una respuesta en stdout. Se propone el estado `started`, `already_running`, `running`, `stopped`, `not_running` o `error`, con `pid` y `port` cuando corresponda y `browser` cuando se haya intentado abrirlo. El comando devuelve error no cero si no puede completar la acción solicitada. El arranque en primer plano conserva `--no-open` y sus mensajes. El modo desacoplado abre el navegador por defecto. Si la apertura falla, informa que el panel sigue activo y la recuperación explícita con `--stop` y un nuevo arranque.

### Identidad y apagado

Serializar la instancia por perfil con un mecanismo de exclusión del sistema operativo. Registrar por escritura atómica el PID, puerto, inicio y referencia a la instancia, con acceso del usuario local. El archivo puede faltar, quedar obsoleto o ser modificado por otro programa. El lanzador toma como autoridad al canal local de control del propietario y comprueba que responde por la instancia registrada antes de pedir el cierre. En Unix se propone un socket local en un directorio privado. En Windows se propone una named pipe restringida al usuario y a conexiones locales. Los mensajes de control se limitan a identidad, estado y cierre. La respuesta de cierre se acredita con la liberación de la instancia. Un registro obsoleto nunca habilita terminar un proceso por PID.

La instancia activa informa su estado aunque el código de apertura anterior haya vencido. La recuperación explícita consiste en `gui --stop` seguido de `gui --detach` y puede cerrar los chats y terminales de ese panel. No se emite un código nuevo en caliente. Si el panel se reemplaza por una actualización interna, el reinicio debe conservar la condición administrada y publicar el estado del proceso que terminó de arrancar, con la recuperación existente si el binario nuevo falla.

```mermaid
flowchart TD
    A["Terminal, skill o slash command"] --> B["gui --detach"]
    B --> C{"¿Instancia administrada verificable?"}
    C -->|"Activa"| D["Informar estado y conservar sesiones"]
    C -->|"Ausente"| E["Arrancar hijo y esperar disponibilidad"]
    E --> F["El binario abre el navegador"]
    E --> G["Devolver resultado operativo"]
    H["gui --stop explícito"] --> I["Comprobar identidad en el canal local"]
    I --> J["Cerrar sesiones y liberar estado y puerto"]
```

### Distribución

Primero entregar el lanzador en `main-UI`. Después empaquetar los accesos como wrappers del CLI, en un PR separado con la misma base de integración. Para instalaciones existentes usar la selección explícita del flujo de instalación administrado. `update --skills-only` actualiza skills gestionadas ya presentes y se conserva esa semántica. El binario presenta un error claro si falta el frontend embebido. Los scripts para compilar desde fuente quedan para otra entrega.

## Risks / Trade-offs

- **Gobernanza ALTO, alcance aprobado por el usuario el 2026-12-03**. La aprobación cubre el canal local de estado y apagado, la identidad del proceso, las carreras de arranque y la transferencia tras actualización. Verificar la ACL del canal y la negativa a detener una identidad ajena en cada plataforma.
- **Gobernanza ALTO, alcance aprobado por el usuario el 2026-12-03**. Usar el flujo existente de instalación explícita, propiedad y respaldo. Verificar con perfiles descartables, incluido un conflicto con un archivo de usuario.
- **Servidor seguro**. La URL con código vive en el flujo de apertura del navegador. Los diagnósticos, el registro operativo y el JSON de automatización excluyen el código y las credenciales de sesión.

## Migration Plan

Los binarios previos conservan su forma de arranque. La skill muestra un diagnóstico si se instala junto a un binario anterior. Quien actualiza el binario adquiere el CLI y puede incorporar los accesos explícitamente. El rollback del ejecutable conserva el camino existente de restauración. El estado del lanzador puede reconstruirse sin editar proyectos ni configuraciones de agentes.

## Verificación visual

Decision: no (no UI). El cambio se verifica mediante el CLI, la apertura del navegador y una comprobación de regresión de la GUI existente.

## Evidencia del PR del lanzador

- [PR #154 a `main-UI`](https://github.com/Group-Active-IA/active-stack/pull/154). La revisión independiente en Windows del commit `b2bd1c4` confirmó las cinco suites de Go y el caso de restauración con un proceso real de prueba. Recibo `6115105e60827d64a03e031aa9248bfb` y SHA-256 de salida redactada `737269458bfdcf5bdf0fb4b417ef4a9adc716349910faef983c7f9faddba1fb6`.
- En Windows, la prueba de la GUI embebida con un perfil descartable y un lanzador de navegador de prueba confirmó arranque desacoplado, puerto predeterminado ocupado, una sola apertura, segunda invocación sin reemplazo y apagado con liberación comprobada. Recibo `ead3d13eb08f2adc91539ccd241bceaf`. `go vet` pasó con recibo `a315bac8a8ea4f4d0470f923e370c564`.
- El binario se compiló de forma cruzada para Linux amd64 y macOS amd64/arm64. Gianfranco05 aprobó el PR #154 y pasaron los seis checks, incluido Go en Windows y Linux. El usuario autorizó integrar con la prueba nativa de macOS pendiente. El merge `4f9fa31` se verificó en `origin/main-UI`, base para el PR de accesos por agente.

## Verificación en clientes

Usar un perfil descartable y un binario con la GUI embebida. Registrar cliente, versión, sistema, frase o comando, y resultado operativo.

| Cliente | Acciones |
|---|---|
| Claude Code | Pedir «levantá la UI» y «open the Active Stack panel». Probar `/active:ui`, consultar el estado y pedir el apagado explícito. |
| Codex | Pedir «abrí la interfaz» y «launch the Active Stack GUI». Consultar el estado y pedir el apagado explícito. |
| OpenCode | Probar `/active-ui` con el panel apagado y volver a invocarlo con el panel activo. |

En cada cliente, comprobar que la primera apertura arranca el panel y la segunda conserva la instancia. Repetir la apertura con un binario anterior en el perfil de prueba para verificar el diagnóstico. Registrar solo el resultado operativo y omitir la URL de acceso y los datos de sesión.

## Evidencia de los accesos por agente

- La revisión independiente en Windows de `c812b2c` confirmó las suites de respaldo, comandos, skill, instalación, retiro y actualización. Recibo `3953d54047d175fb7295eeb45de9c374`. El ciclo con adaptadores reales comprobó los destinos de la vista previa, el respaldo de la primera instalación y la preservación de archivos locales. Recibo `118cd9f54b82ce9ddcabdb906af6b572`.
- El binario compilado en Windows comprobó la instalación nueva y existente, la repetición, el retiro dirigido y las colisiones con una skill y un comando propios. Recibo `9098e47f8fdf66745c3ca27871482813`. `go vet ./...` pasó con recibo `cf0c6ef8eaada7f511ecab6e244d6b4a`.
- El host Windows no permite crear enlaces simbólicos para esas pruebas. La ejecución interactiva en clientes autenticados queda pendiente en 3.3.
