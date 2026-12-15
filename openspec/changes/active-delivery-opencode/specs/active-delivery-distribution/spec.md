# Spec Delta

## Purpose

Define en qué clientes se instala el flujo de entrega guiado, cómo se activa en cada sesión, cómo se retira y con qué evidencia se mide el trabajo.

## ADDED Requirements

### Requirement: La skill de entrega llega a OpenCode
El instalador SHALL instalar `active-delivery` en el directorio de skills de OpenCode en los modos en que la instala para Claude y Codex. `active-roadmap` y Antigravity MUST quedar como estaban.

#### Scenario: Instalación Lite o Full solo con OpenCode
- **WHEN** se instala en modo Lite o Full con OpenCode como único agente
- **THEN** la skill queda en el directorio de skills de OpenCode, sin depender del de Claude

#### Scenario: Custom sin la skill
- **WHEN** se instala en Custom sin elegir `active-delivery`
- **THEN** la skill no se instala

### Requirement: OpenCode recibe la guía de entrega
Al instalar `sdd-orchestrator` en OpenCode, el instalador SHALL dejar en sus instrucciones una sola sección administrada que pida invocar `active-delivery` antes de empezar o retomar una unidad de trabajo. El contenido ajeno del archivo MUST conservarse.

#### Scenario: Reinstalar
- **WHEN** se instala dos veces seguidas
- **THEN** la sección aparece una sola vez y la segunda instalación no modifica el archivo

#### Scenario: Instrucciones propias del usuario
- **WHEN** el `AGENTS.md` ya tiene texto del usuario
- **THEN** ese texto queda intacto y existe una copia previa a la escritura

### Requirement: La guía se puede retirar
Desinstalar `sdd-orchestrator` de OpenCode SHALL quitar la sección de guía y conservar el resto del archivo. Una desinstalación fallida MUST restaurar el contenido anterior.

#### Scenario: Desinstalación
- **WHEN** se desinstala después de instalar sobre un `AGENTS.md` con texto del usuario
- **THEN** el archivo vuelve a tener solo ese texto

### Requirement: La verificación informa la guía ausente
`verify` SHALL comprobar que la sección de guía esté una sola vez en OpenCode. Si falta, MUST avisar sin marcar la instalación como fallida.

#### Scenario: Instalación anterior a este cambio
- **WHEN** se verifica una instalación de OpenCode sin la sección
- **THEN** se informa un aviso que pide reinstalar

### Requirement: La skill cubre el cliente OpenCode
La skill SHALL indicar la inicialización de OpenSpec para OpenCode y cómo obtener de una sesión el modelo y los tokens por categoría facturable, incluidos los subagentes, sin compartir el contenido de la conversación.

#### Scenario: Medir una sesión de OpenCode
- **WHEN** se sigue la referencia de medición sobre una sesión con razonamiento, caché y un subagente
- **THEN** la evidencia suma el razonamiento a la salida, separa la caché, incluye al subagente y pasa el validador
