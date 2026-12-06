# Interfaz visual de Active Stack

Punto de entrada para cualquier persona o agente que quiera trabajar en la interfaz.

## Dónde estamos

| Ficha | Qué resuelve | Responsable | Estado |
|---|---|---|---|
| Preparación del repo | Ordenar el repo y dejar propuesta y método | Juan Cruz Robledo | Integrada ([PR #97](https://github.com/Group-Active-IA/active-stack/pull/97)) |
| [GUI-00](../../knowledge-base/entrega/GUI-00.md) | Decisiones, términos de uso, pruebas técnicas y **división de las tareas** | Juan Cruz Robledo | Cerrada para el desarrollo; consulta y archivo pendientes |

**El reparto está aprobado:** 27 fichas, GUI-01 a GUI-27, en [CHANGES.md](../../CHANGES.md). **Ya se pueden tomar GUI-01 a GUI-04, en paralelo.** Las demás esperan sus dependencias.

```mermaid
flowchart LR
  P["Preparación del repo (hecha)"] --> G["GUI-00: decidir, probar y repartir"]
  G --> A["Hito A: ver y administrar"]
  A --> B["Hito B: trabajar desde el panel"]
  B --> C["Hito C: dirigir agentes"]
```

## Para retomar

**Fase de mejoras:** cambiá a la rama `ui-mejoras-UI`, abrí una sesión en el repo y decí **«continuar»**. El agente lee [Estado.md](Estado.md), hace las preguntas iniciales una sola vez y trabaja por goals. El informe que se está aplicando es el [unificado](informe-unificado-ui-2026-12-02.md).

## Qué leer, en orden

1. [La propuesta](propuesta.md): objetivo, arquitectura, fases, pantallas y decisiones abiertas. [propuesta.html](propuesta.html) es la misma versión para leer en el navegador.
2. [Las reglas de trabajo](../reglas-para-trabajar-en-la-ui.md): ramas, pull requests, revisión e integración.
3. [La ficha GUI-00](../../knowledge-base/entrega/GUI-00.md): lo que falta decidir.
4. [Arquitectura y calidad de la interfaz](arquitectura-y-calidad-ui.md): arneses como módulos independientes en Sesiones y reglas de interacción. Se lee antes de implementar un módulo de Sesiones.

Las decisiones D1 a D16 se aprobaron en [GUI-00](../../knowledge-base/entrega/GUI-00.md#decisiones-aprobadas). Donde la propuesta diga otra cosa, valen las reglas y GUI-00.

## Cómo sumarte

1. Cloná el repositorio y leé los tres documentos de arriba.
2. Mirá la tabla de este índice y [CHANGES.md](../../CHANGES.md) para saber qué fichas hay.
3. Cuando haya una ficha tuya, creá la rama como indican las reglas: el código desde `main-UI` y los documentos de seguimiento desde `main`. `main` y `main-UI` están protegidas: todo entra por PR, y en `main-UI` hace falta además una aprobación.
4. Abrí el pull request con la [plantilla de la interfaz](../../.github/PULL_REQUEST_TEMPLATE/ui.md). Se elige agregando `?template=ui.md` a la dirección de comparación en GitHub, o con `gh pr create --template ui.md`.

## Diseño

El diseño está en Figma, en el archivo "Interfaz Active Stack" del equipo. Las capturas de la propuesta se tomaron el 30 de noviembre de 2026 y muestran datos de ejemplo. Pedí el acceso a quien coordina.

## Seguimiento

El tablero es la lista [Active Stack - Interfaz visual](https://app.clickup.com/1600300000005032/v/l/li/1600300000050818) de ClickUp. El alcance y las dependencias están en [CHANGES.md](../../CHANGES.md).
