# gui-estado-agentes Specification

## Purpose

GUI-07 hace visible qué agente está disponible, cuál tiene una sesión comprobada y cuál figura configurado por Active Stack. Una carpeta personal sola no indica que el programa puede ejecutarse.

## Requirements

### Requirement: Los estados de agente son independientes

El inventario local SHALL distinguir entre encontrar un ejecutable oficial, confirmar una sesión mediante la CLI oficial y hallar evidencia de configuración en el registro de instalación de Active Stack.

#### Scenario: Carpeta huérfana
- **WHEN** existe una carpeta del agente pero el ejecutable no está disponible
- **THEN** Programa indica No instalado, Sesión indica No aplica y el estado de configuración se calcula a partir del registro de Active Stack

#### Scenario: Configuración separada
- **WHEN** el registro de instalación incluye al agente y su binario se retiró
- **THEN** Active Stack indica Configurado mientras Programa indica No instalado

#### Scenario: Sesión verificable
- **WHEN** una CLI soportada devuelve su respuesta oficial reconocida de sesión iniciada o ausente
- **THEN** la vista indica Iniciada o Sin iniciar, respectivamente

#### Scenario: Evidencia insuficiente
- **WHEN** falla una consulta, la CLI no soporta la consulta, el proveedor de autenticación no confirma sesión o el registro no puede leerse
- **THEN** el estado afectado indica No disponible, sin modificar los demás estados

### Requirement: La verificación mantiene la lectura de la interfaz

La interfaz SHALL usar solo consultas de estado aprobadas y el registro local de Active Stack. MUST NOT abrir depósitos de credenciales ni guardar o exponer salida de autenticación.

#### Scenario: La CLI imprime un modo inesperado
- **WHEN** la CLI no produce una confirmación segura de sesión
- **THEN** la API devuelve únicamente el estado desconocido y no incluye salida cruda ni argumentos de autenticación
