# Active Stack GUI, versión 2

> **Fuente de verdad.** Este archivo es la versión editable de la propuesta. [propuesta.html](propuesta.html) es una copia de lectura de la misma versión. Cómo trabajar y en qué ficha estamos: [índice de la interfaz](index.md).


30 de noviembre de 2026 · base `main` en `aac414d` (v0.9.3) · estado: **propuesta sin aprobar**. Amplía la versión 1, que se conserva sin cambios. No se implementó código y no se modificó ninguna pantalla de Figma.

> Que una persona vea el estado de sus proyectos, administre Active Stack sin miedo a romper su configuración y dirija a sus agentes de IA con aprobaciones informadas, desde una sola interfaz local, sin memorizar comandos ni editar archivos a mano. Y que sumar o quitar un arnés no obligue a rehacer la interfaz.

### Qué podrá hacer la persona cuando esté completo

1. **Administrar su máquina:** instalar, reinstalar, desinstalar, cambiar permisos, actualizar, verificar y restaurar backups.
2. **Entender un proyecto de un vistazo:** en qué fase de fundación está, qué arneses tiene, qué documentos y qué tareas.
3. **Saber qué le toca:** sus fichas, revisiones pedidas y aprobaciones pendientes.
4. **Trabajar con sus agentes:** en terminal con cualquiera que tenga CLI, y en chat con los que tengan driver.
5. **Aprobar con información:** ver el cambio propuesto antes de autorizarlo.
6. **Empezar por su problema:** escribir qué quiere resolver y abrir una sesión desde ahí.

### Cómo sabremos que se cumplió

| Criterio comprobable | Se verifica en |
|---|---|
| Instalar, desinstalar y restaurar se completan desde la GUI, siempre con vista previa y backup. | F2 |
| Un arnés nuevo en el catálogo aparece en la interfaz sin cambiar el frontend. Lo prueba un test. | F1 |
| Abrir un proyecto no escribe nada dentro de él. | F3 |
| Se aprueba y se rechaza una escritura real del agente desde la GUI. | F6 |
| Sumar un agente es escribir un driver, sin rehacer pantallas. | F7 |
| Ningún dato se muestra si no tiene una fuente real. Si falta, dice "No disponible". | Todas |
| La GUI no lee, guarda ni transmite credenciales de ningún agente. Lo prueba un test. | F1 en adelante |
| Recargar el navegador a mitad de un turno no pierde ni duplica eventos. | F4, F6 |

### Qué no es

- No reemplaza a la TUI ni al instalador de Windows en esta propuesta.
- No es un editor de código. Documentos es de solo lectura.
- No levanta ni despliega las aplicaciones que el agente crea.
- No ejecuta fases de fundación por su cuenta. Las pide a un agente.
- No es un servicio en la nube. Corre en la máquina de la persona.
- No es Claude Code ni se presenta como el producto de ningún proveedor.
- No administra credenciales ni tiene pantalla de inicio de sesión propia.
- En la primera versión no instala los agentes; enlaza su guía oficial.

```mermaid
flowchart LR
  P["Persona"] -->|usa| G["Active Stack GUI"]
  G -->|instala y verifica| M["Motor de Active Stack"]
  G -->|lee estado| R["Proyectos en disco"]
  G -->|abre sesiones y aprueba| A["Agentes de IA"]
  M -->|configura| A
  A -->|escriben| R
  A -->|envían contenido| N["Proveedor del modelo"]
    
```

*La GUI es un panel local sobre lo que ya existe. El último enlace importa: los agentes envían contenido a su proveedor, así que la interfaz no puede dar a entender que todo queda en la máquina.*

## Qué cambió en la versión 2

Temas sumados después de la primera versión. Lo verificable se comprobó y el resto queda marcado como pendiente.

| Tema nuevo o revisado | Dónde está | Fase |
|---|---|---|
| Términos de uso y credenciales | Sección propia | F0 |
| Tres estados por agente | Fases y pantalla P5 | F1 |
| Cómo se abre y autentica el panel | Arquitectura y seguridad | F1 |
| Eventos, reconexión y envíos duplicados | Cómo funciona | F4, F6 |
| Qué se guarda de cada sesión | Cómo funciona | F4 |
| Un worktree por sesión | Cómo funciona | F4 |
| Protocolo común ACP | Arquitectura | F0, F7 |
| Registro de aprobaciones, comandos no disponibles, tope de gasto | F6 y P13 | F6 |
| Fallos provocados y estados de conexión | Estados y pruebas | F4, F6 |
| Presupuesto de pruebas, lectores de consumo y glosario | F0, F6, F3 | Varias |
| Revisados: primer chat, cupo de Claude, governance, sesiones externas, Antigravity | Decisiones | Varias |

## Términos de uso y credenciales (nuevo en v2)

Esto se resuelve antes que cualquier decisión técnica sobre el chat, porque condiciona las fases F6 y F7.

