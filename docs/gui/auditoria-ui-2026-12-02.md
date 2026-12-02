# Auditoría de la interfaz visual de Active Stack

Fecha: 2 de diciembre de 2026 · Base analizada: `origin/main-UI` (`50998b6`) · Método: lectura de código y de documentación con 4 subagentes, contra la guía del equipo, `docs/gui/propuesta.md` y las capturas de Figma de `docs/gui/img`.

**Límites.** No se levantó la app ni se hizo build (`web/dist` está vacío), así que nada se verificó en el navegador. SES-02 es hipótesis. La guía se leyó vía resúmenes de WebFetch, no en texto literal; las fases de la fundación se completaron con la skill `active-orchestrator`. Las medidas de Figma son aproximadas (capturas de 486 px de ancho). Los hallazgos son 74 en total: 19 de navegación (NAV), 24 de sesiones y agentes (SES) y 31 visuales (VIS).

---

## 1. Diagnóstico en una página

La interfaz no se parece al Figma por **cuatro causas de fondo**, no por 74 defectos sueltos.

1. **El modelo "proyecto primero" no existe en el código.** La guía separa lo que es de un proyecto (fundación, trabajo, sesiones, arneses propios, documentos) de lo que es de la máquina (agentes, actualizaciones, backups, configuración, uso). El shell dibuja siempre ambos grupos (NAV-01). El proyecto activo es un id suelto en `sessionStorage` que nadie valida ni muestra (NAV-02), y no hay onboarding (NAV-03). Ahí nace "¿Resumen de qué proyecto?". Es la raíz de lo que viste en tu captura.
2. **Se descarta información que el backend ya entrega.** Fundación recibe `purpose`, `requirements`, `skill` y `variants` de cada fase y no los muestra (NAV-06, SES-24). El catálogo y el estado de instalación no traen versión de los arneses (SES-19). La pantalla promete más que el contrato, o el contrato más que la pantalla, según el caso.
3. **El sistema visual está incompleto, no ausente.** Los tokens se usan bien y casi no hay valores hardcodeados. Faltan variantes de botón, estilos globales de formulario, jerarquía tipográfica, tono neutro y modo angosto de la sidebar (VIS-03, 05, 06, 11, 12). Y hay defectos estructurales del layout que cortan el contenido (VIS-01).
4. **La terminal y el chat se hicieron como utilidades, no como pantallas del diseño.** xterm sin tema (SES-01), tamaño fijo (SES-04), reproducción completa del búfer al entrar (SES-05), chat con textarea expansible (SES-15). El ciclo de vida de las sesiones tiene un bug de fondo: se guarda un archivo por sesión que nunca se borra (SES-09).

## 2. Hallazgos que explican lo que ya viste

| Lo que viste | Causa | Hallazgos |
|---|---|---|
| "Resumen" sin proyecto elegido | La sidebar siempre dibuja PROYECTO; el id activo es implícito | NAV-01, NAV-02, NAV-03 |
| Fundación sin carpeta, sin poder revisar el pedido | No recibe ni muestra el contexto; el pedido solo está en un modal por fase | NAV-05, NAV-06, SES-24 |
| Carpeta atada al usuario | Backend confinado al home; "Subir" no aparece en la raíz | NAV-07 |
| Dos "Arneses" | Pestaña en Resumen y entrada en sidebar con el mismo título | NAV-08 |
| Botones sin el estilo | 8 `<button>` crudos y solo 2 variantes de `Boton` | VIS-05, VIS-06 |
| Contenido cortado a la derecha | Grid `auto` sin `minmax(0,1fr)` | VIS-01 |
| Logo con "PROVISORIO" recortado | El texto del SVG no entra en el viewBox | VIS-02 |
| Terminal negra, chica y "linuxera" | Sin tema, 16 rem fijos, PTY a 100x28 antes del xterm | SES-01, SES-03, SES-04 |
| Se recarga la sesión al entrar | Búfer desde `offset=0` en cada montaje | SES-05 |
| "Sesión anterior" que no se cierra | Archivos de sesión nunca borrados; botón oculto en archivadas | SES-08, SES-09 |

## 3. Los 12 más graves (orden de impacto)

1. **NAV-01/02/03**: modelo proyecto-primero y onboarding.
2. **SES-09**: ciclo de vida de sesiones.
3. **SES-05**: reproducción del búfer (además contesta consultas del agente dentro del proceso vivo).
4. **SES-01, 03, 04**: terminal sin tema, pantalla negra, tamaño.
5. **VIS-01**: contenido cortado.
6. **NAV-05/06, SES-24**: Fundación sin contexto ni detalle de fases.
7. **VIS-05/06/12**: botones y formularios.
8. **SES-15**: chat vs. Figma.
9. **NAV-07**: selector de carpeta (governance ALTO).
10. **SES-17**: modelo de Codex.
11. **VIS-03 / NAV-09**: sidebar angosta.
12. **SES-22**: uso sin fuente.

## 4. Decisiones que necesitan tu criterio (en una sola tanda)

| # | Decisión | Recomendación del análisis |
|---|---|---|
| D-1 | Pantalla de entrada: "Agregar proyecto" o "¿Qué querés resolver?" (la guía lo deja TBD) | Entrada con estado de la máquina y elegir/crear proyecto antes de cualquier pantalla de proyecto |
| D-2 | ¿El proyecto activo va en la URL? | Sí, para que recargar o compartir no cambie de proyecto (NAV-04) |
| D-3 | Selector de carpeta: diálogo nativo de Windows en el servidor local | Sí; toca governance ALTO, requiere revisión antes de codificar |
| D-4 | Sesiones archivadas: ¿se pueden olvidar? | Cerrar debe borrar o permitir "olvidar"; hoy no hay endpoint |
| D-5 | "Modo de trabajo": salir del formulario y venir de la ficha vía active-delivery | Sí; falta definir el botón "abrir sesión" desde una ficha en Trabajo |
| D-6 | Uso de la suscripción: AgentAPI o hook Stop | Hook Stop para la terminal; el análisis comparó ambas |
| D-7 | Versiones de arneses: fuente de verdad y de "última versión" | Primero solo mostrar la instalada; la comparación en rojo después |
| D-8 | Modelo de Codex: ¿se agrega al driver? | Sí; el driver hoy no acepta modelo |
| D-9 | Logo provisorio y chip "PROVISORIO" | Rehacer el SVG; ya estaba mal en la captura aprobada del design-system |
| D-10 | Contradicción en las fuentes: 7 pasos de fundación (`ARCHITECTURE.md` §4.2) vs. 8 fases (skill vigente) | Seguir la skill vigente |

## 5. Orden de implementación sugerido

Una rama por bloque, desde `main-UI`, con captura de la app real al lado del Figma en cada iteración.

1. **Cimientos visuales**: VIS-01, 02, 05, 06, 07, 11, 12, 13. Sin esto, todo lo demás se ve mal.
2. **Shell y proyecto-primero**: NAV-01 a 05, 08 a 11, VIS-03, 04, 14, 15, 24.
3. **Fundación y carpetas**: NAV-06, 07, SES-24.
4. **Sesiones, ciclo de vida**: SES-08, 09, 11.
5. **Terminal**: SES-01 a 07.
6. **Chat**: SES-15, 16, 18.
7. **Flujo de trabajo / Active Delivery**: SES-12, 13.
8. **Agentes, arneses y uso**: SES-17, 19 a 23.

El bloque 1 antes que el 2 invierte el orden de tu documento, porque los defectos de layout y de botones contaminan cualquier captura comparativa.

## 6. Cambio de enfoque propuesto: objetivos y sistema de diseño, no un mockup por pestaña

**Qué planteó Juan Cruz (2 de diciembre).** Definir un mockup para cada pestaña antes de escribir el código limita lo que puede aparecer durante la implementación. Conviene partir de objetivos y de las características principales de la interfaz, con instrucciones básicas sobre lo que debe tener cada pestaña. El diseño visual se apoya solo en el sistema de diseño y en algunos parámetros fijos. No haría falta un mockup por pantalla.

### Lo que dice la evidencia de esta auditoría

- **A favor.** Una parte importante de los 74 hallazgos no viene de un Figma defectuoso. Viene de pantallas que se armaron sin un contrato claro: cinco textos distintos para "elegí un proyecto" (NAV-03), información que el backend entrega y la pantalla descarta (NAV-06, SES-24), ocho botones fuera del componente (VIS-05). Un mockup no habría evitado eso. Además, varios elementos del Figma no tienen cómo implementarse hoy (versiones de arneses, modelo de Codex, uso de la suscripción), y copiar el mockup literal obliga a inventar datos.
- **Riesgo si se elimina todo mockup.** Sin una referencia, cada pantalla se decide en el momento y vuelve la deriva que hoy se ve. La deriva ya ocurrió con mockups de por medio, así que el problema real es la falta de verificación visual contra algo concreto, no la existencia del mockup.
- **Contradicción con lo aprobado.** El proyecto está en modo `system-and-mockups` (`design-system/README.md`, revisión 2 aprobada el 1 de diciembre), y GUI-00 aprobó D1 a D16 con el Figma como fuente. Cambiar a `system-only` es una revisión de la política del proyecto. Solo la puede pedir el usuario de forma explícita, y se registra en `.active-orchestrator-state.json`, en el README del sistema de diseño y en GUI-00. No es un salto de un mockup puntual.

### Propuesta: tres capas, de más fija a más libre

1. **Sistema de diseño (fijo).** Tokens, `Boton` con todas sus variantes, formularios, pestañas, tarjetas, estados vacío, de carga y de error, insignias, tipografía y modo angosto de la sidebar. Se completa primero (hallazgos VIS). Es lo único que se revisa con rigor visual.
2. **Reglas de estructura (fijas).** Salen de la guía y de la auditoría: proyecto primero, qué es del proyecto y qué es de la máquina, cada pantalla dice su proyecto y su carpeta, un solo patrón de estado vacío, un solo texto para "elegí un proyecto". Se escriben una vez y valen para todas las pantallas.
3. **Contrato por pantalla (libre en la forma).** Una ficha corta por pestaña, sin dibujo: objetivo, a qué pertenece (proyecto o máquina), contenido mínimo, acciones, estados que debe cubrir y fuente de datos. El diseño concreto se resuelve al implementar, con el sistema de diseño y las capturas de la app real.

El Figma pasa a ser referencia de tono, estructura general (sidebar, conmutador de proyecto, composer del chat) y de lo que ya se aprobó en D1 a D16. Deja de ser una especificación píxel a píxel.

### Cómo se evita que vuelva la deriva sin mockups

- **Criterios de aceptación por pantalla**, verificables: "muestra nombre y carpeta del proyecto", "sin proyecto muestra el estado vacío estándar", "cubre carga, error y vacío".
- **Verificación visual con la app corriendo** en cada iteración (390x844 y 1440x900), comparando contra el sistema de diseño y el contrato. Es el paso que hasta ahora faltó.
- **Impeccable como bucle de iteración**: auditar, criticar, pulir y volver a capturar. Se usa por pantalla, no una sola vez.
- **Registro de decisiones.** Lo que se aparta del Figma queda anotado con su motivo, para no perderlo ni repetir la discusión.

### Contratos mínimos propuestos (a confirmar; lo no documentado va como TBD)

| Pestaña | Pertenece a | Objetivo | Contenido mínimo |
|---|---|---|---|
| Proyectos | Máquina | Elegir, crear o abrir un proyecto. Punto de entrada | Lista con nombre, carpeta y estado; alta con selector de carpeta; acciones de gestión |
| Catálogo | Máquina | Ver qué arneses existen y cuáles están instalados | Arneses del catálogo con tipo, estado y versión instalada (versión última: TBD) |
| Resumen | Proyecto | Estado del proyecto de un vistazo | Nombre y carpeta, rama, fundación, roadmap, OpenSpec, memoria, fichas; cada dato con su causa si falta |
| Trabajo | Proyecto | Ver las fichas y arrancar una sesión desde una | Fichas con estado y dependencias; botón para abrir sesión desde la ficha |
| Sesiones | Proyecto | Trabajar con un agente | Pestañas cerrables, modo chat y modo terminal con el aspecto del agente |
| Fundación | Proyecto | Recorrer las fases de la fundación | Carpeta, fases con propósito y requisitos, "Pedir fase al agente", pedido revisable |
| Arneses | Proyecto | Arneses propios del proyecto | Instalados en este proyecto, con versión (TBD si difiere del catálogo) |
| Documentos | Proyecto | Leer los documentos del proyecto | Árbol y visor; proyecto y carpeta visibles |
| Agentes | Máquina | Estado de los agentes instalados | Instalado, autenticado, versión; modelo (Codex incluido) |
| Actualizaciones, Operaciones, Backups, Configuración | Máquina | Mantenimiento de la máquina | (TBD: contrato por pantalla pendiente) |
| Uso | Máquina | Consumo de la suscripción | Depende de D-6; hoy sin fuente real |

Esta tabla es un punto de partida, no una decisión. Las filas con TBD necesitan que las revises.

### Decisión nueva

| # | Decisión | Recomendación del análisis |
|---|---|---|
| D-11 | Pasar la política del proyecto de `system-and-mockups` a `system-only` y reemplazar los mockups por contratos de pantalla | Sí, con contratos y criterios de aceptación escritos antes de implementar y verificación visual en cada iteración. Se registra en el README del sistema de diseño, en el estado del orquestador y en GUI-00 |

Con este enfoque el orden de implementación de la sección 5 se mantiene, pero cada bloque arranca escribiendo el contrato de sus pantallas en lugar de pedir un mockup.

---

# Anexos: informes completos de cada área



---

## Anexo A. Modelo conceptual (guía)

## Informe: modelo conceptual de Active Stack (para auditar la interfaz visual)

Fuentes leídas: guía https://active-stack-guia-equipo.vercel.app/ (v0.9.1; es UNA sola página con anclas `#inicio #mapa #instalacion #arneses #fundacion #desarrollo #soporte`; el WebFetch devuelve solo resúmenes, no texto literal), SKILL.md de `active-orchestrator` (repo externo, pin 09c841e), `assets/skills/active-delivery/SKILL.md` y `references/team-delivery.md`, `ARCHITECTURE.md` (§2-§4), `AGENTS.md`/`CLAUDE.md`, `docs/gui/propuesta.md` (v2), `docs/gui/index.md`, `knowledge-base/entrega/GUI-00.md`.
Nota: las citas "Guía §X" apuntan a las secciones de la página de la guía (Entorno = `#instalacion`/`#arneses`, Fundación = `#fundacion`, Entrega = `#desarrollo`, Soporte = `#soporte`). Lo que no figura en las fuentes va como (TBD).

---

### 1) Glosario

- **Active Stack**: instalador methodology-first (Go, binario único) que instala y configura el "sustrato" (arneses) y deja el proyecto listo para el ciclo OPSX. No es GGA, themes, ni "supercharge any agent" (ARCHITECTURE §1; AGENTS §1).
- **Arnés (harness)**: módulo que prepara o guía el entorno de la IA. NO es sinónimo de "repo". Se materializa como `skill` (SKILL.md), `config` (texto/archivos que configuran al agente), `external` (binario/servicio de terceros: Engram, OpenSpec, Context7) o `command` (slash-command) (ARCHITECTURE §2; AGENTS §2).
- **Catálogo**: `internal/catalog/harnesses.yaml`, embebido; fuente de verdad de qué arneses existen (id, tipo, source, install_modes, depends_on, agents). Hoy: 55 entradas (22 globales + 33 solo de starter) y 5 starters (propuesta P4).
- **Modos de instalación**: Lite (base esencial), Full (Lite + fundación guiada, recomendado), Custom (selección con dependencias) (Guía, Entorno; AGENTS §2).
- **Starter**: bundle temático de dominio, aparte; no se instala automáticamente con Full; revisar contenido antes. Límite conocido v0.9.1: `starter add` puede hacer self-install del binario global aunque el destino sea un proyecto (Guía, Límites).
- **Agente**: claude, codex, opencode, antigravity (con adapter); el modelo de dominio también lista gemini, cursor, vscode, windsurf (AGENTS §2). Soporte por cliente: Claude Code y Codex tienen todas las capacidades guiadas (ODD/SDD, ClickUp, memoria de equipo); OpenCode y Antigravity tienen fundación, diseño y Mermaid, pero NO entrega guiada, ClickUp ni memoria compartida (Guía §Soporte).
- **Tres estados por agente** (propuesta v2, F1): programa instalado / sesión iniciada / configurado con Active Stack.
- **Fundación**: fase única por proyecto, coordinada por `active-orchestrator`, que produce KB, roadmap y reglas del agente (Guía §Fundación).
- **Ruta directa vs fundación**: directa para tarea acotada (~1 día); fundación para trabajo multi-sesión, con handoffs o decisiones duraderas. El usuario puede corregir la recomendación (active-orchestrator SKILL).
- **KB (knowledge-base/)**: 10 .md canónicos del proyecto (kb-creator). **CHANGES.md**: roadmap/índice operativo de changes (roadmap-generator). **AGENTS.md/CLAUDE.md**: reglas del proyecto (agent-instruction).
- **OPSX / SDD**: ciclo `explore → propose → apply → verify → archive` sobre OpenSpec; el CLI `openspec` es dueño del estado (CLAUDE global; ARCHITECTURE §4.3).
- **ODD (Organic Driven Development)**: trabajo acotado, entendido, reversible, con aceptación y verificación claras; sin OpenSpec; traspaso opcional en `knowledge-base/entrega/<id>.md`. **SDD (Spec-Driven Development)**: contratos públicos, migraciones, varios componentes/ownership; usa OpenSpec (active-delivery SKILL; Guía §Entrega).
- **Handoff / ficha de entrega**: `knowledge-base/entrega/<id>.md` (base Git, decisiones, archivos, pruebas, pendientes, "Cómo retomar").
- **Ficha (R-xx / GUI-NN)**: unidad de trabajo del roadmap en modo equipo, con ID estable, responsable, dependencias, zona, modo, PR.
- **Modo equipo**: opcional, se funda en la fase `team-mode` (≥2 integrantes); `.active-stack/team.json`; una rama y un worktree por ficha. **Identidad**: miembro confirmado (`team.py identity --select`), archivo local no versionado.
- **Política de memoria**: local (default) o `cloud-branch` (Engram Cloud, memorias etiquetadas por rama; marcador `.engram/active-stack.json`).
- **Governance**: CRÍTICO (auth, billing, seguridad: solo análisis) / ALTO (propone y espera review) / MEDIO (checkpoints) / BAJO (autonomía si pasan tests). Son instrucciones de comportamiento, no garantías; deben combinarse con permisos técnicos y revisión humana (Guía §Gobernanza; CLAUDE global).
- **Sistema de diseño / mockups**: política visual por proyecto: `system-and-mockups`, `system-only`, `off`, `deferred`.
- **GUI ("interfaz visual")**: `active-stack gui`, servidor local en 127.0.0.1 + web embebida; ramas `main-UI`; fichas GUI-00..GUI-27 (propuesta; GUI-00).
- **Hub / Hito A-B-C**: A = ver y administrar (F1-F3), B = trabajar desde el panel (F4-F5), C = dirigir agentes (F6-F8).
- **Contribución / ranura (slot)**: salida de un `HarnessProvider` que alimenta una pantalla: `catalog.card`, `machine.check`, `project.inspection`, `project.state`, `project.attention`, `foundation.phase`, `session.panel`, `session.authorization`, `document.source`.

