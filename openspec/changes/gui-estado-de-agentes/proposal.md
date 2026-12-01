# Tres estados por agente

## Why

GUI-07 hace visible qué agente está disponible, cuál tiene una sesión comprobada y cuál figura configurado por Active Stack. Una carpeta personal sola no indica que el programa puede ejecutarse.

## What Changes

- Extender la lectura autenticada de Esta máquina con el estado de sesión y de configuración.
- Mostrar estados independientes en las columnas Programa, Sesión y Active Stack.
- Resolver la sesión solo cuando el agente tenga una consulta oficial compatible. Señalar estados desconocidos.

## Capabilities

### New Capabilities

- `gui-estado-agentes`: detección y visualización independiente de programa, sesión y configuración de Active Stack.

### Modified Capabilities

Ninguna.

## Impact

`internal/gui/providers/`, `web/src/agents/` y la vista de Esta máquina. La adición mantiene versión 1, la estructura y todos los campos anteriores de la respuesta.
