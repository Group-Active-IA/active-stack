## Context

El antecedente es [GUI-22](../../../knowledge-base/entrega/GUI-22.md). El recibo de instalación guarda la selección de Codex. El gestor ya entrega al driver el directorio efectivo del proyecto o worktree y media pedidos de archivo. Codex mantiene su inicio de sesión a través de la CLI oficial. En el discovery sobre Windows con Codex 0.173.0, el driver real aprobó y rechazó diffs de prueba. Un control del App Server con un entorno de proceso hijo aislado y shell habilitado leyó un marcador en disco y ejecutó `git --version` con `read-only`. El control no identificó todavía la variable heredada que provocaba el fallo de aprovisionamiento.

## Goals / Non-Goals

- Objetivo operativo del chat — leer y ejecutar dentro de la política efectiva, con resultados observables y diagnósticos de bloqueo.
- Alcance de esta propuesta — chat embebido de Codex y sus contratos compartidos. El instalador, los perfiles de terminal, la autenticación oficial y la experiencia de otros agentes quedan fuera del alcance de implementación.

## Decisions

### Autoridad y alcance de sesión

El servidor resuelve una vez la selección de Codex a partir del recibo existente y la congela para el hilo. El cliente recibe solo el perfil efectivo, su procedencia y el directorio de sesión. Un perfil ausente, inválido o ilegible aplica Estricto, con indicación del motivo y sin usar una selección previa más permisiva. El navegador o un mensaje del chat no pueden suministrar otro perfil, revisor, directorio ni política por turno. Un cambio posterior en el recibo se aplica en el próximo chat.

| Perfil | Política del shell | Aprobaciones | Escritura |
|---|---|---|---|
| Estricto | `read-only`, red deshabilitada | `on-request`, revisor humano para pedidos elegibles | Diff textual puntual y mediado |
| Balanceado | `workspace-write`, red deshabilitada | `on-request`, revisor humano para pedidos elegibles | Directa dentro de las raíces autorizadas |
| Bypass (con sandbox) | `workspace-write`, red deshabilitada | `never` | Directa dentro de las raíces autorizadas |

La única raíz de escritura de datos del usuario es el directorio canónico de la sesión. Usar las opciones disponibles en la versión validada para excluir raíces temporales implícitas o provisionar temporales confinados. El worktree conserva el ciclo de vida vigente aunque el chat falle. Las opciones del runtime se aplican por proceso/hilo y nunca se reescribe la configuración instalada. El perfil Bypass para el chat fue aprobado por el usuario el 2026-12-04.

### Verificación del runtime y de las decisiones

La sesión autenticada en Codex 0.173.0 arranca con el entorno nativo vacío y confirma ese estado en la respuesta. Expone una herramienta dinámica de shell y, en Estricto sobre Windows, una herramienta de diff. El motor de herramientas de Codex enruta sus llamadas al cliente. El shell del cliente usa `command/exec` en un segundo App Server sin sesión de suscripción, con un directorio de configuración temporal y un entorno limitado a variables de plataforma. Al abrir el chat se comprueba que el ejecutor acepta el perfil y puede correr un comando de prueba. En Windows se exige MXC listo. El marcador heredado `CODEX_WINDOWS_REGISTERED_CORE` activaba el aprovisionamiento de Codex Desktop desde un proceso que no tenía acceso a su servicio. El ejecutor arranca como proceso independiente y no hereda ese marcador.

Un `Allow` heredado puede autorizar ejecución sin sandbox incluso sin un aviso de aprobación. El ejecutor usa `command/exec` con un perfil nombrado fijado por el servidor en cada llamada. El App Server aplica la política del perfil a ese proceso y esta vía no consulta las reglas de ejecución del modelo. Los perfiles nombrados limitan también la lectura al proyecto y a las rutas mínimas del runtime. El chat mantiene deshabilitados hooks, plugins, conectores, búsqueda remota y MCP configurados. Si no se puede verificar el arranque, el servidor rechaza el chat con un diagnóstico. La GUI conserva la autenticación oficial.

Distinguir resultado de comando, pedido y decisión. Vincular cada pedido al hilo, turno, ítem, comando y carpeta constatados. La notificación nativa por sí sola no prueba que `accept` conserve la política. Exponer aprobación solo si la versión validada permite una autorización de alcance estrecho sin reejecutar fuera del sandbox. Denegar pedidos de elevación, permisos adicionales, red, cambios de reglas, alcance de sesión y pedidos ambiguos o vencidos. El comando rechazado recibe un estado visible. El perfil Bypass omite los controles de aprobación y conserva las denegaciones.