---

### 2) Mapa proyecto vs máquina

#### 2.1 Pertenece SÍ O SÍ al PROYECTO (vive en/ligado a una carpeta de repo)

| Cosa | Dónde vive / fuente | Referencia |
|---|---|---|
| Fundación (fases y estado) | `.active-orchestrator-state.json` (raíz del proyecto; lee versiones 2-5; sección `foundation` v1 con `order` y `phases`; cada fase: `variant`, `status`, `requires`, `outputs`) | active-orchestrator SKILL; propuesta P9/P11 |
| Knowledge base | `knowledge-base/` | ARCH §4.2 |
| Roadmap | `CHANGES.md`; seguimiento local o ClickUp en `.active-stack/roadmap.json` (+ `roadmap*.json`) | Guía §Fundación; propuesta §3 |
| Reglas del agente | `AGENTS.md` / `CLAUDE.md` del proyecto | Guía §Fundación |
| OpenSpec | `openspec/` (changes, specs; `openspec list/status`); se versiona en Git | AGENTS §7; propuesta |
| Fichas / handoffs / trabajo | `knowledge-base/entrega/<id>.md`; `.active-stack/team.json`; fichas en CHANGES.md; PRs vía `gh` | active-delivery; propuesta P10 |
| Equipo e identidad | `team.json`; identidad local | team-delivery.md |
| Discovery | `discovery/discovery.md` | active-orchestrator |
| Design system / mockups | `design-system/README.md`, tokens, `openspec/changes/<n>/mockups/`; política en `visual_design` del estado | AGENTS global (Design Stage); propuesta P9 |
| Skills del proyecto + registro | `.atl/skill-registry.md`; skills de proyecto (ruta resuelta por adapter) | active-orchestrator; propuesta P12 |
| Arneses "propios del proyecto" (artefactos: OpenSpec, roadmap) vs "heredados de la máquina" | Propuesta P12: nombrarlos distinto (artefactos, no instalaciones) | propuesta P12 |
| Memoria del proyecto | `.engram/*.json`, `.engram/active-stack.json` (política cloud-branch); memorias en la base de Engram | ARCH §5.1; propuesta P14 |
| Documentos | Árbol de archivos del proyecto, solo lectura | propuesta P14 |
| Sesiones de trabajo | Cada sesión se asocia a carpeta + rama + ficha + modo (metadatos en `~/.active-stack/gui/`, pero lógicamente del proyecto) | propuesta §4 |
| Git | rama, worktrees, estado sin commitear | propuesta P9/P13 |
| Starters aplicados al proyecto | Destino proyecto (`starter add`) | Guía; propuesta P12 |
| Uso/evidencia de una ficha (tiempo, tokens, costo) para cerrar/archivar | handoff o change activo | active-delivery §Measure |

Registro de proyectos: la lista de proyectos vive FUERA de las carpetas, en `~/.active-stack/gui/`; registrar no escribe nada en el proyecto (propuesta P2, criterio F3). Hoy no existe ese registro (propuesta P1: "No hay registro").

#### 2.2 Es GLOBAL de la máquina

| Cosa | Fuente | Referencia |
|---|---|---|
| Agentes instalados (programa, versión, sesión iniciada, configurado con Active Stack), modo y permisos por agente | `windows detect`, sondeo de binario, `claude auth status`, `codex login status`, `installation.json` | propuesta P5 |
| Catálogo de arneses (y starters) | `harnesses.yaml` embebido | propuesta P4 |
| Instalación / reinstalación / desinstalación, modo Lite/Full/Custom, nivel de permisos (`--tier`) | pipeline de instalación | propuesta P5, F2 |
| Actualizaciones (del binario y de lo instalado), registro de operaciones, verificación (`internal/verify`) | `update --check`, `update` | propuesta P6 |
| Backups (listar, crear, restaurar, renombrar, borrar) | `internal/backup` | propuesta P7 |
| Configuración (agente y modelo predeterminados, idioma, modelos por fase) | preferencias de la GUI | propuesta P8 (F8) |
| Uso/cupo de agentes | lectores de consumo (Codex construible; Claude no se muestra sin autorización; OpenCode/Gemini no) | propuesta P15 |
| Dependencias (git, gh, python, openspec, engram) | `windows detect` | propuesta P5 |
| Estado de la GUI (sesiones, registro de proyectos, aprobaciones) | `~/.active-stack/gui/` | propuesta §4 |

#### 2.3 Zona gris / dependiente (importante para la auditoría)

- **Arneses**: se instalan por máquina/agente (global), pero el proyecto "hereda" y además tiene arneses propios; la vista por proyecto (P12) debe distinguirlos.
- **Instalación Project vs Machine**: Codex Machine entrega `$sdd-orchestrator` por skill administrada; "la instalación Project conserva su entrega legada" (ARCH §2.1). La existencia de destino proyecto para instalar/starters está documentada; el alcance exacto en la GUI es (TBD).
- **Memoria**: política se elige por proyecto, pero Engram es herramienta externa instalada en la máquina.
- **Agente predeterminado**: preferencia global; el agente de una sesión es por proyecto/sesión.
- **Aprobaciones pendientes y "Te necesitan"**: bandeja transversal a todos los proyectos (P1/F6) aunque cada aprobación pertenece a un proyecto.

---

### 3) Flujos del usuario esperados

#### 3.1 Onboarding esperado (qué DEBERÍA haber antes que todo)

La fuente documenta la navegación Home → {Proyectos, Catálogo, Esta máquina}; Proyectos → {Agregar o crear, Un proyecto}; Un proyecto → {Resumen, Trabajo, Sesiones, Fundación, Arneses, Documentos}; Esta máquina → {Agentes, Actualizaciones, Backups, Configuración, Uso} (propuesta §4 "Navegación propuesta", D6: Documentos en el proyecto, Uso en Esta máquina).

Primer uso (propuesta F2 "primer uso: qué está listo, qué falta y un solo paso siguiente"; P1 "Primera vez: invitación a crear uno"):
1. Abrir `active-stack gui` (código de un solo uso, cookie; propuesta §3 "Cómo se abre").
2. Estado de la máquina: ver agentes (3 estados), dependencias, un único siguiente paso. Si no hay agente, se enlaza la guía oficial (no se instala desde el panel, D13).
3. Instalar/configurar el sustrato con vista previa y backup (Lite/Full/Custom).
4. **Seleccionar o crear proyecto** (abrir, crear o clonar; inspección en solo lectura; registrar fuera de la carpeta) ANTES de las pantallas de proyecto (Resumen, Trabajo, Sesiones, Fundación, Arneses, Documentos). Sin proyecto activo no hay contexto para esas pestañas: deberían mostrar estado vacío/invitación, no datos. El orden estricto "proyecto antes de todo" no está escrito literalmente; se deduce de que P1 es la pantalla de elegir en qué trabajar y de que las vistas por proyecto cuelgan de "Un proyecto". La relación exacta con la instalación de máquina (¿antes o en paralelo?) es (TBD).
5. Proyecto nuevo: ruta directa vs fundación (recomendación del orquestador, corregible); fundación con plan previsualizable y aprobación explícita.
6. Trabajo: confirmar identidad (modo equipo) → ver fichas → elegir ODD/SDD → abrir sesión en la ficha.
7. P3 "¿Qué querés resolver?" (F8): entrada alternativa por intención; decisión entre esta pantalla y "Agregar proyecto" como entrada = abierta (propuesta §7, F8).

#### 3.2 Instalación de máquina (Guía §Entorno; ARCH §4.1)
detectar OS/agentes/deps → elegir agente(s) → modo Lite/Full/Custom → resolver dependencias → backup → instalar externas + arneses → inyectar config con markers idempotentes → verificar. Siempre vista previa (`--dry-run`) antes de aplicar; cancelar antes de confirmar no deja efectos; fallo → rollback y qué se restauró (propuesta §4).

#### 3.3 Fundación (Guía §Fundación; active-orchestrator)
Fases (obligatoria / opcional · qué pide al usuario · artefactos):

| Fase | Oblig. | Skill | Qué pide | Artefactos |
|---|---|---|---|---|
| discovery | No | discovery-research | evidencia, respuestas o URLs de competidores | `discovery/discovery.md` |
| kb | Sí | kb-creator | entrevista, fuentes o KB existente (variantes interview/import/reuse) | `knowledge-base/` |
| visual-design | No | design-system | aprobar política visual (system-and-mockups / system-only / off / deferred / reuse) | `design-system/README.md`, assets |
| roadmap | Sí | roadmap-generator | requiere KB (local-markdown / reuse) | `CHANGES.md` |
| task-management | No | active-orchestrator | elegir seguimiento local o ClickUp | `.active-stack/roadmap.json` |
| find-skill | No | find-skill | criterios o stack; aprobar instalaciones | skills |
| registry | No | skill-registry | inventario de skills | `.atl/skill-registry.md` |
| agents | Sí | agent-instruction | requiere KB y roadmap (generate/update/reuse) | AGENTS.md/CLAUDE.md |
| team-mode | (TBD si oblig.) | active-orchestrator (acción `:team`) | ≥2 integrantes | `.active-stack/team.json` |
| memory-policy | (TBD si oblig.) | active-orchestrator (acción `:memory`) | local o cloud-branch, se elige una vez | `.engram/active-stack.json` |

Orden: discovery antes de KB; task-management después de roadmap; registry antes de instrucciones si se elige. Estados: pending, in_progress, done, failed, skipped, deferred, reused. Reglas: elegir fases/variantes modifica el plan y NO lo aprueba; la aprobación se registra solo tras confirmación explícita; cancelar no deja efectos; se reutiliza antes de recrear; una sesión nueva retoma desde artefactos y archivo de estado, no desde el chat; no se repiten fases validadas; fase interrumpida → inspeccionar y pedir confirmación. (Diferencia: ARCHITECTURE §4.2 lista 7 pasos incluyendo `openspec init`; la skill vigente usa las 8 fases de la tabla. Marcar como posible desfasaje documental.)

#### 3.4 Entrega por unidad de trabajo (active-delivery; Guía §Entrega)
1. Inicio/retomo de sesión (en modo equipo: validar, confirmar identidad, mostrar fichas, revisiones, dependencias).
2. Recomendar ODD o SDD en 1-2 frases tras inspección de solo lectura; ESPERAR confirmación del usuario antes de escribir (salvo modo explícito o handoff con modo ya confirmado). Duración no decide; las señales sí (contrato público/migración/multi-componente = SDD).
3. SDD: ciclo OPSX; si falta workspace, confirmar antes de `openspec init --tools <cliente>`; si el CLI no está, seguir en ODD.
4. ODD: acordar alcance/aceptación/verificación; handoff en `knowledge-base/entrega/<id>.md` si otra sesión/persona debe continuar; sin OpenSpec.
5. Promover ODD→SDD: pausar en el límite del alcance, explicar, pedir confirmación; no hace commits/stash/reset/cambios de rama por sí solo.
6. Medición: tiempo y tokens por rama desde la primera sesión; tras verificar merge, validador de uso; sin evidencia el cierre/archivo queda pendiente.
7. Conciliar roadmap (ClickUp opcional, con vista previa) al retomar/entregar/cerrar.
8. En modo equipo: una rama y un worktree por ficha; un agente por rama/directorio; PR a la rama que corresponda (en la GUI: `main-UI`).

#### 3.5 Trabajo en la GUI por fases (propuesta)
F1 ver catálogo/agentes/backups (solo lectura) → F2 administrar con vista previa+backup → F3 agregar/entender proyecto → F4 sesiones en terminal (worktree por sesión, aviso de carpeta compartida) → F5 fichas/revisiones/fundación ("Pedir fase al agente", no "Ejecutar") → F6 chat y aprobaciones con diff → F7 más agentes y uso → F8 intención y ajustes.

---

### 4) Reglas que la UI debería respetar (checklist de auditoría)

1. **Proyecto antes que lo demás**: las vistas Resumen/Trabajo/Sesiones/Fundación/Arneses/Documentos son hijas de "Un proyecto"; sin proyecto seleccionado no deben mostrar datos. (Propuesta §4 Navegación; P1; D6). Estado vacío de primera vez con invitación a crear/agregar (P1).
2. **Separar máquina de proyecto en la navegación**: Agentes, Actualizaciones, Backups, Configuración, Uso en "Esta máquina"; Documentos dentro del proyecto (propuesta §4; D6). Ningún dato de máquina debe presentarse como dato de proyecto ni al revés.
3. **Arneses: distinguir propios del proyecto vs heredados de la máquina**; OpenSpec y roadmap son artefactos, no instalaciones, y deben nombrarse distinto (propuesta P12).
4. **Ningún dato sin fuente real**; si falta, "No disponible"; no mostrar contadores de sesiones/aprobaciones hasta que existan (propuesta criterios; F3 "No incluye"; AGENTS §5).
5. **Abrir un proyecto no escribe nada en él**; el registro vive fuera (`~/.active-stack/gui/`); la inspección es de solo lectura (propuesta F3, P2).
6. **Toda escritura: plan → confirmación → backup → ejecución → verificación/rollback**; mostrar vista previa; cancelar sin efectos; el plan aplicado es el mostrado (propuesta §4; AGENTS §3 "NUNCA pisar config sin backup").
7. **Restaurar crea antes un backup**; hoy no ocurre, la UI no debe afirmarlo si no es cierto (propuesta P7).
8. **Fundación**: mostrar las fases con su variante, estado y salidas desde `.active-orchestrator-state.json`, incluidas `team-mode` y `memory-policy`; marcar obligatorias (kb, roadmap, agents) vs opcionales; elegir no es aprobar; botón "Pedir fase al agente", no "Ejecutar fase"; la GUI no escribe el estado del orquestador (Guía §Fundación; propuesta P11, F5 "No incluye").
9. **No ejecutar fases de fundación sin agente** y respetar la aprobación explícita del plan (Guía §Fundación; propuesta "Qué no es").
10. **ODD vs SDD**: mostrar el modo de la ficha; nunca panel SDD en una ficha ODD; el cambio de modo exige confirmación del usuario y no hace commits/resets/cambios de rama (propuesta P13; active-delivery §Promote; Guía §Entrega).
11. **Recomendar, no imponer**: la UI no debe elegir ODD/SDD por duración; las señales son de alcance/contrato (active-delivery §Choose).
12. **Modo equipo**: confirmar identidad (no inferirla en silencio), fichas propias, revisiones pedidas, una rama y un worktree por ficha; proyecto sin modo equipo debe tener su diseño (propuesta P10, F5; team-delivery.md).
13. **Ciclo OPSX**: el estado de changes sale del CLI `openspec`, no se infiere ni se inventa (CLAUDE global; propuesta P13).
14. **Gobernanza**: mostrar el nivel (CRÍTICO/ALTO/MEDIO/BAJO) solo si hay fuente; es informativa salvo que la prueba 6 la haga exigible (D16); aclarar que no es una garantía técnica (Guía §Gobernanza; propuesta §7).
15. **Agentes**: mostrar los tres estados (instalado / sesión iniciada / configurado); una carpeta de config huérfana no cuenta como instalado; no instalar agentes desde el panel, solo enlazar la guía oficial (propuesta F1, D13; P5).
16. **Soporte por cliente**: no ofrecer ODD/SDD guiado, ClickUp ni memoria compartida para OpenCode/Antigravity; ocultar o explicar el control ausente, no simularlo (Guía §Soporte; propuesta reglas de desacople 4).
17. **Nada hardcodeado por agente o arnés** en las pantallas: los datos salen del catálogo; un arnés nuevo aparece sin tocar el frontend (propuesta reglas del desacople 1, 2, 5; AGENTS §5).
18. **Credenciales**: la GUI nunca las lee, guarda ni reenvía; el inicio de sesión ocurre en el agente oficial; no hay pantalla de login propia (propuesta Términos, D11; AGENTS §5).
19. **Privacidad**: avisar qué datos salen de la máquina (el texto "Solo en esta máquina" debe reemplazarse por uno que aclare lo enviado al proveedor); contenido de sesiones apagado por defecto (propuesta §7 F4; D12).
20. **Marca propia**: la UI no se presenta como Claude Code ni producto de un proveedor; no mostrar cupo de Claude sin autorización (propuesta Términos reglas 4-5).
21. **Aprobaciones**: existen solo si el agente pide permiso; con permisos amplios la UI debe decirlo; rechazar deja el archivo intacto (propuesta §4, F6).
22. **Memoria**: política local o cloud-branch elegida una vez; lo de otra rama es no verificado; la GUI solo propone el commit de `memory init`, no lo ejecuta (Guía §Memoria; propuesta P9).
23. **Documentos**: solo lectura, sin HTML crudo, rutas limitadas a proyectos registrados (propuesta P14, §8).
24. **Seguridad local**: 127.0.0.1, código de un solo uso + cookie HttpOnly/SameSite estricta, validación de Host y Origin (propuesta §8; AGENTS §5).
25. **Cierre de ficha/archivo**: requiere PR mergeado y evidencia de uso válida (tiempo, tokens, costo); el costo con suscripción se rotula "equivalente de API" (active-delivery §Measure; propuesta P13, F7).
26. **Idiomas**: español e inglés desde F1 (D10).
27. **Estado del diseño pendiente**: sesión de la propuesta §7 lista cambios de diseño aún sin hacer (ubicar Documentos como pestaña de proyecto, quitar contadores sin fuente, quitar Gemini de Uso, etc.); auditar contra esa lista.

