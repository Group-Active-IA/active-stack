# gui-consumption Specification

## Purpose

El panel necesita distinguir mediciones reales, estimaciones por tarifa y evidencia válida para cerrar una ficha.

## Requirements

### Requirement: Medición real o desconocida

El panel SHALL mostrar contadores y cupo de fuentes soportadas. Un valor ausente SHALL mostrarse como No disponible. El costo de una suscripción SHALL rotularse como equivalente de API y referenciar una tarifa fechada cuando el modelo y las categorías sean comprobables.

#### Scenario: Sin fuente de cupo

- **WHEN** el agente no ofrece cuota o no devuelve una ventana utilizable
- **THEN** la pantalla muestra No disponible.

#### Scenario: Se puede estimar el equivalente

- **WHEN** hay modelo identificado y contadores completos compatibles con una tarifa documentada
- **THEN** la pantalla muestra el costo de referencia y su fuente.

### Requirement: Evidencia de trabajo validada

El panel SHALL verificar el merge del PR en el remoto del proyecto y validar la evidencia con la copia embebida de usage.py antes de ofrecer la descarga.

#### Scenario: La evidencia puede exportarse

- **WHEN** el borrador cumple el esquema y se verifica el merge
- **THEN** se presenta una vista previa validada y la persona puede descargar el registro.

#### Scenario: El merge o la evidencia no pueden verificarse

- **WHEN** el PR está abierto, pertenece a otro proyecto o no hay una medición válida
- **THEN** la pantalla muestra un error y no ofrece descargar evidencia.
