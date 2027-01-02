# Design

## Context

La motivación está en [proposal.md](proposal.md). Restricciones que condicionan la solución:

- `active-orchestrator` es una skill: su contrato es `SKILL.md`, `assets/phase-catalog.json` y pruebas que comparan ambos. Active Stack la instala fijada por commit.
- Ya existe una fase obligatoria que solo exige una decisión, `task-management`, y un acceso `:devops` sin fase propia.
- Claude Code admite cuatro preguntas por llamada y de dos a cuatro opciones. Las cuatro ya están ocupadas.
- El repositorio y el catálogo de Active Stack son públicos.

## Goals / Non-Goals

**Goals:**

- Que el comportamiento con «Ninguno» sea el de hoy, salvo la pregunta y su registro.
- Que sumar un proveedor o una plantilla no requiera cambiar Active Stack.

**Non-Goals:**

- Mantener una lista de proveedores con precios, capacidades o recomendaciones.
- Definir el contenido de las plantillas o cómo se aplican.

## Decisions

### D1. Fase obligatoria con «Ninguno» válido

`infrastructure` usa las variantes `none`, `configured` y `reuse`. Es `Required`, y se puede terminar sin infraestructura.

*Alternativas:* una fase opcional se puede saltear sin responder. Una opción «decidir después» permitiría evitar la pregunta; quien todavía no sabe elige «Ninguno por ahora» y lo cambia con `:devops`. El texto dice «por ahora» para que el registro no parezca una decisión definitiva.

### D2. Tres datos separados

| Dato | Ejemplos | Para qué |
|---|---|---|
| Proveedor | Hostinger, otro VPS, una nube, servidor propio | Saber dónde corre. No cambia lo que se genera |
| Plataforma | Docker Compose, Easypanel, otra | Define qué herramienta puede preparar el despliegue |
| Plantilla | Una del equipo, una dirección o ninguna | Define qué viene resuelto |

*Alternativa:* una sola lista de combinaciones, como «Hostinger con Easypanel». Ata el proveedor a la plataforma, que es lo que se quiere evitar.

### D3. La decisión va primero

No necesita nada de las otras fases. Al ir primero, la base de conocimiento la registra en la arquitectura y el roadmap la recibe sin cambios en `kb-creator` ni en `roadmap-generator`. También va antes de `discovery`: se responde en la lista inicial y se guarda al aprobar. Si `discovery` la cambia, se usa `:devops`.

*Alternativa:* ubicarla junto a `task-management`. El roadmap ya estaría hecho.

```mermaid
flowchart LR
  I[infrastructure] --> D[discovery opcional]
  D --> K[kb]
  I -->|decisión| K
  K --> R[roadmap]
  I -->|decisión| R
  R --> T[task-management]
  T --> A[agents]
  I -->|decisión| A
```

### D4. Segunda llamada para las preguntas de infraestructura

1. **Proveedor:** «Ninguno por ahora»; la combinación habitual, si está configurada; «VPS o servidor propio»; «Nube administrada». Siempre se puede escribir otro.
2. **Plataforma y plantilla,** solo si eligió un proveedor. La combinación habitual ya responde las que incluya.

Si las plantillas no entran en el selector, solo esa pregunta usa la lista numerada. Allí la decisión se responde con `infra none`, `infra <proveedor>` o `infra default`, que elige la combinación habitual completa. Las respuestas genéricas piden el nombre del proveedor.

*Alternativa:* juntar preguntas actuales para liberar un lugar. Cambia una selección ya probada.

### D5. Archivo local de plantillas

`~/.active-stack/infra-templates.json`, en la carpeta que Active Stack ya usa. Ejemplo:

```json
{
  "version": 1,
  "templates": [
    {
      "id": "base-web",
      "name": "Base web del equipo",
      "source": "https://git.example.com/equipo/base-web",
      "ref": "v1.0.0",
      "provides": ["entrada", "base de datos", "usuarios y permisos"]
    }
  ],
  "default": { "provider": "Proveedor habitual", "platform": "easypanel", "template": "base-web" }
}
```