### 5) Ítems (TBD) o inconsistentes en las fuentes

- Contenido literal de la guía: solo accesible vía resumen; textos exactos de la página (p. ej. sección `#soporte`) no verificables palabra por palabra.
- Orden exacto instalación-de-máquina vs creación-de-proyecto en el onboarding de la GUI: (TBD); propuesta F8 deja abierta qué pantalla es la entrada (P3 vs P2).
- Si `team-mode` y `memory-policy` son obligatorias u opcionales: (TBD) (la tabla de la skill citada solo lista 8 fases).
- Alcance proyecto vs máquina de la instalación de agentes/arneses en la GUI: (TBD).
- ARCHITECTURE §4.2 (7 pasos con `openspec init`) vs skill active-orchestrator (8 fases, sin `openspec init`): desfasaje documental.
- Propuesta GUI es "sin aprobar" en su portada, pero GUI-00 aprobó D1-D16 (2026-11-30); donde difieran, valen las reglas y GUI-00 (index.md).
- Publicación por hitos (propuesta) vs integración de `main-UI` a `main` solo con la interfaz terminada (GUI-00, choque 1): la propuesta aún no se corrigió.


---

## Anexo B. Navegación y estructura

## Auditoría de arquitectura de información y navegación (GUI de Active Stack)

Alcance: `web/src` del worktree `scratchpad/ui-wt` (App, shell, screens, harnesses, generic). Solo lectura. Rutas relativas a `web/src` salvo indicación.
Referencia de diseño: `docs/gui/propuesta.md` (sección 4 "Navegación propuesta", líneas 275-296; F3, líneas 527-552; P1/P2/P9, líneas 700-830) y capturas `docs/gui/img/p01.jpg` y `p09.jpg`.

### Cómo está construido hoy (resumen)

- La ruta vive en el hash (`shell/useRutaHash.ts`). La tabla `RUTAS` (`shell/rutas.ts:40-58`) es plana. Cada ruta tiene un `grupo` (`interfaz`, `proyecto`, `maquina`).
- El **proyecto activo no está en la URL**. Es un `sessionStorage["active-stack.current-project"]` (`screens/proyectosApi.ts:23-31`). Lo escriben solo dos sitios: al agregar un proyecto (`RegistroProyectos.tsx:121`) y al hacer clic en la lista (`RegistroProyectos.tsx:250`).
- `Navegacion.tsx` pinta los 3 grupos siempre, sin mirar si hay proyecto (`Navegacion.tsx:109-129`).
- `Pantalla.tsx` lee `proyectoActivo()` en cada render y cada pantalla resuelve a su manera el caso "sin proyecto".
- Las capturas pretendidas muestran lo contrario:
  - `p01` (sin proyectos): la sidebar solo ofrece Proyectos, Catálogo y Esta máquina.
  - `p09` (con proyecto): aparece un conmutador de proyecto arriba (nombre y ruta) y las entradas de proyecto solo ahí. Debajo del título van la ruta y la rama.

### Hallazgos

#### NAV-01 · Bloqueante · Shell/sidebar · Los grupos "Proyecto" y "Esta máquina" se muestran sin proyecto elegido
- Evidencia: `shell/Navegacion.tsx:109-129` (mapea `GRUPOS` sin condición), `shell/rutas.ts:45-50` (6 rutas de proyecto en el grupo `proyecto`), `shell/Distribucion.tsx:159-181` (no recibe ni muestra proyecto).
- Actual: la sidebar siempre ofrece Resumen, Trabajo, Sesiones, Fundación, Arneses y Documentos aunque nadie haya elegido proyecto. Cada una abre una pantalla con su aviso de "elegí un proyecto". Nada en el marco indica qué proyecto está activo.
- Esperado (propuesta p01/p09): sin proyecto, solo Proyectos, Catálogo y Esta máquina. Con proyecto, un conmutador de proyecto (nombre y carpeta) y debajo sus 6 entradas. Fundación, Trabajo, Sesiones, Arneses y Documentos pertenecen SIEMPRE a un proyecto.
- Arreglo: añadir a `Ruta` un campo `requiereProyecto` (derivable de `grupo === "proyecto"`). Crear un contexto `ProyectoActivo` (id, nombre, ruta, estado validado). `Navegacion` oculta o deshabilita el grupo si no hay proyecto. Añadir un bloque "Proyecto activo" (nombre, ruta, "Cambiar") entre la marca y los grupos. Renombrar el grupo "Proyecto" al nombre del proyecto activo.

#### NAV-02 · Bloqueante · Shell/App · La selección de proyecto activo es implícita, sin validar y no visible
- Evidencia: `screens/proyectosApi.ts:25-31` (sessionStorage, sin validación ni evento de cambio); `RegistroProyectos.tsx:121` (agregar o crear selecciona en silencio el nuevo); `RegistroProyectos.tsx:122-124` (tras abrir una carpeta solo navega a `#/proyectos`); `RegistroProyectos.tsx:249-252` (la lista no marca cuál es el activo).
- Actual: no hay código que autoseleccione al cargar. Lo que parece "autoselección" (p. ej. `EjemploUI`) es el id que quedó guardado en la pestaña por un alta o clic previo. `sessionStorage` sobrevive a recargas pero no a pestañas nuevas, así que el comportamiento es distinto entre pestañas. Un id borrado o inválido solo da el error genérico "No se pudo leer el proyecto" (`harnesses/Proyecto.tsx:204`) y no se limpia. La persona nunca "eligió", y la UI no lo dice.
- Esperado: elección explícita y visible; si el id guardado ya no existe en el registro, se descarta; el estado es compartible.
- Arreglo: guardar el proyecto activo en `localStorage` o en la ruta (ver NAV-04). Validarlo contra `crearApiProyectos().listar()` al arrancar. Mostrarlo en el conmutador. En la lista, marcar el activo y ofrecer "Abrir" (no "seleccionar" implícito). Tras "Agregar al panel" ir a `#/p/<id>/resumen`.

#### NAV-03 · Bloqueante · Onboarding · No hay primer uso que obligue a elegir o crear proyecto
- Evidencia: `shell/rutas.ts:36` (`RUTA_INICIAL = "proyectos"`, bien) pero no hay ninguna guarda: `shell/Pantalla.tsx:296-345` renderiza cada pantalla de proyecto con `id = null`. `RegistroProyectos.tsx:243-253` solo da un `<p>` "Todavía no hay proyectos registrados".
- Actual: el estado vacío es texto plano con dos enlaces chicos. Las pantallas de proyecto muestran 5 avisos distintos para lo mismo: `harnesses/Proyecto.tsx:93` ("Elegí un proyecto registrado…" + "Ver proyectos"), `Trabajo.tsx:37,93` ("Seleccioná un proyecto…" + "Ver proyectos"), `SesionesTerminal.tsx:91`, `FundacionProyecto.tsx:293,405` ("Ir a Proyectos"), `DocumentosProyecto.tsx:23` ("Ir a Proyectos" / "Go to Projects").
- Esperado (p01): una pantalla de bienvenida con la acción principal "Crear tu primer proyecto" (Abrir, Crear o Clonar). El resto de la app queda bloqueado hasta tener un proyecto activo.
- Arreglo: componente único `RequiereProyecto` en `Pantalla.tsx` que envuelve las rutas con `grupo: "proyecto"`. Sin proyecto muestra el onboarding o redirige a `#/proyectos`. Texto y acción únicos (clave i18n compartida). Si hay 0 proyectos, mostrar el asistente Agregar directamente.

#### NAV-04 · Mayor · Rutas/hash · El proyecto no forma parte de la URL
- Evidencia: `shell/rutas.ts:45-50` (`resumen`, `trabajo`, … sin id); `shell/Pantalla.tsx:297-308` (`key={id}` sale de sessionStorage).
- Actual: `#/fundacion` significa cosas distintas según el estado oculto de la pestaña. No se puede compartir ni marcar un enlace a un proyecto. Dos pestañas con proyectos distintos se pisan la intención. Recargar en otra pestaña da "sin proyecto". La propuesta modela "Un proyecto → sus 6 pantallas" como jerarquía.
- Esperado: `#/proyectos/<id>/resumen|trabajo|sesiones|fundacion|arneses|documentos`.
- Arreglo: reemplazar la tabla plana por rutas con parámetro. `buscarRuta` debe resolver `proyectos/:id/<seccion>`. La sidebar arma los enlaces con el id activo. Mantener alias (`#/resumen` redirige al proyecto activo si existe).

#### NAV-05 · Mayor · Fundación · No dice a qué proyecto ni a qué carpeta pertenece
- Evidencia: `shell/Pantalla.tsx:320-327` (h1 = "Fundación" fijo); `screens/FundacionProyecto.tsx:411-446` (ningún nombre ni ruta; el payload de proyecto no se pide); `screens/FundacionProyecto.tsx:335` (solo recibe el id).
- Actual: la pantalla muestra fases y un formulario "Pedir fase" sin decir qué proyecto y qué carpeta se van a tocar. Lo mismo ocurre en Trabajo, Sesiones y Documentos: el h1 es el nombre de sección y no se identifica el proyecto (`Pantalla.tsx:301-309,338-345`).
- Esperado: encabezado común de proyecto en todas las pantallas del grupo (nombre, ruta absoluta, rama, como en `p09`), por ejemplo: "EjemploUI · E:\...\EjemploUI · Fundación".
- Arreglo: un `EncabezadoProyecto` (breadcrumb "Proyectos › EjemploUI › Fundación" + ruta con botón copiar) en `Pantalla` para todas las rutas de proyecto, alimentado por el contexto de NAV-01.

#### NAV-06 · Mayor · Fundación · No se puede revisar el pedido de cada fase antes de pedirlo; se descarta información que el backend ya entrega
- Evidencia: `screens/FundacionProyecto.tsx:264-273` (el tipo `Fase` trae `skill`, `purpose`, `requirements`, `variants`, `action`); ninguno se muestra (`FundacionProyecto.tsx:417-420` solo nombre y estado). El comando solo aparece en un modal tras "Revisar pedido" (`FundacionProyecto.tsx:435-446`) y solo de la fase del `<select>`. `required` tampoco se usa.
- Actual: la lista de fases es un `<dl>` pasivo (nombre y estado). Para ver qué pide cada fase hay que seleccionarla en un `<select>` y abrir el modal. Roadmap queda sin pedido y la explicación es una línea secundaria (`:431`).
- Esperado: cada fase es una fila expandible con propósito, requisitos, skill y variantes, y su pedido (comando) visible/copiable con acción "Pedir al agente" por fila.
- Arreglo: fusionar los dos paneles: lista de fases con `<details>` o tarjeta por fase (propósito, requisitos, comando), botón por fase, y el selector de agente único arriba. Renderizar `purpose`/`requirements`/`variants`. Marcar obligatorias con `required`.