En Estricto, la edición acotada por diff usa una operación puntual mediada y confinada. En Windows, se fijan los directorios contra sustituciones. Al editar un archivo existente, una transacción NTFS bloquea el predecesor, revalida su identidad y contenido completo y conserva el bloqueo hasta publicar los bytes aprobados. La creación sigue usando una publicación que rechaza sobrescrituras. Si TxF no está disponible o hay un conflicto, el driver rechaza la edición. El shell de Estricto conserva solo lectura. El soporte de TxF depende del volumen y de Windows. [Documentación de Microsoft sobre TxF](https://learn.microsoft.com/en-us/windows/win32/fileio/deprecation-of-txf)

Fuentes primarias — [Codex App Server](https://learn.chatgpt.com/docs/app-server#approvals), [reglas de ejecución en Codex 0.173.0](https://github.com/openai/codex/blob/rust-v0.173.0/codex-rs/core/src/exec_policy.rs#L472-L485) y [ejecución de apply_patch en Codex 0.173.0](https://github.com/openai/codex/blob/rust-v0.173.0/codex-rs/core/src/tools/runtimes/apply_patch.rs#L112-L146).

```mermaid
flowchart TD
    R[Recibo de Active Stack] --> G[Gestor de sesión]
    W[Proyecto o worktree efectivo] --> G
    G --> D[Driver verifica perfil y sandbox]
    D -->|Política verificada| A[Codex App Server autenticado sin entorno nativo]
    D -->|Fallo| X[Diagnóstico de arranque]
    A -->|Herramienta dinámica de shell| S[App Server ejecutor aislado con perfil nombrado]
    A -->|Diff verificable| P[Decisión puntual en el chat]
    A -->|Solicitud fuera de política| B[Bloqueo visible]
    P -->|Aprobación de comando confinada| S
    P -->|Diff textual aprobado| F[Escritura mediada y confinada]
    P -->|Rechazo o vencimiento| B
    S --> O[Resultado visible en la conversación]
```

### Eventos y presentación

Extender el contrato común con capacidades de comandos, modos de escritura y eventos tipados. Vincular inicio, salida acotada y finalización mediante el identificador real del ítem. Mostrar el estado y código de retorno cuando exista. Para un bloqueo sin proceso, mostrar el motivo con un estado propio. Reutilizar el panel de aprobaciones y su expiración, manteniendo las comprobaciones de archivo y el consumo único de decisiones. Tratar comandos y salida como texto y conservar los límites y la autenticación del canal del chat. Mostrar cuando el perfil permite escrituras directas.

## Risks / Trade-offs

- `on-request` puede representar una petición de escalación. Con protocolos que solo ofrecen esa clase de aprobación, se muestran los bloqueos y los comandos ya permitidos siguen disponibles dentro del sandbox.
- Ver el campo de sandbox en la respuesta del hilo no basta para demostrar confinamiento. El criterio de entrega incluye pruebas de escritura exterior, red, reglas heredadas y rutas indirectas sobre el runtime real.
- El alto volumen de salida puede saturar el chat. La salida se acota y se informa el truncamiento sin ocultar el resultado final.
- El arranque del sandbox de Windows depende de la versión y del entorno. El diagnóstico distingue un fallo de aprovisionamiento de una denegación normal.
- Git para Windows normaliza los separadores a barras antes de cambiar al directorio de trabajo. MXC 0.173.0 rechaza esa forma en lectura restringida en el entorno verificado. En un worktree vinculado, el archivo `.git` además apunta a metadata compartida fuera del directorio aislado. El ejecutor mantiene los mismos límites de lectura y escritura para estos casos. [Código de Git para Windows](https://github.com/git-for-windows/git/blob/v2.56.1.windows.1/compat/mingw.c#L504-L525) · [Incidente de Codex MXC](https://github.com/openai/codex/issues/55032)

## Migration Plan

Aplicar el perfil al abrir una sesión nueva. El recibo mantiene su formato actual. Para retirar la funcionalidad se revierte el cambio de GUI. El alcance de entrega es la rama `ui37-gui-codex-chat-perfiles-UI`, basada en `main-UI`.

## UI Mockups

Decision: no (project policy)

Sistema de diseño [aprobado, revisión 3](../../../design-system/README.md), modo `system-only` según la política registrada en el README.
