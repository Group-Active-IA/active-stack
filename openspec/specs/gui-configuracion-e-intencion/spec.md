# gui-configuracion-e-intencion Specification

## Purpose

GUI-27 permite que la persona inicie un proyecto a partir de un objetivo concreto y elija valores iniciales de futuras sesiones en la interfaz.

## Requirements

### Requirement: Entrada por problema con confirmación

La GUI MUST permitir describir un objetivo y elegir un agente disponible, y MUST pedir confirmación antes de crear un repositorio.

#### Scenario: Confirmar creación y preparar una sesión

- **WHEN** la persona confirma la creación del proyecto
- **THEN** el registro crea el proyecto y ofrece preparar una sesión con el objetivo pendiente.
- **AND** el objetivo sólo se envía al agente después de una acción explícita de envío.

#### Scenario: Agente sin traspaso directo

- **WHEN** el objetivo no se puede transferir al agente elegido
- **THEN** la GUI explica la limitación y permite copiar el objetivo manualmente.

### Requirement: Preferencias reales y persistentes

La GUI MUST conservar el agente y modelo inicial admitidos y mostrar los ajustes que no se pueden aplicar por agente.

#### Scenario: Un agente no admite modelo o idioma

- **WHEN** la persona consulta los ajustes de un agente sin soporte de modelo inicial o idioma por la GUI
- **THEN** la GUI explica la limitación y no guarda un valor de modelo no admitido.

#### Scenario: Elegir un modelo Claude válido

- **WHEN** se guarda un alias admitido y se abre una sesión con Claude Code
- **THEN** la GUI lo aplica al iniciar esa sesión y conserva el enlace al ajuste por fase.