#### NAV-07 · Mayor · Selector de carpeta · Confinado a la carpeta de usuario, sin "subir" efectivo, sin unidades
- Evidencia: back-end `internal/gui/providers/projects_http.go:21-64` (`directorySelection` resuelve todo relativo a `r.home` y abre un `os.Root` en el home); `projects_http.go:331-335` (`validProjectName` descarta carpetas que empiezan con "." y las que contienen `:`). Front-end `screens/RegistroProyectos.tsx:191-208` (diálogo propio) y `:195` (el botón "Subir un nivel" solo existe si `carpeta.path` es no vacío, es decir nunca en la raíz = home).
- Actual: el diálogo arranca en el home y no puede salir de él: no hay "subir" desde la raíz, no hay otras unidades (`E:\`), no hay campo para pegar una ruta, no hay migas navegables ni "carpeta nueva" para el origen Crear. Un proyecto en `E:\ESCRITORIO\...` es inalcanzable.
- Esperado: el explorador nativo de Windows (y su equivalente en macOS y Linux).
- Arreglo: nuevo endpoint autenticado `POST /api/v1/projects/pick-directory` que abre el diálogo nativo en el servidor local (127.0.0.1) y devuelve la ruta elegida, que se registra como carpeta confiable (la lectura posterior sigue confinada a carpetas registradas, tal como pide la propuesta, línea 549).
  - Windows: `IFileOpenDialog` con `FOS_PICKFOLDERS`, vía COM o PowerShell.
  - macOS: `osascript`.
  - Linux: `zenity` o `kdialog`.
  - Respaldo cuando no hay GUI: el selector actual con raíces (unidades en Windows), migas, "Subir" siempre activo, campo de ruta y carpetas ocultas opcionales.
  - Governance ALTO: el servidor debe validar `Origin` y `Host` y no aceptar rutas sin la interacción nativa.

#### NAV-08 · Mayor · Arneses/Resumen · Duplicación: pestaña "Arneses" dentro de Resumen y entrada "Arneses" en la sidebar
- Evidencia: `harnesses/Proyecto.tsx:175-218` (misma pantalla `VistaProyecto` para `resumen` y `arneses`; barra de pestañas `:206-209` con los dos enlaces); `shell/rutas.ts:45,49` (ambas rutas en la sidebar); `shell/Pantalla.tsx:296-299`.
- Actual: "Resumen" y "Arneses" aparecen a la vez como entradas de la sidebar y como pestañas dentro de la misma pantalla. Además, el h1 es `datos.name` en ambas vistas (`Proyecto.tsx:201`), así que dos pantallas distintas tienen el mismo título. Se suma el "Catálogo" global (`rutas.ts:44`), que son los arneses de la máquina, y la sección "Heredados de la máquina" dentro de Arneses de proyecto (`Proyecto.tsx:213-215`): tres vistas de "arneses" con ámbito poco claro.
- Esperado: Arneses vive solo como entrada del proyecto, con h1 "Arneses" y subtítulo con el proyecto; Catálogo queda claramente como "todos los disponibles en esta máquina".
- Arreglo: quitar la barra de pestañas (`Proyecto.tsx:206-209`). Dividir en `ResumenProyecto` y `ArnesesProyecto`. Cambiar el h1 por la sección y poner el nombre del proyecto en el encabezado común (NAV-05). Renombrar Catálogo a "Catálogo de arneses (máquina)" y enlazar desde Arneses ("Ver catálogo completo").

#### NAV-09 · Mayor · Sidebar · No se puede colapsar a solo íconos; los ítems no se expanden
- Evidencia: `shell/Distribucion.module.css:80-104` (iconos-solamente solo por `@media` de ancho 48-64rem) y `:106-137` (móvil con botón "Menú"); `shell/Distribucion.tsx:147,166-175` (el único estado es `abierto` para móvil). No hay estado persistente ni botón de colapsar.
- Actual: en escritorio la barra lateral siempre ocupa el ancho completo con 17 entradas (3 grupos); el modo de íconos depende del ancho de ventana. No existen ítems principales con subitems expandibles.
- Esperado: botón "Contraer" persistente (localStorage) que lleva a solo íconos con tooltip. Estructura jerárquica: ítem principal "Proyecto activo" (expansible con sus 6 secciones) y "Esta máquina" (expansible con sus 5 pantallas), más Proyectos y Catálogo.
- Arreglo: añadir estado `colapsada` (con `aria-expanded` y `aria-label`) y clase `.colapsada` que reutilice las reglas del bloque de ancho medio. Convertir cada grupo en un `<details>` o botón de acordeón con `aria-expanded`. En modo ícono, abrir un flyout o expandir al enfocar. Persistir en `localStorage` (con try/catch).

#### NAV-10 · Mayor · Esta máquina · Los h1 de la sección no coinciden con la entrada de la sidebar
- Evidencia: `shell/Pantalla.tsx:247-272` (Actualizaciones, Operaciones, Agentes y Backups usan `t("nav.grupo.maquina")` = "Esta máquina" como h1).
- Actual: al entrar en "Backups", "Agentes", "Actualizaciones" u "Operaciones" el título dice "Esta máquina". La persona pierde el "dónde estoy". Hay además dos pantallas distintas (Operaciones y Configuración) con ícono idéntico (`rutas.ts:53,55`, "engranaje").
- Esperado: el h1 es el nombre de la entrada (Backups, Agentes…) con migas "Esta máquina › Backups".
- Arreglo: usar `t(ruta.texto)` como h1 y un breadcrumb corto de grupo. Dar a Operaciones un ícono propio.

#### NAV-11 · Mayor · Esta máquina/Agentes/Backups · Pestañas internas duplican las entradas de la sidebar
- Evidencia: `screens/Maquina.tsx:36-86` (pestañas Agentes, Dependencias, Backups dentro de la misma pantalla) y `:99` (`inicial={mostrarBackups ? 2 : 0}`); `shell/Pantalla.tsx:265-272` (`key={ruta.ruta}` fuerza remontar al cambiar entre las dos rutas).
- Actual: "Agentes" y "Backups" son rutas de la sidebar y también pestañas de un mismo panel. Al elegir la pestaña "Backups" dentro de "Agentes" la URL no cambia, así que el enlace no es compartible. Tampoco hay ruta propia para "Dependencias". `UsoAgentes` (pantalla de máquina) lee el proyecto activo (`screens/UsoAgentes.tsx:83`), mezclando ámbitos.
- Esperado: una entrada = una pantalla, sin pestañas redundantes; Dependencias dentro de Agentes o en Actualizaciones.
- Arreglo: separar `Maquina` en `AgentesMaquina` y `BackupsMaquina`. Quitar `Pestanas` o limitarlas a subvistas de la misma ruta con hash propio. Aclarar en `UsoAgentes` que lo del proyecto es un filtro opcional.

#### NAV-12 · Menor · Sidebar · El resaltado `aria-current` solo coincide con la ruta exacta
- Evidencia: `shell/Navegacion.tsx:119` (`r.ruta === actual`); rutas sin entrada propia: `rutas.ts:42-43,56`.
- Actual: en "Agregar proyecto", "¿Qué querés resolver?" y "Modelos por fase" no se resalta nada en la sidebar. La persona pierde la orientación.
- Arreglo: resaltar por prefijo o por `padre` declarado en `Ruta` (`proyectos/nuevo` → `proyectos`; `maquina/configuracion/modelos` → `maquina/configuracion`).

#### NAV-13 · Menor · Sidebar · El grupo "Interfaz" es jerga y no existe en la propuesta
- Evidencia: `i18n/es.ts:6` ("Interfaz"), `shell/rutas.ts:25,41-44`; la propuesta (línea 275-296) usa la raíz "Active Stack" con Proyectos, Catálogo y Esta máquina.
- Actual: un grupo "Interfaz" con Proyectos y Catálogo. "Interfaz" no dice nada a quien usa la herramienta.
- Arreglo: sin título de grupo para Proyectos y Catálogo, o llamarlo "Active Stack". Dejar los otros dos como "Proyecto activo (nombre)" y "Esta máquina".

#### NAV-14 · Mayor · Estados vacíos y "No disponible" sin explicación
- Evidencia: `harnesses/Proyecto.tsx:151-152` (rama y worktrees "No disponible"); `:156,159` (fundación); `:164-168` (la lista "Estado en la carpeta" usa "No disponible" para archivos que simplemente no existen: Roadmap, OpenSpec, Memoria, Handoffs, Diseño); `:214-215` (arneses heredados "No disponible" sin causa); `screens/SeleccionCarpeta.tsx:284`.
- Actual: la misma etiqueta "No disponible" se usa para tres cosas distintas: "no existe en la carpeta", "no se pudo leer" y "la fuente no está implementada". Nadie puede distinguir entre un archivo ausente y un fallo. Tampoco ofrece una acción (p. ej. "Iniciar fundación" cuando falta).
- Esperado (propuesta: "Ningún dato se muestra sin una fuente real" + causa): "Sin detectar" para ausencia, "No se pudo leer" + motivo para error, y un siguiente paso.
- Arreglo: separar los tres estados con claves i18n distintas y un componente `ValorOEstado`. Añadir una línea de causa (`title` o texto secundario) y un enlace de acción ("Crear con Fundación").

#### NAV-15 · Menor · Estados vacíos · Lista de proyectos pobre y sin acciones de gestión
- Evidencia: `screens/RegistroProyectos.tsx:243-253`.
- Actual: la lista es un `<ul>` de enlaces con la ruta en pequeño; no hay estado, equipo, fundación ni "sin Git" (la propuesta lo prevé: línea 705), ni "quitar del panel", ni "abrir carpeta en el explorador". Los dos enlaces de acción ("Agregar proyecto", "Empezar por un problema") son texto suelto, no botones.
- Arreglo: tarjetas con nombre, ruta, rama y etiquetas; acción primaria "Agregar proyecto" como `Boton` y secundaria "Empezar por un problema".

#### NAV-16 · Menor · Agregar proyecto · Después de abrir una carpeta se vuelve a la lista sin abrir el proyecto
- Evidencia: `screens/RegistroProyectos.tsx:122-124`.
- Actual: se selecciona el proyecto en silencio (NAV-02) y se navega a `#/proyectos`. La persona no sabe si quedó "abierto".
- Arreglo: ir a `#/proyectos/<id>/resumen` (o a Fundación si no tiene `foundation`), con un aviso de confirmación.

#### NAV-17 · Mayor · i18n · Casi todos los textos de pantalla viven en diccionarios locales y hay textos fijos
- Evidencia: diccionarios `const texto(s) = {es, en}` locales en 13 archivos: `harnesses/Proyecto.tsx:91`, `screens/RegistroProyectos.tsx:10`, `FundacionProyecto.tsx:288`, `DocumentosProyecto.tsx`, `Trabajo.tsx`, `SesionesTerminal.tsx`, `IntencionGUI.tsx`, `SeleccionCarpeta.tsx`, `ConfiguracionGUI.tsx`, `ModelosFase.tsx`, `ObjetivoSesion.tsx`, `GuardarSesion.tsx`, `agents/ChatAgente.tsx`, `generic/chat/PermisoPendiente.tsx`. Los textos fijos aparecen en `RegistroProyectos.tsx:177-179` ("Git", "OpenSpec" y un ternario `idioma === "es" ? "Fundación" : "Foundation"`), `Proyecto.tsx:164` ("Roadmap", "CHANGES.md"), `Maquina.tsx:55,64` ("Active Stack") y `Catalogo.tsx:56` ("Starters").
- Actual: `i18n/es.ts` y `i18n/en.ts` tienen claves tipadas (`ClaveTexto`), pero el resto de las pantallas queda fuera del chequeo de paridad. Los mismos términos ("Fundación", "Arneses", "Resumen", "Ver proyectos"/"Ir a Proyectos") están definidos varias veces con variantes ("Seleccioná" vs "Elegí").
- Arreglo: migrar los diccionarios locales a `i18n/es.ts` / `en.ts` por prefijo (`proyecto.*`, `fundacion.*`, `registro.*`) y reutilizar `ruta.*` para los títulos. Un test que compare las claves de ambos idiomas.

#### NAV-18 · Menor · Títulos/breadcrumbs · No hay migas ni título de documento
- Evidencia: `shell/Distribucion.tsx:182-187` (la barra superior solo trae el selector de idioma); `shell/Pantalla.tsx` (cada ruta pinta su h1 a mano, 12 repeticiones del mismo bloque); no hay `document.title`.
- Actual: la pestaña del navegador no cambia con la pantalla ni con el proyecto, y no hay migas.
- Arreglo: un `<EncabezadoPantalla>` que reciba `ruta`, proyecto y grupo, y que actualice `document.title` ("Fundación · EjemploUI · Active Stack").

#### NAV-19 · Menor · Rutas · La pantalla provisoria de "Todavía no está disponible" es código muerto y las rutas desconocidas no ofrecen contexto
- Evidencia: `shell/Pantalla.tsx:347-356` (todas las rutas de `RUTAS` ya tienen pantalla; el cierre es inalcanzable); `Pantalla.tsx:227-241` (404 vuelve a "inicio" = `proyectos`).
- Arreglo: eliminar el marcador o convertirlo en el contenedor de rutas por tabla (`componente` en `Ruta`). Eso quita el `if` en cadena de 12 ramas y facilita NAV-04.

### Resumen por severidad

- Bloqueante: 3 (NAV-01, 02, 03)
- Mayor: 10 (NAV-04, 05, 06, 07, 08, 09, 10, 11, 14, 17)
- Menor: 6 (NAV-12, 13, 15, 16, 18, 19)
- Total: 19

### Orden de arreglo sugerido

1. Contexto de proyecto activo + URL con id (NAV-02, NAV-04) → habilita todo lo demás.
2. Guarda `RequiereProyecto`, onboarding y sidebar condicional con conmutador (NAV-01, NAV-03).
3. Encabezado común de proyecto con ruta (NAV-05, NAV-18) y limpieza de duplicados (NAV-08, NAV-10, NAV-11).
4. Selector de carpeta nativo (NAV-07, governance alto: pedir revisión).
5. Fundación con detalle por fase (NAV-06).
6. Sidebar colapsable y jerárquica (NAV-09, NAV-12, NAV-13).
7. Estados "No disponible" explicados e i18n unificado (NAV-14, NAV-17).

### Notas y límites de la auditoría

- No se ejecutó la app: la causa de "EjemploUI autoseleccionado" se deduce del código (id guardado en `sessionStorage` por un alta o un clic previo). Conviene confirmarlo en el navegador con `sessionStorage.getItem("active-stack.current-project")`.
- No se revisó el comportamiento real de `Pestanas` ni el CSS de foco; solo la estructura.
- El back-end de proyectos (`internal/gui/providers/projects_http.go`) se leyó solo para NAV-07.


---

## Anexo C. Sistema visual

## Auditoría del sistema visual — frontend Active Stack

Alcance: worktree `.../scratchpad/ui-wt` (solo lectura). `web/src/ui`, `styles`, `shell`, todos los `*.module.css` de `screens`, `harnesses`, `agents`, `generic`; `design-system/` (README, tokens.css, components.html, brand.md, logo.svg); capturas `docs/gui/img/*` y `design-system/previews/*`.
Limitación: `web/dist` está vacío, así que no se renderizó la app. Los hallazgos salen de leer código y de comparar con las capturas de Figma (486 px de ancho, baja resolución: las medidas de Figma son aproximadas). Rutas relativas a `web/src/` salvo que se indique.

### Diagnóstico general

La base está bien tokenizada: no hay colores hex en los CSS de pantallas y el linter `styles/revisarEstilos.ts` lo vigila. El problema NO es "falta de tokens", es que el sistema está **incompleto** (un solo componente de botón, sin estilos globales de formulario ni de h2/h3) y que el **layout del shell tiene defectos estructurales**. Los síntomas del usuario se explican así:

| Síntoma | Causa raíz | IDs |
|---|---|---|
| Botones sin el estilo de la interfaz | 6 `<button>` crudos con estilos ad hoc, controles de formulario nativos y sin variantes | VIS-05, 06, 07, 12 |
| Sidebar demasiado ancha | Solo hay 2 estados (220 px / riel) por media query; sin control del usuario | VIS-03 |
| Pestañas tipo botón poco claras | Maquina las reescribe como botones con borde de 1,25:1 | VIS-08 |
| Tarjetas "No disponible" sin jerarquía | `dd` en negrita para todo; sin Insignia neutra | VIS-09, 10 |
| Chip PROVISORIO recortado | El texto del SVG es más ancho que el viewBox | VIS-02 |
| Pie monoespaciado cortado | `.local` sin envoltura, 11 px mono, en riel de 56 px | VIS-04 |
| Selector ES/EN pegado al borde | Fila `.barra` propia y sin foco visible | VIS-14, 01 |
| Contenido cortado a la derecha | `.principal` es grid con columna `auto`, sin `minmax(0,1fr)` | VIS-01 |

Resumen: 31 hallazgos. Críticos 3, altos 8, medios 14, bajos 6.

---

### Hallazgos

#### VIS-01 — CRÍTICA — Contenido que se corta a la derecha
- **Archivo**: `shell/Distribucion.module.css:73-78` (`.principal`).
- **Actual**: `display:grid; gap; align-content:start` sin `grid-template-columns`. La columna implícita es `auto`, o sea `minmax(auto, auto)`: su mínimo es el min-content del hijo más ancho. Un `pre`, un terminal xterm (`SesionesTerminal.module.css:29`, `width:100%` sobre un contenedor que crece), una tabla (`Maquina.module.css:16`), una ruta larga o una lista de pestañas en `flex` sin `wrap` (`ui/Pestanas.module.css:1-4`) ensanchan la columna más allá de `.contenido` (que ya tiene `min-width:0`). Resultado: el contenido desborda y se corta a la derecha, o aparece scroll horizontal del body.
- **Esperado**: toda pantalla cabe en el ancho disponible; solo scrollean internamente tablas, `pre` y terminal.
- **Arreglo**: `.principal { grid-template-columns: minmax(0, 1fr); }` y `min-width:0` en `.contenido`/`.principal`. Añadir `body{overflow-x:clip}` solo como red de seguridad, no como arreglo. En `.lista` de Pestanas agregar `flex-wrap:wrap` o `overflow-x:auto`.

#### VIS-02 — CRÍTICA — Logo con chip "PROVISORIO" recortado e ilegible
- **Archivo**: `design-system/assets/logo.svg:5-6`; uso en `shell/Distribucion.tsx:31` y `Distribucion.module.css:25-28`.
- **Actual**: viewBox 40x40; `PROVISORIO` en Inter 7 px, 700, 10 caracteres. El texto mide aprox. 45 unidades y el viewBox 40, así que se corta en ambos bordes. Con `height:2rem` (32 px) la escala es 0,8 y queda en 5,6 px. El chip ocupa el 25 % inferior y tapa la base de las letras "AS". `#16181d` sobre `#e08a00` da 6,6:1, pero a 5,6 px no se lee. El defecto ya está en la captura aprobada `design-system/previews/components-1440x900.png`. En el riel de 56 px (padding 8 px) quedan 40 px de ancho y el logo de 32 px queda pegado a los bordes.
- **Esperado**: Figma muestra un cuadrado violeta "AS" limpio y, al lado, nombre y subtítulo en dos líneas. El carácter provisorio se comunica con texto fuera del icono.
- **Arreglo**: quitar la franja del SVG (cuadrado violeta con "AS", sin chip). Mostrar el "provisorio" como texto accesible: `<title>` más un `Insignia tono="atencion"` "MVP · datos de ejemplo" en la barra superior, como en Figma. Convertir el texto de la "AS" a trazos (path) para no depender de la fuente dentro de `<img>`. Subtítulo bajo el nombre ("Panel local"). Si el logo debe seguir diciendo provisorio, usar 8–9 unidades con `textLength` y un chip de 14 unidades.

#### VIS-03 — ALTA — Sidebar demasiado ancha y sin modo angosto elegible
- **Archivo**: `shell/Distribucion.module.css:3` y `81-104`; `design-system/tokens.css:94-96`.
- **Actual**: 220 px fijos (`--as-side-width: 13.75rem`) por encima de 1024 px. Solo se pasa a riel de 56 px por media query (769–1024 px). No hay botón para plegar. El riel no es sticky: `.lateral` no tiene `position:sticky; top:0; height:100vh`, así que en pantallas largas se va con el scroll y arrastra el pie.
- **Esperado**: Figma usa texto sin íconos en el estado expandido (aprox. 17 % del ancho en las capturas) y un riel de íconos de unos 44 px en la pantalla de sesiones (`p13a.jpg`). El usuario pide poder tenerla angosta (solo íconos) a voluntad.
- **Arreglo**: añadir un botón plegar/expandir (`aria-expanded`, `aria-controls`) que fije el modo en `data-nav="riel"` del `.app`; persistir en `localStorage` con `try/catch`. Usar `grid-template-columns: var(--as-side-width) 1fr` según el atributo y no solo por media query. Bajar el ancho expandido a 13rem (208 px) o menos. Hacer el aside sticky y con `overflow-y:auto`. Auto-plegar en pantallas de sesión como en `p13a`.

#### VIS-04 — ALTA — Pie de la sidebar: monoespaciado cortado
- **Archivo**: `shell/Distribucion.module.css:42-51` (`.local`) y `Distribucion.tsx:45-48`.
- **Actual**: `font-family: var(--as-font-mono)` a 11 px (`--as-text-xs`), `display:flex` sin `flex-wrap` ni `min-width:0`, sobre `side-muted` (#8a92a0, 5,77:1 sobre `side-bg`, pasa). Ancho útil: 220 − 24 − 16 = 180 px. En el riel `justify-content:center` y el texto queda en clip; con "Solo en esta máquina" más cualquier ampliación (puerto, versión, `127.0.0.1`) no cabe. La fuente mono se carga desde node_modules y, si falla, cae a `Consolas` con otro ancho.
- **Esperado**: Figma muestra punto verde, texto en sans y debajo una línea mono más pequeña (dirección y versión), con `overflow-wrap:anywhere`.
- **Arreglo**: dos filas: estado (sans, `text-sm`) y detalle mono con `overflow-wrap:anywhere; min-width:0`. En el riel dejar solo el punto con `title`. Subir el tamaño a `--as-text-sm` (12 px).

#### VIS-05 — ALTA — `<button>` crudos fuera del componente `Boton`
- **Archivos**:
  - `screens/Trabajo.tsx:130` ("Confirmar", sin clase ni estilo: queda con el aspecto nativo del navegador).
  - `screens/Catalogo.tsx:57` (filtros) → `Catalogo.module.css:23-35`.
  - `screens/RegistroProyectos.tsx:154` (orígenes) y `:198` (carpetas) → `RegistroProyectos.module.css:19-34`.
  - `screens/DocumentosProyecto.tsx:60` (árbol) y `:112` (enlace) → `DocumentosProyecto.module.css:28-49` y `87-96`.
  - `shell/Distribucion.tsx:34` (menú) → `Distribucion.module.css:30-40`.
  - `shell/SelectorIdioma.tsx:11` → `SelectorIdioma.module.css:9-21`.
- **Actual**: cada uno reimplementa `font:inherit; border; padding; cursor` con valores propios. El de Trabajo no tiene ningún estilo. Ninguno tiene `:hover`, `:active` ni `:disabled` (RegistroProyectos.tsx:154 se deshabilita con `disabled` pero el CSS no cambia nada salvo el cursor). Son el origen de "botones sin el estilo de la interfaz".
- **Esperado**: acciones = `Boton`. Los controles segmentados y de selección = un componente propio compartido.
- **Arreglo**: sustituir `Trabajo.tsx:130` por `<Boton>`. Crear `ui/Segmentado` (grupo con `aria-pressed`) y reutilizarlo en Catalogo, SelectorIdioma y orígenes. Crear `ui/BotonEnlace` para el de DocumentosProyecto:112. El botón de menú móvil debe ser un `Boton` con variante `lateral`.

#### VIS-06 — ALTA — Variantes y tamaños de `Boton` insuficientes
- **Archivo**: `ui/Boton.tsx:3-5` y `ui/Boton.module.css:1-38`.
- **Actual**: solo `primario | secundario`, un único tamaño (alto ≈ 35,5 px: padding 8 px + línea 19,5 px). No hay variante destructiva ni terciaria/ícono. Por eso "Borrar historial" se hace primario violeta en `screens/GuardarSesion.tsx:56`, y `SesionesTerminal.tsx:153-156` usa `Boton` como pestaña/toggle de sesión (primario = activa) con `aria-pressed`, mezclando acción y selección. Figma tiene botones chicos de fila ("Desinstalar", "Terminar", "Revisar diff", "Aprobar") y botones de peligro.
- **Esperado**: variantes `primario | secundario | peligro | fantasma`, tamaños `md | sm`, y soporte de ícono.
- **Arreglo**: añadir `variante="peligro"` con `danger-bg-strong`/`danger` (par de 8,7:1 sobre surface) y `tamano="sm"` (padding `space-1 space-3`). Usar peligro en confirmaciones de borrado/reemplazo. Pasar las sesiones al nuevo `Segmentado` o a Pestanas.

#### VIS-07 — ALTA — Foco invisible dentro de contenedores con `overflow:hidden`
- **Archivos**: `shell/SelectorIdioma.module.css:1-6`, `screens/Catalogo.module.css:13-21` y `37-39`; foco global en `design-system/tokens.css:100-105`.
- **Actual**: el foco se dibuja con `box-shadow` (anillo exterior) y `outline: transparent`. Los botones del selector de idioma y de los filtros están pegados a un padre con `overflow:hidden`, que recorta todo el anillo (queda fuera del borde del hijo). En Catalogo `outline-offset:-4px` con outline transparente no cambia nada, salvo en alto contraste. Resultado: el foco por teclado **no se ve** (WCAG 2.4.7 y 2.4.13).
- **Esperado**: anillo visible en cualquier control (3:1 mínimo, 2 px).
- **Arreglo**: `.opcion:focus-visible, .filtros button:focus-visible { box-shadow: inset 0 0 0 2px var(--as-color-accent-bright); outline-offset:-2px }` o quitar `overflow:hidden` y redondear los extremos con `border-radius` en primer/último hijo. Mejor aún: definir `--as-focus-ring-inset` en tokens. También: `RegistroProyectos.module.css:31-34` usa `box-shadow` para el estado `aria-pressed` y el foco global lo pisa (se pierde el borde de selección al enfocar).

#### VIS-08 — ALTA — Pestañas ambiguas, tipo botón
- **Archivos**: `screens/Maquina.module.css:48-64`; base en `ui/Pestanas.module.css:1-20`.
- **Actual**: el componente base es subrayado (conforme a `design-system/components.html:42-44`), pero Maquina, su único consumidor, lo reescribe como botones con borde `line` (#e3e6eb sobre blanco = 1,25:1), `gap:0`, esquinas rectas y activa con relleno violeta. Resultado: parece una fila de botones sueltos, sin vínculo con el panel de abajo, y la pestaña inactiva casi no tiene borde visible. Además hay 5 patrones de selección distintos: tabs (Maquina), filtros segmentados (Catalogo), enlaces píldora (`harnesses/Proyecto.module.css:7-19`, `Resumen/Arneses`), toggles `Boton` (Sesiones) y tarjetas de origen (Registro).
- **Esperado**: Figma (`p05`, `p08`) muestra una fila de chips con borde nítido y la activa rellena, pero con separación visible y dentro de un mismo patrón. El sistema debe tener un patrón de pestañas y no cinco.
- **Arreglo**: decidir uno. Recomendado: pestañas con subrayado de 2 px en `accent` (como en el sistema), texto `text-secondary` en inactivas, hover con fondo `surface-sunken`, y un `border-bottom` continuo `line-strong`. Quitar el override de Maquina. Para Proyecto (`Resumen`/`Arneses`) usar el mismo componente con `role=tablist` o `nav`.

#### VIS-09 — ALTA — Tarjetas "No disponible" sin jerarquía
- **Archivos**: `harnesses/Proyecto.module.css:50-61` y `harnesses/Proyecto.tsx:80-98`; `screens/SeleccionCarpeta.tsx:64`; `screens/Trabajo.module.css:31-34`.
- **Actual**: `.panel dd { font-weight: var(--as-weight-bold) }` para todos los valores, incluido "No disponible". Un valor ausente tiene el mismo peso y color (`text`) que uno real. `dl div` es `grid 1fr 1fr` fijo: etiqueta y valor ocupan la mitad cada uno aunque la etiqueta sea corta. Los `h2` de los paneles quedan a 19,5 px (ver VIS-11), casi igual al `h1`, así que el título de la tarjeta compite con el de la página. No usa `Insignia` (que está disponible).
- **Esperado**: Figma (`p09`) muestra "Estado en la carpeta" con una insignia por fila ("Listo", "Revisar") y el valor en texto secundario mono. Un dato ausente es un estado atenuado, no un dato.
- **Arreglo**: `dd` en peso medium y `text`; ausente = `Insignia tono="neutro"` ("No disponible") o texto `text-muted` con ícono. `dl` como `grid-template-columns: minmax(8rem, max-content) 1fr`. Añadir `shadow-card` a `.panel`.

#### VIS-10 — MEDIA — Falta el tono neutro en `Insignia` y `Aviso`; se usa "info" para ausencias
- **Archivos**: `ui/tipos.ts:1`; `agents/EstadosAgente.tsx:23,28,33`; `screens/Maquina.tsx:73`; `screens/OperacionesMaquina.tsx:154`.
- **Actual**: `Tono = ok | atencion | error | info`. "No instalado", "No detectado" y "Sin sesión" se muestran en azul `info`, que significa "información" y no "ausente". Mismo tono para SDD/ODD (decisión de la revisión 2) y para estados vacíos, así que el azul pierde significado.
- **Esperado**: Figma usa gris para etiquetas de tipo ("Skill", "Config") y reserva el azul para información.
- **Arreglo**: añadir `neutro` con `surface-sunken` + `text-secondary` (ver contraste en la tabla de abajo). Migrar los 5 usos de ausencia. Añadir token `--as-color-neutral-bg` si se quiere distinto de sunken.

#### VIS-11 — ALTA — Jerarquía tipográfica plana: h2 y h3 sin estilo global
- **Archivo**: `styles/global.css:20-24` (solo `h1`).
- **Actual**: `h1` 20 px (`text-xl`). `h2` sin regla: el navegador aplica `1.5em` de 13 px = **19,5 px**, casi igual que el h1. `h3` = 1,17em = 15,2 px. Solo `VistaCatalogo.module.css:28-31` fuerza `text-lg`. `design-system/components.html:31` define `h2{font-size:text-lg}` y las pantallas no lo heredan. Los paneles (Maquina, Fundación, Modelos, Operaciones, Proyecto) muestran títulos de tarjeta del mismo tamaño que el de página. Tokens `--as-text-2xl` y `--as-space-7` nunca se usan.
- **Esperado**: h1 22–26 px, h2 15 px/medium (como Figma), h3 13 px/bold.
- **Arreglo**: en `global.css` añadir `h2{font-size:var(--as-text-lg);line-height:var(--as-leading-tight);margin:0 0 var(--as-space-3)}` y `h3{font-size:var(--as-text-md)}`. Subir `h1` a `--as-text-2xl` en pantallas de primer nivel. Eliminar los `margin-top:0` repetidos en 8 módulos.

#### VIS-12 — ALTA — Controles de formulario sin estilo global; 7 versiones distintas
- **Archivos**: `screens/IntencionGUI.module.css:19-28`, `RegistroProyectos.module.css:59-68`, `FundacionProyecto.module.css:36-45`, `ModelosFase.module.css:26-35`, `OperacionesMaquina.module.css:25-35`, `UsoAgentes.module.css:26-30`, `SesionesTerminal.module.css:27`, `agents/ChatAgente.module.css:39-44`.
- **Actual**: no hay reglas globales de `input/select/textarea`. Cada pantalla lo repite con diferencias: borde `line` (1,25:1) o `line-strong` (1,46:1); radio `sm` o `md`; fondo `surface`, `bg` o nada; padding `space-2` o `space-2 space-3`. UsoAgentes, SesionesTerminal y el textarea del chat solo heredan la fuente y quedan nativos (borde y fondo del navegador). Checkboxes y radios sin `accent-color` (solo lo tiene `<progress>` en DocumentosProyecto.module.css:84): azul nativo del sistema, no violeta. Ningún control tiene `:focus` propio, estado inválido ni `:disabled` coherente (solo `IntencionGUI.module.css:29`).
- **Esperado**: Figma (`p08`, `p11`) muestra selects con chevron, borde nítido y altura uniforme.
- **Arreglo**: crear `ui/Campo` y un bloque global `input,select,textarea{...}` con token `--as-color-control-border` (ver VIS-13), `accent-color: var(--as-color-accent)` en `:root`, `min-height: 2.25rem`, flecha propia para `select`. Borrar los 7 duplicados.

#### VIS-13 — MEDIA — Bordes de control y de tarjeta bajo el 3:1 de contraste no textual
- **Archivos**: `design-system/tokens.css:17-18`; usos en todos los controles (VIS-12).
- **Actual**: `line` = 1,25:1 sobre `surface`; `line-strong` = 1,46:1. El borde es la única pista de un input, de un botón secundario o de una pestaña. WCAG 1.4.11 pide 3:1 para el borde de los controles que lo necesitan para identificarse.
- **Esperado**: 3:1 en bordes de control (aprox. `#8a92a0` sobre blanco da 3,3:1). Los bordes de tarjeta decorativos pueden seguir en `line`.
- **Arreglo**: añadir `--as-color-control-border: #8a92a0` (o más oscuro) y usarlo en controles y `Boton` secundario. Extender `styles/contraste.test.ts` con este par a 3:1.

#### VIS-14 — MEDIA — Selector ES/EN en fila propia, sin ancla visual, y pegado al borde
- **Archivos**: `shell/Distribucion.module.css:67-71` (`.barra`), `Distribucion.tsx:51-53`; `SelectorIdioma.module.css`.
- **Actual**: una fila `header` completa (alto ≈ 40 px + 16 px de padding) contiene solo el selector, alineado a la derecha con `padding: space-4 space-5 0`. El borde `line-strong` (1,46:1) casi no se ve, con lo cual el control parece suelto. En móvil el margen derecho baja a 16 px y queda junto al borde del viewport; si hay desborde horizontal (VIS-01) se corta. Botones de ≈ 27 px de alto (`padding: space-1 space-3`) y sin foco visible (VIS-07). Esa fila no está en Figma, que no muestra selector de idioma en la barra de contenido.
- **Arreglo**: mover el selector a la barra lateral (junto al pie) o a una barra superior sticky con título de página y acciones, con alto 2,25 rem y `margin-inline-end: var(--as-space-5)`. Si queda en la barra, darle `min-height: 2rem` por botón y borde de control (VIS-13).

#### VIS-15 — MEDIA — Selección activa y hover de la barra lateral casi indistinguibles
- **Archivo**: `shell/Navegacion.module.css:31-39` (reales; el archivo empieza en la 1) y `design-system/tokens.css:30-31`.
- **Actual**: hover = `side-raised` #272b38; seleccionado = `side-selected` #2a2e3b (diferencia de luminancia ≈ 1,04:1 entre ambos). Seleccionado vs fondo de la barra = 1,34:1. En el riel de íconos la única diferencia entre "actual" y el resto es ese fondo (1,34:1) y un icono blanco vs gris `b9bfcb` (7,3:1 vs 11:1, ambos legibles pero sin cue visual de selección). WCAG 1.4.11 y 1.4.1.
- **Esperado**: un indicador que no dependa del color de fondo.
- **Arreglo**: barra de acento de 3 px a la izquierda (`box-shadow: inset 3px 0 0 var(--as-color-accent-bright)`) en `[aria-current=page]`; aclarar `side-selected` o oscurecer `side-raised`. `accent-bright` sobre `side-bg` da 3,98:1 (pasa 3:1).

#### VIS-16 — MEDIA — Breakpoints incoherentes y no tokenizados
- **Archivos**: `Distribucion.module.css:81,107`; `Navegacion.module.css:47,65`; `Catalogo.module.css:55,59`; `Actualizaciones.module.css:55`; `OperacionesMaquina.module.css:73`; `SeleccionCarpeta.module.css:63`; `Maquina.module.css:70`; `Trabajo.module.css:37`; el resto de pantallas con 48rem / 43.75rem.
- **Actual**: 9 valores distintos: 600 px, 700 px, 43.75rem (700), 800 px, 850 px, 48rem (768), 65.625rem (1050), 64rem (1024), y `--as-bp-narrow:48rem` definido pero no usable en `@media` (las variables no entran en consultas). Una pantalla puede estar en una columna mientras otra en dos, en el mismo ancho. El riel (≤1024) y el cambio a una columna de contenido (≤700–850) ocurren a anchos distintos.
- **Arreglo**: fijar 3 puntos: 48rem (móvil), 64rem (riel), 80rem (escritorio ancho). Documentarlos en `design-system/README.md` y usar `@custom-media` (o PostCSS) en vez de números sueltos. Añadir un test en `revisarEstilos.ts` que rechace `@media` fuera de la lista.

#### VIS-17 — MEDIA — Medidas fuera del linter: anchos, alturas y tamaños construidos con tokens de espaciado
- **Archivos**: `Distribucion.module.css:25-28` (`.logo height: var(--as-space-6)`); `Navegacion.module.css:41-44` (`.icono` 16 px = `space-4`); `VistaCatalogo.module.css:12` (`min-height: calc(space-6 * 5)`) y `:37` (`calc(space-6 + space-2)` = 40 px); `SesionesTerminal.module.css:32` (`calc(space-6 * 8)` = 256 px); `Boton.module.css:40-41`; `FundacionProyecto.module.css:6` (`68rem`), `ModelosFase.module.css:11` (`60rem`), `RegistroProyectos.module.css:5` (`59.375rem`), `ChatAgente.module.css:19` (`32rem`), `PermisoPendiente.module.css:11` (`36vh`), `Trabajo.module.css:33` (`font-weight:600`, no es un token), `Navegacion.module.css:8` (`letter-spacing: 0.06em`).
- **Actual**: `revisarEstilos.ts:19-33` solo revisa `padding|margin|gap|border-radius` y colores. Todo lo demás pasa. El espaciado se usa para dimensiones de ícono y de caja, lo que acopla el tamaño del ícono a la escala de espaciado. 3 anchos máximos distintos para contenido.
- **Arreglo**: tokens `--as-size-icon: 1rem`, `--as-size-avatar: 2.5rem`, `--as-size-control: 2.25rem`, `--as-content-max: 68rem`, `--as-tracking-caps: 0.06em`, `--as-weight-semibold`. Ampliar el linter a `width|height|min-*|max-*|font-size|letter-spacing|font-weight`.

#### VIS-18 — MEDIA — Radios y sombras: tokens de sombra sin usar; superficie plana frente a Figma
- **Archivos**: `design-system/tokens.css:82-83`; todos los módulos de panel.
- **Actual**: `--as-shadow-card` y `--as-shadow-pop` no se referencian en ningún CSS de la app (sí en `components.html`, línea 26). Los diálogos (`.dialogo` en 8 pantallas) no tienen sombra ni `::backdrop` propio, y `GuardarSesion.tsx:51` ni siquiera tiene clase (`<dialog>` con estilo nativo: borde negro de 3 px del navegador, sin padding de token). Los paneles son planos con borde 1,25:1; Figma muestra tarjetas con sombra suave.
- **Radios**: `lg` (12 px) para paneles, `md` (8 px) para controles y `sm` solo en selects de Fundación y Modelos (inconsistentes con los de IntencionGUI, que usan `md`).
- **Arreglo**: `.panel/.tarjeta { box-shadow: var(--as-shadow-card) }`, `.dialogo { box-shadow: var(--as-shadow-pop) }`, `dialog::backdrop { background: rgb(22 24 29 / 40%) }` global y crear `ui/Panel` y `ui/Dialogo` para cerrar la duplicación de 12 reglas `.panel,.dialogo`.

#### VIS-19 — MEDIA — Estados `:active`, `:hover` y `disabled` incompletos
- **Archivos**: `ui/Boton.module.css:16-33`; `Navegacion.module.css:31`; ninguno en `.opcion`, `.filtros button`, `.origenes button`, `.arbol button`, `.pestana`.
- **Actual**: no existe `:active` en ningún componente. `.pestana` no tiene hover. Los segmentados no tienen hover ni disabled. Botón deshabilitado = `opacity:.5` (primario queda a 2,6:1; secundario a 3,4:1: legible a duras penas, aunque WCAG exime a los deshabilitados). `aria-busy` baja la opacidad a .85 pero conserva el hover (usa `aria-disabled` y no `disabled`) y el cursor `progress`. El spinner usa `border-top-color: on-accent` y solo funciona sobre primario; en secundario (blanco) el giro es blanco sobre blanco: invisible. Ver `Boton.module.css:40-47` y el uso de `enCurso` en `Catalogo`/`Actualizaciones` con secundario.
- **Arreglo**: añadir `:active` (translateY o `accent-deep`), `hover` en pestañas/segmentados, color de giro `currentColor` con `border-top-color: transparent`, y deshabilitado con color propio (`text-faint` sobre `surface-sunken`) en vez de opacidad.

#### VIS-20 — MEDIA — Movimiento: reduced-motion cubre transiciones pero el spinner queda estático, sin sustituto
- **Archivos**: `design-system/tokens.css:107-116`; `ui/Boton.module.css:40-47`; `ui/EstadoCarga.module.css`.
- **Actual**: `prefers-reduced-motion` fuerza `animation-duration:0.01ms` e `iteration-count:1`: el spinner queda congelado en un cuarto de giro, parece un arco decorativo. `EstadoCarga` conserva el texto (bien); `Boton enCurso` no muestra texto alternativo salvo `aria-busy`. Únicas transiciones: `background` en botón y enlace (120 ms). No hay animación de plegado del riel, apertura de menú ni diálogo.
- **Arreglo**: en reduced-motion mostrar un indicador estático distinto (puntos "…" o barra) en vez del arco; añadir `transition` de ancho al riel (con `--as-motion-base`); `@keyframes girar` está duplicado en `Boton.module.css:49-53` y `EstadoCarga.module.css:19-23` (se puede mover a `global.css`).

#### VIS-21 — MEDIA — Íconos: conjunto mínimo, duplicados y sin tamaño de token
- **Archivos**: `ui/Icono.tsx:1-35`; `shell/rutas.ts:32,34,35`.
- **Actual**: 13 trazos provisorios dibujados a mano ("se exportan de Figma (TBD)"). `engranaje` se repite en Operaciones, Configuración y Modelos por fase: tres entradas con el mismo ícono, indistinguibles en el riel de solo íconos (VIS-03). `robot` y `casa` ambiguos; `chat` ya usado para Sesiones. No hay íconos en botones (Aprobar, Reintentar, Descargar), ni de estado en `Aviso`. `strokeWidth=1.6` y tamaño 16 px fijo en CSS. Figma muestra en el riel puntos y cuadrados de color (provisorios también).
- **Arreglo**: ícono distinto para Operaciones (`herramienta`) y Configuración (`ajustes`); decidir si Figma lleva íconos en el estado expandido (hoy no los tiene, ver Diferencias); `--as-size-icon`; añadir `Icono` a `Aviso` por tono (también aporta señal no cromática).

#### VIS-22 — MEDIA — Densidad: base de 13 px y áreas táctiles bajo 44 px
- **Archivos**: `styles/global.css:10-18`; `Boton.module.css:1-14`; `SelectorIdioma.module.css:12`.
- **Actual**: cuerpo 13 px / 1,5, pie y badges 11 px (`text-xs`), `text-sm` 12 px. `Boton` ≈ 35,5 px de alto; selector de idioma ≈ 27 px; entradas de nav ≈ 35,5 px; filtros ≈ 35,5 px. Pasan WCAG 2.5.8 (24 px) pero no el objetivo de 44 px en móvil. Figma es igual de denso en escritorio; el móvil no existe en Figma.
- **Arreglo**: `@media (pointer: coarse)` para subir controles a 44 px; mantener 13 px en escritorio.

#### VIS-23 — MEDIA — Foco global usa anillo blanco interno que se ve duro sobre la barra lateral
- **Archivo**: `design-system/tokens.css:86` y `100-105`.
- **Actual**: `--as-focus-ring` = 2 px `surface` (blanco) + 2 px `accent-bright`. Sobre `side-bg` el anillo blanco de 2 px es muy agresivo y `accent-bright` sobre `side-selected` da 2,97:1 (bajo 3:1). El `outline` transparente solo existe para alto contraste (bien).
- **Arreglo**: variable `--as-focus-gap` que cambie por contexto (`side-bg` en la barra lateral); o `outline: 2px solid accent-bright; outline-offset:2px` y quitar `box-shadow`, que evita el recorte de VIS-07 (también `accent-bright` sobre `bg` 4,17:1, sobre `surface` 4,55:1).

#### VIS-24 — MEDIA — Barra lateral sin separación entre grupos en el riel; títulos como `h2`
- **Archivo**: `shell/Navegacion.module.css:5-12` y `47-63`; `Navegacion.tsx:78`.
- **Actual**: en el riel se ocultan los títulos de grupo ("INTERFAZ / PROYECTO / ESTA MÁQUINA") y los 13 íconos quedan en una pila sin separadores, 3 de ellos repetidos. Los títulos son `h2` dentro de `nav`: añaden 3 niveles de encabezado de página que compiten con el `h1` y con los `h2` de contenido, y heredan 19,5 px hasta que `.titulo` los reduce.
- **Arreglo**: en el riel dejar un `hr` de `side-line` entre grupos; usar `<p>` o `<span role="presentation">` con `aria-label` en cada `<ul>`.

#### VIS-25 — MEDIA — Insignias del sistema sin padding vertical y con texto de 11 px
- **Archivo**: `ui/Insignia.module.css:1-8`.
- **Actual**: `padding: 0 space-2` (sin vertical), `text-xs` 11 px, altura final 16,5 px (línea 1,5). En `Aviso` + título esto produce pastillas apretadas (se ven en la captura de componentes). El contraste de pares sí pasa (verificado abajo).
- **Arreglo**: `padding: 1px space-2`, `line-height: 1.3`, `min-height: 1.25rem`.

#### VIS-26 — MEDIA — `Aviso` sin icono ni borde; mismo fondo a ancho completo
- **Archivo**: `ui/Aviso.module.css:1-28`.
- **Actual**: bloque de color a ancho completo, `flex-wrap`, sin icono ni borde lateral; la señal es solo color + título opcional. Figma usa fondo suave con borde sutil y compacto.
- **Arreglo**: `border-inline-start: 3px solid currentColor` y un `Icono` por tono; `max-width:60rem` para que no se estire a 1200 px.

#### VIS-27 — BAJA — `EstadoVacio` no admite acción ni ícono; `descripcion` va sin etiqueta
- **Archivo**: `ui/EstadoVacio.tsx:3-9`, `EstadoVacio.module.css`.
- **Actual**: `<strong>` + texto suelto, sin `p`, sin acción. Borde punteado `line-strong`.
- **Arreglo**: slot `accion` y `<p>` para la descripción.

#### VIS-28 — BAJA — `.tipo` en tarjetas del catálogo sin jerarquía
- **Archivo**: `generic/VistaCatalogo.module.css:34-62`.
- **Actual**: `.iniciales` es un cuadro azul `info` con las 2 primeras letras del id (como Figma, pero todos del mismo azul; Figma varía el color). `.tipo` es una píldora gris de 12 px que no usa `Insignia`. `.agentes` mono 12 px `text-muted`. `min-height: 10 rem` genera huecos en tarjetas cortas. Layout de 3 columnas con `gap: space-5 space-6` (24/32 px), mayor que el de otras pantallas (16 px).
- **Arreglo**: reutilizar `Insignia tono="neutro"`; color de iniciales derivado del tipo (token por tipo); usar un solo `gap`.

#### VIS-29 — BAJA — Documentos: botones de árbol y enlace no siguen hover/seleccionado de la nav
- **Archivo**: `screens/DocumentosProyecto.module.css:28-49`.
- **Actual**: seleccionado = borde `accent` + fondo `sunken` + negrita; sin hover. El enlace-botón (`.enlace`) es texto subrayado en `accent` (7,87:1, pasa), pero sin foco propio.
- **Arreglo**: mismo patrón que la nav (VIS-15) y que el segmentado (VIS-05).

#### VIS-30 — BAJA — `design-system/` y `docs` desalineados con lo entregado
- **Archivos**: `design-system/README.md:20-24`; `components.html:42-44`; `design-system/brand.md:5`.
- **Actual**: el README declara "Revisión 2, aprobada" con pestañas subrayadas e insignias SDD/ODD azules, pero la app las reescribe (VIS-08). `components.html` no incluye los componentes que existen en la app: `Segmentado`, formulario, `Panel`, `Dialogo`, tabla, `Aviso` con icono, estado deshabilitado de pestañas. El mockup aprobado ya mostraba el logo recortado (VIS-02) y nadie lo detectó, lo que indica que la revisión visual no se hizo sobre pantallas reales.
- **Arreglo**: ampliar `components.html` con todos los componentes reales y volver a renderizar las capturas 390/1440; sumar una captura por pantalla en el verify de cada ficha (`mockups/verify/`).

#### VIS-31 — BAJA — Fuentes y tema
- **Archivos**: `styles/fuentes.css:1-17`; `design-system/tokens.css:1-3,6`.
- **Actual**: Inter y JetBrains Mono variables, solo subconjunto latino (cubre ES/EN). Sin `color-scheme` ni modo oscuro (TBD declarado). `font-display: swap` produce un salto de ancho en el pie y en el nav (Consolas → JetBrains Mono, +6 % de ancho).
- **Arreglo**: `size-adjust` en el `@font-face` de la mono o `font-display: optional` para la mono del pie; declarar `color-scheme: light` en `:root` para que controles nativos y scrollbars no mezclen temas con la barra oscura.

---

### Contraste (WCAG 2.2, calculado)

Pares que ya valida `styles/contraste.test.ts` (todos ≥ 4,5:1): se confirman. Pares **no** cubiertos por el test:

| Par | Ratio | Veredicto |
|---|---|---|
| text / bg | 16,29 | pasa |
| text-muted / accent-soft | 5,05 | pasa |
| text-faint / accent-soft | 4,53 | pasa (justo) |
| accent / bg | 7,87 | pasa |
| accent-bright / surface (foco) | 4,55 | pasa (≥3) |
| accent-bright / side-bg (foco en barra) | 3,98 | pasa (≥3) |
| accent-bright / side-selected | **2,97** | **falla 3:1** (VIS-23) |
| accent-bright / accent (foco sobre primario) | **1,89** | **falla**, pero el anillo blanco interno lo salva |
| side-muted / side-bg | 5,77 | pasa |
| side-muted / side-selected | 4,32 | **falla 4,5** (texto del grupo si se selecciona) |
| side-text / side-selected | 7,33 | pasa |
| ok-dot / side-bg | 9,64 | pasa |
| text / warn-dot (chip del logo) | 6,60 | pasa, pero a 5,6 px es ilegible (VIS-02) |
| line / surface (borde de tarjeta, input) | **1,25** | **falla 3:1 en controles** (VIS-13) |
| line-strong / surface | **1,46** | **falla 3:1 en controles** |
| side-selected / side-bg | **1,34** | **falla 3:1** como único indicador (VIS-15) |
| side-raised / side-selected (hover vs actual) | ≈ 1,04 | indistinguibles |
| Botón primario deshabilitado (opacity .5) | 2,61 | exento, pero muy débil |
| Botón secundario deshabilitado | 3,37 | exento |
| ok/okbg, warn/warnbg, danger/dangerbg, info/infobg | 6,0–8,7 | pasan |

### Diferencias concretas contra Figma, por pantalla

(Capturas de 486 px; las medidas son estimaciones.)

- **Shell / barra lateral** (todas): Figma = marca "AS" + nombre y subtítulo (dos líneas), entradas **solo texto** sin íconos en el estado expandido, y un pie con punto verde + "Solo en esta máquina" + una línea mono (dirección/versión). Implementación = íconos delante de cada texto, marca de una sola línea, sin subtítulo, pie de una línea. No hay chip "MVP navegable · datos de ejemplo" en la parte superior del contenido (Figma lo muestra en todas las pantallas). En `p13a` Figma usa un riel de ≈ 44 px; la app no lo ofrece por elección (VIS-03).
- **P1 Proyectos** (`p01b`): contadores (4 tarjetas), tarjetas de proyecto con insignias de color y bandeja "Te necesitan". El filtro "Todas / Mi nombre / Equipo" y el botón "+ Proyecto nuevo" arriba a la derecha. La app no tiene sombras (VIS-18) y el botón de acción principal queda debajo del `h1` en lugar de alineado a la derecha.
- **P2 Agregar proyecto** (`p02`): tres tarjetas de origen con la activa con borde violeta y fondo suave, y una inspección "Qué encontré" en lista con insignias Listo/Revisar. La app resuelve los orígenes con `<button>` de borde 1,25:1 y `box-shadow:1px` (VIS-05/07); la inspección es `dl` plano.
- **P4 Catálogo** (`p04`): filtros como chips separados con la activa violeta y tarjetas con iniciales **de color variable** (azul, verde). La app: segmentado unido con `overflow:hidden` (foco invisible) y todas las iniciales azules.
- **P5/P8 Esta máquina** (`p05`, `p08`): pestañas como chips con borde nítido, tabla de agentes con **botones chicos por fila** ("Desinstalar", "Terminar", "Instalar") y panel lateral "Instalación" con segmentados. La app no tiene botón `sm` ni peligro (VIS-06); en `p08` Figma pone selects con chevron y los "Modelos por fase" en columna derecha con selects alineados; la app deja selects nativos sin estilo en algunas pantallas.
- **P9 Resumen** (`p09`): "Estado en la carpeta" = filas con insignia "Listo/Revisar" y valor mono; "Fundación" = fases con insignias de color. La app: `dl` de dos columnas iguales, valor en negrita y sin insignias (VIS-09). Tarjeta de sesiones: no existe equivalente de la lista con estado.
- **P10 Trabajo** (`p10`): banner "¿Quién eres en este proyecto?" con select y botones Seleccionar/Continuar, fichas con insignia de estado y acción por fila. La app: `Confirmar` sin estilo (`Trabajo.tsx:130`) y fichas en `dl` (`Trabajo.module.css:23-35`) sin insignia.
- **P11 Fundación** (`p11`): lista de fases con casillas, insignias "Obligatoria/Opcional", select de variante y botón por fila; pie con aviso verde y primario "Empezar a trabajar". La app: panel de dos columnas (`FundacionProyecto.module.css:1-8`) con select y `dl`, sin las insignias por fase y sin acento verde en el estado completo.
- **P12 Arneses** (`p12`): tarjetas con iniciales, nombre, ruta mono, insignia de tipo y descripción. La app (`Proyecto.module.css:21-26`): tarjetas en 2 columnas con `h3` + `p` + `details`, sin iniciales ni insignia de tipo (distintas de las del Catálogo).
- **P13 Sesión SDD/ODD** (`p13a`): pestañas de sesión con punto de estado y panel derecho "Acción/Detalles" con progreso, tareas y KPIs. La app: sesiones como `Boton` primario/secundario (VIS-06), terminal de 256 px de alto (VIS-17).
- **P14 Documentos** (`p14`): árbol con conteos, lector con casillas y bloque de código con tema oscuro. La app: árbol con botones sin hover (VIS-29).

### Plan de arreglo sugerido (orden)

1. **Ya mismo (bloquean uso)**: VIS-01 (contenido cortado), VIS-02 (logo), VIS-05 (botón crudo de Trabajo), VIS-07 (foco invisible), VIS-04 (pie).
2. **Sistema**: VIS-11, VIS-12, VIS-13, VIS-06, VIS-10, VIS-08 (h2/h3 globales, formularios, borde de control, variantes de botón, tono neutro, un solo patrón de pestañas).
3. **Shell**: VIS-03, VIS-14, VIS-15, VIS-24 (riel elegible, selector de idioma, indicador de selección).
4. **Pulido**: VIS-09, VIS-16–23 y 25–31.
5. **Evitar regresión**: ampliar `revisarEstilos.ts` (VIS-17), `contraste.test.ts` (VIS-13/15/23) y exigir captura de cada pantalla a 390/768/1440 px en el verify de cada ficha.


---

## Anexo D. Sesiones, terminal y agentes

## Auditoría: Sesiones, Terminal, Chat, Agentes, Arneses y Uso

Alcance: solo lectura sobre el worktree `ui-wt`. Rutas relativas a la raíz del worktree. Los números de línea son los del worktree auditado. Lo que no se pudo comprobar sin ejecutar la app se marca como **(hipótesis)**.

Referencias de diseño: `docs/gui/propuesta.md` (P5, P9, P11, P12, P13, P15) e imágenes `docs/gui/img/p13a.jpg` (composer abajo con Agente / Modelo / Esfuerzo y «Enviar», panel derecho Acción/Detalles, pestañas de sesión con estado), `p11.jpg` (Fundación con casillas, variante, estado y botón «Pedir fase» por fila), `p15.jpg` (barras de uso restante).

Archivos abreviados: `ST` = `web/src/screens/SesionesTerminal.tsx`, `TV` = `web/src/screens/TerminalViewport.tsx`, `STcss` = `web/src/screens/SesionesTerminal.module.css`, `CA` = `web/src/agents/ChatAgente.tsx`, `mgr` = `internal/gui/session/manager.go`.

---

### Resumen

| Sev. | Cantidad |
|---|---|
| Alta | 11 |
| Media | 9 |
| Baja | 4 |

Total: 24 hallazgos (más 3 observaciones de contexto al final).

---

### A. Terminal embebida

#### SES-01 · Terminal sin tema (negra, «linuxera») · Alta
- **Archivo:** `TV:75-80`, `STcss:29-37`.
- **Síntoma:** la terminal se ve negro puro con texto blanco de xterm por defecto, sin relación con la paleta de Claude/Codex ni con los tokens de la GUI.
- **Causa raíz:** `new Terminal({...})` solo recibe `disableStdin`, `fontFamily`, `scrollback` y `cursorBlink`. No hay `theme`, `fontSize`, `lineHeight` ni `letterSpacing`. El CSS `.terminal` pone `background: var(--as-color-side-bg)`, pero xterm 6 pinta su propio fondo en `.xterm-viewport`/`.xterm-screen` (por defecto `#000000`) y lo tapa por completo. Además `padding` está en el contenedor, así que el fit calcula mal el espacio útil (ver SES-04).
- **Esperado:** colores de fondo, texto, cursor, selección y paleta ANSI (16 colores) tomados de los tokens de `design-system/tokens.css`. Para parecerse a Claude/Codex hace falta que respeten `COLORFGBG`/modo claro-oscuro y que el cursor y los colores 256 se vean bien.
- **Arreglo:** definir `theme: {background, foreground, cursor, cursorAccent, selectionBackground, black…brightWhite}` leyendo `getComputedStyle(document.documentElement)` de los tokens `--as-*` al crear la terminal, y reaplicarlo al cambiar el tema claro/oscuro. Fijar `fontSize` 13-14, `lineHeight` ~1.2, `allowTransparency: false`. Mover el padding a un wrapper externo.
- **Decisión de producto:** sí. Hay que decidir la paleta (¿tema fijo oscuro tipo Claude Code o seguir el tema de la GUI?). El proyecto no tiene definidas las variables `--as-term-*` y `--as-font-mono` está marcada `(TBD)` en `design-system/tokens.css:55`.

#### SES-02 · Fuente: `var(--as-font-mono)` pasada como `fontFamily` de xterm · Media **(hipótesis)**
- **Archivo:** `TV:77`.
- **Síntoma:** posible fuente de reemplazo del navegador (serif o proporcional) o glifos desalineados.
- **Causa raíz:** xterm recibe la cadena literal `"var(--as-font-mono)"`. En xterm 6 con renderizador DOM la regla CSS puede resolverla, pero la medición de celda y cualquier renderizador de canvas no resuelven `var()`. Además `JetBrains Mono` no se carga con `@font-face` (solo está en la pila), así que en máquinas sin esa fuente cae a `ui-monospace`/`Consolas`.
- **Esperado:** una pila monoespaciada concreta y medida.
- **Arreglo:** leer el valor con `getComputedStyle(...).getPropertyValue('--as-font-mono')` y pasar la cadena resuelta, o fijar una pila literal. Esperar `document.fonts.ready` antes de `fit()`.
- **Decisión de producto:** sí, junto con la fuente `(TBD)` del sistema de diseño.

#### SES-03 · Pantalla negra al abrir una sesión en modo terminal · Alta
- **Archivos:** `TV:23-103`, `internal/gui/session/manager.go:254`, `ST:197`.
- **Síntoma:** al crear una sesión aparece un recuadro negro vacío, a veces durante varios segundos o sin llegar a dibujar la interfaz del agente.
- **Causas raíz (varias se acumulan):**
  1. **Carrera entre tamaño del PTY y tamaño de xterm.** El proceso se lanza con `startProcess(path, args, directory, 100, 28)` (`mgr:254`) y empieza a dibujar su TUI a 100x28 antes de que exista el xterm. El xterm nace en 80x24 (`TV:75`), se hace `fit()` (`TV:100`) y recién entonces `onResize` manda `/size`. La salida ya generada a 100x28 se escribe en un terminal de otro ancho y la TUI de Claude/Codex (que redibuja con posicionamiento absoluto) queda rota o vacía hasta que el agente reciba SIGWINCH y repinte.
  2. **`fit()` con contenedor de tamaño cero.** `terminal.open` y `fit()` corren en un `useEffect` async tras `import()` dinámico; si el contenedor aún no tiene layout, `proposeDimensions` devuelve `undefined` y no se ajusta nada. El `ResizeObserver` lo corrige después, pero no hay `fit()` tras cargar fuentes.
  3. **Sin `terminal.focus()`** (`TV` no lo llama en ningún lado): el cursor no parpadea ni se ve nada que invite a escribir; Claude/Codex además esperan una respuesta de cursor (`ESC[6n`) y la reciben solo mientras `activo && conectado`.
  4. **Sin estado de «conectando».** Hasta que llega el primer `salida.data`, el componente muestra la caja negra, sin spinner ni texto (`TV:113` solo devuelve el `div`).
  5. **Sondeo cada 120 ms** (`TV:62`), no flujo continuo, sumado a trozos de 16 KiB (`maxChunk`, `mgr:23`): el primer pintado y cada pulsación tienen latencia perceptible.
- **Esperado:** al abrir se ve de inmediato la interfaz del agente (o un indicador de carga) ya al tamaño correcto.
- **Arreglo:** (a) crear el PTY con las dimensiones reales: enviar `columns/rows` en el POST de `abrir` o esperar al primer `/size` antes de lanzar el proceso; (b) mostrar «Conectando con el agente…» hasta el primer byte; (c) `terminal.focus()` al montar y al seleccionar la pestaña; (d) pasar a un canal de empuje (WebSocket/SSE) en lugar de sondear; (e) `fit()` tras `document.fonts.ready` y tras el primer layout (`requestAnimationFrame`).
- **Decisión de producto:** no, salvo (d) que cambia el transporte (governance MEDIO/ALTO por el servidor local).

#### SES-04 · Terminal pequeña · Alta
- **Archivo:** `STcss:32` (`height: calc(var(--as-space-6) * 8)` = 16 rem = 256 px), `STcss:7-10` (`.columnas` 2fr / 1fr), `STcss:34-37` (padding).
- **Síntoma:** unas 14 filas visibles y solo ~2/3 del ancho de la pantalla; una TUI de agente casi no cabe.
- **Causa raíz:** altura fija en rem, independiente de la ventana, dentro de una grilla de dos columnas con un panel lateral estático. El `fit` calcula filas sobre esa altura.
- **Esperado:** la terminal ocupa todo el alto disponible de la vista (viewport menos cabecera y pestañas), con el panel Acción plegable (como `p13a.jpg`).
- **Arreglo:** `height: calc(100dvh - <cabecera>)` o un contenedor flex con `min-height: 0; flex: 1`, panel lateral colapsable y modo «pantalla completa». Mantener un mínimo de 24 filas.
- **Decisión de producto:** parcial: si el panel Acción es colapsable por defecto en modo terminal.

#### SES-05 · Al entrar a una sesión se recarga todo el contenido de arriba abajo · Alta
- **Archivos:** `TV:30` (`let offset = 0`), `TV:111` (efecto con dependencias `[sesion.id, sesion.projectId]`), `ST:197` (`key={sesion.id…}`), `mgr:325-342` (`Output`).
- **Síntoma:** al volver a una sesión (cambiar de pestaña y regresar, o recargar), se ve cómo se vuelve a escribir todo el historial desde la primera línea.
- **Causa raíz:** sí, se reproduce el búfer completo. `TerminalViewport` se desmonta/monta al cambiar de sesión (la `key` cambia), crea un `Terminal` nuevo y pide la salida desde `offset = 0`. El servidor guarda hasta 256 KiB (`maxOutput`) y los entrega en trozos de 16 KiB cada 120 ms, de modo que hay hasta 16 viajes y la pantalla se «escribe» progresivamente.
- **Efectos secundarios graves:**
  - El replay incluye consultas del agente al terminal (DA, estado del cursor, etc.). xterm las vuelve a responder por `onData` y esas respuestas se **escriben en el stdin del proceso en marcha** (`TV:90-99`): teclas fantasma en el prompt del agente.
  - El replay a un ancho distinto del original (ver SES-03) deja el contenido deformado.
  - 256 KiB de secuencias de escape pueden representar mucho más de la pantalla actual y no reproducen el estado real, solo una aproximación.
- **Esperado:** volver a la pestaña muestra el estado actual al instante, sin reescribir ni reenviar respuestas.
- **Arreglo:** (a) no desmontar: mantener un `Terminal` por sesión y ocultar los inactivos con CSS (el estado visible se conserva); o (b) añadir `@xterm/addon-serialize` y guardar el snapshot al salir; o (c) en el servidor, mantener un emulador de pantalla (por ejemplo `vt10x`/`go-vt`) para entregar un snapshot de la pantalla actual en lugar del flujo crudo. Mientras dure el replay, ignorar `onData` (bandera `reproduciendo`) para no reenviar respuestas.
- **Decisión de producto:** no (es un defecto), pero la opción (c) tiene costo técnico alto.

#### SES-06 · Entrada de teclado y datos binarios mal tratados · Media
- **Archivo:** `TV:90-99`.
- **Síntoma:** pegados grandes o teclas con bytes no UTF-8 (selección con ratón en TUIs, `onBinary`) no llegan o llegan mal; secuencias largas de Unicode pueden fallar.
- **Causa raíz:** solo se usa `onData`, no `onBinary`; `btoa(String.fromCharCode(...bloque))` revienta con bloques grandes en algunos motores (límite de argumentos del spread, aquí 4096 es seguro); no se envía modo de pegado entre corchetes.
- **Arreglo:** manejar `onBinary`, cargar `@xterm/addon-clipboard` y `web-links`, `unicode11`.
- **Decisión de producto:** no.

#### SES-07 · Sin teclas/atajos de la app y sin recuperación de foco · Baja
- **Archivo:** `TV:113` (no hay `tabIndex`, `attachCustomKeyEventHandler`, ni `focus`).
- **Síntoma:** al hacer clic fuera de la terminal se pierde el teclado y las teclas de la aplicación (Ctrl+L, Esc) compiten con atajos del navegador.
- **Arreglo:** `terminal.focus()` al seleccionar la pestaña, manejador de eventos para dejar pasar `Ctrl+Tab`/atajos propios.
- **Decisión de producto:** no.

---

### B. Gestión de sesiones (pestañas)

#### SES-08 · No se pueden cerrar sesiones abiertas (falta la X) · Alta
- **Archivo:** `ST:152-158` (tira de pestañas), `ST:202` (único botón «Cerrar terminal»).
- **Síntoma:** las pestañas son botones sin cierre. El único cierre es un botón al pie del panel y solo para la sesión activa.
- **Causa raíz:** `Boton` simple con `aria-pressed`, sin elemento de cierre por pestaña. El diseño (`p13a.jpg`) muestra pestañas con indicador de estado y tamaño compacto; no hay una X dibujada, pero la propuesta pide «Pestañas y nueva sesión» (P13).
- **Esperado:** cada pestaña con una X (accesible, con confirmación si el proceso sigue en marcha).
- **Arreglo:** componente `PestanaSesion` con botón de cierre propio (`aria-label="Cerrar sesión <agente> · n"`), cierre con botón central y atajo.
- **Decisión de producto:** sí: confirmar al cerrar una sesión viva (se mata el proceso).

#### SES-09 · Tras cerrar una sesión, la siguiente solo dice «Sesión anterior» y no se puede cerrar · Alta
- **Archivos:** `ST:135-146` (`cerrar`), `ST:143` (`seleccionar(siguientes[0])`), `ST:202` (`!sesion.archived` oculta el botón), `ST:201`, `mgr:164` (orden por ID aleatorio), `mgr:263` (`Record` siempre), `content.go:237` (`Erase` conserva metadatos).
- **Síntoma:** al cerrar la sesión activa, la selección salta a otra que muestra el texto «Sesión anterior», sin salida útil ni botón de cierre. Las sesiones cerradas vuelven a aparecer como «anteriores» y se acumulan.
- **Causa raíz (cadena):**
  1. `m.store.Record(info)` guarda un registro `.json` al iniciar **toda** sesión, con o sin captura de contenido (`mgr:263`).
  2. `Stop` (`mgr:379`) borra la sesión viva pero **no el registro**; `List` (`mgr:157-163`) lo devuelve como `archived: true`.
  3. `List` ordena por ID aleatorio (`mgr:164`), no por fecha: el orden de pestañas cambia entre recargas y `siguientes[0]` es casi siempre una sesión archivada cualquiera.
  4. El botón de cierre se oculta con `{!sesion.archived && ...}` (`ST:202`) y no existe endpoint para borrar un registro individual. «Borrar copia del contenido» (`Erase`) elimina solo `.tty` y retiene los `.json` (comentario en `content.go:236`).
  5. La etiqueta de pestaña es `agentName · índice` (`ST:155-157`) y el índice se recalcula, así que no se puede reconocer cuál es cuál.
- **Esperado:** una sesión archivada se puede abrir (solo lectura), ocultar y eliminar; las cerradas por el usuario no reaparecen como «anteriores» salvo que haya captura guardada.
- **Arreglo:** (a) `Stop` debe eliminar el registro cuando no hay captura (o marcarlo `dismissed`); (b) añadir `POST /sessions/forget`; (c) ordenar por fecha de inicio (añadir `startedAt` al registro); (d) separar «Activas» de «Historial» en la UI y poner X también en las archivadas; (e) tras cerrar, seleccionar la vecina inmediata, no `[0]`; (f) nombre de pestaña estable (agente + rama o ficha).
- **Decisión de producto:** sí: ¿se conserva el historial por defecto? ¿cuánto? ¿se puede ocultar o solo borrar?

#### SES-10 · Estados de pestaña del diseño no implementados · Media
- **Archivo:** `ST:152-158`.
- **Síntoma:** solo hay un botón primario/secundario. El diseño (`p13a.jpg` y la sección «Estados que muestran las pestañas») prevé iniciando, activa, cerrada, conexión caída, captura parcial, agente y ficha.
- **Causa raíz:** el estado vive en avisos dentro del panel de la sesión seleccionada (`desconectada`, `incompleta`, `ST:196-199`), no por pestaña; una sesión en segundo plano que murió no se nota.
- **Arreglo:** punto de color por pestaña alimentado por un sondeo liviano de `/sessions` (o evento push) y etiqueta con ficha/rama.
- **Decisión de producto:** no (ya está en el diseño).

#### SES-11 · Cambiar de pestaña desde el chat mata el chat · Alta
- **Archivos:** `ST:154` (`setChat(undefined)` en cada clic de pestaña), `CA:131-135` (cleanup del efecto: `/close`).
- **Síntoma:** si hay un chat con contexto y se hace clic en una pestaña de terminal, el chat se destruye junto con la conversación (los eventos están solo en estado local, `CA:91`).
- **Causa raíz:** el chat no es una sesión de la lista: es un estado único (`chat`) que se desmonta al cambiar; ese desmontaje llama a `/api/v1/chat/close`. El botón «Nueva sesión» queda deshabilitado mientras hay chat (`ST:157`), así que solo puede existir **un** chat y no aparece en la tira de pestañas.
- **Esperado:** el chat es una sesión más (pestaña), con varias en paralelo y con historial recuperable.
- **Arreglo:** unificar `lista` y `chats` bajo un mismo modelo `Sesion {tipo: 'terminal'|'chat'}` en `GET /sessions`; mantener montados los chats ocultos; no cerrar en el desmontaje sino por acción explícita.
- **Decisión de producto:** sí (alcance del Hito C).

#### SES-12 · «Modo de trabajo» SDD/ODD elegido a mano en el formulario · Media
- **Archivos:** `ST:177-179` (select), `ST:53`-estado `modo`, `internal/gui/session/manager.go` (`modeAllowed`), `ST:206-215` (panel Acción), `ST:104-105` (en chat no se envía).
- **Síntoma:** el formulario de nueva sesión pide «Modo de trabajo» SDD/ODD como dato libre, con valor por defecto SDD.
- **Causa raíz:** el modo se trata como preferencia de sesión, pero es un atributo de la **ficha** (campo `Modo` en `CHANGES.md`, y lo decide la skill `active-delivery`). El backend solo valida que sea `SDD`/`ODD` y lo reenvía a la UI; no hay ningún efecto real: el panel «Acción» muestra textos fijos («Vinculá un change…», «Revisá los criterios…», `ST:212-214`). En el chat el modo ni siquiera se envía (`abrir` no lo pasa a `chat/start`, `ST:106`).
- **Esperado (propuesta, P13 y F5):** el modo sale de la ficha o del flujo `active-delivery` (que ya acuerda ODD/SDD con la persona); una sesión sin ficha no presenta el selector; el panel SDD nunca aparece en una ficha ODD.
- **Arreglo:** quitar el select; crear la sesión desde una ficha de «Trabajo» (hoy `Trabajo.tsx:112-119` solo la lista, sin botón «Abrir sesión»); derivar `mode` leyendo la ficha (`delivery.py`) y mostrarlo como dato, no como control. Para sesiones sin ficha, ofrecer «Sesión libre» sin modo.
- **Decisión de producto:** sí.

#### SES-13 · Panel «Acción» con contenido estático, sin fuente · Media
- **Archivo:** `ST:206-215`.
- **Síntoma:** muestra «Modo: SDD» y una frase fija, sin progreso del change, sin tareas, sin fase ni etiqueta de governance.
- **Causa raíz:** falta el proveedor (`openspec status --json`, ficha). Incumple la regla de AGENTS.md §5 «Ningún dato se muestra sin una fuente real».
- **Arreglo:** o conectar el proveedor o ocultar el panel hasta que exista.
- **Decisión de producto:** sí (prioridad frente a F6).

#### SES-14 · Un solo directorio / carpeta compartida: el error se pierde · Baja
- **Archivos:** `ST:122-132` y `internal/gui/providers/foundation.go:232` (`StartWithPrompt` siempre `DirectoryCurrent`, `allowShared=false`).
- **Síntoma:** al pedir una fase de Fundación con otra sesión viva en la misma carpeta, el servidor responde 409 `shared_directory` y la UI solo dice «No se pudo cargar la fundación o comenzar el pedido».
- **Causa raíz:** el flujo de Fundación no maneja `ErrCarpetaCompartida` ni ofrece worktree aislado.
- **Arreglo:** replicar el diálogo de `SeleccionCarpeta` (o forzar `isolated` cuando haya cambios).
- **Decisión de producto:** no.

---

### C. Chat

#### SES-15 · El chat no se parece al Figma; el input se expande y los tamaños son grandes · Alta
- **Archivos:** `CA:168-172` (formulario), `CA:156-195` (layout), `web/src/agents/ChatAgente.module.css:235-240`, `:211-217`.
- **Síntoma:** un `<textarea rows={3}>` con etiqueta «Mensaje» y el botón debajo; el navegador deja arrastrar la esquina. Mensajes en tarjetas grandes con `<strong>` y un `<p>`. Panel derecho con datos técnicos.
- **Causa raíz:**
  1. `textarea` sin `resize: none`: el navegador ofrece el control de redimensionado y la caja crece a mano. El diseño (`p13a.jpg`) pide un input de una línea («Pedile algo al agente…») que crece, como máximo, por contenido, con Enter para enviar.
  2. No existe el composer del diseño: faltan Agente, **Modelo del subproceso** y **Esfuerzo** (Bajo, Medio, Alto, Muy alto, Máx), el contador de contexto y la fila de ayuda.
  3. La conversación es un `div` con `max-height: 32rem`, sin autoscroll al último mensaje, sin formato Markdown, sin bloques de código ni diffs, sin distinción de herramientas, sin avatar ni hora. Solo se muestran `user.message` y `assistant.completed` (`CA:90`); se descartan eventos intermedios (herramientas, pensamiento, pasos) y no hay streaming de texto.
  4. Tamaños de texto, relleno y gaps usan los mismos tokens de las pantallas administrativas (`--as-space-3/4`), lo que da cajas holgadas frente al diseño denso.
  5. El panel derecho muestra proveedor, modelo y protocolo como lista, no las pestañas Acción/Detalles del diseño; los avisos de «sin herramientas de escritura» ocupan mucho.
- **Esperado:** composer compacto y fijo al pie, mensajes de ancho acotado, tipografía 13-14 px, panel con pestañas.
- **Arreglo:** reescribir `ChatAgente` en componentes (`ListaMensajes`, `Composer`, `PanelLateral`), `textarea` con `rows={1}`, `resize: none`, autoajuste con tope (p. ej. 6 líneas), Enter envía y Shift+Enter nueva línea, selector de modelo/esfuerzo cuando el driver lo declare (`Capabilities.Effort`, `driver.go:41`), `scrollIntoView` al llegar eventos, Markdown seguro.
- **Decisión de producto:** sí (qué controles del composer entran en F6 y cuáles no).

#### SES-16 · El chat Claude arranca sin skills, hooks ni MCP · Media
- **Archivo:** `internal/gui/drivers/claude/claude.go:62-70`.
- **Síntoma:** en el chat no funcionan `/opsx:*`, `/sdd-orchestrator`, Engram ni las skills del proyecto; el botón «Comandos OPSX» del diseño no tendría efecto.
- **Causa raíz:** el driver lanza `claude --print` con `--setting-sources ""`, `--disable-slash-commands`, `--strict-mcp-config --mcp-config {"mcpServers":{}}` y `"disableAllHooks":true`, además de `--tools ""` (solo lectura) o `Edit,Write` con permiso. Es una decisión de seguridad deliberada, pero anula el flujo SDD/OPSX en el chat.
- **Esperado:** documentar la limitación en la UI o permitir un perfil «con skills» tras verificación.
- **Decisión de producto:** sí (es una tensión entre seguridad y utilidad; governance ALTO).

#### SES-17 · Codex: no se puede elegir modelo ni en configuración ni en el chat · Alta
- **Archivos:** `internal/gui/preferences/preferences.go:46-51` (`Models` devuelve solo alias de Claude), `web/src/screens/ConfiguracionGUI.tsx:77-84` (select deshabilitado si no hay modelos y texto «Esta interfaz no permite ajustar el modelo…»), `internal/gui/drivers/codex/driver.go:239-241` (`thread/start` sin `model`), `internal/gui/drivers/codex/driver.go:229-250` (el modelo es solo lectura: `started.Model`), `mgr:251-253` (`--model` solo si hay preferencia).
- **Síntoma:** para Codex la lista de modelos es vacía; el campo queda inactivo con el aviso de que no se puede.
- **Causa raíz:** `preferences.Models(agent)` está cableada a `claude` (`if agent == "claude"`); no hay fuente de modelos de Codex. El driver de chat de Codex tampoco acepta `StartWithModel` (no implementa la interfaz que `chat.go:112-116` busca), así que aun con la preferencia guardada no se aplicaría. En terminal, además, `start()` solo inyecta `--model` si `len(args)==0` (se ignora en sesiones de Fundación).
- **Esperado:** elegir modelo (y esfuerzo) por agente, incluido Codex y OpenCode, desde una fuente real.
- **Arreglo:** (a) obtener la lista en caliente: `codex app-server` expone listado de modelos (verificar el nombre exacto del método, **hipótesis** `model/list`) y `opencode models`; (b) cachearla con caducidad; (c) `thread/start` con `"model"` y `"effort"`; (d) `codex --model <id>` en terminal; (e) validar contra la lista dinámica en lugar de `slices.Contains` estático.
- **Decisión de producto:** sí: ¿lista cerrada mantenida por Active Stack o consultada en vivo a cada CLI?

#### SES-18 · El chat no persiste ni recupera conversación · Media
- **Archivo:** `CA:78-136`, `CA:91` (`slice(-128)`).
- **Síntoma:** recargar la página pierde la conversación; solo se guardan los últimos 128 eventos en memoria de React.
- **Causa raíz:** el efecto crea siempre una sesión nueva (`/start`) y el cleanup la cierra; no hay reanudación por cursor, aunque la propuesta pide «Reconexión sin pérdidas… secuencia y cursor».
- **Decisión de producto:** sí (alcance F6).

---

### D. Agentes y arneses

#### SES-19 · Los arneses no muestran versión (ni instalada, ni última) · Media
- **Archivos:** `web/src/harnesses/Proyecto.tsx:9-15` (el tipo `Arnés` no tiene versión) y `:63-75`, `internal/gui/providers/project_summary.go:63-70` (`ProjectHarness` sin versión), `internal/gui/providers/catalog.go:20-34`, `internal/model/harness.go:132-150` (el catálogo no tiene campo de versión), `internal/update/state.go` (estado de instalación sin versión por arnés).
- **Síntoma:** las tarjetas muestran nombre y descripción, nada más. Tampoco aparece la versión de cada programa agente en `Maquina.tsx:40-61` (la propuesta P5 la pide: «Programa instalado y versión»).
- **Causa raíz:** no existe el dato: el catálogo YAML no declara versión, `installation.json` no la registra por arnés y `machine.go` solo hace `exec.LookPath` (sin `--version`).
- **Esperado a futuro:** mostrar «instalada» y «última»; en rojo si está desactualizada.
- **Arreglo propuesto:**
  1. Modelo: `version`/`source_ref` en cada `Harness` del catálogo (skills: hash o tag del `Source`; MCP: versión fijada como `@playwright/mcp@0.0.83`; externos: `--version`) y registrar la versión instalada en el estado.
  2. Backend: `latest` desde `internal/update/release.go` (ya hay chequeo de releases) con caché y modo sin conexión («no disponible»).
  3. UI: insignia con la versión y estado `ok / desactualizada (rojo) / desconocida`, con texto además del color (accesibilidad) y acción «Actualizar» que reutiliza `update`.
- **Decisión de producto:** sí: qué es «versión» de un arnés que es un archivo de configuración (¿hash del paquete, versión del binario de Active Stack, versión del skill?) y con qué frecuencia se consulta la red.

#### SES-20 · Configuración de la máquina: solo Claude tiene modelos por fase · Media
- **Archivos:** `web/src/screens/ModelosFase.tsx` (líneas 217-376 del volcado: aliases de Claude, texto `other`), `internal/harness/config/model_assignments.go:57-66`.
- **Síntoma:** «El ajuste por fase no está disponible para los demás agentes».
- **Causa raíz:** la tabla de delegación solo se escribe para Claude (propuesta P8: «la entrega nativa de Codex omite la tabla»).
- **Decisión de producto:** sí (aceptado como limitación; falta decidir si Codex tendrá equivalente).

#### SES-21 · Programas agentes sin detalle y sin acciones · Baja
- **Archivo:** `web/src/screens/Maquina.tsx:49-60`.
- **Síntoma:** tabla con tres insignias, sin versión, sin acción «Iniciar sesión», sin «Probar», sin enlace a la guía oficial (el diseño P5 incluye acciones y panel de modo/permisos).
- **Decisión de producto:** no (ya diseñado).

---

### E. Uso

#### SES-22 · `/api/v1/usage` sin definir: sin fuente para terminal ni para Claude · Alta
- **Archivos:** `internal/gui/session/usage_http.go:15-79`, `internal/gui/session/chat.go:128,186` (único punto que alimenta `consumption.Observe`), `internal/consumption/usage.go:61-83` (`cost`), `web/src/screens/UsoAgentes.tsx:69-216`.
- **Síntoma:** la pantalla de Uso casi siempre dice «No disponible». Con sesiones en terminal (el modo principal) no aparece nada.
- **Causa raíz:**
  1. **Solo el chat observa uso.** Las sesiones en terminal nunca llaman a `consumption.Observe`; el flujo de terminal no tiene ningún canal para tokens.
  2. **El almacén es memoria** (`consumption.Store`, `maxSessions = 128`): se pierde al reiniciar el servidor.
  3. **Costo hardcodeado para un único modelo** (`u.Model != "gpt-6.2-sol"`, tarifas fijas en `usage.go:61-83`, fecha `2026-12-01`): para cualquier otro modelo `equivalent` es `nil`.
  4. **Cupo solo Codex** (`QuotaProvider`); Claude figura «No prometer» hasta tener autorización de Anthropic (propuesta P15). OpenCode depende del proveedor.
  5. La captura de uso para evidencia de entrega (`usage.py`) tiene un formulario de PR/JSON manual (`UsoAgentes.tsx:185-214`) pero no se genera desde datos reales.
- **Opciones evaluadas para tener una fuente (necesitan decisión):**
  - **A. AgentAPI (supervisor del proceso del agente):** envolver el CLI en un puente que expone mensajes y estado por HTTP. Pros: independiente del agente, sirve también para chat, resuelve SES-03/05 de paso. Contras: dependencia externa nueva (binario de terceros que hay que distribuir, versionar y verificar), el agente corre bajo un adaptador y el flujo de credenciales debe seguir dentro del agente oficial; no entrega tokens por sí mismo salvo que el CLI los imprima.
  - **B. Hook `Stop` del agente (Claude Code, y su equivalente en Codex):** un hook que, al terminar cada turno, lee el transcript local (`~/.claude/projects/**.jsonl`, `~/.codex/sessions`) y reporta tokens por modelo al servidor local. Pros: usa el binario oficial sin tocar su ejecución, funciona con terminal, da tokens reales, ya existe `memory hook` como precedente. Contras: hay que inyectar el hook en la config del usuario (governance ALTO: `backup` + `filemerge` con marcadores), es específico de cada agente, dependen del formato del transcript (no contractual) y de hooks habilitados (el chat los desactiva con `disableAllHooks`).
  - **Recomendación del auditor:** B para Claude (terminal) y `app-server` para Codex ya existente; AgentAPI solo si se decide también migrar el transporte de la terminal (SES-03/05). No se debe guardar contenido, solo contadores.
- **Esperado:** pantalla con tarjetas por agente y barras (`p15.jpg`) alimentadas desde una fuente persistida; «No disponible» cuando falte.
- **Arreglo:** persistir en `~/.active-stack/gui/usage/` (JSONL de solo agregado, sin contenido), tarifas en un archivo de datos fechado y versionado (no en código), endpoint de ingestión autenticado para el hook, y unificar con la evidencia de `usage.py`.
- **Decisión de producto:** sí (opción A vs B, ver arriba, y tratamiento del cupo de Claude bajo los términos de Anthropic).

#### SES-23 · La pantalla de Uso mezcla ideas y no sigue el diseño · Baja
- **Archivo:** `web/src/screens/UsoAgentes.tsx:147-215`.
- **Síntoma:** lista de pares dt/dd y un formulario de evidencia, sin las tarjetas de «Uso restante por agente» de `p15.jpg`.
- **Causa raíz:** el diseño es «solo referencia, falta diseñarla» (propuesta P15). El componente se construyó para el contrato de evidencia, no para la imagen.
- **Decisión de producto:** sí (diseñar P15).

---

### F. Fundación

#### SES-24 · Fundación no muestra la carpeta ni deja revisar el pedido de cada fase · Alta
- **Archivos:** `web/src/screens/FundacionProyecto.tsx:9-18` (el tipo `Fase` declara `purpose`, `requirements`, `variants`, `required`, `skill`, pero **no se renderizan**), `:156-179` (listado y selector global), `:125-145` (`pedir`), `:180-191` (diálogo con una sola frase), `internal/gui/providers/foundation.go:187-240` (`foundationPrompt` y `Request`), `internal/gui/providers/foundation.go:40-46` (`FoundationView` sin carpeta).
- **Síntoma:** la pantalla es una lista de nombre + estado más un panel con dos select (fase y agente) y un botón «Revisar pedido». No muestra: la carpeta del proyecto, el agente por defecto, la variante, qué es obligatoria, qué produce cada fase ni su propósito. Tras confirmar, salta a `#/sesiones` sin volver (`:134`).
- **Causa raíz:**
  1. La vista `FoundationView` no incluye la ruta ni el nombre del proyecto (solo `phases`, `agents`, `step`, `version`); la UI no consulta `GET /projects` para el nombre completo.
  2. El diseño (`p11.jpg`) tiene una fila por fase con casilla, variante, estado y un botón «Pedir fase» **por fila**. Aquí hay un selector único, y la revisión del pedido es una frase de comando, no el texto que el agente recibirá ni el alcance.
  3. El «pedido» es solo `"/active-orchestrator <acción>"` (`foundationPrompt`, `:200-210`); la persona no puede ajustarlo ni ver variantes. Las fases sin `action` (roadmap) no pueden pedirse ni revisarse.
  4. La sesión se abre siempre en la carpeta actual y no aísla (SES-14).
  5. El diálogo no muestra el agente elegido ni el modo de instalación.
- **Esperado:** encabezado con nombre y ruta del proyecto; una fila por fase con propósito, requisitos, variante, estado y «Revisar pedido» que abre el texto exacto, el agente, la carpeta y la rama antes de lanzar; botón de «Abrir carpeta» y de copiar el pedido.
- **Arreglo:** agregar `projectName`, `path` y `branch` a `FoundationView`; renderizar los campos que el contrato ya trae; botón por fila; diálogo con el prompt completo, agente y carpeta; manejar el error 409 de carpeta compartida.
- **Decisión de producto:** sí: ¿se permite editar el pedido antes de lanzar? ¿variantes elegibles en la GUI (el diseño las muestra)? ¿qué hacer con las fases coordinadas (roadmap)?

---

### Observaciones de contexto (no son hallazgos independientes)

1. **Trabajo ↔ Sesiones desconectados** (`web/src/screens/Trabajo.tsx:112-119`): la propuesta F5 dice «abrir una sesión desde una ficha»; hoy no hay botón. Es la raíz de SES-12.
2. **Objetivo de proyecto → chat solo para Claude** (`ST:276-282`): `setUsarChat(agenteObjetivo.id === "claude")`. Código atado al nombre del agente, contra la regla de AGENTS.md §5 «Las pantallas no preguntan por nombres de agente».
3. **Duplicación del chat y la terminal** en `ST` (formulario, selección y cierre mezclados en un componente de 220 líneas) y estado repetido (`chat`, `usarChat`, `mostrando`): conviene extraer `useSesiones()` antes de implementar SES-08/09/11.

---

### Prioridad sugerida

1. SES-05 + SES-03 (replay y tamaño inicial: el mismo cambio de arquitectura, sin eso la terminal no es usable).
2. SES-09 + SES-08 (historial y cierre de sesiones).
3. SES-01 + SES-04 (tema y tamaño).
4. SES-15 (composer del chat), SES-11 (chat como sesión).
5. SES-12 (modo desde la ficha) con SES-24 (Fundación) y SES-22 (Uso, tras decidir fuente).

Sin cambios de código ni build, como se pidió.
