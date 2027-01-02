# Spec Delta

## Purpose

Definir cómo la fundación pregunta, guarda y comunica la infraestructura de un proyecto, con libertad para elegir cualquier proveedor o continuar sin ninguno.

## ADDED Requirements

### Requirement: Decisión de infraestructura obligatoria

La fundación SHALL incluir la fase obligatoria `infrastructure` y SHALL obtener una respuesta explícita sobre el proveedor antes de pedir la aprobación del plan. SHALL ofrecer «Ninguno por ahora» como respuesta válida, también para quien todavía no lo decidió. Una recomendación o una configuración local MUST NOT reemplazar la respuesta de la persona.

#### Scenario: Fundación nueva

- **WHEN** una persona inicia la fundación y no hay una decisión registrada
- **THEN** la fundación pregunta qué proveedor de infraestructura usa el proyecto, con «Ninguno» entre las opciones

#### Scenario: Aceptar lo recomendado sin responder

- **WHEN** la persona responde `ok` a la lista numerada sin decidir la infraestructura
- **THEN** la decisión sigue pendiente y la fundación la pregunta antes de mostrar el resumen para aprobar

#### Scenario: Decisión ya registrada

- **WHEN** se retoma una fundación con la decisión de infraestructura aprobada
- **THEN** la fundación muestra la decisión y no vuelve a preguntar

### Requirement: Continuar sin infraestructura

Con la respuesta «Ninguno», la fundación SHALL registrar la decisión y SHALL continuar igual que antes de existir esta fase. MUST NOT preguntar plataforma ni plantilla, crear archivos de infraestructura ni instalar herramientas.

#### Scenario: Proyecto sin infraestructura

- **WHEN** la persona elige «Ninguno»
- **THEN** la fase queda terminada con variante `none` y las demás fases reciben las mismas entradas que hasta ahora

### Requirement: Proveedor, plataforma y plantilla de libre elección

Cuando se elige un proveedor, la fundación SHALL preguntar la plataforma de despliegue y la plantilla. SHALL aceptar un nombre de proveedor o plataforma que no esté entre las opciones, y SHALL ofrecer «Sin plantilla». Las opciones incluidas en Active Stack MUST NOT recomendar un proveedor.

#### Scenario: Proveedor que no figura en las opciones

- **WHEN** la persona escribe un proveedor distinto de los ofrecidos
- **THEN** la fundación lo acepta y lo registra con el nombre que confirmó

#### Scenario: Proveedor sin plantilla

- **WHEN** la persona elige un proveedor y «Sin plantilla»
- **THEN** la fundación registra el proveedor y la plataforma, con la plantilla vacía

#### Scenario: Plataforma sin decidir

- **WHEN** hay un proveedor pero la persona todavía no sabe la plataforma
- **THEN** la fundación la registra como `(TBD)` y continúa

#### Scenario: Plataforma sin soporte

- **WHEN** la plataforma elegida no tiene una herramienta instalada que genere su despliegue
- **THEN** la fundación avisa que la elección solo queda registrada y continúa

### Requirement: Plantillas propias fuera del repositorio público

La fundación SHALL leer las plantillas disponibles de `~/.active-stack/infra-templates.json` cuando exista. Active Stack MUST NOT incluir en su repositorio plantillas ni direcciones de un equipo. Cada plantilla SHALL tener `id` y `name`; los demás campos de una plantilla son opcionales. Un archivo ausente o inválido MUST NOT bloquear la fundación.

#### Scenario: Equipo con plantillas configuradas

- **WHEN** el archivo local contiene plantillas válidas
- **THEN** la fundación las ofrece por nombre junto con «Sin plantilla» y la opción de indicar otra

#### Scenario: Configuración habitual del equipo

- **WHEN** el archivo local marca una combinación habitual de proveedor, plataforma y plantilla
- **THEN** la fundación la ofrece como una opción y la aplica solo si la persona la elige

#### Scenario: Plantilla incompleta

- **WHEN** a una plantilla del archivo le falta `id` o `name`
- **THEN** la fundación avisa cuál es, no la ofrece y sigue ofreciendo las demás

#### Scenario: Plantilla sin campos opcionales

- **WHEN** una plantilla tiene solo `id` y `name`
- **THEN** la fundación la ofrece y marca `(TBD)` lo que resuelve

#### Scenario: Archivo inválido

- **WHEN** el archivo local no se puede leer o no cumple el formato
- **THEN** la fundación informa el problema, no lo modifica y permite indicar una plantilla a mano o seguir sin ella