| Qué dice la documentación oficial | Fuente |
|---|---|
| Un tercero no puede ofrecer en su producto el inicio de sesión de claude.ai ni sus límites, salvo aprobación previa. Se indica usar API key. | [Agent SDK](https://code.claude.com/docs/en/agent-sdk/overview) |
| El producto no puede llamarse ni aparentar ser Claude Code. | [Agent SDK](https://code.claude.com/docs/en/agent-sdk/overview) |
| Un tercero no puede recolectar, guardar ni intermediar credenciales o tokens. El binario no se modifica. | [Legal y cumplimiento](https://code.claude.com/docs/en/legal-and-compliance) |
| Una persona puede iniciar sesión en el binario de Claude Code sin modificar con su propia suscripción. | [Legal y cumplimiento](https://code.claude.com/docs/en/legal-and-compliance) |

> **Sin resolver:** si conducir ese binario por `stream-json` con una suscripción está cubierto. También falta confirmar si hay límites para usar la autenticación de `codex app-server` en servicios comerciales u hospedados; no se encontró una prohibición en la [página de app-server](https://learn.chatgpt.com/docs/app-server). Hay que consultarlo por escrito con ambos proveedores. Este documento no es asesoramiento legal.

```mermaid
flowchart LR
  P["Persona"] -->|inicia sesión| CLI["Agente oficial en la terminal embebida"]
  CLI -->|guarda| CR["Credenciales del agente"]
  CLI -->|habla con| PROV["Proveedor"]
  GUI["Active Stack GUI"] -->|abre sin modificar| CLI
  GUI -->|pregunta solo el estado| CLI
```

*La GUI abre el agente y le pregunta si hay sesión. Ningún camino llega desde la GUI hasta las credenciales.*

#### Reglas propuestas

1. Ejecutar solo el binario oficial, sin modificar, en la máquina de la persona.
2. Nunca leer, guardar, copiar ni reenviar credenciales. El inicio de sesión ocurre dentro del agente.
3. No usar el Claude Agent SDK, ni adaptadores basados en él, con una suscripción.
4. Marca propia. Los nombres de agentes solo identifican qué herramienta se está usando.
5. No mostrar el cupo de Claude hasta tener autorización.
6. Si la respuesta es negativa, el chat de Claude queda con API key o se mantiene solo la terminal.

## 2. Hitos y alcance

Las nueve fases se agrupan en tres hitos. Cada hito es una versión que se puede publicar y usar, aunque el siguiente nunca se haga.

- ****Hito A · Ver y administrar**** (F1 a F3): Catálogo, máquina y proyectos. Reemplaza consultar archivos y recordar comandos. Es el producto mínimo.

- ****Hito B · Trabajar desde el panel**** (F4 y F5): Sesiones en terminal, mis fichas y fundación. La persona ya no sale de la GUI para trabajar.

- ****Hito C · Dirigir agentes**** (F6 a F8): Chat, aprobaciones, más agentes, uso y entrada por intención.

```mermaid
flowchart LR
  F0["F0 Acordar"] --> F1["F1 Cimiento"]
  subgraph A["Hito A"]
    F1 --> F2["F2 Máquina"]
    F1 --> F3["F3 Proyectos"]
  end
  subgraph B["Hito B"]
    F4["F4 Terminal"] --> F5["F5 Trabajo y fundación"]
  end
  subgraph C["Hito C"]
    F6["F6 Chat Claude"] --> F7["F7 Más agentes"]
    F6 --> F8["F8 Intención y ajustes"]
  end
  F3 --> F4
  F4 --> F6
  F2 --> F8
  T{"Términos resueltos"} -->|condiciona| F6
  F0 --> T
    
```

*Dependencias entre fases. F2 y F3 pueden hacerse en paralelo. El chat espera además la respuesta sobre términos.*

## 3. Arquitectura

El mismo binario levanta un servidor local (`active-stack gui`) y sirve una aplicación web embebida. Se conserva el binario único y se reutilizan los paquetes Go actuales.

```mermaid
flowchart TB
  subgraph NAV["Navegador"]
    UI["Pantallas y registro de componentes"]
  end
  subgraph BIN["Binario active-stack"]
    API["Servidor local con token"]
    APP["Capa de aplicación"]
    HP["Proveedores por arnés"]
    AD["Drivers por agente"]
    EV["Registro de eventos"]
    TUI["TUI e instalador Windows"]
    CORE["Motor actual"]
  end
  UI <-->|JSON y eventos| API
  API --> APP
  TUI --> CORE
  APP -->|instala, respalda, verifica| CORE
  APP -->|pide estado| HP
  APP -->|abre sesiones| AD
  HP -->|lee| DISK["Archivos del proyecto"]
  HP -->|consulta| TOOLS["git, gh, openspec"]
  AD -->|publica eventos| EV
  EV -->|reenvía con secuencia| API
  AD -->|nativo| AGENTS["claude, codex"]
  AD -->|ACP| ACPA["opencode y otros"]
    
```

*Lo nuevo es el servidor, la capa de aplicación, los proveedores y los drivers. El motor se reutiliza y la TUI sigue funcionando igual.*

### Reutilizar, construir y no prometer

| Área | Ya existe | Hay que construir |
|---|---|---|
| Catálogo | `catalog.Load()`, descripciones ES y EN, 5 starters | Salida completa para la GUI |
| Instalación | Contrato `active-stack windows` con eventos NDJSON | Vista previa estructurada (hoy `--dry-run` es texto) |
| Backups | Listar, restaurar, renombrar, borrar | Crear a mano y guardar estado antes de restaurar |
| Verificación | Motor `internal/verify` | Comando independiente con salida JSON y registro de operaciones |
| Proyectos | Archivos de estado en cada repo | Registro de proyectos y lectores |
| Equipo | `delivery.py`, `team.py`, campos de ficha | Salida estable de fichas |
| Sesiones | Interfaces de las CLI de cada agente | Gestor, terminal y drivers |

### Un protocolo común para sumar agentes (nuevo en v2)

[Agent Client Protocol (ACP)](https://agentclientprotocol.com/overview/agents) estandariza la comunicación entre un cliente y un agente de código por JSON-RPC. Un driver ACP puede servir a varios agentes.

| Agente | Soporte ACP | Propuesta |
|---|---|---|
| OpenCode | Nativo, con `opencode acp`. Verificado en la versión instalada | Primer uso del driver ACP |
| Gemini CLI | Figura en la lista | Posible más adelante; hoy no hay adapter en Active Stack |
| Codex | Mediante adaptador | Driver nativo con `app-server` |
| Claude | Mediante adaptador basado en el SDK | Driver nativo sobre la CLI, por la restricción de términos |
| Antigravity | No figura en la lista | Solo configuración hasta probar su CLI |

`AgentDriver` no cambia: ACP es una implementación más de esa interfaz.

### Cómo se abre y se autentica el panel (nuevo en v2)

```mermaid
sequenceDiagram
  actor P as Persona
  participant C as Comando
  participant S as Servidor
  participant N as Navegador
  P->>C: active-stack gui
  C->>S: Escucha en 127.0.0.1 en un puerto fijo
  C->>N: Abre con código de un solo uso
  N->>S: Canjea el código
  S-->>N: Cookie HttpOnly y SameSite estricto
  N->>S: Pedidos con la cookie
  S-->>N: Código usado o vencido se rechaza
```

*El código sirve una vez. Si el puerto está ocupado se avisa y se ofrece otro. Si el servidor no corre, la página indica cómo iniciarlo.*

No se propone una PWA instalable en la primera versión: suma un service worker y el arranque del servidor sin mejorar el uso. Puede evaluarse después, porque el puerto fijo ya la permite.

### Desacople: un componente solo donde aporta

Con 22 arneses globales y 4 agentes con adapter, hacer un componente por cada cruce daría hasta 88. La propuesta separa responsabilidades.

| Eje | Es dueño de | Código |
|---|---|---|
| **Arnés** | Sus datos y paneles | Proveedor en Go y, si hace falta, componente propio |
| **Agente** | Conversación: compositor, permisos, subagentes, contexto | Driver en Go y pocas variantes visuales |
| **Genérico** | Todo lo demás | Un componente por tipo y ranura |

```mermaid
flowchart TD
  C["Catálogo embebido"] --> Q1{"¿El arnés tiene proveedor?"}
  Q1 -->|no| T["Datos básicos del catálogo"]
  Q1 -->|sí| P["Proveedor devuelve contribuciones"]
  T --> Q2{"¿Hay componente propio para esa ranura?"}
  P --> Q2
  Q2 -->|no| GEN["Componente genérico"]
  Q2 -->|sí| CUS["Componente del arnés"]
  GEN --> S["Pantalla"]
  CUS --> S
    
```

*Camino de un arnés hasta la pantalla. Un arnés nuevo recorre la rama genérica sin que nadie toque el frontend.*

#### Reglas del desacople

1. Un arnés no conoce al agente y un agente no conoce al arnés. El backend resuelve el cruce con `SupportsAgent` y capacidades.
2. Las pantallas no preguntan por nombres de agente o de arnés. Solo el registro conoce IDs.
3. Un arnés eliminado desaparece solo. Un test falla si queda un proveedor apuntando a un ID inexistente.
4. Si un agente no tiene una capacidad, el control se oculta o explica el motivo. No se simula.
5. Los datos de arneses y agentes salen del catálogo. La interfaz nunca los escribe a mano.

### Qué arneses necesitan componente propio

| Arnés | Pantallas | Fuente de datos |
|---|---|---|
| `active-orchestrator` | Agregar, Resumen, Fundación | `.active-orchestrator-state.json` |
| `active-delivery` | Proyectos, Trabajo, Resumen, Sesiones | `team.json`, `delivery.py`, `knowledge-base/entrega/`, `usage.py` |
| `openspec` | Agregar, Resumen, Sesiones, Documentos | `openspec list` y `status` en JSON |
| `sdd-orchestrator` | Sesiones, Configuración, Verificación | Configuración inyectada en el agente |
| `permissions` | Agentes, Sesiones, Verificación | `installation.json` y config del agente |
| `active-roadmap` | Arneses, Sesiones | `.active-stack/roadmap*.json` |
| `engram` | Resumen, Documentos, Verificación | `.engram/*.json`; lectura de memorias por definir |
| `design-system` | Resumen, Fundación | `design-system/README.md` |

El resto usa componentes genéricos. Las skills de fundación (`discovery-research`, `kb-creator`, `roadmap-generator`, `find-skill`, `skill-registry`, `agent-instruction`) comparten una fila de fase.

## 4. Cómo funciona

### Navegación propuesta

```mermaid
flowchart LR
  H["Active Stack"] --> PR["Proyectos"]
  H --> CA["Catálogo"]
  H --> MA["Esta máquina"]
  PR --> ADD["Agregar o crear"]
  PR --> ONE["Un proyecto"]
  ONE --> RE["Resumen"]
  ONE --> TR["Trabajo"]
  ONE --> SE["Sesiones"]
  ONE --> FU["Fundación"]
  ONE --> AR["Arneses"]
  ONE --> DO["Documentos"]
  MA --> AG["Agentes"]
  MA --> AC["Actualizaciones"]
  MA --> BA["Backups"]
  MA --> CO["Configuración"]
  MA --> US["Uso"]
    
```

*Parte de la sección Fusión de Figma. Documentos y Uso se suman porque hoy no tienen lugar en esa navegación.*

### Toda escritura sigue el mismo camino

```mermaid
sequenceDiagram
  actor P as Persona
  participant G as GUI
  participant S as Servidor
  participant M as Motor
  P->>G: Elige instalar
  G->>S: Pide plan
  S->>M: Simula sin escribir
  M-->>G: Archivos y pasos previstos
  P->>G: Confirma
  G->>S: Aplica ese plan
  S->>M: Ejecuta
  M->>M: Backup previo
  M-->>G: Progreso paso a paso
  alt Falla un paso
    M->>M: Rollback
    M-->>G: Qué falló y qué se restauró
  else Todo bien
    M->>M: Verificación
    M-->>G: Resultado
  end
    
```

*Cancelar antes de confirmar no deja efectos. El plan aplicado es el mismo que se mostró.*

### Una sesión con aprobación

```mermaid
sequenceDiagram
  actor P as Persona
  participant G as GUI
  participant D as Driver
  participant A as Agente
  P->>G: Nueva sesión en una ficha
  G->>D: Carpeta, rama, modo y modelo
  D->>A: Inicia
  P->>G: Pedido
  G->>D: Envía
  D->>A: Mensaje
  A-->>D: Pide permiso para escribir
  D-->>G: Archivo y diff
  P->>G: Aprueba o rechaza
  G->>D: Decisión
  D->>A: Respuesta
  A-->>G: Resultado y consumo
    
```

*La aprobación existe solo si el agente pide permiso. Con permisos amplios no hay pedido que interceptar, y la interfaz tiene que decirlo.*

```mermaid
stateDiagram-v2
  state "Sin conexión" as SinConexion
  [*] --> Iniciando
  Iniciando --> Lista
  Lista --> Trabajando: pedido
  Trabajando --> Esperando: pide permiso
  Esperando --> Trabajando: decisión
  Trabajando --> Lista: respuesta
  Trabajando --> Interrumpida: cancelar
  Interrumpida --> Lista
  Lista --> Cerrada
  Trabajando --> SinConexion: se corta la conexión
  SinConexion --> Trabajando: reconecta
  Esperando --> Interrumpida: aprobación vencida
  Trabajando --> Error: proceso caído
  Error --> Iniciando: retomar
  Cerrada --> [*]
    
```

*Estados que muestran las pestañas de Sesiones. En modo terminal solo se conocen iniciando, activa y cerrada. Una sesión cuyo historial llegó incompleto se rotula como captura parcial.*

### Eventos, reconexión y envíos duplicados (nuevo en v2)

```mermaid
sequenceDiagram
  participant N as Navegador
  participant S as Servidor
  participant A as Agente
  N->>S: Pedido con clave única
  S->>A: Entrega una sola vez
  A-->>S: Eventos
  S-->>N: Evento 17 y 18
  Note over N,S: Se recarga la página
  N->>S: Reconecta desde el 18
  S-->>N: Evento 19 en adelante
  N->>S: Reintenta con la misma clave
  S-->>N: Ya recibido, no se reenvía
```

*Cada evento lleva versión y número de secuencia. Hay un turno activo por sesión. Si no se sabe si un pedido llegó, se comprueba antes de reenviar.*

### Qué se guarda de cada sesión (nuevo en v2)

| Dato | Dónde | Por defecto |
|---|---|---|
| Agente, carpeta, rama, ficha, modo e identificador nativo | Disco, en `~/.active-stack/gui/` | Siempre |
| Eventos recientes para reconectar | Memoria del servidor | Siempre; se pierden al cerrar |
| Conversación completa | La conserva el agente; se retoma con su identificador | La GUI no la duplica |
| Copia del contenido | Un archivo JSONL de solo agregado por sesión | Apagado; se activa por proyecto y se puede borrar |
| Aprobaciones: qué se pidió, decisión, hora y archivo, sin contenido | Disco | Siempre, desde F6 |

Si más adelante hace falta buscar en el historial, SQLite tiene que ser una implementación en Go puro, porque `release.yml` compila con `CGO_ENABLED=0`.

### Dos sesiones no pisan la misma carpeta (nuevo en v2)

```mermaid
flowchart TD
  N["Nueva sesión"] --> Q1{"¿Hay otra activa en la carpeta?"}
  Q1 -->|no| U["Usa la carpeta"]
  Q1 -->|sí| Q2{"¿Modo equipo?"}
  Q2 -->|sí| W["delivery.py workspace: vista previa y creación"]
  Q2 -->|no| O["Ofrece crear un worktree o compartir con aviso"]
```

*En modo equipo ya existe la herramienta. Un worktree con cambios sin commitear nunca se borra solo.*

### Capacidades por agente

"Interfaz" indica que la CLI ofrece el mecanismo. Ninguna integración está construida ni probada.

| Capacidad | Claude Code 2.1.327 | Codex 0.166.0 | OpenCode 1.18.32 | Antigravity |
|---|---|---|---|---|
| Terminal embebida | Construible | Construible | Construible | No instalado en la máquina revisada |
| Chat programático | Interfaz `stream-json` | `app-server`, experimental | `serve`, sin examinar | Sin dato |
| Aprobar desde la GUI | `--permission-prompts host` | `requestApproval` | Por comprobar | Sin dato |
| Diff en vivo | Desde la herramienta o Git | `turn/diff/updated` | Por comprobar | Sin dato |
| Modelo y esfuerzo | `--model`, `--effort` | `model/list` | Por comprobar | Sin dato |
| Retomar | `--resume` | `thread/resume` | Por comprobar | Sin dato |
| Cupo restante | No se muestra sin autorización | `account/rateLimits/read` | Depende del proveedor | Sin dato |
| ACP | Adaptador, no se usa | Adaptador | Nativo | No figura |
| Tope de gasto | `--max-budget-usd`, para API | Por comprobar | Por comprobar | Sin dato |

## 5. Plan por fases

Cada fase tiene un objetivo, un resultado que se puede mostrar y criterios para darla por terminada. El tamaño es relativo (chico, mediano, grande); no hay estimación en tiempo.

### F0 · Acordar y reducir riesgo

**Objetivo: decidir lo pendiente y probar las incógnitas técnicas antes de escribir producto.**

**Al terminar:** Hay un documento de decisión aprobado, un diseño base fijado y un resultado "se puede / no se puede" por cada prueba.

**Trabajo:**

- Resolver las decisiones de la sección 11.
- Actualizar `ARCHITECTURE.md`: la GUI amplía el alcance del producto.
- Prueba 1: pedido de permiso de ida y vuelta con Claude Code usando la cuenta real, y qué informa de cupo.
- Prueba 2: estabilidad de `codex app-server` entre versiones.
- Prueba 3: terminal embebida en Windows, Linux, macOS y Termux.
- Prueba 4: compilar y embeber el frontend dentro de `release.yml`.
- **Nuevo:** consultar por escrito los términos de Anthropic y OpenAI.
- **Nuevo:** prueba 5, sesión de OpenCode por ACP con permiso y diff.
- **Nuevo:** prueba 6, exigir aprobación por ruta con reglas de permiso, incluido el modo sin preguntas.
- **Nuevo:** fijar tope de corridas y aprobar el gasto antes de cada prueba.

**No incluye:** Código de producto.

**Listo cuando:** Cada prueba tiene comando, salida y decisión escrita. Si una falla, la fase afectada se redefine acá.

**Tamaño y riesgo:** Chico. Governance: análisis.

### F1 · Cimiento visible

**Objetivo: tener `active-stack gui` segura y demostrar el desacople con datos reales de solo lectura.**

**La persona puede:** Abrir el panel, recorrer el catálogo completo y ver agentes detectados, dependencias y backups existentes.

**Pantallas:** Catálogo. Esta máquina: Agentes y Backups en lectura.

**Trabajo:**

- Servidor local con token y validaciones de la sección 8.
- Extraer la capa de aplicación desde `headless` sin cambiar comportamiento.
- Registro de componentes y los genéricos de tarjeta y fila.
- Salida completa del catálogo.
- **Nuevo:** tres estados por agente (programa instalado, sesión iniciada, configurado con Active Stack). Hoy `windows detect` solo mira carpetas de configuración.
- **Nuevo:** acceso con código de un solo uso y cookie.

**No incluye:** Ninguna escritura.

**Listo cuando:**

- Un arnés de prueba agregado al catálogo aparece sin tocar el frontend.
- Se rechazan pedidos sin token o con `Host` ajeno.
- Una carpeta de configuración huérfana no aparece como agente instalado.
- Las pruebas actuales de TUI y contrato Windows siguen en verde.

**Riesgo:** Diseñar un contrato demasiado grande. Se crean solo las ranuras que se usan.

**Tamaño y control:** Mediano. Governance medio.

### F2 · Administrar sin romper nada

**Objetivo: operar la máquina desde la GUI con las garantías de la TUI, más vista previa y backup.**

**La persona puede:** Instalar, reinstalar, desinstalar, cambiar el nivel de permisos, actualizar, verificar, crear y restaurar backups. En el primer uso ve qué está listo, qué falta y un solo paso siguiente.

**Pantallas:** Agentes, Actualizaciones y Backups completas. Nuevas: primer uso, vista previa, progreso y rollback, selector custom, estrategia de desinstalación.

**Cambios en el motor:**

- Plan previo en formato estructurado.
- Verificación independiente con salida JSON.
- Crear backup a mano.
- Guardar el estado actual antes de restaurar.
- Registro de operaciones.

**Arneses:** `permissions`, `sdd-orchestrator`, `openspec`, `engram`.

**Listo cuando:**

- Cancelar una vista previa no cambia ningún archivo.
- Un fallo provocado a mitad de instalación deja todo restaurado.
- Restaurar crea antes un backup.
- La GUI y la TUI producen el mismo `installation.json`.
- Actualizar reinicia la GUI en Windows sin procesos huérfanos.

**Riesgo:** Destruir configuración de la persona.

**Tamaño y control:** Mediano. Governance **alto**: toca backup y pipeline.

### F3 · Entender un proyecto

**Objetivo: agregar una carpeta y comprender su estado sin abrir archivos.**

**La persona puede:** Abrir, crear o clonar un proyecto, ver su inspección, resumen, arneses y documentos.

**Pantallas:** Proyectos, Agregar, Resumen, Arneses, Documentos.

**Trabajo:**

- Registro de proyectos en `~/.active-stack/gui/`.
- Navegador de carpetas servido por el backend.
- Proveedores de lectura para Git, fundación, roadmap, OpenSpec, handoffs, diseño y memoria.
- Lector Markdown con progreso de tareas y diagramas.
- **Nuevo:** explicaciones en contexto de arnés, governance, SDD, ODD y worktree, a partir de `long_description` y un glosario corto.

**No incluye:** Contadores de sesiones ni aprobaciones: se ocultan hasta que tengan fuente.

**Listo cuando:**

- Los valores coinciden con los de las CLI sobre este mismo repo.
- El árbol del proyecto no cambia al abrirlo.
- No se puede leer fuera de las carpetas registradas.
- Una versión de estado no soportada se informa como tal.

**Tamaño y control:** Mediano. Governance bajo, con pruebas de seguridad sobre lectura de rutas.

### F4 · Trabajar desde el panel

**Objetivo: abrir el agente real dentro de la GUI, para cualquier agente con CLI, sin integrar su protocolo.**

**La persona puede:** Abrir varias sesiones en terminal por proyecto o ficha, con carpeta, rama y cambios sin commitear a la vista.

**Pantallas:** Sesiones en modo terminal. Nueva: crear sesión.

**Trabajo:**

- Gestor de sesiones y terminal embebida.
- Datos por sesión: agente, carpeta, rama, ficha y modo elegido.
- Paneles de lectura según los arneses activos.
- **Nuevo:** eventos con secuencia y reconexión.
- **Nuevo:** política de guardado y borrado.
- **Nuevo:** worktree por sesión.

**Por qué antes que el chat:** Sirve para todos los agentes con una sola implementación y queda como respaldo cuando un driver falle.

**Listo cuando:**

- Funciona en Windows, Linux y macOS, y se declara el soporte de Termux.
- Recargar la página recupera la sesión.
- Cerrar la GUI no deja procesos sin control.
- Una ficha ODD no muestra panel SDD.
- Cortar la conexión o matar el proceso deja un estado visible y recuperable.
- Dos sesiones en la misma carpeta generan aviso.

**Tamaño y control:** Mediano. Governance **alto**: ejecuta comandos.

### F5 · Saber qué toca

**Objetivo: mostrar fichas, revisiones y fundación, y lanzar el pedido correcto en una sesión.**

**La persona puede:** Confirmar quién es, ver sus fichas y revisiones, abrir una sesión desde una ficha y pedir una fase de fundación.

**Pantallas:** Trabajo, Fundación, bandeja "Te necesitan" (identidad y revisiones). Nueva: proyecto sin modo equipo.

**Trabajo:**

- Salida JSON estable para fichas, sin duplicar las reglas de `team.py`.
- Publicar el catálogo de fases como dato en la skill `active-orchestrator` (repo externo y nuevo pin en el catálogo).
- Revisiones mediante `gh`.

**No incluye:** Escribir el estado del orquestador desde la GUI. Estado de ClickUp en vivo.

**Listo cuando:**

- La identidad coincide con `delivery.py`.
- Las fases coinciden con el archivo de estado, incluidas `team-mode` y `memory-policy`.
- "Pedir fase" usa la sintaxis correcta de cada agente.
- Sin `gh` o sin Python, se explica qué falta.

**Tamaño y control:** Mediano. Governance medio.

### F6 · Aprobar con información

**Objetivo: chat con Claude Code donde la persona ve qué va a cambiar antes de autorizarlo.**

**La persona puede:** Conversar, ver subagentes y diffs, aprobar o rechazar, elegir modelo y esfuerzo, y ver aprobaciones pendientes de todos sus proyectos.

**Pantallas:** Sesiones v2 con paneles Acción y Detalles. "Te necesitan" completa.

**Trabajo:**

- Contrato `AgentDriver` y driver de Claude Code.
- Cola de autorizaciones.
- Aviso de qué datos salen de la máquina.
- Definir el mapa de governance por ruta según la prueba 6, o quitar la etiqueta.
- **Nuevo:** registro de aprobaciones.
- **Nuevo:** el compositor lista solo comandos que el driver declara y ofrece "Abrir en terminal" para el resto.
- **Nuevo:** tope de gasto, visible solo con API key.
- **Nuevo:** mover los lectores de `eval/baseline/capture` a un paquete interno.

**Condición de entrada:** Respuesta sobre términos. Si es negativa, el chat sale con API key o la fase se hace primero con OpenCode.

**Arneses:** `sdd-orchestrator`, `openspec`, `active-delivery`, `permissions`, `active-roadmap`.

**Listo cuando:**

- Rechazar deja el archivo intacto.
- Con permisos amplios se avisa que habrá escrituras sin preguntar.
- Si el driver falla, se puede seguir en terminal.
- Aprobación vencida, evento repetido y proceso caído tienen prueba automática.

**Tamaño y control:** Grande. Governance **alto**.

### F7 · El mismo panel con más agentes

**Objetivo: comprobar que sumar un agente es sumar un driver, y mostrar consumo con datos reales.**

**La persona puede:** Usar chat con Codex y OpenCode, ver cupo cuando exista fuente y reunir evidencia de tiempo y tokens para cerrar una ficha.

**Pantallas:** Sesiones y Uso de agentes.

**Trabajo:**

- Un driver por agente, entregado por separado. OpenCode usa ACP.
- Capacidad `quota`, sin Claude hasta tener autorización.
- Generar la evidencia que valida `usage.py`, con tarifas fechadas.

**Listo cuando:**

- Ninguna pantalla cambia por nombre de agente.
- Sin fuente de cupo se lee "No disponible".
- La evidencia generada pasa el validador.
- El costo con suscripción se rotula como equivalente de API.

**Tamaño y control:** Grande. Governance medio.

### F8 · Entrada simple y ajustes

**Objetivo: que se pueda empezar escribiendo el problema y ajustar modelos sin perder la elección al reinstalar.**

**La persona puede:** Escribir qué quiere resolver, elegir un ejemplo, fijar agente y modelo predeterminados y, donde el agente lo admita, modelos por fase.

**Pantallas:** ¿Qué querés resolver? y Configuración.

**Trabajo:**

- Override de modelos que la composición del orquestador respete.
- Preferencias de la GUI.
- Plantillas de ejemplo con datos ficticios.

**No incluye:** Vista previa automática de la aplicación creada.

**Listo cuando:**

- Reinstalar conserva la elección.
- Donde no se admite, la pantalla lo dice.
- Crear la carpeta pide confirmación.

**Tamaño y control:** Mediano. Governance **alto**: cambia lo que se inyecta en la config.

## 6. Pantalla por pantalla

Las imágenes son capturas del Figma tomadas el 30 de noviembre de 2026, con sus datos de ejemplo.

### P1 · Proyectos · F3, completa en F6

**Para qué:** elegir en qué trabajar y ver qué espera atención. **Arneses:** `active-orchestrator`, `active-delivery`, `permissions`.

![Pantalla Proyectos con contadores, tarjetas y bandeja Te necesitan](img/p01b.jpg)

*Con proyectos*

![Pantalla Proyectos vacía con invitación a crear uno](img/p01.jpg)

*Primera vez*

| Elemento | Estado | Fuente o cambio |
|---|---|---|
| Lista de proyectos | Cambio | No hay registro. `installation.json` solo anota destinos de starters. |
| Etiquetas equipo, fundación, sin Git | Construible | `team.json`, estado de fundación, Git |
| Agentes instalados | Existe | `windows detect` |
| Sesiones abiertas desde la GUI | Cambio | Gestor de sesiones (F4) |
| Sesiones abiertas por fuera | Cambio | Primera etapa: solo las iniciadas con un comando voluntario. Hooks por evaluar; ya existe `memory hook`. Sin probar |
| Aprobaciones pendientes | Cambio | Cola de autorizaciones (F6) |
| Identidad y revisiones | Construible | `delivery.py identity` y `gh` (F5) |

### P2 · Agregar proyecto · F3

**Para qué:** sumar una carpeta entendiendo qué ya tiene. **Arneses:** `active-orchestrator`, `roadmap-generator`, `openspec`, `agent-instruction`.

![Pantalla Agregar proyecto con tres orígenes e inspección en solo lectura](img/p02.jpg)

| Elemento | Estado | Fuente o cambio |
|---|---|---|
| Inspección en solo lectura | Construible | Existencia y lectura de archivos, una fila por arnés |
| Elegir carpeta | Construible | El navegador no entrega rutas absolutas: el backend lista carpetas |
| Crear o clonar | Construible | `git init` y `git clone`, con errores de acceso visibles |
| Registrar sin escribir en la carpeta | Construible | El registro vive fuera del proyecto |

### P3 · ¿Qué querés resolver? · F8

**Para qué:** empezar por el problema y dejar lo técnico como opción avanzada. **Arneses:** `active-orchestrator`.

![Pantalla con campo de texto libre, tres ejemplos y opciones avanzadas](img/p03.jpg)

| Elemento | Estado | Fuente o cambio |
|---|---|---|
| Texto libre que abre una sesión | Cambio | Crear carpeta y lanzar el agente con ese pedido |
| Ejemplos | Construible | Plantillas que hay que redactar y mantener |
| Preguntas previas | Construible | Depende del comportamiento del orquestador |
| Probar la app sin configurar | No prometer | Active Stack no levanta aplicaciones |

### P4 · Catálogo · F1

**Para qué:** conocer qué arneses existen. Es la prueba del desacople. **Arneses:** las 55 entradas (22 globales, 33 solo de starter) y 5 starters.

![Catálogo con filtros por tipo y tarjetas de arneses](img/p04.jpg)

| Elemento | Estado | Fuente o cambio |
|---|---|---|
| Tarjetas, tipos, agentes, descripciones | Existe | `catalog.Load()` |
| Filtro Starters | Existe | `windows starters list` |
| Salida completa para la GUI | Construible | `windows options` solo devuelve lo seleccionable |
| Marca de instalado | Construible | `installation.json` y disco |

### P5 · Esta máquina: Agentes · F1 lectura, F2 acciones

**Para qué:** ver cada agente con su modo y permisos, y cambiarlo. **Arneses:** `permissions`, `sdd-orchestrator`.

![Lista de agentes con acciones y panel de modo y permisos](img/p05.jpg)

| Elemento | Estado | Fuente o cambio |
|---|---|---|
| Detección y dependencias | Existe | `windows detect` |
| Modo y permisos por agente | Construible | Agregar el estado "detectado, no instalado por Active Stack" |
| Instalar y desinstalar con progreso | Existe | Eventos NDJSON |
| Selector custom y estrategia de desinstalación | Existe | Falta diseñar sus pantallas |
| Niveles de permisos | Existe | `--tier`. Distinguen niveles Claude, Codex y OpenCode; `permissions` no aplica a Antigravity |
| Agente predeterminado | Construible | Preferencia de la GUI |
| Programa instalado y versión (nuevo en v2) | Construible | Sondear el binario |
| Sesión iniciada (nuevo en v2) | Construible | `claude auth status` y `codex login status` |
| Instalar el agente desde la GUI (nuevo en v2) | No prometer | Se enlaza la guía oficial; no se ejecutan scripts remotos |

### P6 · Esta máquina: Actualizaciones · F2

**Para qué:** mantener la instalación al día y sana. **Arneses:** `permissions`, `sdd-orchestrator`, `openspec`, `engram`.

![Buscador de actualizaciones, registro y verificación](img/p06.jpg)

| Elemento | Estado | Fuente o cambio |
|---|---|---|
| Buscar y aplicar | Existe | `update --check` y `update`; falta salida JSON |
| Reinicio tras actualizar | Cambio | El binario se reemplaza a sí mismo |
| Registro | Cambio | No hay log consultable |
| Verificar ahora | Construible | `internal/verify` hoy corre al instalar |

### P7 · Esta máquina: Backups · F1 lista, F2 acciones

**Para qué:** volver atrás con seguridad. **Motor:** `internal/backup`.

![Lista de backups con renombrar, borrar y restaurar](img/p07.jpg)

| Elemento | Estado | Fuente o cambio |
|---|---|---|
| Listar, renombrar, borrar, restaurar | Existe | `windows backups` |
| Crear backup ahora | Cambio | Falta el comando y definir qué archivos entran |
| Backup previo a restaurar | Cambio | Hoy no ocurre, aunque el texto del diseño lo afirma |

### P8 · Esta máquina: Configuración · F8

**Para qué:** fijar valores por defecto. **Arneses:** `sdd-orchestrator`.

![Valores de sesiones nuevas y tabla de modelos por fase](img/p08.jpg)

| Elemento | Estado | Fuente o cambio |
|---|---|---|
| Agente y modelo iniciales | Construible | Preferencias aplicadas al abrir sesión |
| Idioma de respuestas | Cambio | `--lang` cambia el instalador, no al agente |
| Ver modelos por fase | Construible | Tabla de texto en los assets |
| Editar modelos por fase | Cambio | Falta un override persistente |
| Garantizar el modelo usado en todos los agentes | No prometer | Es una instrucción; la entrega nativa de Codex omite la tabla |

### P9 · Proyecto: Resumen · F3, sesiones en F4

**Para qué:** saber dónde está parado el proyecto. **Arneses:** `active-orchestrator`, `openspec`, `active-delivery`, `design-system`, `engram`, `roadmap-generator`.

![Resumen con sesiones, fundación, estado en la carpeta y memoria](img/p09.jpg)

| Elemento | Estado | Fuente o cambio |
|---|---|---|
| Rama y worktrees | Construible | `git worktree list --porcelain` |
| Fases de fundación | Construible | Estado versiones 2 a 5; sumar `team-mode` y `memory-policy` |
| Estado en la carpeta | Construible | Git, estado, `CHANGES.md`, `openspec/`, equipo, identidad, handoffs, diseño |
| Cambiar la memoria | Construible | `memory init` propone el commit y no lo ejecuta |
| Sesiones | Cambio | Gestor de sesiones |

### P10 · Proyecto: Trabajo · F5

**Para qué:** ver qué le toca a cada integrante. **Arneses:** `active-delivery`, `active-roadmap`.

![Confirmación de identidad, mis fichas y revisiones pedidas](img/p10.jpg)

| Elemento | Estado | Fuente o cambio |
|---|---|---|
| Identidad y consulta | Existe | `delivery.py identity`, requiere Python |
| Fichas | Construible | Campos definidos en `CHANGES.md`, incluido Modo |
| En curso, esperando, bloqueada | Cambio | Derivar de Git, PR y handoffs |
| Modo en proyectos individuales | Cambio | En el handoff es texto libre |
| Revisiones pedidas | Construible | `gh` |
| ClickUp en vivo | Cambio | Hoy lo accede el agente por MCP |

### P11 · Proyecto: Fundación · F5

**Para qué:** ver el avance y pedir la fase siguiente. **Arneses:** los de fundación.

![Lista de fases con casillas, variantes, estado y botón de ejecución](img/p11.jpg)

| Elemento | Estado | Fuente o cambio |
|---|---|---|
| Estado, variante y salidas | Construible | Archivo de estado |
| Catálogo de fases | Cambio | Hoy es una tabla dentro del `SKILL.md` |
| Elegir fases y variantes | Construible | Arma el pedido al agente |
| Ejecutar fase | Cambio | Abre sesión; el agente pregunta y pide aprobación |
| Ejecutar sin agente | No prometer | El orquestador es dueño del estado |

### P12 · Proyecto: Arneses · F3

**Para qué:** distinguir lo propio del proyecto de lo heredado. **Arneses:** los aplicables.

![Arneses propios del proyecto y heredados de la máquina](img/p12.jpg)

| Elemento | Estado | Fuente o cambio |
|---|---|---|
| Heredados | Existe | Catálogo e instalación |
| Skills del proyecto | Construible | Ruta resuelta por el adapter del agente |
| OpenSpec y roadmap como propios | Construible | Son artefactos, no instalaciones: nombrarlos distinto |
| Instalar un starter | Existe | Falta el botón en el diseño |
| Activo en la sesión | Cambio | Lo informa cada driver |

### P13 · Sesiones SDD y ODD · F4 terminal, F6 chat, F7 más agentes

**Para qué:** dirigir al agente y decidir. **Arneses:** `sdd-orchestrator`, `openspec`, `active-delivery`, `permissions`, `active-roadmap`. Regla acordada: el panel muestra solo arneses activos y nunca SDD en una ficha ODD.

![Sesión SDD con conversación y panel Acción](img/p13a.jpg)

*v2, modo SDD*

![Sesión ODD con siguiente paso y aceptación acordada](img/p13b.jpg)

*v2, modo ODD*

| Elemento | Estado | Fuente o cambio |
|---|---|---|
| Carpeta, rama, sin commitear | Construible | `git status` |
| Pestañas y nueva sesión | Cambio | Gestor de sesiones |
| Aprobar escritura | Cambio | Driver; solo si el agente pregunta |
| Etiqueta de governance | Cambio | Falta un mapa ruta y nivel; es informativa |
| Artefactos y progreso | Existe | `openspec` |
| Fase actual | Cambio | Se infiere solo en parte |
| Botones OPSX | Construible | El driver traduce a la sintaxis del agente |
| Commit, push, PR | Construible | Pedido al agente |
| Estado en ClickUp | Cambio | Vista previa de `active-roadmap` vía agente |
| ODD: aceptación, handoff, promover | Cambio | Aceptación en formato estable; promover pasa por el agente |
| Tiempo y tokens | Construible | Eventos de la sesión |
| Costo | Cambio | Tarifas fechadas; no equivale al cargo real |
| Archivar y cerrar ficha | Cambio | Requiere PR mergeado y evidencia válida |
| Reconexión sin pérdidas (nuevo en v2) | Cambio | Secuencia y cursor |
| Conexión caída y captura parcial (nuevo en v2) | Cambio | Estados propios con sus acciones |
| Worktree por sesión (nuevo en v2) | Construible | `delivery.py workspace` en equipo |
| Comandos de cuenta en el chat (nuevo en v2) | No prometer | Abrir en terminal. La falta de esos comandos está sin comprobar |
| Tope de gasto (nuevo en v2) | Construible | Solo con API key |
| Registro de aprobaciones (nuevo en v2) | Cambio | Sin guardar contenido |

### P14 · Documentos · F3

**Para qué:** leer propuesta, tareas y reglas sin abrir un editor. **Arneses:** `openspec`, `agent-instruction`, `active-roadmap`, `engram`.

![Árbol de documentos y lector Markdown con tareas](img/p14.jpg)

| Elemento | Estado | Fuente o cambio |
|---|---|---|
| Árbol, lectura y diagramas | Construible | Archivos del proyecto, sin interpretar HTML crudo |
| Progreso de tareas | Existe | `openspec` |
| Memoria del equipo | Cambio | Vive en la base de Engram |
| Enviar selección al agente | Cambio | Requiere sesiones |

### P15 · Uso de agentes · F7

**Para qué:** saber cuánto cupo queda y cómo seguir. Es una imagen de referencia, falta diseñarla.

![Referencia con porcentaje de uso restante por agente](img/p15.jpg)

| Agente | Estado | Detalle |
|---|---|---|
| Codex | Construible | El método figura en el esquema; sin probar |
| Claude Code | No prometer | No se muestra sin autorización de Anthropic |
| OpenCode | No prometer | El cupo depende del proveedor |
| Gemini | No prometer | No hay adapter registrado |

## 7. Cambios pendientes en el diseño

Ninguno está hecho. Conviene resolver cada bloque antes de la fase que lo usa.

| Antes de | Cambio |
|---|---|
| F1 | Fijar una sola versión como base. Unificar la barra lateral (texto en Fusión, íconos en v2) y la navegación. |
| F1 | Corregir datos de ejemplo: `sdd-orchestrator` y `active-orchestrator` también soportan Antigravity; `permissions` soporta Claude, Codex, OpenCode, Gemini y VS Code. |
| F1 | Tres estados por agente y un solo paso siguiente. Revisar cómo se usan nombres de agentes como marca. |
| F4 | Aviso de carpeta compartida, interruptor de guardado de contenido y estados de conexión. |
| F6 | Botón "Abrir en terminal" y registro de aprobaciones. |
| F2 | Diseñar primer uso, vista previa, progreso y rollback, selector custom, desinstalación. Explicar cada nivel de permisos, por ejemplo "Preguntar antes de cambiar archivos". |
| F3 | Ubicar Documentos como pestaña del proyecto. Definir estados vacíos y de carga. Quitar contadores sin fuente. |
| F4 | Diseñar nueva sesión y selector chat o terminal. Reemplazar "Solo en esta máquina" por un texto que aclare qué se envía al proveedor. |
| F5 | Sumar fases de equipo y memoria. Cambiar "Ejecutar fase" por "Pedir fase al agente". Diseñar proyecto sin modo equipo. |
| F6 | Adoptar Sesiones v2. Diseñar rechazo, error del driver y aviso de permisos amplios. |
| F7 | Diseñar Uso con estado "No disponible". Quitar Gemini. |
| F8 | Ajustar la promesa de "¿Qué querés resolver?" y elegir entre esa pantalla y "Agregar proyecto" como entrada. |

## 8. Seguridad

Un servidor local que escribe configuración y abre terminales permite ejecutar comandos si queda expuesto. Estas reglas entran en F1 y no se negocian.

| Amenaza | Control |
|---|---|
| Acceso desde la red | Escuchar solo en `127.0.0.1` |
| Otro proceso o pestaña llama a la API | Código de un solo uso canjeado por cookie `HttpOnly` y `SameSite` estricto |
| El acceso queda en el historial del navegador (nuevo en v2) | El código vence al usarse y no sirve de nuevo |
| Exposición de credenciales (nuevo en v2) | La GUI no las lee ni las guarda |
| Ejecución de instaladores remotos (nuevo en v2) | No se ejecutan desde el panel |
| Historial con datos sensibles (nuevo en v2) | Contenido apagado por defecto y borrable |
| DNS rebinding y pedidos cruzados | Validar `Host` y `Origin`; sin CORS |
| Lectura de archivos ajenos | Rutas resueltas y limitadas a proyectos registrados |
| Fuga de secretos | Nunca servir `.env` ni credenciales; no guardar la salida de terminal sin consentimiento |
| Contenido malicioso en Markdown o en respuestas | Sin HTML crudo; los enlaces se muestran antes de abrir |
| Escritura no deseada | Plan, confirmación y backup |
| Datos que salen de la máquina | Aviso visible antes de adjuntar o enviar |

## 9. Contratos técnicos

Borrador para discutir en F0 y F1. Los nombres no son definitivos.

### Interfaces en Go

```go
// Opcional por arnés. El ID tiene que existir en el catálogo.
type HarnessProvider interface {
    ID() string
    Probe(ctx context.Context, s Scope) ([]Contribution, error) // solo lectura
    Run(ctx context.Context, action string, in Input) (<-chan Event, error)
}

// Opcional por agente. Sin driver, el agente funciona en modo terminal.
type AgentDriver interface {
    Agent() model.Agent
    Capabilities() Capabilities // chat, approvals, diff, usage, quota, subagents, effort, resume
    Start(ctx context.Context, spec SessionSpec) (Session, error)
}

type Session interface {
    Events() <-chan Event
    Send(ctx context.Context, msg Message) error
    Decide(ctx context.Context, requestID string, d Decision) error
    Interrupt(ctx context.Context) error
    Close() error
}
```

`AgentDriver` va separado de `internal/agents.Adapter`, que resuelve rutas de instalación y conviene mantener chico.

### Una contribución

```json
{
  "harness": "openspec",
  "slot": "project.state",
  "version": 1,
  "status": "ready",
  "title": "Workspace OpenSpec",
  "summary": "Inicializado",
  "source": "openspec/",
  "actions": [],
  "data": {}
}
```

**Ranuras:** `catalog.card`, `machine.check`, `project.inspection`, `project.state`, `project.attention`, `foundation.phase`, `session.panel`, `session.authorization`, `document.source`. El estado es `ready`, `missing`, `review`, `unsupported` o `error`.

### Un evento de sesión (nuevo en v2)

```json
{
  "schemaVersion": 1,
  "sessionId": "s_01",
  "turnId": "t_04",
  "sequence": 18,
  "occurredAt": "2026-11-30T13:00:01Z",
  "agent": "codex",
  "nativeId": null,
  "type": "approval.requested",
  "payload": {}
}
```

**Tipos iniciales:** `user.message`, `turn.started`, `assistant.delta`, `assistant.completed`, `tool.started`, `tool.completed`, `approval.requested`, `approval.resolved`, `usage.reported`, `turn.completed`, `turn.failed`, `turn.cancelled`. Un dato de uso ausente se informa como desconocido.

### API local

| Ruta bajo `/api/v1` | Uso | Fase |
|---|---|---|
| `GET /meta`, `GET /catalog`, `GET /machine` | Versión, catálogo, agentes y dependencias | F1 |
| `POST /machine/plan`, `POST /machine/apply` | Plan y ejecución del mismo plan, con eventos | F2 |
| `GET` y `POST /backups` | Lista y acciones | F1, F2 |
| `GET` y `POST /projects` | Registro de proyectos | F3 |
| `GET /projects/{id}/contributions` | Estado por ranura | F3 |
| `GET /projects/{id}/documents` | Árbol y contenido | F3 |
| `POST /auth/exchange` | Canje del código de acceso | F1 |
| `POST /sessions`, `WS /sessions/{id}?after=18` | Terminal y chat, con cursor | F4, F6 |
| `POST /sessions/{id}/turns` | Pedido con clave única | F6 |
| `POST /sessions/{id}/requests/{rid}` | Decisión de una aprobación | F6 |

### Estructura de carpetas

```text
cmd/active-stack/gui.go
internal/app/                 capa compartida
internal/gui/server/          HTTP, eventos, seguridad
internal/gui/providers/<id>/  un paquete por arnés con datos propios
internal/gui/drivers/<agent>/ un paquete por agente
internal/gui/session/         terminal, eventos y registro de sesiones
internal/gui/drivers/acp/      driver común ACP
internal/consumption/         lectores de consumo
web/src/shell/                navegación
web/src/screens/              pantallas
web/src/generic/              componentes por tipo y ranura
web/src/harnesses/<id>/       componentes propios
web/src/agents/<agent>/       variantes por agente
```

**Frontend propuesto:** React, TypeScript y Vite, embebido con `go:embed`. Suma Node al pipeline de release.

## 10. Pruebas y riesgos

| Nivel | Qué cubre |
|---|---|
| Unitarias en Go | Proveedores y drivers con archivos y eventos de ejemplo |
| Contrato | Todo proveedor apunta a un ID del catálogo; esquema JSON fijado; tipos web generados desde Go |
| Componentes | Genéricos ante arneses desconocidos y capacidades ausentes |
| De punta a punta | Navegador contra una carpeta de usuario temporal |
| Seguridad | Token, `Host`, `Origin`, rutas fuera de alcance, ninguna lectura de credenciales |
| Fallos provocados (nuevo en v2) | Corte del flujo, evento repetido, doble envío, proceso caído, aprobación vencida, dato ausente |
| Muestras grabadas (nuevo en v2) | Salidas reales sin datos sensibles, una serie por versión de agente |
| Plataformas | Windows, Linux, macOS, WSL y Termux según lo que se declare |

### Riesgos

| Riesgo | Impacto | Respuesta |
|---|---|---|
| Los términos no permiten el chat con suscripción (nuevo en v2) | Cae parte del hito C | Resolver en F0; salida con API key, OpenCode o solo terminal |
| ACP no cubre lo que pide la pantalla (nuevo en v2) | Driver incompleto | Prueba 5 antes de adoptarlo |
| Las pruebas consumen cupo o dinero (nuevo en v2) | Costo no previsto | Tope y aprobación por prueba |
| Cambia el protocolo de un agente | Se rompe el chat | Fijar versiones probadas, detectar la versión y caer a terminal |
| La GUI duplica reglas de las skills | Dos verdades | Leer salidas estables, no reimplementar validadores |
| Cambia el formato de estado | Datos erróneos | Verificar versión y mostrar "no soportado" |
| Release publica Windows, Linux amd64 y macOS | Termux en ARM no recibe binario publicado | Agregar `linux/arm64` o declararlo fuera |
| El instalador Windows y la GUI se superponen | Doble mantenimiento | Capa de aplicación común y decisión D8 |
| El diseño sigue cambiando | Retrabajo | Congelar por fase y registrar la fecha de la versión usada |

## 11. Decisiones abiertas

Cada una tiene una recomendación. Se cierran en F0. D11 a D16 son nuevas en esta versión.

| ID | Decisión | Recomendación y motivo |
|---|---|---|
| D1 | Diseño oficial | Fusión, más v2 y Documentos. Son las más completas y recientes. |
| D2 | Web embebida o escritorio | Web. Conserva el binario único y funciona sin entorno gráfico propio. |
| D3 | Terminal o chat primero | Terminal. Una implementación para todos. |
| D4 | Primer chat | Revisada: decidir después de los términos. Claude Code si están cubiertos; OpenCode si quedan en duda. |
| D5 | Modelos editables | Recién en F8; antes solo lectura. |
| D6 | Lugar de Documentos y Uso | Documentos en el proyecto; Uso en Esta máquina. |
| D7 | ODD o SDD | SDD. Contrato público nuevo, varios componentes y seguridad. |
| D8 | Instalador Windows actual | Mantenerlo en los hitos A y B y reevaluar. |
| D9 | Plataformas de la primera versión | Windows, Linux amd64 y macOS; Termux según la prueba 3. |
| D10 | Idiomas | Español e inglés desde F1, porque el motor ya los maneja. |
| D11 (nuevo en v2) | Credenciales | La GUI no las toca. Condición no negociable. |
| D12 (nuevo en v2) | Guardado de conversaciones | Solo metadatos; contenido opcional por proyecto. |
| D13 (nuevo en v2) | Instalar agentes desde el panel | No en la primera versión. |
| D14 (nuevo en v2) | PWA instalable | No al principio; el puerto fijo deja la puerta abierta. |
| D15 (nuevo en v2) | ACP | Usarlo para OpenCode si pasa la prueba 5. |
| D16 (nuevo en v2) | Governance | Exigirla con reglas de permiso si pasa la prueba 6; si no, informativa o sin etiqueta. |

## 12. Cómo pasar a implementarlo

Cada fila es un change de OpenSpec con su propuesta, especificación, diseño y tareas. Se propone uno por vez, o en paralelo cuando no comparten archivos.

| Orden | Change sugerido | Depende de |
|---|---|---|
| F0 | `gui-decisiones-y-pruebas` | Nada |
| F0 | `gui-terminos-y-credenciales` (decisión, sin código) | Nada |
| F1 | `gui-servidor-seguro`, con acceso por código | F0 |
| F1 | `gui-catalogo-y-registro` | servidor |
| F1 | `gui-maquina-lectura` | registro |
| F1 | `gui-estado-de-agentes` | lectura de máquina |
| F2 | `motor-plan-estructurado` | F1 |
| F2 | `motor-backup-manual-y-previo` | F1 |
| F2 | `gui-maquina-acciones` | los dos anteriores |
| F2 | `gui-verificacion-y-actualizacion` | acciones |
| F3 | `gui-registro-de-proyectos` | F1 |
| F3 | `gui-resumen-y-arneses` | registro de proyectos |
| F3 | `gui-documentos` | registro de proyectos |
| F4 | `gui-sesiones-terminal` | F3 |
| F4 | `gui-eventos-y-guardado` | sesiones en terminal |
| F4 | `gui-worktrees` | sesiones en terminal |
| F5 | `gui-trabajo` | F4 |
| F5 | `gui-fundacion` | F4 |
| F6 | `gui-driver-claude` | F4 |
| F6 | `gui-autorizaciones` | driver de Claude |
| F7 | `gui-driver-codex`, `gui-driver-opencode` | F6 |
| F7 | `gui-driver-acp` | F6 y prueba 5 |
| F7 | `gui-uso-y-evidencia` | drivers |
| F8 | `motor-modelos-por-fase` | F2 |
| F8 | `gui-configuracion-e-intencion` | F6 y modelos |

> **Primer paso concreto:** enviar la consulta de términos y aprobar o corregir las decisiones D1 a D16 y proponer el change `gui-decisiones-y-pruebas`. Hasta entonces no se escribe código de producto.

Alcance de la verificación: se leyó el código, la ayuda de las CLI, el esquema de `codex app-server` y el Figma en el navegador. No se ejecutó ningún flujo de punta a punta.

## 13. Ideas descartadas

| Idea | Motivo |
|---|---|
| Backend en TypeScript | Se pierde la reutilización directa del motor en Go |
| Claude Agent SDK | Suma un proceso en Node y queda bajo la restricción de términos |
| OpenCode como pasarela única | Se pierde la experiencia de Claude Code y Codex, y el costo pasa a ser por token |
| Instalar agentes desde el panel | Riesgo alto para la primera versión |
| Envolver en una ventana nativa más adelante | No resuelve un problema actual |
| Dar por validada la aprobación de escrituras | Se apoya en documentación y falta la prueba |
