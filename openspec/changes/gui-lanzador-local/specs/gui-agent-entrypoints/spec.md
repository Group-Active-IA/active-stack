## Purpose

Dar acceso al panel local desde clientes compatibles, mediante frases en español e inglés o comandos explícitos que delegan la operación al lanzador del binario.

## ADDED Requirements

### Requirement: La frase y el comando usan el mismo lanzador

La skill `active-ui` SHALL cubrir apertura, consulta y apagado en español e inglés. La skill y los comandos nativos SHALL delegar al CLI. SHALL informar el resultado operativo sin pedir, mostrar ni conservar el código de acceso.

#### Scenario: Abrir por frase o comando
- **WHEN** la persona pide abrir la GUI en un cliente compatible o invoca el slash command
- **THEN** el acceso usa `active-stack gui --detach --json` e informa si el panel arrancó o ya estaba abierto

#### Scenario: Apagar por pedido explícito
- **WHEN** la persona pide apagar la GUI
- **THEN** el acceso usa `active-stack gui --stop --json` e informa el resultado

#### Scenario: Binario viejo o ausente
- **WHEN** el binario no está disponible o no soporta los flags del lanzador
- **THEN** el acceso explica cómo obtener una versión compatible y omite cualquier intento de buscar o detener procesos por su cuenta

### Requirement: Los accesos se entregan por instalación administrada

El catálogo SHALL ofrecer `active-ui` a Claude y Codex y los comandos explícitos a Claude y OpenCode en Lite y Full. Una instalación existente SHALL poder incorporar los accesos mediante una selección explícita en el flujo administrado, con las garantías de propiedad, respaldo e idempotencia vigentes.

#### Scenario: Selección compatible en una instalación nueva
- **WHEN** se instala un modo elegible para un cliente compatible
- **THEN** el binario y el acceso correspondiente quedan disponibles sin instalar Node para usar la GUI

#### Scenario: Selección compatible en una instalación existente
- **WHEN** una persona con un binario compatible elige incorporar los accesos
- **THEN** el flujo administrado instala los artefactos seleccionados, conserva archivos no administrados y una segunda ejecución no duplica los accesos
