# Elegir infraestructura en la fundación

## Why

La fundación no pregunta dónde se va a desplegar el proyecto ni si reutiliza una plantilla de infraestructura. Por eso cada equipo lo resuelve después y el roadmap puede incluir tareas para construir algo que ya existe. Active Stack lo usan equipos con infraestructuras distintas: la elección tiene que ser libre y no favorecer a ningún proveedor.

## What Changes

- La fundación suma la fase obligatoria `infrastructure`. Lo obligatorio es **responder**, no usar infraestructura: «Ninguno por ahora» es una respuesta válida, también para quien todavía no lo decidió.
- Si se elige un proveedor, también se pregunta la plataforma de despliegue y la plantilla. «Sin plantilla» es válido.
- El proveedor es texto libre. Las plantillas propias se leen de un archivo local de cada persona, fuera del repositorio público.
- La decisión se guarda en el estado de la fundación y llega a la base de conocimiento y al roadmap.
- `/active-orchestrator devops`, hoy sin contenido, pasa a abrir esta fase para decidir o cambiar la elección.
- Las fundaciones ya terminadas no se reabren.

## Capabilities

### New Capabilities

- `foundation-infrastructure-choice`: cómo la fundación pregunta, guarda y comunica el proveedor, la plataforma y la plantilla de infraestructura de un proyecto.

### Modified Capabilities

Ninguna.

## Impact

- Repositorio `Group-Active-IA/active-orchestrator`: `SKILL.md`, `assets/phase-catalog.json`, `README.md` y pruebas de contrato. Requiere su propio PR.
- `internal/catalog/harnesses.yaml` (governance BAJO): nuevo `ref` de `active-orchestrator`, y las dos pruebas que lo fijan.
- `README.md` y `CHANGES.md` de este repositorio.
- Rama `main-UI`: la interfaz incluye una copia de `phase-catalog.json` fijada al mismo `ref`. Necesita su propio PR, con las reglas de la interfaz, para incorporar el nuevo.

## Fuera de alcance

- Aplicar la plantilla, desplegar o crear recursos en un proveedor.
- Publicar `active-devops` y el formato `fabrica.yaml`: van en otro change, cuando el equipo apruebe el formato.
- Crear las plantillas. Cada equipo mantiene las suyas.
- Cambios en `kb-creator` y `roadmap-generator`.
