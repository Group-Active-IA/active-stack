# gui-trabajo Specification

## Purpose

GUI-18 muestra las fichas asignadas y las solicitudes de revisión del proyecto seleccionado.

## Requirements

### Requirement: Identidad de Active Delivery

La GUI MUST consultar la identidad con el contrato de `delivery.py` para el proyecto registrado.

#### Scenario: Identidad sugerida sin selección previa

- **WHEN** la CLI de GitHub identifica una cuenta y Active Delivery devuelve una sugerencia
- **THEN** la GUI permite confirmarla para esa pestaña antes de mostrar fichas asignadas.

### Requirement: Fuentes de trabajo distinguibles

Trabajo MUST presentar la procedencia de las fichas y consultar revisiones abiertas del repositorio GitHub del proyecto.

#### Scenario: Observación de ClickUp guardada

- **WHEN** existe una observación local con responsables y fecha en un proyecto con seguimiento ClickUp
- **THEN** la GUI muestra la observación asignada con su fecha.

#### Scenario: Dependencia ausente

- **WHEN** GitHub CLI o Python no están disponibles
- **THEN** la GUI muestra qué dependencia falta y conserva los resultados de la otra fuente.