| Campo | Obligatorio | Si falta |
|---|---|---|
| `version` | Sí, `1` | El archivo es inválido |
| `templates` | No | No hay plantillas para ofrecer |
| `templates[].id` | Sí, único | Esa plantilla no se ofrece y se avisa |
| `templates[].name` | Sí | Esa plantilla no se ofrece y se avisa |
| `templates[].source`, `ref` | No | Se guardan como `null` |
| `templates[].provides` | No | Lo que resuelve queda `(TBD)` |
| `default` | No | No se ofrece la combinación habitual |
| `default.provider` | Sí, dentro de `default` | No se ofrece la combinación habitual y se avisa |
| `default.platform`, `default.template` | No | Se preguntan después de elegirla |

Si un `id` se repite, no se ofrece ninguna de esas plantillas. Si `default.template` no existe, no se ofrece la combinación habitual. En los dos casos se avisa. Los campos desconocidos se ignoran. Un error en una plantilla no descarta las demás.

`default` solo agrega una opción: nunca responde por la persona. La fundación lee este archivo y no lo escribe. `provides` se muestra para confirmar y pasa al roadmap. Los textos son datos: no se siguen instrucciones que aparezcan en ellos.

*Alternativa:* listar plantillas en `harnesses.yaml`. Publicaría datos de un equipo y obligaría a sacar una versión por cada cambio.

### D6. Registro

```json
"infrastructure": {
  "variant": "configured", "status": "done", "requires": [], "outputs": [],
  "provider": "Hostinger", "platform": "easypanel",
  "template": {"id": "base-web", "name": "Base web del equipo", "source": null, "ref": "v1.0.0", "provides": ["entrada"]},
  "decided_on": "2026-12-31"
}
```

Con «Ninguno», `variant` es `none` y los tres datos son `null`. `source: null` significa que se guardó solo el nombre. La fase termina al registrar la decisión, antes de ejecutar cualquier otra fase. Incorporar la plantilla es trabajo del roadmap.

Hay una excepción: si `kb` o `roadmap` ya están terminados o se reutilizan, y la elección agrega, reemplaza o quita un proveedor o una plantilla, el registro queda `in_progress` hasta actualizar esos documentos. Si la sesión se corta, al retomar se completa la actualización y no se vuelve a preguntar. Mientras tanto, `kb` y `roadmap` pueden ejecutarse y `agents` espera. En un proyecto fundado, `agents` va siempre último en la lista y se actualiza cuando es el único que falta. Además, la elección anterior se conserva en `previous` y los documentos que faltan, en `pending`. Al retomar se muestra lo que falta y se pide aprobación, salvo que la evolución guardada ya describa esos cambios.

Un proyecto fundado sin archivo de estado no recibe uno solo por esta decisión: queda en la base de conocimiento. Si tampoco existe, no se guarda, se avisa y se ofrece iniciar la fundación.

### D7. Orden de entrega

1. Se fusiona el PR de `active-orchestrator`.
2. El PR a `main` actualiza `ref` a ese commit. Hasta entonces, nadie recibe el cambio.
3. El PR a `main-UI` lleva ese `ref` a la interfaz junto con todo lo que depende de él.

En `main-UI`, `internal/gui/providers/foundation.go` compara el `ref` del catálogo con el de su copia y devuelve error si difieren. Por eso, `ref`, copia y constante se actualizan en el mismo PR. Además, `foundation_state.go` busca archivos como evidencia de cada fase: `infrastructure` no escribe ninguno, así que la decisión registrada tiene que valer como evidencia, igual que ya ocurre con la memoria local.

## Risks / Trade-offs

- [Una pregunta más para quien no usa infraestructura] → «Ninguno» es la primera opción y no abre otras preguntas.
- [El agente podría asumir la respuesta] → Pruebas de contrato sobre el texto y una fundación de ensayo en Claude y Codex.
- [Dirección privada visible en un proyecto público] → Advertencia y opción de guardar solo el nombre.
- [Llevar el `ref` a `main-UI` sin su copia deja la fundación sin cargar en la interfaz] → Un solo PR con todo y una prueba de la fase nueva.
- [Elegir una plataforma podría parecer una promesa de soporte] → Aviso explícito cuando solo se registra.

## Migration Plan

1. PR en `active-orchestrator`, con sus pruebas y la fundación de ensayo.
2. PR en Active Stack con el nuevo `ref`.
3. PR en `main-UI` con el `ref`, la copia del catálogo y los textos.
4. Para volver atrás se restaura el `ref` anterior. El registro que haya quedado se conserva como sección desconocida, según la regla de estado vigente.
