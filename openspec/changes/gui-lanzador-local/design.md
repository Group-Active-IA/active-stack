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

- **Gobernanza ALTO, revisión pendiente**. El canal local de estado y apagado, la identidad del proceso, las carreras de arranque y la transferencia tras actualización requieren revisión humana previa a cualquier cambio de código. Verificar la ACL del canal y la negativa a detener una identidad ajena en cada plataforma.
- **Gobernanza ALTO, revisión pendiente**. La instalación de los accesos toca configuración del usuario. Usar el flujo existente de propiedad y respaldo y verificar con perfiles descartables, incluido un conflicto con un archivo de usuario.
- **Servidor seguro**. La URL con código vive en el flujo de apertura del navegador. Los diagnósticos, el registro operativo y el JSON de automatización excluyen el código y las credenciales de sesión.

## Migration Plan

Los binarios previos conservan su forma de arranque. La skill muestra un diagnóstico si se instala junto a un binario anterior. Quien actualiza el binario adquiere el CLI y puede incorporar los accesos explícitamente. El rollback del ejecutable conserva el camino existente de restauración. El estado del lanzador puede reconstruirse sin editar proyectos ni configuraciones de agentes.

## Verificación visual

Decision: no (no UI). El cambio se verifica mediante el CLI, la apertura del navegador y una comprobación de regresión de la GUI existente.