### Requirement: Registro de la decisión

La fundación SHALL guardar la decisión aprobada en `foundation.phases["infrastructure"]` de `.active-orchestrator-state.json`, con variante, proveedor, plataforma, plantilla y fecha. MUST NOT guardar credenciales. Antes de guardar la dirección de una plantilla privada en un repositorio público, SHALL advertirlo y permitir registrar solo su nombre.

#### Scenario: Guardar después de aprobar

- **WHEN** la persona aprueba el resumen de la fundación
- **THEN** el estado guarda la decisión una sola vez, sin copiarla en otros archivos de configuración

#### Scenario: Proyecto fundado sin archivo de estado

- **WHEN** un proyecto fundado no tiene `.active-orchestrator-state.json`
- **THEN** no se crea uno solo por esta decisión: queda en la base de conocimiento o, si tampoco existe, se informa que no se guardó

#### Scenario: Dirección con credenciales

- **WHEN** la dirección de la plantilla incluye un usuario, una clave o un token
- **THEN** la fundación la rechaza sin repetirla y pide una dirección sin credenciales

#### Scenario: Repositorio público con plantilla privada

- **WHEN** el proyecto es público, o no se puede comprobar que sea privado, y la plantilla tiene una dirección
- **THEN** la fundación advierte que quedaría visible y pregunta si guarda solo el nombre

### Requirement: La decisión orienta las fases siguientes

La fase `infrastructure` SHALL ejecutarse antes de `kb`, y la fundación SHALL entregar la decisión como entrada a `kb`, `roadmap` y `agents`. Con una plantilla elegida, el roadmap SHALL incluir el trabajo de incorporarla y MUST NOT planificar de nuevo lo que la persona confirmó que la plantilla ya resuelve.

#### Scenario: Proyecto con plantilla

- **WHEN** se genera el roadmap de un proyecto con plantilla y con la lista confirmada de lo que resuelve
- **THEN** incluye una ficha para incorporar y comprobar la plantilla, y ninguna para construir esos componentes

#### Scenario: Contenido de la plantilla desconocido

- **WHEN** no se confirmó qué resuelve la plantilla
- **THEN** la fundación lo marca `(TBD)` y no supone qué incluye

#### Scenario: Contenido confirmado en parte

- **WHEN** la persona confirma solo algunos componentes
- **THEN** el registro marca los demás con `(TBD)` y el roadmap no los da por resueltos

### Requirement: Cambiar la decisión después

`/active-orchestrator devops` SHALL permitir ver, tomar o cambiar la decisión sin repetir otras fases. Un cambio SHALL mostrar qué documentos y fichas quedan afectados y esperar aprobación antes de escribir.

#### Scenario: Cambiar de proveedor

- **WHEN** la persona elige otro proveedor en un proyecto ya fundado
- **THEN** se muestra el impacto y, con aprobación, la actualización sigue el flujo de evolución existente

#### Scenario: Dejar de usar una plantilla

- **WHEN** la persona reemplaza o quita una plantilla
- **THEN** se retira o ajusta su ficha y se agregan fichas para lo que la elección nueva no resuelve

### Requirement: Compatibilidad con fundaciones existentes

Una fundación terminada sin esta decisión SHALL seguir terminada. En una fundación sin terminar, la decisión SHALL preguntarse y agregarse al plan con aprobación, sin repetir fases completas. La ausencia del registro MUST NOT interpretarse como «Ninguno».

#### Scenario: Fundación terminada

- **WHEN** se abre un proyecto fundado antes de este cambio
- **THEN** no se reabre la fundación y la decisión puede tomarse con `/active-orchestrator devops`

#### Scenario: Fundación a medias

- **WHEN** se retoma una fundación sin terminar que ya completó `kb`
- **THEN** se pregunta la infraestructura y se agrega antes de la próxima fase pendiente, sin volver a generar la base de conocimiento

#### Scenario: Fundación a medias con proveedor

- **WHEN** la persona elige un proveedor o una plantilla y `kb` o `roadmap` ya están completos
- **THEN** cada uno se actualiza solo con esa decisión, con aprobación, y la fase termina cuando se verifican

#### Scenario: Corte antes de actualizar los documentos

- **WHEN** la sesión se interrumpe con la decisión guardada y los documentos sin actualizar
- **THEN** al retomar se muestran los documentos que faltan y se completan, sin volver a preguntar la elección
