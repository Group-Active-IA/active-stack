# Informe unificado de la interfaz visual de Active Stack

> **Nota visible: ya no faltan fuentes. Se leyeron las cinco: Juan Cruz, Matías, Gianfranco, Giuliano y Emiliano.** Giuliano y Emiliano se leyeron desde archivos HTML exportados de sus artefactos, **sin sus imágenes** (11 y 20 imágenes incrustadas, que no se transcribieron). Esta versión (v2) reemplaza al v1, que cubría tres fuentes, y conserva todo su contenido salvo lo que una fuente nueva corrige: cada corrección se señala en la sección 4 (tabla «Correcciones respecto del v1»). La coincidencia máxima ahora es 5/5.

## Fuentes y alcance

Commit auditado por las cinco fuentes: `50998b6` (rama `main-UI`). Los textos completos de los cinco informes se anexan aparte; este documento no los reproduce.

| Fuente | Autor | Archivo | Qué contiene | Método y límites declarados |
|---|---|---|---|---|
| Juan Cruz | Juan Cruz Robledo (con 4 subagentes) | `docs/gui/auditoria-ui-2026-12-02.md` | 74 hallazgos: 19 NAV, 24 SES, 31 VIS. Diagnóstico, decisiones D-1 a D-11, orden de implementación y propuesta de enfoque | **No se levantó la app ni se hizo build** (`web/dist` vacío): todo sale de leer código y documentación. SES-02 es hipótesis. La guía se leyó vía resúmenes de WebFetch. Las medidas de Figma son aproximadas: se compararon contra las capturas de `docs/gui/img` (486 px de ancho), no contra el archivo Figma |
| Matías | Matías (Google Doc «Active Stack GUI — Auditoría QA y tickets») | `informe-matias.md` | 23 hallazgos M-01 a M-23 (= QA-01 a QA-22; M-05 es QA-04b) con ticket cada uno, prioridades P1/P2/P3 | **Sí ejecutó la app** (macOS, Chrome con Playwright, 1440×900 y una pasada a 390×844, HOME temporal, repo de prueba `Proyecto-QA`, Codex desechable). El binario local tenía `vcs.modified=true`. Figma (marco 57:625 «Fusión») inspeccionado desde Chrome tras alcanzar el límite del plan del MCP. Límites: sin chat autenticado con mensajes reales, sin filas pobladas, Windows sin probar, historiales largos sin medir. Las figuras e imágenes del documento no se pudieron leer, solo el texto |
| Gianfranco | Gianfranco (Google Doc «Informe de mejoras de la interfaz») | `informe-gianfranco.md` | 62 ítems G-01 a G-62 (numeración asignada al leer): problemas, diferencias con Figma, 15 fichas propuestas, decisiones y dudas | **Sí levantó el panel en local** (14 rutas sin errores de consola) y capturó a 1440×900 Resumen, Trabajo, Fundación, Arneses, Catálogo, Agentes, Actualizaciones, Backups, Configuración y Sesiones, con un proyecto descartable sin fundación ni modo equipo. **No verificó** Proyectos, Agregar proyecto, Proyecto nuevo v2, Documentos, Operaciones ni Uso. Los puntos que vienen de observaciones del equipo no se reprodujeron: pantalla negra de la terminal, recarga al volver, «Sesión anterior», chat que se sale del recuadro. Imágenes no legibles |
| Giuliano | Giuliano (artefacto «Discrepancias GUI vs Figma + bugs de estado», leído desde HTML exportado) | `informe-giuliano.md` | 11 ítems: sección 0 (bug de contexto de proyecto fantasma, con subcasos a y b), 0b (solo 2 de 6 pantallas dicen de qué proyecto se trata), y secciones 1 a 6 (Proyectos, Sesiones SDD chat, Sesiones terminal, CSP que bloquea xterm.js, estados vacíos inconsistentes, favicon 401 y 404) más el contexto del roadmap | **Sí ejecutó la app** y verificó programáticamente (seleccionó proyecto, fue a Sesiones, volvió a Proyectos y navegó directo a `#/sesiones`); contó errores de consola por sesión (20 a 37 idénticos). Compara contra el Figma «Interfaz Active Stack», sección «Fusión – Active Stack UI» (nodos 57:764 y 57:706). Plataforma no declarada. Límites: **no se transcribieron sus 11 imágenes**; no da severidad más que «bug confirmado» o «nit» |
| Emiliano | Emiliano (artefacto «Prueba de la interfaz Active Stack», https://claude.ai/artifact/3bVFCY3fPMDXfKWncfENMd, leído desde HTML exportado) | `informe-emiliano.md` | 17 pantallas y vistas recorridas; 4 bloqueantes (E-B1 a E-B4), 12 importantes (E-M1 a E-M12), 7 menores (E-m1 a E-m7); prueba botón por botón; tabla «Figma contra la interfaz»; contraste punto por punto con los 8 bloques del documento MEJORAS; los 5 puntos de «Por qué no salió como el Figma»; 8 propuestas probadas o documentadas (P1 a P8); orden de arreglo. Cada hallazgo indica la causa en el código (archivo y línea) | **Sí ejecutó la app en Windows 11** con datos reales de esa máquina y agentes reales (Claude Code 2.1.319, Codex CLI 0.167.1, OpenCode 1.18.34), en un panel aparte (puerto 7421); 134 de 134 pruebas de la web pasan. Es la primera prueba en Windows. Figma revisado desde el navegador (límite del plan gratuito del conector). **No se probó:** «Aplicar plan», «Restaurar respaldo», «Crear carpeta nueva», «Clonar», mandar mensajes a Claude o Codex ni aprobar cambios, sesiones con worktree y «Guardar copia del contenido», OpenCode y Antigravity en sesión. P5 y P7 están respaldadas por documentación, sin prueba en vivo. **No se transcribieron sus 20 imágenes** |

Diferencia de base de comparación que conviene tener presente: Juan Cruz compara contra las capturas de la propuesta (`docs/gui/img/p01`…`p15`), mientras que Matías y Gianfranco comparan contra el archivo Figma «Interfaz Active Stack / Fusión» a 1440 px. Por eso Juan Cruz habla de «p09», «p13a» y Matías y Gianfranco de marcos 57-xxx, «Sesiones v2» y «Proyecto nuevo v2». Giuliano compara contra el Figma «Fusión» (nodos 57:764 barra global y 57:706 barra de proyecto); Emiliano contra el Figma (zona «Fusión» a la derecha, nodo 13-19 para Uso, y la zona de referencias de otras apps con notas del equipo a la izquierda) y contra el documento «MEJORAS». **Plataformas:** Matías macOS, Emiliano Windows 11, el resto sin declarar o sin ejecutar la app (Juan Cruz).

**Convención de IDs.** `NAV-xx`, `SES-xx`, `VIS-xx`: Juan Cruz. `M-xx`: Matías (con su `QA-xx` entre paréntesis cuando ayuda; `M-nn` = `QA-(nn)` salvo `M-05` = `QA-04b`, y de `M-06` en adelante `M-nn` = `QA-(nn−1)`). `G-xx`: Gianfranco (G-01 a G-20 problemas; G-21 a G-39 comparación con Figma; G-40 a G-54 = fichas 1 a 15; G-55 a G-60 decisiones; G-61 y G-62 dudas). `D-1` a `D-11`: decisiones de Juan Cruz. `Gi-xx`: Giuliano: `Gi-0` agrupa la sección 0 (bug de contexto fantasma), con `Gi-0a` (app recién abierta, sin proyecto elegido) y `Gi-0b` (después de visitar un proyecto y volver a la lista); `Gi-0c` es la sección 0b del documento (solo 2 de 6 pantallas de proyecto muestran qué proyecto es); `Gi-1` a `Gi-6` son las secciones numeradas 1 a 6 (Proyectos, Sesiones SDD chat, Sesiones terminal, CSP y xterm.js, estados vacíos, favicon) y `Gi-7` es el contexto de roadmap. `E-xx`: Emiliano: `E-B1` a `E-B4` bloqueantes, `E-M1` a `E-M12` importantes, `E-m1` a `E-m7` menores (la mayúscula o minúscula distingue `E-M1` de `E-m1`), `E-P1` a `E-P8` propuestas, `E-C1` a `E-C5` los cinco puntos de «Por qué no salió como el Figma», `E-MEJ1` a `E-MEJ8` el contraste con los ocho bloques del documento MEJORAS (la sección «Fundación (fuera de los bloques)» de ese contraste se cubre con `E-M7`) y `E-F` la tabla «Figma contra la interfaz» junto con las notas de la zona de referencias del Figma (una sola fila de matriz).

**Escala de severidad unificada** (convención de este documento, no una medición nueva): Crítica = NAV «Bloqueante» o VIS «CRÍTICA»; Alta = NAV «Mayor», VIS «ALTA», SES «Alta» o Matías P1; Media = NAV «Menor», VIS «MEDIA», SES «Media» o Matías P2; Baja = VIS «BAJA», SES «Baja» o Matías P3. Gianfranco no asigna severidad (solo gobernanza por ficha: BAJO, MEDIO o ALTO). Cuando las fuentes difieren se anota la más alta con el detalle en la columna de notas. «(TBD)» = ninguna fuente da severidad. **Ampliación v2.** Emiliano: Bloqueante = Crítica, Importante = Alta, Menor = Media (salvo `E-m6`, que él mismo llama «lo esperable en una compilación local»: Baja). Giuliano: «bug confirmado» (`Gi-0`, `Gi-0a`, `Gi-0b`, `Gi-0c`, `Gi-4`) = Alta; `Gi-1`, `Gi-2` y `Gi-3` son brechas con el Figma (Alta si falta una función central); «nit» (`Gi-5`, `Gi-6`) = Baja; `Gi-7` sin severidad. Las propuestas `E-P` y los puntos de proceso `E-C` no son defectos: heredan la severidad del problema que atienden. Cuando una fuente nueva eleva un problema, la fila toma la severidad más alta y lo anota.

---

## 1. Resumen ejecutivo

1. **Consenso hasta 5/5.** Las cinco fuentes coinciden en que la interfaz no sigue el diseño. Coinciden las cinco (5/5) en tres problemas: la identidad del proyecto no se ve (nombre y carpeta, sobre todo en Fundación: NAV-05, M-04, G-04 y G-06, Gi-0c, E-M1 y E-M7), la terminal sale negra y «linuxera» (SES-01, M-15 en parte, G-11, Gi-4, E-B1) y la pantalla Sesiones queda lejos del diseño (SES-10 y SES-13, M-02, G-14 y G-44, Gi-2 y Gi-3, E-B3). Coinciden cuatro (4/5) en: barras global y de proyecto, barra lateral que no se contrae a íconos, selector de carpetas atado al HOME, lista de Proyectos pobre, recarga del historial al volver a una sesión, terminal chica, aspecto del chat, «Modo de trabajo» SDD/ODD mal ubicado en el alta de sesión, Codex sin elección de modelo, arneses sin versión, acciones de Agentes fuera de la fila, «No disponible» sin causa y Fundación sin información por fase.
2. **Los seis problemas que ya coincidían en las tres fuentes originales siguen en pie** (identidad del proyecto, barra que no se contrae, selector atado al HOME, «Modo de trabajo», Codex sin modelo, arneses sin versión) y ahora suman a Emiliano en los seis (y a Giuliano en la identidad del proyecto).
3. **Causa raíz de la terminal negra y las líneas encimadas (nueva en el v2).** Emiliano la encuentra en el código y Giuliano la observa en la consola: `internal/gui/server/controls.go:12` define la política CSP `default-src 'self'` sin `style-src`, y eso bloquea los estilos inline que xterm.js inyecta para medir celdas y colores (191 errores acumulados en la prueba de Emiliano, 20 a 37 idénticos por sesión nueva en la de Giuliano). Además `web/src/screens/TerminalViewport.tsx:75` crea la terminal sin `theme` (de ahí el negro) y con `fontFamily: "var(--as-font-mono)"`. Con solo corregir la CSP desde el navegador, los errores pasaron de 191 a 0 y Claude Code se vio con sus colores y columnas alineadas. Esto **resuelve en lo esencial la hipótesis SES-02/SES-03** de Juan Cruz (la fuente por variable CSS queda como factor a aislar, TBD; la carrera PTY/xterm de SES-03 deja de ser necesaria para explicar lo visto) y explica por qué Matías no lo reprodujo (macOS, prompt simple). Es un cambio chico, probado, y desbloquea los bloques 1 y 5 de MEJORAS; la CSP es **governance ALTO: proponer y esperar revisión**.
4. **Lo que aporta Juan Cruz y los otros no vieron:** la causa de fondo en el código del proyecto activo (id en `sessionStorage` sin validar, NAV-02/04), el ciclo de vida de sesiones (archivos nunca borrados, SES-09), el chat que muere al cambiar de pestaña (SES-11), la lista completa del sistema visual y de contraste (VIS-01 a VIS-31), i18n (NAV-17) y el diagnóstico de `/api/usage` con sus dos opciones (SES-22). Es el único informe con ubicación en archivos y líneas **hasta la llegada de Emiliano**, que también las da.
5. **Lo que aporta Matías:** probó con la app y datos reales en macOS: confirmó con evidencia de red que el historial vuelve a pedir `offset=0` (M-17), encontró que el botón Atrás restaura la ruta pero muestra otro proyecto (M-20, P1), el 409 de `/api/v1/chat/start` en Codex (M-07, P1; Emiliano da ahora la causa probable, E-B4), la pérdida de la consigna al elegir ejemplos (M-21), la cabecera móvil que ocupa el 41 % del alto (M-22; coincide con E-m1) y que `kb-creator` aparece como propio por una carpeta vacía (M-18). Cada ítem trae ticket y criterio de aceptación.
6. **Lo que aporta Gianfranco:** el mapa de las pantallas del Figma («qué define el Figma»), la comparación pantalla por pantalla, **15 fichas** con gobernanza y dependencias, un orden por tandas y seis decisiones que bloquean fichas (G-55 a G-60).
7. **Lo que aporta Giuliano:** el **bug de contexto de proyecto fantasma** reproducido en la app: la barra lateral muestra las seis pestañas de proyecto sin proyecto elegido (Gi-0a: el Figma separa dos barras, global en el nodo 57:764 y de proyecto en el 57:706, y la implementación las colapsó en una) y, tras visitar un proyecto y volver a la lista, `#/sesiones` muestra las sesiones del proyecto anterior sin avisar cuál es (Gi-0b); solo 2 de 6 pantallas de proyecto dicen de qué proyecto se trata (Gi-0c); la brecha de la pantalla Proyectos (Gi-1) y de las dos modalidades de Sesiones (Gi-2, Gi-3); la CSP (Gi-4); seis implementaciones distintas del estado vacío (Gi-5); el favicon que responde 401 y luego 404 (Gi-6); y que `CHANGES.md` no está reconciliado con las ramas ya mergeadas (Gi-7).
8. **Lo que aporta Emiliano:** la primera prueba **en Windows 11 con agentes reales**, con causa en código para cada hallazgo. Además de la CSP: las sesiones anteriores no se pueden cerrar (E-B2, reproducido: confirma SES-09 y G-13); el chat de Claude no edita archivos porque la edición solo se activa con la variable `ACTIVE_STACK_CLAUDE_VERIFY_PERMISSIONS=1` (E-B3); el chat de Codex y el de OpenCode no arrancan porque el driver de Codex exige exactamente `codex-cli 0.171.0-alpha.13.2` y el de OpenCode solo acepta versiones que empiezan con 2 (E-B4); el panel arrancado desde Claude Code hereda `CLAUDE_CODE_CHILD_SESSION` y el Claude de adentro no guarda el historial (E-P4); el cupo de Claude puede leerse de la statusline y no del hook Stop (E-P5); y los **cinco puntos de proceso** de por qué no salió como el Figma (E-C1 a E-C5): el mockup de cada ficha reemplazó al Figma, 17 de 23 cambios se archivaron con «Visual verify: differences», todo se aprobó en un día y por una sola persona, la verificación no usó agentes reales en Windows y nadie tuvo a cargo la estructura de la navegación.
9. **Discrepancias (detalle y correcciones respecto del v1 en la sección 4):** (a) la «pantalla negra» de la terminal y el cierre de sesiones, que en el v1 eran observaciones del equipo no reproducidas, **ahora están reproducidas** (Emiliano y Giuliano; E-B1, Gi-4, E-B2); queda la diferencia con Matías, que abrió y cerró dos terminales sin problema, explicable por plataforma y por lo que se verificó; (b) Juan Cruz infiere contenido cortado a la derecha (VIS-01), Matías no vio desborde horizontal a 390 px y Emiliano vio solo una línea cortada en la terminal; (c) Gianfranco y el Figma agrupan «Esta máquina» en una entrada con cuatro pestañas y Juan Cruz propone una entrada por pantalla sin pestañas (NAV-11); (d) las fichas de Gianfranco asumen mockup por pantalla, Juan Cruz propone pasar a `system-only` y tratar el Figma como referencia (D-11) y Emiliano propone lo contrario: verificar cada ficha contra el nodo del Figma y no contra un mockup propio (E-C1, E-P8); (e) cuántas entradas tiene la barra (17, 13, 14 y ahora 15); (f) Giuliano dice que Resumen y Arneses muestran el nombre del proyecto como título, y Juan Cruz y Emiliano dicen que ninguna pantalla lo muestra (4.14); (g) fuente del cupo de Claude: Juan Cruz recomienda el hook Stop y Emiliano muestra que el hook no recibe el cupo (4.19).
10. **Prioridad de Matías:** P1 = M-04 (destino de Fundación), M-07 (chat de Codex) y M-20 (historial entre proyectos). Emiliano ordena por riesgo e impacto y pone primero la terminal (P1), luego los agentes que hoy no arrancan (P2, P3, P4), después el ciclo de vida de sesiones, la barra según el proyecto y una ficha de alineación con el Figma por pantalla. La sección 6 resuelve el cruce y **adelanta al paso 1 lo de bajo riesgo y alto impacto** (CSP y tema de la terminal, versiones de los drivers, variables heredadas, favicon), respetando que la CSP y el selector de carpetas son governance ALTO.
11. **Cobertura:** la matriz cubre los 215 IDs de las cinco fuentes leídas (sección 7); el recuento sale de un script que se puede volver a ejecutar.

---

## 2. Matriz de hallazgos por tema

Las filas están agrupadas por tema. Un mismo ID puede aparecer en más de una fila cuando toca dos temas. «Coincidencia» cuenta cuántas de las cinco fuentes leídas ven el mismo problema (no solo la misma pantalla).

### 2.1 Modelo «proyecto primero», onboarding y contexto del proyecto

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Barras global y de proyecto | Una sola barra con tres grupos siempre visibles; la de proyecto aparece aunque no haya proyecto elegido; no hay conmutador de proyecto. «Interfaz» es jerga y no está en la propuesta | NAV-01, NAV-13 | — | G-03, G-21, G-22, G-45 | Gi-0, Gi-0a | E-M1, E-MEJ2 | 4/5 (JC, G, Gi, E) | Crítica (NAV-01 Bloqueante; Gi-0a bug confirmado; E-M1 Importante) | G-45 es la ficha 6 (MEDIO, sin dependencias). Ver D-1 **v2:** Gi-0a: el Figma tiene dos barras («Barra lateral global / Proyectos», nodo 57:764, con Proyectos, Catálogo y Esta máquina; «Barra lateral de proyecto / Sesiones», nodo 57:706, con las seis pestañas) y la implementación las colapsó en una que siempre muestra las seis, haya proyecto o no; al entrar a una pestaña sin proyecto, cada pantalla improvisa su estado vacío (ver Gi-5). E-M1 describe los tres estados del Figma (fuera de un proyecto: tres entradas; dentro: «Todos los proyectos», nombre y rama y solo sus secciones; en Sesiones: barra angosta de íconos) y cuenta 15 entradas fijas (ver 4.5). Causa de proceso en la fila E-C5 |
| Proyecto activo implícito | El proyecto activo es un id en `sessionStorage`, sin validar ni mostrar, y no está en la URL; Atrás restaura la ruta pero muestra el proyecto equivocado | NAV-02, NAV-04 | M-20 (QA-19) | — | Gi-0b | — | 3/5 (JC, M, Gi) | Crítica (NAV-02 Bloqueante; M-20 P1) | M-20 confirma con la app lo que Juan Cruz dedujo del código. Ver D-2 **v2:** Gi-0b lo reprodujo programáticamente: eligió el proyecto, fue a Sesiones, volvió a «Proyectos» (resaltado correctamente) y navegó directo a `#/sesiones`: la pantalla devuelve las sesiones del proyecto anterior (carpeta e historial incluidos) sin pedir selección ni avisar de qué proyecto son. Gi dice «memoria/URL»; NAV-04 y M-20 precisan que el id está en `sessionStorage` y no en la URL |
| Sin primer uso | No hay onboarding que obligue a elegir o crear proyecto; cinco textos distintos para «elegí un proyecto». En Proyecto nuevo el primer paso pide ejemplos, nombre y carpeta antes de la consigna | NAV-03 | M-01 (QA-01) | — | — | E-M12 | 3/5 parcial (JC, M, E; misma zona, defectos distintos) | Crítica (NAV-03 Bloqueante); M-01 P2 | Ver D-1 **v2:** E-M12: de la propuesta 1 del Figma («¿Qué querés crear?») solo existe en parte «¿Qué querés resolver?» (objetivo, ejemplo, nombre y carpeta) y faltan las tarjetas de ejemplo con datos ficticios |
| Alta por intención | Elegir un ejemplo descarta la consigna escrita y deja el texto del ejemplo aunque el selector diga «Sin ejemplo» | — | M-21 (QA-20) | — | — | — | 1/5 | Media (P2) | Matías lo pone en su prioridad de regresión |
| Lista de Proyectos | Lista pobre, sin estado, rama, equipo ni acciones de gestión; sin filtros ni bandeja de atención como en el Figma | NAV-15 | M-09 (QA-08) | — | Gi-1 | E-M2 | 4/5 (JC, M, Gi, E) | Alta (E-M2 Importante; NAV-15 Menor; M-09 P2) | Gianfranco no verificó la pantalla Proyectos **v2:** Gi-1 y E-M2 coinciden en lo que falta del Figma: los cuatro contadores (proyectos, sesiones abiertas, «Te necesitan», agentes instalados), buscador, filtros Todos / Te necesitan / Equipo, insignias (Equipo, Fundación completa, gobernanza), rama y sesiones activas por agente, el panel «Te necesitan» con acciones directas (revisar diff, confirmar identidad, revisar PR) y el botón «+ Proyecto nuevo». Hoy es una lista plana con dos enlaces de texto. Pantalla que Gianfranco no verificó: la cubren Giuliano y Emiliano |
| Alta de carpeta | Tras abrir una carpeta vuelve a la lista sin abrir el proyecto; la inspección solo muestra Git/OpenSpec/Fundación (el diseño tiene cinco comprobaciones con fuente y rama) | NAV-16 | M-10 (QA-09) | — | — | — | 2/5 parcial (JC, M; mismo flujo, defecto distinto) | Media | M-10 pide diferenciar archivo ausente de lectura fallida (conecta con NAV-14) **v2:** La tabla de parecido de Emiliano (E-F) confirma 3 filas de inspección frente a 6 del Figma (Git, Fundación, Roadmap, Diseño, Workspace OpenSpec, Reglas de agente), ver 4.15. E probó «Agregar al panel»: respondió 201 y el proyecto aparece en la lista |
| Encabezado de proyecto | Las pantallas de proyecto no dicen a qué proyecto ni carpeta pertenecen (h1 fijo, sin ruta ni migas, sin `document.title`) | NAV-05, NAV-18 | M-04 (QA-04), M-05 (QA-04b), M-11 (QA-10) | G-04, G-05, G-06, G-22 | Gi-0c | E-M1, E-MEJ2 | 5/5 | Alta (NAV-05 Mayor; M-04 P1; Gi-0c bug confirmado; E-M1 Importante) | M-05 extiende a Documentos (dos archivos homónimos de repos distintos). G-04 añade que en las pantallas generales y de configuración no debe mostrarse **v2:** Gi-0c: solo Resumen y Arneses muestran el nombre del proyecto como título; Trabajo y Fundación tienen título genérico, Documentos también y Sesiones solo muestra la ruta de carpeta enterrada en el panel de terminal. Con Gi-0a y Gi-0b, en 4 de las 6 pantallas se pueden estar mirando datos de un proyecto arbitrario sin pista visual. Contradice en parte a NAV-05 y E-M1 (ver 4.14) |
| Arneses: ámbito duplicado | «Arneses» aparece como pestaña en Resumen y como entrada de la barra, con el mismo h1; Catálogo, Arneses del proyecto y «Heredados» se confunden | NAV-08 | — | G-05, G-30 | — | — | 2/5 | Alta (NAV-08 Mayor) | G-05: dentro de un proyecto los arneses y la fundación deben ser del proyecto **v2:** Gi-0c anota que Arneses sí muestra el nombre del proyecto como título |
| Esta máquina: títulos y pestañas | Los h1 dicen «Esta máquina» en cuatro pantallas; Agentes y Backups son entrada de la barra y pestaña a la vez | NAV-10, NAV-11 | — | G-32, G-49 | — | — | 2/5 en el problema; **contradicen la solución** | Alta (Mayor) | Ver discrepancia 4.4: Figma y G-49 quieren una entrada con cuatro pestañas; NAV-11 quiere una entrada por pantalla **v2:** E-M9 describe la implementación actual: las acciones están juntas en «Operaciones». Ver U-14 |
| Estados vacíos sin componente compartido | Sin proyecto seleccionado, cada una de las seis pantallas de proyecto improvisa su mensaje y su llamada a la acción: Resumen, Trabajo, Sesiones y Arneses dicen «Ver proyectos»; Fundación y Documentos dicen «Ir a Proyectos» (Documentos además con saltos de línea extra) | NAV-03, VIS-27 | — | — | Gi-5 | — | 2/5 (JC, Gi) | Baja (Gi-5 «nit»; VIS-27 Baja) | Son seis implementaciones separadas del mismo estado vacío, fuente probable de más inconsistencias. NAV-03 contó cinco textos distintos para «elegí un proyecto» y VIS-27 señala que `EstadoVacio` no tiene acción; es la contraparte en la app de «un solo texto» de las reglas de estructura (sección 6) |

### 2.2 Barra lateral y navegación

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Contraer la barra a íconos | 220 px siempre en escritorio, sin botón para plegar; el riel solo aparece por media query (769–1024 px). El Figma de flujos v2 muestra barra de íconos | NAV-09, VIS-03, VIS-24 | M-02 (QA-02) | G-07, G-39, G-46 | — | E-M1, E-MEJ2 | 4/5 (JC, M, G, E) | Alta (NAV-09 Mayor, VIS-03 ALTA; M-02 P2) | Anchos: M-02 mide 66 px en los marcos v2; VIS-03 estima ≈44 px y el riel real es 56 px. G-46 es la ficha 7 (depende de la 6). Decisión G-55/U-12 **v2:** E-M1 y la tabla E-F: el Figma tiene barra angosta de íconos en Sesiones y la barra «Usado» al pie de la barra lateral |
| Indicador de selección y resaltado | Hover y seleccionado casi idénticos (1,04:1); `aria-current` solo en ruta exacta, sin resaltado en «Agregar proyecto» ni «Modelos por fase» | NAV-12, VIS-15 | — | — | — | — | 1/5 | Media (NAV-12 Menor; VIS-15 MEDIA) | **v2:** Gi-0b: «Proyectos» sí queda resaltado al volver a la lista |
| Marca y pie de la barra | Logo con chip «PROVISORIO» recortado; pie monoespaciado cortado; Figma tiene nombre y subtítulo en dos líneas, «Active Stack · Panel local · v0.9.2» | VIS-02, VIS-04 | — | G-23, G-38 | — | — | 2/5 | Crítica (VIS-02 CRÍTICA); VIS-04 Alta | VIS-02 ya estaba mal en la captura aprobada del sistema de diseño. D-9. G-38 pide además la versión del producto |
| Entradas sin equivalente en Figma | Documentos, Operaciones y Uso están en la barra y no tienen frame comparable | NAV-10 (Operaciones y Configuración con el mismo ícono) | — | G-37, G-57 | — | — | 2/5 parcial | (TBD) | Juan Cruz propone Documentos como pestaña del proyecto. Decisión G-57/U-13 |
| Rutas y código muerto | La pantalla «Todavía no está disponible» es inalcanzable; 12 ramas `if` encadenadas | NAV-19 | — | — | — | — | 1/5 | Media (Menor) | Facilita NAV-04 si se pasa a tabla de rutas |

### 2.3 Selector de carpeta

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Carpeta confinada al HOME | El backend resuelve todo relativo al home; «Subir un nivel» no aparece en la raíz; sin otras unidades ni campo de ruta; se quiere el explorador nativo | NAV-07 | M-03 (QA-03) | G-16, G-17, G-47, G-58 | — | E-M6, E-P7, E-MEJ3 | 4/5 (JC, M, G, E) | Alta (NAV-07 Mayor; M-03 P2; E-M6 Importante) | Gobernanza ALTO (G-47, NAV-07). M-03 dejó Windows sin validar. G-16 dice «no tiene subir»; M-03 precisa que dentro de una subcarpeta sí hay. Ver 4.6. Decisión D-3/G-58 **v2:** E-M6 lo verificó en Windows: el cuadro arranca en `C:\Users\<usuario>`, sin «Subir un nivel», sin otras unidades (D:\) y sin explorador nativo; la causa es `os.OpenRoot(home)` en `internal/gui/providers/projects_http.go:46`. Resuelve la pendiente de M-03 (Windows sin validar) en cuanto al síntoma. E-P7: endpoint local que abre el diálogo del sistema (`FolderBrowserDialog` por PowerShell en Windows, `osascript choose folder` en macOS) y devuelve la ruta; un navegador no entrega rutas absolutas con `webkitdirectory` ni `showDirectoryPicker`. No probado (no abrir ventanas en el escritorio). **Governance ALTO: proponer y esperar revisión** |

### 2.4 Fundación

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Destino no identificado | Fundación y su vista previa no muestran nombre ni ruta del proyecto antes de «Abrir terminal»; `FoundationView` no los trae | NAV-05, SES-24 | M-04 (QA-04) | G-06, G-50 | Gi-0c | E-M7 | 5/5 | Alta (SES-24 Alta; M-04 P1) | Es el ticket P1 de Matías **v2:** Gi-0c: Fundación tiene título genérico. E-M7: tampoco dice la carpeta y «Abrir terminal» abre una sesión de terminal nueva cada vez |
| Información de fase descartada | El backend entrega `purpose`, `requirements`, `skill`, `variants`, `required` y no se muestran; el pedido solo se ve en un modal tras elegir la fase en un selector; Figma asocia estado, descripción y acción a cada fila | NAV-06, SES-24 | M-12 (QA-11) | G-29, G-50 | — | E-M7 | 4/5 (JC, M, G, E) | Alta (NAV-06 Mayor; SES-24 Alta; M-12 P2) | G-50 es la ficha 11 (MEDIO, depende de la 6) **v2:** E-M7: el Figma «Ruta y fundación» tiene casilla por fase, descripción, insignia Obligatoria u Opcional, desplegable de variante, estado y «Ejecutar fase», más el aviso «Fundación completa… Empezar a trabajar». Hoy el Roadmap no se puede pedir por separado y no se puede revisar el pedido de cada fase tras lanzarlo |
| Error 409 de carpeta compartida | El flujo de Fundación no maneja `shared_directory` y solo dice «No se pudo cargar…» | SES-14 | — | — | — | — | 1/5 | Baja (SES-14 Baja) |  |

### 2.5 Sesiones: ciclo de vida y estructura

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Cerrar sesiones | No hay X por pestaña; el cierre solo existe para la sesión activa; tras cerrar, la siguiente dice «Sesión anterior» y no se puede cerrar (archivos de sesión nunca borrados, orden por ID aleatorio) | SES-08, SES-09 | — (ver notas) | G-13, G-42 | — | E-B2, E-P6, E-MEJ4 | 3/5 (JC, G, E; M en contra parcial) | Crítica (E-B2 Bloqueante; SES-08, SES-09 Alta) | Matías abrió y cerró dos terminales seguidas sin problema y vio que «Sesión anterior» identificaba la archivada. Ver 4.2. G-42 es la ficha 3 (MEDIO) **v2:** E-B2 lo reprodujo en Windows: al cerrar, la selección salta a la primera pestaña (`SesionesTerminal.tsx:143`, `siguientes[0]`, que puede ser una archivada) y la «Sesión anterior» no tiene «Cerrar terminal» (`SesionesTerminal.tsx:202`, `!sesion.archived`); en `test-interfaz` quedaron 4 pestañas «Claude Code · 1» a «· 4» sin forma de sacarlas, y las pestañas no tienen X. Resuelve 4.2 a favor de SES-09 y G-13. E-P6: X en cada pestaña, también en las anteriores, que borre sus metadatos de `~/.active-stack/gui/` y seleccione la activa más cercana |
| Recarga completa al volver | Al volver a una sesión en terminal se vuelve a leer el búfer desde `offset=0`; el replay además reenvía respuestas al stdin del proceso | SES-05 | M-17 (QA-16) | G-12, G-42 | — | E-M5, E-P6, E-MEJ4 | 4/5 (JC, M, G, E) | Alta (SES-05 Alta; M-17 P2) | M-17 lo demuestra con la secuencia de offsets (1143, luego 0, luego 1143). La duración del salto con historial largo está sin medir **v2:** E-M5 da la línea: `web/src/screens/TerminalViewport.tsx:30` arranca con `offset = 0` en cada montaje y sondea cada 120 ms. E-P6: guardar el offset por sesión fuera del componente (por ejemplo, un mapa en el módulo) |
| Estructura de la pantalla Sesiones | Faltan pestañas con unidad/agente/estado, barra de ruta y rama, panel «Esperan tu autorización», selectores de agente, modelo y esfuerzo; el panel «Acción» es estático y sin fuente | SES-10, SES-13 | M-02 (QA-02) | G-14, G-36, G-44, G-55 | Gi-2, Gi-3 | E-B3 | 5/5 parcial (JC, M, G, Gi, E) | Alta (G-44 ficha 5, 4 dependencias); SES-10/13 Media | G-55: qué frame seguir (barra completa o v2 con íconos). M-02 detalla la variante v2 **v2:** Gi-2: falta el panel derecho del Figma («Esperan tu autorización», «Unidad de trabajo», «OpenSpec», «Orquestador SDD» con explore, propose, apply, verify y archive, «Modelos por fase» y «Evidencia para cerrar»). Gi-3: el panel actual solo tiene «Guardado de la sesión» y «Acción» (modo de trabajo y marcador de OpenSpec), lo que corrobora SES-13. E-B3: el Figma tiene «Acción / Detalles» con pedido de permiso, «Revisar diff» y «Aprobar», progreso del change, tiempo, costo y tokens, y los selectores de agente, modelo y esfuerzo |
| Chat como sesión | El chat no es una sesión de la lista: un clic en otra pestaña lo destruye junto con la conversación; solo puede haber uno; no persiste ni se recupera | SES-11, SES-18 | — | — | — | E-B3 | 2/5 (JC, E) | Alta (SES-11); Media (SES-18) | M-07 es la cara de arranque del mismo chat **v2:** E-B3: con el chat abierto, la pestaña marcada como activa es «Claude Code · 1» (otra sesión) y «Nueva sesión» queda deshabilitado |
| Texto de confirmación al usar la carpeta actual | Con «Usar la carpeta actual», la confirmación igual dice «El worktree y la rama se conservan al cerrar la sesión» | — | — | — | — | E-m5 | 1/5 (E) | Media (E-m5 Menor) | Texto engañoso: no se crea worktree en ese caso |

### 2.6 Terminal

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Terminal sin tema | xterm sin `theme`: negro por defecto, «linuxera»; la fuente se pasa como `var(--as-font-mono)` (hipótesis) | SES-01, SES-02 | M-15 (QA-14) (parcial) | G-11, G-41 | Gi-4 | E-B1, E-P1, E-MEJ5 | 5/5 (M parcial) | Crítica (E-B1 Bloqueante; SES-01 Alta; SES-02 Media, hipótesis) | Matías verificó tamaño y tema de xterm y concluyó que el fondo negro mostraba un prompt real. G-41 es la ficha 2 (BAJO): terminal clara con tokens. Decisión U-15 (paleta) **v2:** **Causa raíz (E-B1, E-P1, Gi-4):** `internal/gui/server/controls.go:12` define `default-src 'self'` sin `style-src` y bloquea los estilos inline de xterm; `web/src/screens/TerminalViewport.tsx:75` crea la terminal sin `theme` y con `fontFamily: "var(--as-font-mono)"`, que xterm no resuelve al medir caracteres. Resuelve en lo esencial la hipótesis SES-02/SES-03: corrigiendo solo la CSP desde el navegador, los errores pasaron de 191 a 0. El efecto propio de la fuente con variable CSS no está aislado (TBD). E-MEJ5: la pantalla negra y el aspecto «linuxero» tienen la misma causa. Ver la fila siguiente y 4.1 |
| Pantalla negra al abrir | Carrera entre el PTY (100×28) y el xterm (80×24), sin estado «conectando», sin foco, sondeo cada 120 ms | SES-03 | — | G-11 (observación del equipo, no reproducida) | Gi-4 | E-B1 | 4/5 (JC, G, Gi, E); M no la reprodujo | Crítica (E-B1 Bloqueante; SES-03 Alta) | Matías no la reprodujo. Ver 4.1 **v2:** E-B1 la reprodujo en Windows 11 con Claude Code real: cuadro negro de unos 170 px, logo y líneas que se pisan, caracteres desalineados y última línea cortada; ruta: Proyecto, Sesiones, Nueva sesión, Claude Code · Terminal, Abrir sesión. Gi-4: 20 a 37 errores CSP idénticos por sesión nueva. La causa observable es la CSP; la carrera PTY/xterm de SES-03 sigue sin verificarse (TBD). Ver 4.1 |
| Tamaño y ampliar | La terminal mide 256 px de alto fijo (≈2/3 del ancho; 721×252 px medidos); sin control para ampliar | SES-04 | M-15 (QA-14) | G-09, G-11 | — | E-B1, E-P1, E-MEJ5 | 4/5 (JC, M, G, E) | Alta (SES-04; M-15 P2) | G-09 pide ampliar terminal y chat y que el contenido se agrande sin desbordar **v2:** E-B1 mide unos 170 px de alto; E-P1 probó darle `calc(100vh - 260px)`: xterm se reajustó solo y Claude se redibujó ocupando todo el alto. Medidas distintas entre fuentes, ver 4.16 |
| Teclado y atajos | Solo `onData`, sin `onBinary`; sin `focus()` ni atajos propios | SES-06, SES-07 | — | — | — | — | 1/5 | Media (SES-06); Baja (SES-07) |  |
| CSP del servidor bloquea los estilos de xterm | La política `default-src 'self'` de `internal/gui/server/controls.go:12`, sin `style-src` ni nonce, bloquea los estilos inline que xterm.js inyecta para el cursor, el tamaño de celda y los colores: 20 a 37 errores idénticos por sesión nueva (Gi-4) y 191 acumulados en la prueba de Emiliano | — | — | — | Gi-4 | E-B1, E-P1, E-MEJ1, E-MEJ5 | 2/5 en la causa (Gi, E); explica el síntoma que ven las cinco (fila «Terminal sin tema») | Crítica (E-B1 Bloqueante; Gi-4 bug confirmado) | Propuesta E-P1: agregar `style-src 'self' 'unsafe-inline'`. Probada desde el navegador (191 a 0 errores; Claude Code con logo naranja, aviso de permisos en rojo y columnas alineadas). xterm (`DomRenderer.ts`) crea elementos `<style>` con contenido dinámico y atributos `style` por celda y no admite nonce: con una CSP estricta sin `unsafe-inline` no puede funcionar. Riesgo bajo: `unsafe-inline` solo en estilos, los scripts siguen en `self`. E-MEJ1: antes de cambiar colores hay que arreglar la CSP, si no ningún tema se aplica. **Governance ALTO (seguridad del servidor local): proponer y esperar revisión**. Decisión U-26 |

### 2.7 Chat

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Aspecto y comportamiento del chat | No se parece al Figma: `textarea` expansible a mano, sin composer con agente/modelo/esfuerzo, mensajes sin Markdown ni autoscroll, tamaños grandes; recuadros fuera de estilo | SES-15 | — | G-08, G-10, G-43 | Gi-2 | E-B3, E-M11, E-MEJ6 | 4/5 (JC, G, Gi, E) | Crítica (E-B3 Bloqueante; SES-15 Alta) | Matías declara que no puede afirmar paridad ni defecto del compositor porque su prueba solo llegó al estado de error. G-43 es la ficha 4 (BAJO, depende de la 1). G-08 «se sale del recuadro» no se reprodujo **v2:** Gi-2 y E-B3: sin bloques de diff ni botones «Aprobar escritura» / «Pedir cambios», sin conversación con burbujas ni panel SDD; el cuadro de mensaje se agranda a mano (`resize: both`) y hay dos botones (E-B3, E-M11). Matías sigue sin poder afirmar paridad ni defecto del compositor |
| Fallo de arranque del chat de Codex | HTTP 409 en `/api/v1/chat/start`; el mensaje no da diagnóstico y «Abrir en terminal» vuelve al formulario | — | M-07 (QA-06) | — | — | E-B4 | 2/5 (M, E; misma falla, causa probable en E) | Alta (P1) | El 409 en entorno aislado no determina la causa en una cuenta configurada **v2:** E-B4: con Codex y con OpenCode, «Abrir sesión» en modo Chat termina en «El agente no pudo continuar el chat. Podés abrir la terminal»; la causa está en el driver (ver las dos filas de driver en 2.9). No se confirmó que el 409 de M-07 en un HOME aislado sea la misma causa (TBD) |
| Chat Claude sin skills ni hooks | El driver lanza `claude --print` con configuración, slash-commands y MCP deshabilitados | SES-16 | — | — | — | — | 1/5 | Media (SES-16 Media) | Decisión de seguridad deliberada (gobernanza ALTO). U-17 **v2:** Ver la fila siguiente: E-B3 da la causa del aviso «Chat sin herramientas de escritura» y U-28 |
| Chat de Claude sin herramientas de escritura (variable de entorno) | El chat de Claude abre con «Chat sin herramientas de escritura. La edición dirigida requiere verificación con esta CLI»: no hay diff, ni «Aprobar escritura», ni «Pedir cambios» | SES-16 | — | — | Gi-2 | E-B3, E-P3 | 3/5 (JC relacionada, Gi, E) | Crítica (E-B3 Bloqueante) | Causa (E-B3): la edición está apagada por defecto y solo se activa si el panel arranca con `ACTIVE_STACK_CLAUDE_VERIFY_PERMISSIONS=1` (`internal/gui/session/chat.go:53`); sin ella Claude corre con `--permission-mode plan --tools ""`. Probado: con la variable, el aviso desaparece y el chat queda habilitado para pedir aprobación de Edit y Write; el flujo de aprobación con diff no se probó (no se mandaron mensajes). E-P3: usar `claude.NewPermissionVerification` por defecto (`chat.go:52`) o como opción en Configuración, en lugar de una variable que nadie conoce. SES-16 describe `claude --print` con configuración, slash-commands y MCP deshabilitados: otra restricción del mismo driver, decisión de seguridad deliberada (ver 4.21, U-17 y U-28) |

### 2.8 Modo de trabajo, Active Delivery y fichas

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| «Modo de trabajo» en el alta | El formulario de nueva sesión pide SDD/ODD como dato libre; es atributo de la ficha y lo decide `active-delivery`; en el chat ni siquiera se envía | SES-12 | M-06 (QA-05) | G-15, G-48, G-56 | — | E-m7, E-MEJ7 | 4/5 (JC, M, G, E) | Media (SES-12 Media; M-06 P2) | G-48 es la ficha 9 (MEDIO). G-56 y D-5: cómo se elige el modo dentro del flujo **v2:** E-m7 y E-MEJ7: «Modo de trabajo SDD / ODD» sigue en el formulario de sesión nueva; el documento MEJORAS pide sacarlo, pero antes hay que decidir cómo se conecta con Active Delivery (TBD) |
| Trabajo ↔ Sesiones | No hay botón «Abrir sesión» desde una ficha; la pantalla Trabajo queda lejos del Figma (sin «Mías/Todas», identidad, etiqueta SDD/ODD) | SES-12 (raíz, observación 1) | — | G-28, G-54 | — | E-M10 | 3/5 parcial (JC, G, E) | Media | Matías vio «Consultando trabajo» como estado transitorio. G-54 es la ficha 15 (BAJO, depende de la 6) **v2:** E-M10: Trabajo solo dice «Este proyecto no está configurado en modo equipo» y muestra la identidad de GitHub; el Figma tiene «¿Quién sos en este proyecto?» con confirmación, las fichas con su estado y «Abrir sesión», y las revisiones con «Revisar» |

### 2.9 Codex y modelos

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Elegir modelo en Codex | `preferences.Models` solo devuelve alias de Claude; el selector queda con «Predeterminado del agente» deshabilitado; el driver de chat no acepta modelo | SES-17 | M-08 (QA-07) | G-19, G-52 | — | E-M3, E-P2, E-MEJ8 | 4/5 (JC, M, G, E) | Alta (SES-17 Alta; M-08 P2) | G-52 es la ficha 13 (MEDIO, sin dependencias). D-8 **v2:** E-M3 localiza `internal/gui/preferences/preferences.go:46`: `Models()` devuelve la lista solo cuando el agente es `claude`. E-P2 probó que `codex app-server` responde `model/list` con 3 modelos y sus niveles de esfuerzo: el dato está disponible y falta usarlo. El driver exige además una versión alfa exacta (fila de driver de Codex) |
| Preferencias y modelos por fase | Solo Claude tiene modelos por fase; las preferencias se reparten entre pantallas y el idioma se delega al agente; falta «Restablecer» | SES-20 | M-23 (QA-22) | G-35 | — | — | 3/5 | Media (SES-20 Media; M-23 P2) | Decisión U-18: qué puede gestionar cada driver |
| Driver de Codex exige una versión alfa exacta | `internal/gui/drivers/codex/driver.go:21` exige que `codex --version` sea exactamente `codex-cli 0.171.0-alpha.13.2`; con 0.167.1 el driver se da por no disponible (línea 52) y el chat con Codex falla con «El agente no pudo continuar el chat» | — | — | — | — | E-B4, E-P2, E-C4 | 1/5 (E); relacionada con M-07, M-08 y SES-17 | Crítica (E-B4 Bloqueante) | Por lo mismo fallan el cupo (E-M4) y cualquier lista de modelos de Codex. E-P2 probó que con 0.167.1 `initialize` responde bien, `model/list` devuelve 3 modelos y `account/rateLimits/read` devuelve 3 % usado. Propuesta: reemplazar la igualdad exacta de `VerifiedVersion` por una versión mínima del protocolo o por comprobar que `initialize` responde. Por qué no se vio (E-C4): la verificación se hizo con la versión exacta instalada en la máquina de quien implementó los cambios. Documentación: protocolo JSON-RPC por stdio con `initialize` e `initialized`; esquema por versión con `codex app-server generate-json-schema`; el PR openai/codex #5302 agregó `account/rateLimits/read`. Decisión U-27 |
| Driver de OpenCode solo acepta versiones 2.x | `internal/gui/drivers/acp/acp.go:281` solo acepta agentes cuya versión empiece con 2; OpenCode está en 1.18.34 y el chat no arranca | — | — | — | — | E-B4 | 1/5 (E) | Crítica (E-B4 Bloqueante) | Causa **probable**: falta confirmarla con el registro del intercambio ACP (TBD). OpenCode no se abrió en sesión (no probado). E-C4 explica por qué no se vio: verificación solo con la versión de la máquina de quien implementó. Decisión U-27 |

### 2.10 Arneses y versiones

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Versión de arneses | No se muestra versión instalada ni última; el catálogo y el estado no tienen el dato; primero mostrar la instalada, después comparar y marcar en rojo | SES-19 | M-19 (QA-18) | G-18, G-51, G-60 | — | E-M8, E-MEJ8 | 4/5 (JC, M, G, E) | Media (SES-19 Media; M-19 P2) | Nunca inventar la versión (M-19). G-51 es la ficha 12 (BAJO, depende de la 6). Fuente de «última»: G-60/D-7 **v2:** E-M8: las 23 tarjetas de Arneses muestran nombre, descripción y desplegable, sin versión; `internal/gui/providers/catalog.go` no la trae y el modelo `Harness` no tiene el campo; las versiones reales viven en el registro de instalación (embebida, SHA clonado o binario externo) |
| Fuente de detección del arneso | Una carpeta `knowledge-base/` vacía basta para listar `kb-creator` como propio, sin distinguir inferido, instalado y activo | — | M-18 (QA-17) | — | — | — | 1/5 | Media (P2) |  |

### 2.11 Uso de la suscripción (`/api/usage`)

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Fuente de datos de uso | Solo el chat observa uso; el almacén es memoria; costo hardcodeado para un modelo; cupo solo Codex; pantalla casi siempre «No disponible» y sin las tarjetas de `p15` | SES-22, SES-23 | — (ver notas) | G-20, G-53, G-59, G-62 | — | E-M4, E-P2, E-MEJ8 | 3/5 (JC, G, E; M anota sin abrir ítem) | Alta (SES-22 Alta; E-M4 Importante); Baja (SES-23) | Opciones AgentAPI o hook Stop. Matías anota que en un HOME aislado Uso muestra tokens, costo y cupo sin datos, pero no abre ítem. G-53 es la ficha 14 (ALTO si hay hooks). G-62: ¿existe la PWA? **v2:** E-M4: Tokens, cupo y costo dicen «No disponible»; el selector solo ofrece Codex y «Consultar cupo» devuelve `{"primary":null,"secondary":null}`. El Figma (nodo 13-19) tiene el widget «Usage» (Claude 58 % a 3 d 5 h, Codex 3 % a 14 d 1 h, vista Detallada o Compacta) y la barra «Usado» al pie. Claude no se consulta por diseño (la propuesta dice que el cupo no se muestra sin autorización). Para Codex el dato existe (`account/rateLimits/read` devolvió 3 % usado, ventana de 30 días y fecha de renovación) y el panel nunca lo pide porque el driver descarta a Codex por la versión; `usage_http.go:53` traga el error y responde vacío. Ver la fila de cupo de Claude |
| Cupo de Claude: leerlo de la statusline, no del hook Stop | Ninguna de las dos opciones del documento MEJORAS resuelve los porcentajes de Claude: el hook Stop recibe la sesión y la ruta del transcript, no el cupo; AgentAPI lee la pantalla de `/usage` como texto, que cambia de formato entre versiones | — | — | — | — | E-P5, E-MEJ8 | 1/5 (E); contradice la recomendación de JC (hook Stop) | Alta (E-M4 Importante) | Propuesta E-P5: Claude Code le pasa a la statusline un JSON con `rate_limits.five_hour.used_percentage` y `rate_limits.seven_day.used_percentage`, cada uno con su `resets_at`; un script de statusline instalado como arnés, con backup y markers, escribe esos dos números en `~/.active-stack/usage.json` y el panel los lee: da el «58 % a 3 d 5 h» del Figma sin pedir credenciales. Cuidado: cada ventana puede faltar (issue anthropics/claude-code #45133 reporta que el campo desapareció en una versión): el panel debe mostrar «sin dato». Toca la configuración del usuario: **governance ALTO**. Documentada, **no probada en vivo (TBD)**. Ver U-6 y 4.19 |

### 2.12 Sistema visual y botones

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Botones fuera del componente | `<button>` crudos con estilos propios; `Boton` solo tiene `primario` y `secundario`, un tamaño; sin `:active`, `:hover`, `disabled` coherentes; spinner invisible sobre secundario | VIS-05, VIS-06, VIS-19 | — | G-01, G-02, G-40 | — | E-M11, E-MEJ1 | 3/5 (JC, G, E) | Alta (VIS-05, VIS-06 ALTA); Media (VIS-19) | G-40 es la ficha 1 (BAJO, sin dependencias, desbloquea ficha 4). Conteo de botones difiere entre fuentes (4.8) **v2:** E-M11: 65 usos de `<Boton>`, 8 `<button>` sueltos y 17 `<select>` nativos en 7 pantallas, y enlaces que hacen de botón («Cancelar», «Agregar proyecto»). Ver 4.8 |
| Pestañas y patrones de selección | Cinco patrones de selección distintos; Maquina reescribe las pestañas como botones con borde de 1,25:1 | VIS-08 | — | G-25 | — | — | 2/5 | Alta (VIS-08 ALTA) |  |
| Formularios y tipografía | Sin estilos globales de `input/select/textarea` (7 versiones); `h2` casi igual al `h1` (19,5 px frente a 20 px); Figma tiene títulos grandes con descripción | VIS-11, VIS-12 | — | G-24 | — | E-M11 | 3/5 (JC, G, E) | Alta (VIS-11, VIS-12 ALTA) | G-24 («títulos más chicos») es coherente con VIS-11 **v2:** E-M11: desplegables nativos sin estilo en Sesiones y Uso, cuadros de texto que se pueden agrandar (Intención y Chat) y ningún componente de campo común |
| Tarjetas, insignias, avisos y vacíos | `dd` en negrita para valores ausentes; falta tono neutro; sombras sin usar; insignias sin padding vertical; `Aviso` sin ícono; `EstadoVacio` sin acción; tarjetas de Catálogo con un solo color | VIS-09, VIS-10, VIS-18, VIS-25, VIS-26, VIS-27, VIS-28 | — | G-26, G-31 | — | — | 2/5 | Alta (VIS-09); Media (VIS-10, 18, 25, 26); Baja (VIS-27, 28) | G-26 y G-31 dicen que fondo/tarjetas y Catálogo «se parecen»; VIS-18 dice superficie plana frente a Figma. Ver 4.10 |
| «No disponible» sin causa | La misma etiqueta sirve para ausente, no se pudo leer y no implementado; sin acción siguiente | NAV-14 | M-10 (QA-09), M-11 (QA-10) | G-27 | — | E-m4, E-M4 | 4/5 (JC, M, G, E) | Alta (NAV-14 Mayor); M-10 y M-11 P2 | M-10 pide «diferenciar archivo ausente de lectura fallida». G-27 describe la lista de «No disponible» en «Estado en la carpeta» **v2:** E-m4: «Verificar» marca «No disponible» en `config:sdd-orchestrator:claude` y `external:mcp-endpoint:context7` y muestra identificadores técnicos (`external:mcp-config:context7:antigravity`); E-M4: error tragado en `usage_http.go:53` |
| Tokens, linter, breakpoints, movimiento, íconos, fuentes, documentación | 9 breakpoints distintos; medidas fuera del linter; reduced-motion deja el spinner congelado; 13 íconos con `engranaje` repetido tres veces; `components.html` desalineado; fuentes y `color-scheme` | VIS-16, VIS-17, VIS-20, VIS-21, VIS-30, VIS-31 | — | — | — | — | 1/5 | Media (VIS-16, 17, 20, 21); Baja (VIS-30, 31) | VIS-30: el mockup aprobado ya mostraba el logo recortado: la revisión visual no se hizo sobre pantallas reales |

### 2.13 Layout y responsive

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Contenido cortado a la derecha | `.principal` es un grid con columna `auto`; `pre`, xterm, tablas o rutas largas ensanchan la columna | VIS-01 | M-22 (QA-21) (en contra, ver notas) | G-08 (parcial) | — | — | 2/5 parcial, sin reproducción | Crítica (VIS-01 CRÍTICA) | Matías: ninguna de las doce rutas muestreadas a 390 px mostró desborde horizontal. VIS-01 se infiere del CSS. Ver 4.3 |
| Cabecera móvil | A 390×844 con menú cerrado, la cabecera mide 303 px y el contenido empieza al 41 % del alto | — | M-22 (QA-21) | — | — | E-m1 | 2/5 (M, E) | Media (P2) | VIS-22 (áreas táctiles) toca móvil pero otro asunto **v2:** E-m1: a 390 px la barra oscura de arriba ocupa casi 300 px vacíos antes del contenido; coincide con los 303 px de M-22 |

### 2.14 Internacionalización

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Textos fuera de `i18n/` | Diccionarios locales en 13 archivos y textos fijos; términos repetidos con variantes; selector ES/EN en una fila propia pegada al borde | NAV-17, VIS-14 | — (ver notas) | — | — | — | 1/5 | Alta (NAV-17 Mayor); Media (VIS-14) | Matías verificó que los filtros y descripciones del Catálogo se traducen y que cambiar el idioma conserva nombre y consigna; no abrió ítem **v2:** Emiliano verificó que el selector ES/EN cambia todos los textos sin recargar |

### 2.15 Accesibilidad

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Foco, contraste y áreas táctiles | Foco invisible dentro de contenedores con `overflow:hidden`; bordes de control bajo 3:1; foco con anillo duro sobre la barra; base de 13 px y controles bajo 44 px; títulos de grupo como `h2` | VIS-07, VIS-13, VIS-22, VIS-23 | — | — | — | — | 1/5 | Alta (VIS-07 ALTA); Media (VIS-13, 22, 23) | Contraste calculado en el anexo C. G-40 pide foco visible como criterio de la ficha 1 |
| Menú móvil y teclado | Con Menú abierto, Escape no lo cierra (`aria-expanded` sigue en `true`) | — | M-16 (QA-15) | — | — | — | 1/5 | Baja (P3) | Matías lo presenta como mejora de interacción, sin atribuirle incumplimiento normativo |

### 2.16 Documentos

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Documentos | Árbol con botones sin hover; el lector no identifica el repositorio; la entrada no tiene frame comparable en Fusión | VIS-29 | M-05 (QA-04b) | G-37, G-57 | Gi-0c | — | 4/5 parcial (JC, M, G, Gi; defectos distintos en la misma pantalla) | Baja (VIS-29); M-05 P1 al heredar QA-04 | Gianfranco no verificó la pantalla. Juan Cruz la ubica como pestaña de proyecto en el contrato **v2:** Gi-0c: título genérico «Documentos» y mensaje de vacío propio («Ir a Proyectos», con saltos de línea extra). Emiliano (E-F) la da muy parecida al Figma («Alto»): coinciden el árbol, el lector y el avance de tareas (4 de 9) |

### 2.17 Backups, Agentes, Actualizaciones, Configuración y Resumen frente al Figma

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Agentes: acciones por fila | Tabla de estados sin botones; Figma tiene Instalar, Desinstalar, Reinstalar por fila y panel de modo/permisos; las acciones están en «Operaciones» y se pierde el agente | SES-21 | M-13 (QA-12) | G-32, G-38, G-49 | — | E-M9 | 4/5 (JC, M, G, E) | Media (M-13 P2); SES-21 Baja | G-49 es la ficha 10 (MEDIO para acciones destructivas: backup previo obligatorio) **v2:** E-M9: Agentes es una tabla de lectura; instalar, reinstalar, desinstalar, permisos y crear o restaurar respaldo están juntos en «Operaciones» con tres desplegables. El Figma trae Desinstalar y Reinstalar por agente y un panel «Instalación» (Lite, Full, Custom y permisos). Dato raro: Antigravity aparece como «No instalado» y a la vez «Configurado» |
| Backups | Estado vacío sin acción de creación; filas sin Renombrar, Borrar, Restaurar | — | M-14 (QA-13) | G-34 | — | E-M9 | 3/5 (M, G, E) | Media (P2) | Matías no probó restauración **v2:** E-M9: Backups lista los respaldos sin Renombrar, Borrar ni Restaurar; el Figma los trae por fila, más «Crear backup ahora» |
| Actualizaciones y Verificación | «Active Stack dev» sin versión; Registro vacío; Verificación solo con botón y sin lista OK/Aviso | — | — (ver notas) | G-33 | — | E-m4, E-m6 | 2/5 (G, E) | (TBD) | Matías cubre Actualizaciones en «Cobertura y límites» («en línea con las áreas del diseño») sin abrir ítem **v2:** E-m6: «Active Stack dev» y «No hay una actualización disponible», lo esperable en una compilación local (Baja). G-33 dice que la Verificación solo tiene botón sin lista OK/Aviso; E corrió «Verificar» y obtuvo unos 60 chequeos con 2 «No disponible» (ver 4.17) |
| Resumen | Sin ruta, sin botones «Quitar del panel» y «Volver a leer», sin tarjeta de Sesiones, «Estado en la carpeta» como lista de «No disponible» | VIS-09 | M-11 (QA-10) | G-27, G-54 | Gi-0c | E-M10 | 5/5 parcial (defectos distintos en la misma pantalla) | Media (M-11 P2) | G-54 es la ficha 15 **v2:** E-M10: faltan las sesiones del proyecto con «+ Nueva sesión», los botones «Abrir carpeta» y «Ver en GitHub» y el selector de memoria. Gi-0c: Resumen sí muestra el nombre del proyecto como título |
| Catálogo | Es la pantalla más parecida al Figma; títulos largos cortados; iniciales todas del mismo azul | VIS-28 | — | G-31 | — | — | 2/5 | Baja (VIS-28) | Matías no estableció diferencia de contenido por elemento del catálogo **v2:** E-F: parecido «Alto» (coinciden filtros y tarjetas); el recorrido de filtros da 60 arneses (46 + 4 + 4 + 1 + 5), coherente con el total |

### 2.18 Otros (no encajan en un tema)

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Dudas abiertas de Gianfranco | G-61: en la lista original de «Arneses» quedó un ítem vacío, ¿falta algo? G-62: ¿existe la PWA mencionada en el bloque de uso o es una idea futura? | — | — | G-61, G-62 | — | — | 1/5 | (TBD) | G-62 cambia dónde se muestra el dato de uso (ver 2.11) |

### 2.19 Servidor, arranque y entorno

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Favicon responde 401 y después 404 | En cada carga nueva el navegador pide `/favicon.ico` dos veces: la primera el servidor responde 401 (como si fuera una ruta protegida de la API) y la segunda 404 | — | — | — | Gi-6 | E-m2 | 2/5 (Gi, E) | Baja (Gi-6 nit; E-m2 Menor) | Gi-6: el middleware de autenticación se aplica a una ruta estática que no debería necesitarlo. E-m2 solo anota el 404 en cada carga. Ver 4.18 |
| Variables CLAUDE_CODE_CHILD_SESSION heredadas | Si el panel se arranca desde una sesión de Claude Code, hereda sus variables de entorno y el Claude que se abre adentro avisa «Transcript saving is off — inherited CLAUDE_CODE_CHILD_SESSION marker» y no guarda el historial | — | — | — | — | E-P4 | 1/5 (E) | Media (sin severidad propia en E; afecta el historial) | Probado: con el panel arrancado sin esas variables el aviso desaparece; con ellas aparece siempre, y pasará cada vez que alguien abra el panel desde una sesión de Claude Code. Propuesta: quitar `CLAUDECODE` y `CLAUDE_CODE_*` del entorno antes de lanzar cada agente, como ya se filtran otras en `subscriptionEnv()`. Mientras tanto, arrancarlo desde la terminal propia (`go run ./cmd/active-stack gui`). Decisión U-29. El mensaje de arranque del panel (dirección con `#code=`, código de un solo uso con vencimiento de 2 minutos, `internal/gui/server/access.go:15`) no es un error |
| Agentes y Operaciones tardan unos 10 s | Cada vez que se entra a Agentes u Operaciones la pantalla tarda unos 10 segundos porque vuelve a detectar la máquina | — | — | — | — | E-m3 | 1/5 (E) | Media (E-m3 Menor) | Sin caché de la detección; ningún otro informe midió tiempos |

### 2.20 Proceso: por qué no salió como el Figma, y roadmap

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| El mockup de cada ficha reemplazó al Figma | Cada cambio armó su propio HTML (`mockups/GUI-NN/index.html`) y ese HTML fue el criterio de aceptación; algunos citan el Figma como «referencia», pero la verificación se hizo contra el mockup, que ya era una versión simplificada | — | — | — | — | E-C1 | 1/5 (E); relacionado con D-11 y 4.11 | Alta (causa del desvío) | La política vigente es `system-and-mockups` (revisión 2 aprobada el 1 de diciembre). El proceso se cumplió en lo formal. Contrasta con la propuesta de Juan Cruz (D-11, pasar a `system-only`): ver U-11 y U-30 |
| 17 de 23 cambios archivados con diferencias visuales | 17 de los 23 cambios de la fase 2 dicen `Visual verify: differences` y aun así se archivaron; solo 3 dicen `passed` (con diferencias menores: documentos, registro de proyectos y la base de GUI-04) | VIS-30 | — | — | — | E-C2 | 2/5 (JC parcial, E) | Alta (causa del desvío) | Los 23 cambios se archivaron el 1 de diciembre de 2026. VIS-30 ya notaba que el mockup aprobado mostraba el logo recortado: la revisión visual no se hizo sobre pantallas reales. Relacionado con la fila de roadmap (Gi-7) y U-31 |
| Todo se aprobó en un día y por una sola persona | Los mockups de casi todas las fichas figuran aprobados por la misma persona que implementó esas fichas; nadie más miró la parte visual antes del archivo | — | — | — | — | E-C3 | 1/5 (E) | Alta (causa del desvío) | Contrasta con la regla de la interfaz del proyecto (PR con al menos una aprobación de otra persona, AGENTS.md sección 5). E-P8 pide que cada ficha la apruebe otra persona |
| Verificación sin agentes reales en Windows | Sesiones se verificó en macOS con «un programa local en un perfil temporal», no con Claude Code real; con un programa que imprime poco texto y sin colores el problema de la CSP con xterm no se nota, y con Claude Code en Windows salta enseguida | — | — | — | — | E-C4 | 1/5 (E); coherente con los límites declarados por M (macOS, Windows sin probar) | Alta (causa del desvío) | Explica en parte por qué Matías no reprodujo la terminal rota (4.1) y por qué los drivers pasaron con la versión exacta de la máquina de quien implementó (E-B4). Decisión U-33 |
| Nadie tuvo a cargo la estructura de la navegación | La base (GUI-04) dejó una tabla de rutas global con marcadores y cada ficha solo reemplazó el suyo; la barra que cambia según el proyecto, que el Figma resuelve en «Componentes · barra lateral», no quedó en ninguna ficha | NAV-01 | — | G-45 | Gi-0a | E-C5 | 4/5 en el síntoma (JC, G, Gi, E); la causa de proceso es solo de E | Crítica (NAV-01 Bloqueante) | E-C5 agrega que las referencias de Orca, el widget de uso y las cinco propuestas parecen posteriores a las fichas (TBD: confirmar las fechas en Figma) |
| Roadmap `CHANGES.md` no reconciliado con el estado real | `CHANGES.md` marca GUI-12, GUI-13, GUI-15 y GUI-21 como «pendiente», pero esas ramas (ui15 a ui27) ya están mergeadas en `main-UI` según `git log` | — | — | — | Gi-7 | — | 1/5 (Gi); evidencia relacionada en E-C2 | Media (Gi-7 contexto) | Gi-7 supone que las fichas se dieron por cerradas sin portar el alcance visual completo del mockup aprobado ni las dos variantes de barra lateral. E-C2 aporta evidencia (17 de 23 archivados con diferencias). A verificar contra el repo (TBD). Decisión U-31 |
| Una ficha de alineación con el Figma por pantalla (propuesta P8) | Primero la barra lateral que cambia según el proyecto; después Proyectos, Fundación, Sesiones (chat) y Uso; cada ficha con dos condiciones nuevas: comparar la captura contra el nodo de Figma y no contra un mockup propio, y que la apruebe otra persona | — | — | — | — | E-P8 | 1/5 (E); en tensión con D-11 (4.11) | Alta | Decisiones previas (TBD): dónde va «Modo de trabajo» dentro de Active Delivery y si las acciones de agentes y backups vuelven a cada fila (Figma) o quedan en Operaciones. Decisión U-30 |

### 2.21 Figma: propuestas nuevas y tabla de parecido

| Tema | Qué pasa | IDs Juan Cruz | IDs Matías | IDs Gianfranco | IDs Giuliano | IDs Emiliano | Coincidencia | Severidad unificada | Notas |
|---|---|---|---|---|---|---|---|---|---|
| Las cinco propuestas del Figma no están (salvo la 1, en parte) | El Figma tiene cinco propuestas numeradas, cada una con su mini-pantalla: 1 «¿Qué querés crear?» (empezar por lo que la persona quiere resolver), 2 «Revisá antes de aplicar», 3 «¿Qué datos va a recibir el agente?», 4 «Claude está cerca del límite» (aviso de cupo), 5 «Prepará tu asistente» (guía de primer uso). Solo la 1 existe, en parte | — | — | — | — | E-M12 | 1/5 (E); parcial con NAV-03 y M-01 | Alta (E-M12 Importante) | La 4 depende de la fuente de cupo (U-6) y la 5 se relaciona con el onboarding (U-1, U-25). Decisión U-32 |
| Tabla «Figma contra la interfaz» y notas de la zona de referencias | Emiliano califica el parecido con el Figma por pantalla: Barra lateral Bajo; Proyectos Bajo; Agregar proyecto Medio (3 filas de inspección frente a 6); Catálogo Alto; Resumen Medio; Trabajo Medio; Fundación Bajo; Arneses Alto (faltan versiones); Documentos Alto; Sesiones Bajo; Esta máquina Medio; Uso Bajo. Las notas de la zona de referencias (Orca, OpenCode) piden: visualización de uso por modelos de IA (no está), ver PR y revisores (en Trabajo solo «Revisiones pedidas», y solo en modo equipo con origen GitHub), ventana emergente para agregar un proyecto (hoy es una página completa), selector de ejecución de agentes para trabajar en chat o terminal (existe como desplegable) y lector Markdown (está y se parece) | — | — | — | — | E-F | 1/5 (E); contrastable con G-21 a G-39 | (TBD) | Es la única calificación cuantitativa de parecido; en las filas por tema se citan sus datos como «E-F». No hay equivalente en las otras cuatro fuentes con esa escala |

---

## 3. Hallazgos únicos de una sola fuente

Se listan los IDs que no tienen contraparte en las otras cuatro fuentes leídas (las cuasi coincidencias parciales están en la matriz).

### 3.1 Solo Juan Cruz (lectura de código)

| ID | Una línea |
|---|---|
| NAV-12 | `aria-current` solo coincide con la ruta exacta; «Agregar proyecto» y «Modelos por fase» no resaltan nada |
| NAV-17 | Casi todos los textos viven en diccionarios locales y hay textos fijos (13 archivos) |
| NAV-19 | La pantalla «Todavía no está disponible» es código muerto |
| SES-06 | Entrada de teclado y datos binarios mal tratados (`onBinary`, pegado grande) |
| SES-07 | Sin atajos de la app ni recuperación de foco en la terminal |
| SES-14 | El error 409 `shared_directory` de Fundación se pierde |
| SES-18 | El chat no persiste ni recupera la conversación (últimos 128 eventos en memoria) |
| VIS-01 | Contenido cortado a la derecha por el grid `auto` |
| VIS-04 | Pie de la barra monoespaciado y cortado |
| VIS-07 | Foco invisible dentro de contenedores con `overflow:hidden` |
| VIS-10 | Falta el tono neutro en `Insignia` y `Aviso` |
| VIS-13 | Bordes de control y tarjeta bajo 3:1 |
| VIS-14 | Selector ES/EN en fila propia, sin ancla visual |
| VIS-15 | Selección activa y hover de la barra casi indistinguibles |
| VIS-16 | Nueve breakpoints distintos, sin tokenizar |
| VIS-17 | Medidas fuera del linter |
| VIS-18 | Sombras sin usar, diálogos sin sombra ni backdrop |
| VIS-19 | Estados `:active`, `:hover` y `disabled` incompletos |
| VIS-20 | Reduced-motion deja el spinner congelado |
| VIS-21 | Íconos mínimos y duplicados |
| VIS-22 | Base de 13 px y áreas táctiles bajo 44 px |
| VIS-23 | Foco global con anillo blanco duro sobre la barra |
| VIS-24 | Riel sin separación entre grupos; títulos de grupo como `h2` |
| VIS-25 | Insignias sin padding vertical y con texto de 11 px |
| VIS-26 | `Aviso` sin ícono ni borde |
| VIS-29 | Documentos: botones del árbol sin hover |
| VIS-30 | `design-system/` y la documentación desalineados de lo entregado |
| VIS-31 | Fuentes y tema (`color-scheme`, salto de ancho de la mono) |

### 3.2 Solo Matías (con la app ejecutada)

| ID | Una línea |
|---|---|
| M-16 (QA-15) | Escape no cierra el menú móvil (P3) |
| M-18 (QA-17) | Una carpeta vacía basta para listar `kb-creator` como propio |
| M-21 (QA-20) | Elegir un ejemplo descarta la consigna propia |

### 3.3 Solo Gianfranco (comparación con Figma y fichas)

| ID | Una línea |
|---|---|
| G-23 | Figma tiene la cabecera «Active Stack · Panel local · v0.9.2»; la app solo «Active Stack» (cercano a VIS-02, sin hallazgo equivalente sobre la versión) |
| G-26 | Fondo claro y tarjetas blancas «se parece»; con espaciados y títulos distintos (observación de coincidencia, no defecto) |
| G-37 | Documentos, Operaciones y Uso sobran en la barra respecto del Figma |
| G-61 | Ítem vacío en la lista original de «Arneses» |
| G-62 | ¿Existe la PWA mencionada en el bloque de uso? |

### 3.4 Solo Giuliano

Ninguno de sus IDs queda sin contraparte en las otras cuatro fuentes. Los más aislados:

| ID | Una línea |
|---|---|
| Gi-5 | Seis implementaciones del mismo estado vacío, con dos textos («Ver proyectos» e «Ir a Proyectos»); contraparte parcial en NAV-03 y VIS-27 |
| Gi-7 | `CHANGES.md` marca GUI-12/13/15/21 «pendiente» y sus ramas ya están mergeadas; contraparte parcial en E-C2 |

### 3.5 Solo Emiliano

| ID | Una línea |
|---|---|
| E-P4 | Variables `CLAUDECODE` y `CLAUDE_CODE_*` heredadas: el Claude de adentro del panel no guarda el historial |
| E-P5 | Cupo de Claude desde la statusline (`rate_limits.five_hour` y `rate_limits.seven_day`), no desde el hook Stop |
| E-m3 | Agentes y Operaciones tardan unos 10 s cada vez que se entra |
| E-m5 | Con «Usar la carpeta actual» la confirmación igual habla de worktree y rama |
| E-C3 | Todo se aprobó en un día y por una sola persona |
| E-C4 | La verificación no se hizo con agentes reales en Windows |
| E-M12 | Las cinco propuestas nuevas del Figma (contraparte parcial en M-01 y NAV-03 solo para la propuesta 1) |
| E-P8 | Una ficha de alineación por pantalla verificada contra el nodo de Figma y aprobada por otra persona (en tensión con D-11) |
| E-F | Tabla de parecido «Figma contra la interfaz» y notas de la zona de referencias |

### 3.6 Retirados de las listas del v1

Por tener ahora contraparte en una fuente nueva se retiraron de 3.1 a 3.3: SES-02 (causa en E-B1, Gi-4), SES-11 (E-B3), SES-13 (Gi-3), SES-16 (E-B3, E-P3), SES-23 (E-M4), VIS-27 (Gi-5), M-01 (E-M12, parcial), M-07 (E-B4), M-10 (E-F), M-22 (E-m1) y G-33 (E-m4, E-m6).

---

## 4. Discrepancias y contradicciones entre fuentes

| N.º | Tema | Lado A | Lado B | Cuál parece correcta / estado |
|---|---|---|---|---|
| 4.1 | Terminal «negra» y «pantalla negra al abrir» | SES-01/SES-03 y G-11: terminal negra, a veces vacía durante segundos | M-15: «el fondo negro mostró un prompt real, por lo que ese color no demuestra un bloqueo»; G-11 la marca como observación del equipo no reproducida | Parcialmente reconciliable: el tema por defecto de xterm es negro (visible en el código: `new Terminal` sin `theme`). Que quede **vacío durante segundos** no está reproducido (TBD); SES-03 es una hipótesis de carrera inferida del código **Actualización v2:** Emiliano reprodujo la pantalla negra, las líneas encimadas y la última línea cortada en Windows 11 con Claude Code real (E-B1) y Giuliano contó 20 a 37 errores de CSP idénticos por sesión nueva (Gi-4). La causa es la CSP (`default-src 'self'` sin `style-src`, `controls.go:12`) más xterm sin `theme` y con `fontFamily` por variable CSS (`TerminalViewport.tsx:75`): **resuelve la hipótesis SES-02/SES-03 en lo esencial.** Explica por qué Matías no la vio: verificó en macOS con un prompt simple, y E-C4 señala que con poco texto y sin colores la CSP no se nota. La carrera PTY/xterm de SES-03 deja de ser necesaria para explicar lo observado, pero sigue sin verificarse (TBD). |
| 4.2 | Cierre de sesiones y «Sesión anterior» | SES-08, SES-09, G-13, G-42: no se puede cerrar la siguiente; solo dice «Sesión anterior» | Matías abrió y cerró dos terminales seguidas con «Cerrar terminal»; «Sesión anterior» identificaba la archivada | Compatibles según el código: SES-09 apunta a que el botón de cierre se oculta en sesiones archivadas (`!sesion.archived`); Matías cerró sesiones activas. Falta la prueba de G-42 (tres sesiones, cerrar la del medio). (TBD) **Actualización v2:** Emiliano lo reprodujo en Windows (E-B2): al cerrar, la selección salta a `siguientes[0]` (`SesionesTerminal.tsx:143`), que puede ser una sesión archivada, y el botón se oculta con `!sesion.archived` (`SesionesTerminal.tsx:202`); en `test-interfaz` quedaron cuatro pestañas «Claude Code · 1» a «· 4» sin forma de sacarlas. Confirma SES-09 y G-13; Matías solo cerró sesiones activas. Queda (TBD) únicamente la prueba de G-42 con tres sesiones. |
| 4.3 | Contenido cortado o fuera del recuadro | VIS-01 (inferido del CSS) y G-08 (chat, observación del equipo no reproducida) | M-22: ninguna de las doce rutas a 390 px tuvo desborde horizontal; la pasada de alta por intención tampoco | (TBD): Matías usó datos vacíos y viewport estrecho; VIS-01 depende de contenido ancho (`pre`, xterm, tablas). Requiere probar con contenido real a 1440 px **Actualización v2:** Emiliano (E-B1) vio la última línea de la terminal cortada, pero no desborde horizontal de la página; VIS-01 sigue sin reproducción con contenido ancho. |
| 4.4 | «Esta máquina»: una entrada con cuatro pestañas o una entrada por pantalla | G-32, G-49 (ficha 10) y los marcos de Fusión: un ítem «Esta máquina» con cuatro pestañas (Agentes, Actualizaciones, Backups, Configuración) | NAV-11: «una entrada = una pantalla, sin pestañas redundantes»; separar `Maquina` en `AgentesMaquina` y `BackupsMaquina` | Contradicción de diseño, no de hecho: ambos ven la duplicación actual. Según el enfoque de Juan Cruz (el Figma como referencia de estructura general), la decisión es de producto: U-14 |
| 4.5 | Cuántas entradas tiene la barra | NAV-09: 17 entradas; VIS-24: 13 íconos | G-21: 14 ítems | G-21 es correcta. Verificado en `origin/main-UI:web/src/shell/rutas.ts`: la tabla `RUTAS` tiene 17 filas pero solo 14 tienen grupo (2 de interfaz, 6 de proyecto, 6 de máquina). NAV-09 contó la tabla entera; VIS-24 contó mal. NAV-11 también habla de «5 pantallas» de máquina, y son 6 **Actualización v2:** Emiliano cuenta 15 entradas fijas (E-M1, y «15 enlaces» en su prueba botón por botón); no coincide con las 14 con grupo verificadas en `rutas.ts`. Diferencia de una entrada sin explicar (TBD). |
| 4.6 | «Subir un nivel» en el selector | G-16: «el selector del panel no tiene subir» | M-03: dentro de una subcarpeta el botón sí aparece; desaparece al volver al HOME. NAV-07: solo existe si `carpeta.path` no es vacío | M-03 y NAV-07 coinciden con el código. G-16 es una simplificación: el límite real es que no se puede salir del HOME ni elegir otra unidad |
| 4.7 | Medida de la barra angosta de Figma | M-02: 66 px en los dos marcos v2 | VIS-03: «unos 44 px» en `p13a.jpg`; el riel real de la app es 56 px | Matías midió en los marcos a 1440 px; Juan Cruz estimó desde capturas de 486 px, que él mismo declara aproximadas. Preferible 66 px (TBD hasta medir en Figma) |
| 4.8 | Conteo de botones crudos y de `Boton` | VIS-05: 8 sitios en 6 archivos (el resumen del anexo C dice «6»; la tabla de síntomas dice 8) | G-01: 7 archivos, incluye `Pestanas.tsx` | Diferencia menor: Gianfranco incluye `Pestanas.tsx`; Juan Cruz lo trata dentro de VIS-08. Un barrido con la prueba que pide la ficha 1 lo resuelve **Actualización v2:** Emiliano (E-M11) cuenta 65 usos de `<Boton>`, 8 `<button>` sueltos y 17 `<select>` nativos en 7 pantallas; el 8 coincide con VIS-05. |
| 4.9 | Conteo de severidades internas de Juan Cruz | El resumen del anexo C dice 3 críticos, 8 altos, 14 medios, 6 bajos | El detalle de los 31 hallazgos da 2 críticos, 9 altos, 15 medios, 5 bajos | Prevalece el detalle por hallazgo. El encabezado del anexo es el que está desactualizado |
| 4.10 | Qué tan lejos está del Figma el estilo base | G-26: fondo claro y tarjetas blancas «se parece»; G-31: Catálogo «es la más parecida» | VIS-18: superficie plana frente al Figma (sombras sin usar); VIS-28: iniciales de un solo color en Catálogo | Compatibles: coinciden en estructura y difieren en pulido. Juan Cruz mide en detalle y Gianfranco compara a ojo; no es contradicción |
| 4.11 | Qué hacer con los mockups | Fichas de Gianfranco: «mockup antes de implementar si la política lo exige»; ficha 5 pide «capturas lado a lado con el frame elegido» | Sección 6 de Juan Cruz y D-11: pasar a `system-only`, contratos por pantalla, Figma como referencia de tono y estructura | La rama `ui-politica-system-only-UI` ya tiene `Mode: system-only` en `design-system/README.md` y la nota en `GUI-00.md`, pero son cambios **sin commit** en el worktree y no están en `main-UI`. Hasta que se integre, rige `system-and-mockups` (revisión 2 aprobada el 2026-12-01). Las fichas deben leerse como si «frame» fuera referencia, no especificación píxel a píxel **Actualización v2:** Emiliano (E-C1, E-P8) va en sentido contrario a D-11: atribuye la brecha a que el mockup de cada ficha reemplazó al Figma y pide comparar cada captura contra el nodo de Figma, con aprobación de otra persona. Es una decisión de producto (U-30, U-11). |
| 4.12 | Prioridad del chat y la terminal | SES-01, SES-03, SES-04, SES-05 (Altas); G-41 (ficha 2) y G-42 (ficha 3) en la primera tanda | M-15 (terminal) P2; Matías pone P1 a M-04, M-07 y M-20 | No contradice: Matías tiene datos reales y prioriza el riesgo de actuar sobre el proyecto equivocado y la recuperación del chat. Ver orden en 6 **Actualización v2:** los Bloqueantes de Emiliano (E-B1 terminal, E-B3 chat de Claude, E-B4 chats de Codex y OpenCode) elevan la terminal y los chats a Crítica; el orden de la sección 6 los adelanta. |
| 4.13 | Estado «Consultando trabajo» | G-28: «a veces queda varios segundos» | Matías: estado transitorio que no demuestra carga bloqueada ni ausencia de revisiones | Misma observación, interpretaciones distintas. (TBD) |
| 4.14 | Nombre del proyecto en el título de las pantallas | Gi-0c: Resumen y Arneses muestran el nombre del proyecto como título (verificado en la app); Trabajo, Sesiones, Fundación y Documentos no | NAV-05 (h1 fijo, sin ruta ni migas) y E-M1 («ninguna pantalla dice a qué proyecto y carpeta pertenece»); M-11: Resumen sin ruta | (TBD): verificar en la app corriendo. Compatible si Resumen y Arneses muestran el nombre pero no la ruta de carpeta. En cualquier caso 4 de 6 pantallas no dicen de qué proyecto son (Gi-0c) |
| 4.15 | Cuántas comprobaciones tiene la inspección al agregar una carpeta | M-10: el diseño tiene cinco comprobaciones con fuente y rama | E-F: el Figma tiene 6 filas (Git, Fundación, Roadmap, Diseño, Workspace OpenSpec, Reglas de agente) con «Listo» o «Falta»; la app muestra 3 | (TBD): contar en el nodo de Figma. Las dos fuentes coinciden en que la app muestra 3 (Git, OpenSpec y Fundación) y en que faltan |
| 4.16 | Alto de la terminal | SES-04: 256 px fijos; M-15: 721×252 px (macOS) | E-B1: unos 170 px a 1440×900 (Windows) | Compatibles en lo importante: caja chica y fija. La diferencia probablemente viene de plataforma y de que la terminal sin CSP no se medía bien; (TBD) volver a medir tras corregir la CSP |
| 4.17 | «Verificar» en Actualizaciones | G-33: Verificación solo con botón y sin lista OK/Aviso | E-m4: «Verificar» corre unos 60 chequeos con 2 «No disponible»; Matías: Actualizaciones «en línea con el diseño» | Probablemente G describió la pantalla antes de ejecutar la verificación (TBD). Emiliano la corrió y vio la lista |
| 4.18 | Favicon | Gi-6: primero 401 y después 404 en cada carga | E-m2: 404 en cada carga | Compatible: Emiliano solo cuenta el 404; el 401 puede ser la primera petición sin la cookie de acceso (TBD). El problema es el mismo: `/favicon.ico` no se sirve |
| 4.19 | Fuente de datos del cupo de Claude | SES-22 y D-6 (Juan Cruz): hook Stop para terminal y `app-server` para Codex; G-59: los hooks son más simples | E-P5 y E-MEJ8: el hook Stop no recibe el cupo (solo sesión y ruta del transcript) y AgentAPI leería `/usage` como texto; propone la statusline; para Codex, `app-server` ya funciona (probado) | Corrige la recomendación del v1: el hook Stop sirve para tokens, no para porcentajes de cupo. La statusline está documentada pero sin prueba en vivo (TBD). Ver U-6 |
| 4.20 | Cantidad de errores de consola por la CSP | Gi-4: entre 20 y 37 por sesión nueva | E-B1: 191 en la prueba, unos 190 acumulados | Compatibles: distinto alcance del conteo (por sesión nueva frente al total acumulado de la prueba) |
| 4.21 | Cómo se lanza el chat de Claude | SES-16: `claude --print` con configuración, slash-commands y MCP deshabilitados | E-B3: sin la variable `ACTIVE_STACK_CLAUDE_VERIFY_PERMISSIONS=1`, Claude corre con `--permission-mode plan --tools ""` (`chat.go:53`) | Compatibles: son dos restricciones del mismo arranque; E-B3 localiza la que apaga la edición (TBD si el modo con la variable conserva las restricciones de SES-16) |

### Correcciones respecto del v1

Lo que el v1 afirmaba y las fuentes nuevas corrigen o matizan. El resto del v1 se conserva sin cambios.

| Tema | El v1 decía | El v2 dice |
|---|---|---|
| Causa de la terminal negra | SES-01 (sin tema) y SES-02 (fuente por variable CSS, hipótesis) y SES-03 (carrera PTY/xterm, hipótesis); «pantalla negra» como observación del equipo no reproducida | Causa raíz identificada y probada: CSP sin `style-src` más xterm sin `theme` y con `fontFamily` por variable CSS (E-B1, E-P1, Gi-4). La pantalla negra está reproducida en Windows. SES-02 queda parcialmente resuelta (falta aislar la fuente); SES-03 no es necesaria para explicar lo visto |
| Cierre de sesiones | Prueba de G-42 pendiente; compatible con lo de Matías | Reproducido por Emiliano con causa en el código (E-B2); 4.2 queda resuelta a favor de SES-09 y G-13 |
| Reproducción de observaciones del equipo | G-11 (pantalla negra) y G-13 (cierre) sin reproducir | Ambas reproducidas por otras fuentes (E-B1, Gi-4, E-B2). Siguen sin reproducir G-08 (chat que se sale del recuadro) y «Sesión anterior» fuera de lo de E-B2 |
| M-07, 409 del chat de Codex | «El 409 en entorno aislado no determina la causa» | Causa probable en el driver: versión alfa exacta (E-B4); no se confirmó que el 409 sea el mismo síntoma (TBD) |
| Cobertura de pantallas | Gianfranco no verificó Proyectos, Agregar proyecto, Documentos, Operaciones ni Uso | Las cubren Giuliano (Gi-1) y Emiliano (E-M2, E-F, E-M4, prueba botón por botón de Operaciones y Documentos) |
| Windows | M-03 dejó Windows sin validar; «sin probar» en los límites de Matías y Gianfranco | Emiliano probó en Windows 11 el selector (E-M6) y la terminal (E-B1) |
| Fuente del uso | U-6: Juan Cruz recomienda hook Stop para terminal | El hook Stop no recibe el cupo (E-P5); ver 4.19 y U-6 |
| Identidad del proyecto en el título | NAV-05: ninguna pantalla lo muestra (h1 fijo) | Giuliano dice que Resumen y Arneses sí muestran el nombre (Gi-0c); (TBD), ver 4.14 |
| Severidad de terminal y chats | SES-01, SES-03 y SES-15 Alta | Crítica por los Bloqueantes de Emiliano (E-B1, E-B3, E-B4) |
| Máximo de coincidencia | 3/3 | 5/5; todas las coincidencias se recalcularon sobre cinco fuentes |
| Orden de implementación | Terminal en el paso 2; cimientos visuales primero | Terminal legible y drivers adelantados al paso 1 (bajo riesgo, alto impacto), sección 6.3 |
| Hallazgos únicos | SES-02, SES-11, SES-13, SES-16, SES-23, VIS-27, M-01, M-07, M-10, M-22 y G-33 eran de una sola fuente | Tienen contraparte; ver 3.6 |

---

## 5. Decisiones pendientes unificadas

Se deduplican D-1 a D-11 (Juan Cruz), G-55 a G-60 y G-61/G-62 (Gianfranco), las decisiones implícitas en Matías y las que aportan Giuliano y Emiliano (U-26 a U-33, y ampliaciones a U-1 a U-23). «Bloquea» indica qué trabajo no debería empezar sin cada una. Las marcadas «(governance ALTO)» siguen la regla del proyecto: proponer y esperar revisión antes de escribir.

| N.º | Decisión | Origen | Recomendación o estado en las fuentes | Bloquea |
|---|---|---|---|---|
| U-1 | Pantalla de entrada: «Agregar proyecto» o «¿Qué querés resolver?»; estado de la máquina y elegir o crear proyecto antes de cualquier pantalla de proyecto | D-1 (Juan Cruz); implícita en M-01; E-M12 (propuesta 1), E-F (ventana emergente) | Juan Cruz recomienda entrada con estado de máquina y elección de proyecto. M-01 pide consigna → Empezar → ejemplos, con carpeta y clon como accesos secundarios Emiliano: de la propuesta 1 del Figma solo existe en parte «¿Qué querés resolver?» (faltan las tarjetas de ejemplo con datos ficticios) y una nota del Figma pide una ventana emergente para agregar un proyecto (hoy es una página completa). | NAV-03, M-01, M-21 |
| U-2 | Proyecto activo en la URL (`#/proyectos/<id>/…`) | D-2; implícita en M-20; Gi-0a, Gi-0b, E-M1 | Sí (Juan Cruz). M-20 pide además cubrir otra pestaña y proyecto eliminado Gi-0a y E-M1 piden además dos barras (global, nodo 57:764, y de proyecto, nodo 57:706) con barra angosta de íconos en Sesiones: decidir si se adopta ese modelo (U-12). | NAV-01 a 05, ficha 6, M-20, todo lo de proyecto, Gi-0a a Gi-0c, Gi-5, E-M1 |
| U-3 | Selector de carpeta: diálogo nativo desde el servidor local y mecanismo | D-3; G-58; implícita en M-03; E-P7, E-M6 | Sí, con revisión de seguridad antes de codificar (gobernanza ALTO). Mecanismo (TBD): `osascript`, PowerShell/COM, `zenity` o `kdialog` (propuesta de NAV-07). M-03 pide validar Windows y macOS Emiliano concreta el mecanismo: endpoint local que abre el diálogo del sistema (`FolderBrowserDialog` por PowerShell en Windows, `osascript choose folder` en macOS), porque el navegador no entrega rutas absolutas; no probado. Confirmó el síntoma en Windows (E-M6). **(governance ALTO)** | NAV-07, ficha 8, M-03, E-M6 |
| U-4 | Sesiones archivadas: ¿se pueden olvidar? ¿se conserva historial por defecto y cuánto? | D-4; SES-09; E-B2, E-P6 | Cerrar debe borrar o permitir «olvidar»; hoy no hay endpoint E-P6: X en cada pestaña que borre los metadatos de `~/.active-stack/gui/` y seleccione la activa más cercana. | SES-08, SES-09, ficha 3, E-B2 |
| U-5 | «Modo de trabajo» fuera del formulario y cómo se elige SDD/ODD dentro del flujo de Active Delivery; botón «Abrir sesión» desde una ficha | D-5; G-56; M-06; E-m7, E-MEJ7 | Sí (Juan Cruz y Gianfranco). Matías: requiere acordar el contrato de Active Delivery Emiliano: antes de tocar el formulario hay que decidir cómo se conecta con Active Delivery (TBD). | SES-12, M-06, ficha 9, ficha 5, E-m7 |
| U-6 | Fuente del uso de la suscripción: AgentAPI o hook Stop (y qué pasa con la PWA) | D-6; G-59; G-62; E-P5, E-M4, E-MEJ8 | Juan Cruz recomienda hook Stop para terminal y `app-server` para Codex. Gianfranco: hooks son más simples pero tocan la configuración del usuario (backup previo, marcadores idempotentes, sin leer credenciales). Cupo de Claude: tratamiento bajo los términos de Anthropic (TBD) **Actualización v2 (E-P5):** el hook Stop no recibe el cupo (solo sesión y ruta del transcript) y AgentAPI leería la pantalla de `/usage`, que cambia de formato; Emiliano propone leer el cupo de Claude de la statusline (`rate_limits.five_hour.used_percentage` y `rate_limits.seven_day.used_percentage` con `resets_at`) con un script instalado como arnés, con backup y markers, que escribe `~/.active-stack/usage.json`, y mostrar «sin dato» si falta una ventana (issue anthropics/claude-code #45133). Para Codex ya funciona `account/rateLimits/read` de `codex app-server`. Opciones a decidir: statusline (Claude), hook Stop (solo tokens), AgentAPI. No probada en vivo (TBD). **(governance ALTO: toca la configuración del usuario)** | SES-22, ficha 14, E-M4, E-P5 |
| U-7 | Versiones de arneses: fuente de verdad y de «última versión»; qué es «versión» de un arnés que es un archivo de configuración | D-7; G-60; M-19; E-M8 | Primero mostrar solo la instalada, la comparación en rojo después. Nunca inventar un número; cubrir catálogo remoto inaccesible (M-19) E-M8: las versiones reales viven en el registro de instalación (embebida, SHA clonado o binario externo), no en el catálogo. | SES-19, ficha 12 (paso 2) |
| U-8 | Modelo de Codex: ¿lista cerrada mantenida por Active Stack o consulta en vivo? ¿se agrega al driver? | D-8; SES-17; M-08; E-M3, E-P2 | Sí al driver. Si el proveedor no expone modelos, explicar dónde configurarlo (M-08) E-P2 probó que `codex app-server` responde `model/list` con 3 modelos y sus esfuerzos: la consulta en vivo es viable sin lista cerrada. | SES-17, ficha 13, M-08, E-M3, E-B4 |
| U-9 | Logo provisorio y chip «PROVISORIO» | D-9 | Rehacer el SVG | VIS-02, VIS-04 |
| U-10 | Contradicción documental: 7 pasos de fundación (`ARCHITECTURE.md` §4.2) o 8 fases (skill vigente) | D-10 | Seguir la skill vigente | Fundación (NAV-06, SES-24, ficha 11) |
| U-11 | Política del proyecto: de `system-and-mockups` a `system-only`, con contratos por pantalla | D-11; E-C1, E-P8 | Sí, con contratos y criterios escritos antes de implementar y verificación visual con la app corriendo. Solo el usuario puede pedirlo (ya pedido el 2026-12-02); falta integrar la rama `ui-politica-system-only-UI` **Tensión con Emiliano (E-C1, E-P8):** pide comparar cada ficha contra el nodo de Figma y no contra un mockup propio, con aprobación de otra persona; ver U-30 y 4.11. | Todo el trabajo visual; cómo se leen las fichas de Gianfranco |
| U-12 | Frame de Sesiones a seguir: «Proyecto · Sesiones» (barra completa) o «Sesiones v2» (barra de íconos y panel «Acción») | G-55; M-02; VIS-03; Gi-0a, E-M1 | (TBD). Matías mide la barra v2 en 66 px E-M1: el Figma muestra barra angosta de íconos en Sesiones. | Ficha 5, SES-10, SES-13, M-02 |
| U-13 | Destino de «Documentos», «Operaciones» y «Uso» en la navegación | G-57 | (TBD). Juan Cruz lo propone como pestaña del proyecto para Documentos (propuesta §7) | Ficha 6, VIS-24 |
| U-14 | «Esta máquina»: una entrada con cuatro pestañas (Figma, G-49) o una entrada por pantalla (NAV-11) | Implícita (discrepancia 4.4); E-M9, E-P8 | (TBD) E-P8: decidir si las acciones de agentes y backups vuelven a cada fila (Figma) o quedan en Operaciones (TBD). | Ficha 10, NAV-10, NAV-11 |
| U-15 | Paleta de la terminal: tema fijo oscuro tipo Claude Code o clara con los tokens de la GUI | SES-01 («decisión de producto: sí»); G-11, G-41; E-B1, E-P1, Gi-4 | Gianfranco pide clara y con tokens `--as-color-*`; Juan Cruz deja abierta la paleta y señala que `--as-term-*` no existe y la fuente mono está `(TBD)` E-P1: pasar un `theme` con los colores del sistema de diseño y un nombre de fuente concreto (`"JetBrains Mono"`, Consolas, monospace) en lugar de `var(--as-font-mono)`. Depende de U-26: con la CSP actual ningún tema se aplica (E-MEJ1). | SES-01, SES-02, ficha 2, E-B1 |
| U-16 | Cerrar una sesión viva: ¿se pide confirmación porque se mata el proceso? | SES-08 | Sí (Juan Cruz) | SES-08, ficha 3 |
| U-17 | Chat de Claude: ¿perfil «con skills» tras verificación o documentar la limitación? | SES-16 | (TBD): tensión entre seguridad y utilidad, gobernanza ALTO Relacionada con U-28 (E-B3, E-P3: edición apagada por variable de entorno). | SES-16 |
| U-18 | Preferencias: qué ajustes puede gestionar cada driver, cuáles se delegan al agente, si Codex tendrá modelos por fase y «Restablecer» | M-23; SES-20; G-35 | Acordar y enlazar preferencias iniciales y por fase E-M3 (prueba botón por botón): «Modelos por fase» aplica solo a Claude. | M-23, SES-20, ficha 10 (Configuración) |
| U-19 | Panel «Acción»: conectar el proveedor (`openspec status`, ficha) u ocultarlo hasta que exista | SES-13; Gi-3 | (TBD) Gi-3 confirma que el panel «Acción» tiene modo de trabajo y un marcador de OpenSpec. | SES-13, ficha 5 |
| U-20 | Fundación: ¿se puede editar el pedido? ¿variantes elegibles en la GUI? ¿qué hacer con las fases coordinadas (Roadmap)? | SES-24; M-12; E-M7, Gi-2 | (TBD) E-M7: el Roadmap no se puede pedir por separado, «Abrir terminal» abre una sesión nueva cada vez y no se puede revisar el pedido de cada fase tras lanzarlo; el Figma tiene casilla por fase, variante y «Ejecutar fase». | SES-24, M-12, ficha 11 |
| U-21 | Chat: alcance del composer en la fase F6 y si el chat pasa a ser una sesión más con varias en paralelo | SES-11, SES-15, SES-18; E-B3, Gi-2 | «Sí» como decisión de producto (Juan Cruz); alcance concreto (TBD) | SES-11, SES-15, SES-18, ficha 4 |
| U-22 | Semántica del arnés: coincidencia inferida, instalación verificada y uso activo | M-18 | Distinguir los tres estados y mostrar la fuente | M-18, ficha 12 |
| U-23 | Alcance de la lista de Proyectos: filtros por equipo y atención, bandeja de pendientes | M-09; Gi-1, E-M2 | (TBD); depende del modo equipo Gi-1 y E-M2: el Figma tiene contadores, buscador, filtros Todos / Te necesitan / Equipo, tarjetas con insignias y panel «Te necesitan». | M-09, NAV-15 |
| U-24 | G-61: ¿falta algo en la lista original de «Arneses»? | G-61 | Duda abierta (TBD) | Ficha 12 |
| U-25 | Pendientes documentales de la guía: orden instalación de máquina frente a creación de proyecto, si `team-mode` y `memory-policy` son obligatorias, alcance proyecto/máquina de la instalación de agentes, y publicación por hitos frente a integrar `main-UI` solo con la interfaz terminada | Anexo A §5 de Juan Cruz | (TBD) | NAV-03, U-1 |
| U-26 | CSP del servidor: ¿permitir `style-src 'self' 'unsafe-inline'` para los estilos de xterm? **(governance ALTO)** | Gi-4; E-B1, E-P1, E-MEJ1 | Emiliano propone agregar `style-src 'self' 'unsafe-inline'` en `internal/gui/server/controls.go:12`; probado desde el navegador (191 a 0 errores). xterm no admite nonce. Riesgo bajo: solo estilos, los scripts siguen en `self`. **Proponer y esperar revisión antes de escribir.** | E-B1, Gi-4, SES-01 a SES-03, U-15, todo tema de terminal |
| U-27 | Versiones de los drivers: mínimo de protocolo o comprobación de `initialize` en lugar de igualdad exacta (Codex `0.171.0-alpha.13.2`; OpenCode solo 2.x), y cómo se verifica con versiones reales | E-B4, E-P2, E-C4 | Sí (Emiliano): versión mínima o comprobar que `initialize` responde (probado con Codex 0.167.1); confirmar la causa de OpenCode con el registro ACP (TBD). Nivel de governance del código de drivers (TBD); proponer con diff mínimo y pruebas con más de una versión | E-B4, M-07, M-08, E-M3, E-M4 |
| U-28 | Edición del chat de Claude: encender `claude.NewPermissionVerification` por defecto, ofrecerlo en Configuración o dejarlo apagado | E-B3, E-P3, Gi-2; relacionada SES-16 | E-P3: encenderlo por defecto o como opción. Solo se probó que el aviso desaparece; el flujo de aprobación con diff no se probó. Tensión con la decisión de seguridad deliberada de SES-16 (U-17) (TBD) | E-B3, Gi-2, ficha 4 |
| U-29 | Variables heredadas: filtrar `CLAUDECODE` y `CLAUDE_CODE_*` al lanzar agentes | E-P4 | Sí (Emiliano), como ya se filtran otras en `subscriptionEnv()`; probado. Mientras tanto, arrancar el panel desde la terminal propia | Historial del Claude de adentro del panel |
| U-30 | Verificación contra el Figma: ¿una ficha de alineación por pantalla comparada con el nodo de Figma y aprobada por otra persona? | E-P8, E-C1, E-C3 | Emiliano: sí. Tensión con U-11 (Figma como referencia y contratos por pantalla) (TBD) | Cómo se verifica cada pantalla |
| U-31 | Reconciliar `CHANGES.md` con el estado real y decidir qué hacer con los 17 cambios archivados con «Visual verify: differences» | Gi-7, E-C2 | (TBD): reabrir fichas, abrir fichas de brecha o aceptar las diferencias; verificar primero contra el repo | Paso 0 de la sección 6 |
| U-32 | Alcance de las cinco propuestas del Figma | E-M12 | (TBD): cuáles se implementan y en qué orden; solo la 1 existe en parte | Paso 11 de la sección 6 |
| U-33 | Verificación con agentes reales en Windows y macOS al cerrar cada ficha de sesiones o drivers | E-C4, E-B4 | Emiliano: las verificaciones previas no corrieron con agentes reales ni en Windows (TBD cómo se exige) | Cierre de las fichas de sesiones, chat y drivers |

---

## 6. Enfoque de trabajo y orden de implementación unificado

### 6.1 Enfoque (tomado de la sección 5 y 6 de Juan Cruz)

- **Objetivos y sistema de diseño en lugar de un mockup por pestaña.** Tres capas, de más fija a más libre: (1) sistema de diseño (tokens, `Boton` con todas sus variantes, formularios, pestañas, tarjetas, estados vacío/carga/error, insignias, tipografía, modo angosto de la barra); (2) reglas de estructura (proyecto primero, qué es del proyecto y qué es de la máquina, cada pantalla dice su proyecto y su carpeta, un solo patrón de estado vacío, un solo texto para «elegí un proyecto»); (3) un **contrato por pantalla** (objetivo, a qué pertenece, contenido mínimo, acciones, estados, fuente de datos), libre en la forma. Los contratos de partida están en la tabla de la sección 6 de Juan Cruz y las filas con (TBD) necesitan revisión.
- **Política `system-only`.** Ya existe en la rama `ui-politica-system-only-UI` (`design-system/README.md` con `Mode: system-only`, `Revision: 2` y `Approval: approved (2026-12-01)` sin tocar, más una nota en `GUI-00.md`), pero son cambios sin commit en el worktree y la política vigente sigue siendo `system-and-mockups` hasta que se integre. Hay que registrarla también en `.active-orchestrator-state.json` según Juan Cruz.
- **Verificación sin mockups.** Criterios de aceptación verificables por pantalla; verificación visual con la app corriendo a 390×844 y 1440×900 en cada iteración; **Impeccable** como bucle (auditar, criticar, pulir, volver a capturar) por pantalla, con las skills y el procedimiento de la sección 6.4; registro de decisiones cuando algo se aparta del Figma.
- **Salvedad conservada: el Figma pasa a ser referencia** de tono, estructura general (barra, conmutador de proyecto, composer del chat) y de lo ya aprobado en D1 a D16 de GUI-00; **deja de ser una especificación píxel a píxel**. Esta salvedad vale para los criterios «capturas lado a lado con el frame» de las fichas de Gianfranco y para los «Esperado» de Matías: son referencia estructural, no copia literal. Varios elementos del Figma no tienen cómo implementarse hoy (versión de arneses, modelo de Codex, uso) y copiarlos obligaría a inventar datos, algo que el proyecto prohíbe («ningún dato sin una fuente real»).
- **Tensión nueva con Emiliano (E-C1, E-P8, U-30).** Emiliano atribuye la brecha con el Figma a que cada mockup reemplazó al Figma y pide verificar cada ficha contra el nodo del Figma y con aprobación de otra persona. Juan Cruz propone el Figma como referencia de tono y estructura y contratos por pantalla. Las dos posturas comparten que el mockup propio no debe ser la única vara; la diferencia es cuánta fidelidad pixel a pixel se exige. Queda como decisión (U-11, U-30). Hasta resolverla, la verificación visual del paso 1A y de los siguientes se hace con la app real a 390×844 y 1440×900 y, donde existe, contra el nodo de Figma.

### 6.2 Cruce de los cinco órdenes

| Fuente | Orden propuesto |
|---|---|
| Juan Cruz (sec. 5) | 1 Cimientos visuales (VIS-01, 02, 05, 06, 07, 11, 12, 13); 2 Shell y proyecto primero (NAV-01 a 05, 08 a 11, VIS-03, 04, 14, 15, 24); 3 Fundación y carpetas (NAV-06, 07, SES-24); 4 Ciclo de vida de sesiones (SES-08, 09, 11); 5 Terminal (SES-01 a 07); 6 Chat (SES-15, 16, 18); 7 Active Delivery (SES-12, 13); 8 Agentes, arneses y uso (SES-17, 19 a 23). Cada bloque arranca escribiendo el contrato de sus pantallas |
| Gianfranco (sec. 5) | 1.ª tanda independiente: fichas 1, 2, 3, 13; 2.ª: fichas 4 y 6; 3.ª: fichas 7, 10, 11, 12, 15 en cualquier orden; 4.ª: ficha 9 y luego la 5; aparte con revisión de seguridad: fichas 8 y 14 |
| Matías (prioridad de regresión) | M-20 (historial entre proyectos), M-04 (destino de Fundación), M-07 (recuperación del chat), M-21 (preservar borrador); luego los P2 y, al final, M-16 (P3) |
| Giuliano | No propone un orden. Señala como bug a corregir la CSP («conviene corregirlo»), el contexto de proyecto fantasma (Gi-0a, Gi-0b, Gi-0c) y la reconciliación del roadmap (Gi-7) |
| Emiliano («Qué arreglar primero») | 1 La terminal (P1): cambio chico, ya probado, desbloquea los bloques 1 y 5; la CSP es governance ALTO: proponer y esperar revisión. 2 Los agentes que hoy no arrancan (P2, P3, P4): versiones de Codex por rango, control de versión de OpenCode, edición de Claude y variables heredadas. 3 Ciclo de vida de sesiones (B2, M5; P6). 4 La barra lateral según el proyecto (M1). 5 Una ficha de alineación con el Figma por pantalla (Proyectos, Fundación, Sesiones y Uso primero), verificada contra el Figma y revisada por otra persona. Decisiones pendientes: fuente del cupo, dónde va «Modo de trabajo» y si el servidor puede abrir el explorador nativo |

Puntos de contacto: las cinco fuentes ponen primero lo que no depende de nada (botones y sistema visual; terminal y ciclo de vida de sesiones) y dejan para el final Sesiones completa (ficha 5), por sus cuatro dependencias, y lo que toca configuración del usuario (selector nativo, hooks o statusline de uso). La diferencia está en dos momentos. Primero, la identidad del proyecto: Juan Cruz y Gianfranco la sitúan en el bloque 2; Matías la sitúa como P1; no es una contradicción si la identidad del proyecto se separa en dos pasos. Segundo, **la terminal**: Juan Cruz la deja en el bloque 5, Gianfranco en su primera tanda (ficha 2), Matías la pone P2 y Emiliano primera. La causa raíz de la CSP, que el v1 no tenía, cambia el cálculo: la terminal pasa de «pulido visual» a «cambio chico y probado que desbloquea otros bloques». Emiliano es el único que ordena explícitamente por riesgo e impacto, y es el criterio que el v2 adopta para el paso 1.

### 6.3 Orden único propuesto, con dependencias

Cambio respecto del v1: se insertan dos pasos de bajo riesgo y alto impacto (1A, 1B y 1C) antes de los cimientos visuales, y se agrega el paso 11 (alineación con el Figma y propuestas nuevas). El paso 1 no depende del paso 0, salvo la revisión de la CSP (governance ALTO). La numeración del v1 se desplaza: v1 1A y 1B pasan a 2A y 2B; v1 2 a 8 pasan a 3 a 9; v1 9 pasa a 10.

| Paso | Qué | Cubre (IDs) | Depende de | Desbloquea |
|---|---|---|---|---|
| 0 | **Política, contratos y reconciliación.** Integrar `system-only` (U-11) o la alternativa de verificación contra el Figma (U-30); escribir las reglas de estructura y los contratos por pantalla; resolver U-1, U-2 y U-14, que gobiernan todo lo demás; reconciliar `CHANGES.md` con el estado real de `main-UI` y decidir qué hacer con los cambios archivados con diferencias (U-31). Sin código de producto. Corre en paralelo con el paso 1 | D-11, D-1, D-2; Gi-7; E-C1, E-C2, E-C3, E-P8 | Aprobación del responsable | Pasos 2A a 11 |
| 1A | **Terminal legible (bajo riesgo, alto impacto).** (i) **Proponer y esperar revisión** del cambio de CSP, `style-src 'self' 'unsafe-inline'` en `internal/gui/server/controls.go:12`: **governance ALTO, no se escribe sin aprobación** (U-26). (ii) Con la CSP aprobada, en `TerminalViewport.tsx` pasar `theme` con los tokens del sistema de diseño, un nombre de fuente concreto en lugar de `var(--as-font-mono)` y el alto disponible (`calc(100vh - 260px)` probado). (iii) Verificar con Claude Code real en Windows y macOS, sin errores de CSP en la consola. Sin la CSP, ningún tema se aplica (E-MEJ1) | Gi-4; E-B1, E-P1, E-MEJ1, E-MEJ5; SES-01, SES-02 (aislar la fuente), SES-03 (reevaluar), SES-04 (alto); G-11, G-41; M-15 | U-26 (revisión), U-15 (paleta) | Bloques 1 y 5 de MEJORAS; paso 3 (resto de la terminal) |
| 1B | **Drivers y arranque (bajo riesgo, alto impacto).** Aceptar las versiones de Codex por rango o por comprobación de `initialize` (hoy exige exactamente `0.171.0-alpha.13.2`); revisar el control de versión de OpenCode (solo 2.x, causa probable a confirmar con el registro ACP); quitar `CLAUDECODE` y `CLAUDE_CODE_*` al lanzar agentes; que `usage_http.go` explique el fallo en lugar de responder vacío; servir el favicon sin autenticación. Con esto el chat de Codex arranca y el cupo y los modelos de Codex pasan a ser alcanzables | E-B4, E-P2 (parte de driver), E-P4, E-m2, E-C4; Gi-6; M-07 (arranque fallido, probable misma causa, TBD) | U-27, U-29, U-33; probar con varias versiones reales | Pasos 4 y 8 |
| 1C | **Edición del chat de Claude.** Decidir U-28 y, si procede, encender `claude.NewPermissionVerification` por defecto (`chat.go:52`) o como opción en Configuración | E-B3, E-P3; Gi-2 (parte); SES-16 | U-28, U-17 | Paso 4 |
| 2A | **Cimientos visuales.** Layout del shell (grid sin desborde), logo, `Boton` con todas las variantes y estados, foco visible, jerarquía tipográfica global, estilos globales de formulario (incluido un componente de campo común) y borde de control. Incluye ficha 1 | VIS-01, 02, 04, 05, 06, 07, 11, 12, 13, 19; G-01, G-02, G-40; E-M11, E-MEJ1 | Paso 0 (la prueba de «ningún `<button>` crudo» se acuerda aquí) | Ficha 4 (chat), todas las capturas comparativas, pasos 3 a 7 |
| 2B | **Contexto de proyecto (parte lógica).** Proyecto activo validado y en la URL; guarda `RequiereProyecto` con un solo texto y un solo componente de estado vacío; barras global y de proyecto separadas, con la de proyecto solo cuando hay proyecto elegido; encabezado común con nombre y ruta. Es el tramo P1 de Matías: M-20 y M-04 | NAV-01 a 05, 18; M-20, M-04, M-05, M-01 (si se decide U-1); G-03, G-04, G-06, G-21, G-22, G-45; Gi-0, Gi-0a, Gi-0b, Gi-0c, Gi-5; E-M1, E-MEJ2, E-C5 | Paso 0 (U-2); en paralelo con 2A salvo choque en `shell/Distribucion` y `Navegacion` (coordinar) | Fichas 7, 10, 11, 12, 15; pasos 5 a 7 |
| 3 | **Sesiones: ciclo de vida y resto de la terminal** (independiente de 2A y 2B). Cerrar cualquier sesión (X en cada pestaña, borrar metadatos de `~/.active-stack/gui/`, seleccionar la activa más cercana) y registro de historial; no recargar el búfer (offset por sesión) y crear el PTY con el tamaño real; ampliar; teclado. Incluye ficha 3 y M-17 | SES-03 a 09; G-09, G-12, G-13, G-42; M-15, M-17; E-B2, E-M5, E-P6, E-MEJ4 | U-4, U-16; el paso 1A para el tema | Ficha 5 (Sesiones completa) |
| 4 | **Chat.** Recuperación del arranque fallido (M-07, P1), composer y recuadros del estilo, chat como sesión, persistencia | SES-11, 15, 16, 18; M-07; G-08, G-10, G-43; E-B3, E-MEJ6 | Ficha 1 (paso 2A); pasos 1B y 1C; U-17, U-21. La parte de arranque fallido no depende del estilo y puede adelantarse | Ficha 5 |
| 5 | **Pantallas de proyecto con contrato** (en cualquier orden, una por rama): Proyectos como tablero (Gi-1, E-M2), Fundación (ficha 11), Arneses con versión (ficha 12, solo «mostrar la instalada» primero), Resumen y Trabajo (ficha 15), Documentos y alta de carpeta | NAV-06, 08, 14, 15, 16; SES-14, 19, 24; M-09, M-10, M-11, M-12, M-18, M-19; G-27 a G-31, G-50, G-51, G-54; Gi-1; E-M2, E-M7, E-M8, E-M10 | Paso 2B; U-7, U-10, U-20, U-22, U-23 para sus partes | Ficha 5 (datos reales de unidad de trabajo) |
| 6 | **Barra lateral contraíble y «Esta máquina».** Ficha 7 y ficha 10 (agentes con acciones por fila y panel de instalación, backups con crear, renombrar y restaurar, configuración, verificación), pestañas unificadas, estados «No disponible» explicados | NAV-09 a 13; VIS-03, 08, 15, 24; M-02, M-13, M-14, M-23; G-07, G-32 a G-35, G-37, G-38, G-39, G-46, G-49; E-M9, E-m4, E-m6 | Paso 2B (ficha 6); U-13, U-14, U-18 | — |
| 7 | **Modo de trabajo y pantalla Sesiones del diseño.** Ficha 9, luego ficha 5 (pestañas por sesión, barra de ruta y rama, panel de autorizaciones y «Acción / Detalles», selectores) | SES-10, 12, 13; M-06; G-14, G-15, G-36, G-44, G-48; Gi-2, Gi-3; E-m7, E-MEJ7 | Fichas 1, 2, 3, 4 (pasos 2A, 1A, 3, 4) y 9; U-5, U-12, U-19; pasos 2B y 5 (Trabajo) para datos reales | — |
| 8 | **Codex y modelos** (pista paralela). Modelos desde `app-server`, cupo de Codex, modelo en el chat | SES-17, 20; M-08; G-19, G-35, G-52; E-M3, E-M4 (parte Codex), E-P2, E-MEJ8 | Paso 1B (versión del driver); U-8; para el selector de modelo del chat, el paso 4 | — |
| 9 | **Rama aparte con revisión de seguridad previa (governance ALTO):** selector nativo de carpeta (ficha 8) y fuente de uso, incluido el cupo de Claude por statusline y los hooks (ficha 14) | NAV-07; SES-22, 23; M-03; G-16, G-17, G-20, G-47, G-53; E-M6, E-P5, E-P7, E-MEJ3 | U-3 y U-6; no bloquean ni son bloqueadas por el resto | — |
| 10 | **Pulido y regresión.** i18n unificado, tokens, breakpoints y linter, accesibilidad (Escape en el menú, áreas táctiles), cabecera móvil, preservar el borrador en el alta, texto de confirmación de carpeta, tiempo de detección de Agentes y Operaciones, íconos, `design-system/` al día, `contraste.test.ts` ampliado | NAV-12, 17, 19; VIS-09, 10, 14 a 18, 20 a 31; M-16, M-21, M-22, M-01; E-m1, E-m3, E-m5 | Pasos anteriores | — |
| 11 | **Alineación con el Figma y propuestas nuevas.** Fichas de alineación por pantalla comparadas con el nodo del Figma (primero barra, Proyectos, Fundación, Sesiones y Uso) y las cuatro propuestas del Figma que faltan (revisión antes de aplicar, datos que recibe el agente, aviso de cupo, guía de primer uso); ventana emergente para agregar proyecto; checklist de parecido de E-F | E-P8, E-M12, E-F | U-30, U-32; pasos 2B, 5, 6, 7 y 9 (la propuesta 4 depende de U-6) | — |

**Reglas que cruzan todos los pasos:** una rama por bloque desde `main-UI` con PR a `main-UI` (nunca a `main`); contrato de la pantalla escrito antes de implementar; captura de la app real a 390×844 y 1440×900 y sin errores de consola en cada iteración (la consola sin errores de CSP es criterio explícito desde el paso 1A); verificación con agentes reales y con más de una versión de cada agente (U-33); los casos de prueba de Matías se usan como criterios de aceptación (por ejemplo M-20: A → listado → B → Atrás dos veces = A y Adelante dos veces = B); las partes que escriban configuración del usuario o cambien el modelo de seguridad del servidor (CSP, selector nativo, hooks o statusline de uso, instalación y restauración desde Esta máquina) piden backup previo y **revisión antes de escribir (governance ALTO)**.

**Qué bloquea qué (resumen):** U-26 bloquea el paso 1A (sin CSP corregida ningún tema de la terminal se aplica). U-27 y U-29 bloquean el paso 1B. U-28 bloquea el paso 1C. U-2 y la ficha 6 (paso 2B) bloquean las fichas 7, 10, 11, 12 y 15 y la identidad en Fundación. La ficha 1 (paso 2A) bloquea la ficha 4. La ficha 5 espera a las fichas 1, 2, 3, 4 y 9, y a U-12. U-3 y U-6 bloquean las fichas 8 y 14, que además requieren revisión de seguridad. U-7 y G-60 bloquean solo el paso 2 de la ficha 12 (comparar y marcar en rojo). U-30 y U-32 bloquean el paso 11.

### 6.4 Skills de diseño: instalación y uso (añadido el 2026-12-02)

Sin mockups por pantalla, la calidad visual depende de un bucle de diseño y de skills que lo sostengan. Esta sección fija cuáles, de dónde salen y cómo se usan. El procedimiento operativo (comandos, preguntas iniciales, criterios por goal) está en [Estado.md](Estado.md#skills-de-diseño).

| Skill | Origen | Versión fijada | Rol |
|---|---|---|---|
| **Impeccable** (Apache-2.0) | `pbakaus/impeccable`, instalación con `npx impeccable install` | npm `4.13.0` (commit `3add552` del 2026-12-02) | **Núcleo.** Bucle: `critique`, `audit`, `polish`, `animate`. Detector contra la app levantada (`npx impeccable detect http://localhost:<puerto>`) y hook que revisa cada archivo de UI editado |
| **emil-design-eng** (MIT) | `emilkowalski/skills`, subcarpeta `skills/emil-design-eng` | commit `e8a175de22ae1e49370fc144c1f3bb9aeedf988d` (el del catálogo de Active Stack) | **Núcleo.** Animación y detalles de interacción |
| design-taste-frontend-v1 (MIT) | `Leonxlnx/taste-skill`, subcarpeta `skills/taste-skill-v1` | commit `b482f7a970abb98c4108d4a9f761e458c64cefc8` (catálogo) | Respaldo. Criterio estético base |
| frontend-design | `anthropics/skills`, subcarpeta `skills/frontend-design` | commit `6e83444ffacecd38b93d1be8381967de84a427f6` (2026-12-02) | Respaldo. Guía general |

- **Alcance.** Las cuatro sirven en Claude Code, Codex, OpenCode y Antigravity. La instalación de Impeccable es **global** (en la máquina de quien trabaja), para no meter archivos de terceros en el repo. Instala el agente, tras aprobarlo en la tanda inicial; el hook de Impeccable escribe en la configuración del usuario y se aprueba aparte.
- **El sistema de diseño aprobado manda.** Las skills proponen y `design-system/` decide. Si una propuesta se aparta de los tokens (color, fuente, espaciado, movimiento), se sigue el sistema; si el cambio conviene, se sube la `Revision:` del sistema y se registra. Nunca se aplica en silencio.
- **Bucle por pantalla** (G2, G4, G5, G6; G1 solo una pasada liviana): implementar con las skills cargadas, capturar a 390×844 y 1440×900, auditar y criticar, correr el detector contra la app levantada, pulir y animar, recapturar y registrar. **Máximo dos vueltas por pantalla.**
- **Movimiento con propósito.** Duraciones y curvas salen de `tokens.css`; se respeta `prefers-reduced-motion`; no se anima la terminal (xterm).
- **Contexto de Impeccable.** `/impeccable init` escribe `PRODUCT.md` (y `.impeccable/config.json`); `/impeccable document` escribe `DESIGN.md`. El agente responde lo que pregunte `init` con `docs/gui/propuesta.md` y marca `(TBD)` lo que no pueda inferir, sin preguntar. `DESIGN.md` se deriva de `design-system/` y no lo contradice.
- **Respaldo.** Si falta Impeccable, se usa la primera disponible de las otras tres; si no hay ninguna, una lista manual (jerarquía, contraste, foco, estados vacío/carga/error, movimiento y responsive). Siempre se anota en «Validaciones para el usuario». Nunca se pregunta durante un goal.
- **Límite.** El detector y el hook de Impeccable trabajan sobre HTML y CSS en navegador: sirven para esta interfaz web, no para la TUI.

---

## 7. Cobertura

Verificación hecha con un script (`check_v2.py`, Python ejecutado con `-I`, que lee este mismo archivo) que extrae las columnas de IDs de la sección 2 y las compara con la lista esperada de cada fuente. Se reejecutó sobre el archivo final y el resultado es el de la tabla.

| Fuente | Rango de IDs | IDs en la fuente | IDs ubicados en la matriz (sección 2) | Fuera de la matriz |
|---|---|---|---|---|
| Juan Cruz, navegación | NAV-01 a NAV-19 | 19 | 19 | 0 |
| Juan Cruz, sesiones y agentes | SES-01 a SES-24 | 24 | 24 | 0 |
| Juan Cruz, sistema visual | VIS-01 a VIS-31 | 31 | 31 | 0 |
| Matías | M-01 a M-23 (= QA-01 a QA-22, con M-05 = QA-04b) | 23 | 23 | 0 |
| Gianfranco | G-01 a G-62 | 62 | 62 | 0 |
| Giuliano | Gi-0 (con Gi-0a y Gi-0b), Gi-0c, Gi-1 a Gi-7 | 11 | 11 | 0 |
| Emiliano | E-B1 a E-B4, E-M1 a E-M12, E-m1 a E-m7, E-P1 a E-P8, E-C1 a E-C5, E-MEJ1 a E-MEJ8, E-F | 45 | 45 | 0 |
| **Total** | | **215** | **215** | **0** |

- Filas de la matriz: **73** (distribuidas en 21 tablas temáticas, secciones 2.1 a 2.21). Cada ID aparece al menos una vez en las columnas de IDs; varios aparecen en dos o más filas por tocar dos temas. De esas filas, 19 son nuevas respecto del v1: temas que ninguna fuente anterior cubría (CSP y xterm, favicon, drivers de Codex y OpenCode, chat de Claude sin escritura, variables heredadas, cupo de Claude por statusline, los puntos de proceso, las propuestas del Figma, el roadmap, entre otros).
- Decisiones de Juan Cruz: D-1 a D-11 (11) aparecen en la sección 5 como U-1 a U-11. Decisiones y dudas de Gianfranco: G-55 a G-60 en U-12, U-13, U-3, U-5, U-6 y U-7; G-61 en U-24; G-62 en U-6. Los pendientes documentales del anexo A de Juan Cruz van en U-25. Las decisiones que aportan Giuliano y Emiliano van en U-26 a U-33 y en ampliaciones de U-1 a U-23 (origen anotado en cada fila).
- Los 22 tickets de Matías (QA-01 a QA-22, más QA-04b) están representados por su hallazgo M-xx, que incluye el alcance y el criterio de aceptación del ticket en el texto original (anexado aparte).
- Giuliano: `Gi-0` es la sección 0 completa (agrupa `Gi-0a` y `Gi-0b`); `Gi-0c` es la sección 0b del documento. Emiliano: la sección «Fundación (fuera de los bloques)» del contraste con MEJORAS se cubre con `E-M7`, porque `E-MEJ1` a `E-MEJ8` corresponden a los ocho bloques numerados del documento.
- IDs que no se pudieron ubicar: **ninguno**.
- Fuera de cobertura: las figuras e imágenes de los documentos de Matías y Gianfranco, las 11 imágenes de Giuliano y las 20 de Emiliano (solo se leyó el texto), y el archivo Figma, que no se abrió en este trabajo.

---

# Anexos: textos completos de cada fuente

Se conservan íntegros para que no se pierda ningún detalle. Los de Giuliano y Emiliano se leyeron desde archivos HTML exportados, sin sus imágenes.


---

## Anexo A. Informe de Juan Cruz (auditoría con subagentes, 74 hallazgos, enfoque y decisiones)

### Auditoría de la interfaz visual de Active Stack

Fecha: 2 de diciembre de 2026 · Base analizada: `origin/main-UI` (`50998b6`) · Método: lectura de código y de documentación con 4 subagentes, contra la guía del equipo, `docs/gui/propuesta.md` y las capturas de Figma de `docs/gui/img`.

**Límites.** No se levantó la app ni se hizo build (`web/dist` está vacío), así que nada se verificó en el navegador. SES-02 es hipótesis. La guía se leyó vía resúmenes de WebFetch, no en texto literal; las fases de la fundación se completaron con la skill `active-orchestrator`. Las medidas de Figma son aproximadas (capturas de 486 px de ancho). Los hallazgos son 74 en total: 19 de navegación (NAV), 24 de sesiones y agentes (SES) y 31 visuales (VIS).

---

#### 1. Diagnóstico en una página

La interfaz no se parece al Figma por **cuatro causas de fondo**, no por 74 defectos sueltos.

1. **El modelo "proyecto primero" no existe en el código.** La guía separa lo que es de un proyecto (fundación, trabajo, sesiones, arneses propios, documentos) de lo que es de la máquina (agentes, actualizaciones, backups, configuración, uso). El shell dibuja siempre ambos grupos (NAV-01). El proyecto activo es un id suelto en `sessionStorage` que nadie valida ni muestra (NAV-02), y no hay onboarding (NAV-03). Ahí nace "¿Resumen de qué proyecto?". Es la raíz de lo que viste en tu captura.
2. **Se descarta información que el backend ya entrega.** Fundación recibe `purpose`, `requirements`, `skill` y `variants` de cada fase y no los muestra (NAV-06, SES-24). El catálogo y el estado de instalación no traen versión de los arneses (SES-19). La pantalla promete más que el contrato, o el contrato más que la pantalla, según el caso.
3. **El sistema visual está incompleto, no ausente.** Los tokens se usan bien y casi no hay valores hardcodeados. Faltan variantes de botón, estilos globales de formulario, jerarquía tipográfica, tono neutro y modo angosto de la sidebar (VIS-03, 05, 06, 11, 12). Y hay defectos estructurales del layout que cortan el contenido (VIS-01).
4. **La terminal y el chat se hicieron como utilidades, no como pantallas del diseño.** xterm sin tema (SES-01), tamaño fijo (SES-04), reproducción completa del búfer al entrar (SES-05), chat con textarea expansible (SES-15). El ciclo de vida de las sesiones tiene un bug de fondo: se guarda un archivo por sesión que nunca se borra (SES-09).

#### 2. Hallazgos que explican lo que ya viste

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

#### 3. Los 12 más graves (orden de impacto)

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

#### 4. Decisiones que necesitan tu criterio (en una sola tanda)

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

#### 5. Orden de implementación sugerido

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

#### 6. Cambio de enfoque propuesto: objetivos y sistema de diseño, no un mockup por pestaña

**Qué planteó Juan Cruz (2 de diciembre).** Definir un mockup para cada pestaña antes de escribir el código limita lo que puede aparecer durante la implementación. Conviene partir de objetivos y de las características principales de la interfaz, con instrucciones básicas sobre lo que debe tener cada pestaña. El diseño visual se apoya solo en el sistema de diseño y en algunos parámetros fijos. No haría falta un mockup por pantalla.

##### Lo que dice la evidencia de esta auditoría

- **A favor.** Una parte importante de los 74 hallazgos no viene de un Figma defectuoso. Viene de pantallas que se armaron sin un contrato claro: cinco textos distintos para "elegí un proyecto" (NAV-03), información que el backend entrega y la pantalla descarta (NAV-06, SES-24), ocho botones fuera del componente (VIS-05). Un mockup no habría evitado eso. Además, varios elementos del Figma no tienen cómo implementarse hoy (versiones de arneses, modelo de Codex, uso de la suscripción), y copiar el mockup literal obliga a inventar datos.
- **Riesgo si se elimina todo mockup.** Sin una referencia, cada pantalla se decide en el momento y vuelve la deriva que hoy se ve. La deriva ya ocurrió con mockups de por medio, así que el problema real es la falta de verificación visual contra algo concreto, no la existencia del mockup.
- **Contradicción con lo aprobado.** El proyecto está en modo `system-and-mockups` (`design-system/README.md`, revisión 2 aprobada el 1 de diciembre), y GUI-00 aprobó D1 a D16 con el Figma como fuente. Cambiar a `system-only` es una revisión de la política del proyecto. Solo la puede pedir el usuario de forma explícita, y se registra en `.active-orchestrator-state.json`, en el README del sistema de diseño y en GUI-00. No es un salto de un mockup puntual.

##### Propuesta: tres capas, de más fija a más libre

1. **Sistema de diseño (fijo).** Tokens, `Boton` con todas sus variantes, formularios, pestañas, tarjetas, estados vacío, de carga y de error, insignias, tipografía y modo angosto de la sidebar. Se completa primero (hallazgos VIS). Es lo único que se revisa con rigor visual.
2. **Reglas de estructura (fijas).** Salen de la guía y de la auditoría: proyecto primero, qué es del proyecto y qué es de la máquina, cada pantalla dice su proyecto y su carpeta, un solo patrón de estado vacío, un solo texto para "elegí un proyecto". Se escriben una vez y valen para todas las pantallas.
3. **Contrato por pantalla (libre en la forma).** Una ficha corta por pestaña, sin dibujo: objetivo, a qué pertenece (proyecto o máquina), contenido mínimo, acciones, estados que debe cubrir y fuente de datos. El diseño concreto se resuelve al implementar, con el sistema de diseño y las capturas de la app real.

El Figma pasa a ser referencia de tono, estructura general (sidebar, conmutador de proyecto, composer del chat) y de lo que ya se aprobó en D1 a D16. Deja de ser una especificación píxel a píxel.

##### Cómo se evita que vuelva la deriva sin mockups

- **Criterios de aceptación por pantalla**, verificables: "muestra nombre y carpeta del proyecto", "sin proyecto muestra el estado vacío estándar", "cubre carga, error y vacío".
- **Verificación visual con la app corriendo** en cada iteración (390x844 y 1440x900), comparando contra el sistema de diseño y el contrato. Es el paso que hasta ahora faltó.
- **Impeccable como bucle de iteración**: auditar, criticar, pulir y volver a capturar. Se usa por pantalla, no una sola vez.
- **Registro de decisiones.** Lo que se aparta del Figma queda anotado con su motivo, para no perderlo ni repetir la discusión.

##### Contratos mínimos propuestos (a confirmar; lo no documentado va como TBD)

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

##### Decisión nueva

| # | Decisión | Recomendación del análisis |
|---|---|---|
| D-11 | Pasar la política del proyecto de `system-and-mockups` a `system-only` y reemplazar los mockups por contratos de pantalla | Sí, con contratos y criterios de aceptación escritos antes de implementar y verificación visual en cada iteración. Se registra en el README del sistema de diseño, en el estado del orquestador y en GUI-00 |

Con este enfoque el orden de implementación de la sección 5 se mantiene, pero cada bloque arranca escribiendo el contrato de sus pantallas en lugar de pedir un mockup.

---

### Anexos: informes completos de cada área



---

#### Anexo A. Modelo conceptual (guía)

#### Informe: modelo conceptual de Active Stack (para auditar la interfaz visual)

Fuentes leídas: guía https://active-stack-guia-equipo.vercel.app/ (v0.9.1; es UNA sola página con anclas `#inicio #mapa #instalacion #arneses #fundacion #desarrollo #soporte`; el WebFetch devuelve solo resúmenes, no texto literal), SKILL.md de `active-orchestrator` (repo externo, pin 09c841e), `assets/skills/active-delivery/SKILL.md` y `references/team-delivery.md`, `ARCHITECTURE.md` (§2-§4), `AGENTS.md`/`CLAUDE.md`, `docs/gui/propuesta.md` (v2), `docs/gui/index.md`, `knowledge-base/entrega/GUI-00.md`.
Nota: las citas "Guía §X" apuntan a las secciones de la página de la guía (Entorno = `#instalacion`/`#arneses`, Fundación = `#fundacion`, Entrega = `#desarrollo`, Soporte = `#soporte`). Lo que no figura en las fuentes va como (TBD).

---

##### 1) Glosario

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

##### 2) Mapa proyecto vs máquina

###### 2.1 Pertenece SÍ O SÍ al PROYECTO (vive en/ligado a una carpeta de repo)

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

###### 2.2 Es GLOBAL de la máquina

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

###### 2.3 Zona gris / dependiente (importante para la auditoría)

- **Arneses**: se instalan por máquina/agente (global), pero el proyecto "hereda" y además tiene arneses propios; la vista por proyecto (P12) debe distinguirlos.
- **Instalación Project vs Machine**: Codex Machine entrega `$sdd-orchestrator` por skill administrada; "la instalación Project conserva su entrega legada" (ARCH §2.1). La existencia de destino proyecto para instalar/starters está documentada; el alcance exacto en la GUI es (TBD).
- **Memoria**: política se elige por proyecto, pero Engram es herramienta externa instalada en la máquina.
- **Agente predeterminado**: preferencia global; el agente de una sesión es por proyecto/sesión.
- **Aprobaciones pendientes y "Te necesitan"**: bandeja transversal a todos los proyectos (P1/F6) aunque cada aprobación pertenece a un proyecto.

---

##### 3) Flujos del usuario esperados

###### 3.1 Onboarding esperado (qué DEBERÍA haber antes que todo)

La fuente documenta la navegación Home → {Proyectos, Catálogo, Esta máquina}; Proyectos → {Agregar o crear, Un proyecto}; Un proyecto → {Resumen, Trabajo, Sesiones, Fundación, Arneses, Documentos}; Esta máquina → {Agentes, Actualizaciones, Backups, Configuración, Uso} (propuesta §4 "Navegación propuesta", D6: Documentos en el proyecto, Uso en Esta máquina).

Primer uso (propuesta F2 "primer uso: qué está listo, qué falta y un solo paso siguiente"; P1 "Primera vez: invitación a crear uno"):
1. Abrir `active-stack gui` (código de un solo uso, cookie; propuesta §3 "Cómo se abre").
2. Estado de la máquina: ver agentes (3 estados), dependencias, un único siguiente paso. Si no hay agente, se enlaza la guía oficial (no se instala desde el panel, D13).
3. Instalar/configurar el sustrato con vista previa y backup (Lite/Full/Custom).
4. **Seleccionar o crear proyecto** (abrir, crear o clonar; inspección en solo lectura; registrar fuera de la carpeta) ANTES de las pantallas de proyecto (Resumen, Trabajo, Sesiones, Fundación, Arneses, Documentos). Sin proyecto activo no hay contexto para esas pestañas: deberían mostrar estado vacío/invitación, no datos. El orden estricto "proyecto antes de todo" no está escrito literalmente; se deduce de que P1 es la pantalla de elegir en qué trabajar y de que las vistas por proyecto cuelgan de "Un proyecto". La relación exacta con la instalación de máquina (¿antes o en paralelo?) es (TBD).
5. Proyecto nuevo: ruta directa vs fundación (recomendación del orquestador, corregible); fundación con plan previsualizable y aprobación explícita.
6. Trabajo: confirmar identidad (modo equipo) → ver fichas → elegir ODD/SDD → abrir sesión en la ficha.
7. P3 "¿Qué querés resolver?" (F8): entrada alternativa por intención; decisión entre esta pantalla y "Agregar proyecto" como entrada = abierta (propuesta §7, F8).

###### 3.2 Instalación de máquina (Guía §Entorno; ARCH §4.1)
detectar OS/agentes/deps → elegir agente(s) → modo Lite/Full/Custom → resolver dependencias → backup → instalar externas + arneses → inyectar config con markers idempotentes → verificar. Siempre vista previa (`--dry-run`) antes de aplicar; cancelar antes de confirmar no deja efectos; fallo → rollback y qué se restauró (propuesta §4).

###### 3.3 Fundación (Guía §Fundación; active-orchestrator)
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

###### 3.4 Entrega por unidad de trabajo (active-delivery; Guía §Entrega)
1. Inicio/retomo de sesión (en modo equipo: validar, confirmar identidad, mostrar fichas, revisiones, dependencias).
2. Recomendar ODD o SDD en 1-2 frases tras inspección de solo lectura; ESPERAR confirmación del usuario antes de escribir (salvo modo explícito o handoff con modo ya confirmado). Duración no decide; las señales sí (contrato público/migración/multi-componente = SDD).
3. SDD: ciclo OPSX; si falta workspace, confirmar antes de `openspec init --tools <cliente>`; si el CLI no está, seguir en ODD.
4. ODD: acordar alcance/aceptación/verificación; handoff en `knowledge-base/entrega/<id>.md` si otra sesión/persona debe continuar; sin OpenSpec.
5. Promover ODD→SDD: pausar en el límite del alcance, explicar, pedir confirmación; no hace commits/stash/reset/cambios de rama por sí solo.
6. Medición: tiempo y tokens por rama desde la primera sesión; tras verificar merge, validador de uso; sin evidencia el cierre/archivo queda pendiente.
7. Conciliar roadmap (ClickUp opcional, con vista previa) al retomar/entregar/cerrar.
8. En modo equipo: una rama y un worktree por ficha; un agente por rama/directorio; PR a la rama que corresponda (en la GUI: `main-UI`).

###### 3.5 Trabajo en la GUI por fases (propuesta)
F1 ver catálogo/agentes/backups (solo lectura) → F2 administrar con vista previa+backup → F3 agregar/entender proyecto → F4 sesiones en terminal (worktree por sesión, aviso de carpeta compartida) → F5 fichas/revisiones/fundación ("Pedir fase al agente", no "Ejecutar") → F6 chat y aprobaciones con diff → F7 más agentes y uso → F8 intención y ajustes.

---

##### 4) Reglas que la UI debería respetar (checklist de auditoría)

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

##### 5) Ítems (TBD) o inconsistentes en las fuentes

- Contenido literal de la guía: solo accesible vía resumen; textos exactos de la página (p. ej. sección `#soporte`) no verificables palabra por palabra.
- Orden exacto instalación-de-máquina vs creación-de-proyecto en el onboarding de la GUI: (TBD); propuesta F8 deja abierta qué pantalla es la entrada (P3 vs P2).
- Si `team-mode` y `memory-policy` son obligatorias u opcionales: (TBD) (la tabla de la skill citada solo lista 8 fases).
- Alcance proyecto vs máquina de la instalación de agentes/arneses en la GUI: (TBD).
- ARCHITECTURE §4.2 (7 pasos con `openspec init`) vs skill active-orchestrator (8 fases, sin `openspec init`): desfasaje documental.
- Propuesta GUI es "sin aprobar" en su portada, pero GUI-00 aprobó D1-D16 (2026-11-30); donde difieran, valen las reglas y GUI-00 (index.md).
- Publicación por hitos (propuesta) vs integración de `main-UI` a `main` solo con la interfaz terminada (GUI-00, choque 1): la propuesta aún no se corrigió.


---

#### Anexo B. Navegación y estructura

#### Auditoría de arquitectura de información y navegación (GUI de Active Stack)

Alcance: `web/src` del worktree `scratchpad/ui-wt` (App, shell, screens, harnesses, generic). Solo lectura. Rutas relativas a `web/src` salvo indicación.
Referencia de diseño: `docs/gui/propuesta.md` (sección 4 "Navegación propuesta", líneas 275-296; F3, líneas 527-552; P1/P2/P9, líneas 700-830) y capturas `docs/gui/img/p01.jpg` y `p09.jpg`.

##### Cómo está construido hoy (resumen)

- La ruta vive en el hash (`shell/useRutaHash.ts`). La tabla `RUTAS` (`shell/rutas.ts:40-58`) es plana. Cada ruta tiene un `grupo` (`interfaz`, `proyecto`, `maquina`).
- El **proyecto activo no está en la URL**. Es un `sessionStorage["active-stack.current-project"]` (`screens/proyectosApi.ts:23-31`). Lo escriben solo dos sitios: al agregar un proyecto (`RegistroProyectos.tsx:121`) y al hacer clic en la lista (`RegistroProyectos.tsx:250`).
- `Navegacion.tsx` pinta los 3 grupos siempre, sin mirar si hay proyecto (`Navegacion.tsx:109-129`).
- `Pantalla.tsx` lee `proyectoActivo()` en cada render y cada pantalla resuelve a su manera el caso "sin proyecto".
- Las capturas pretendidas muestran lo contrario:
  - `p01` (sin proyectos): la sidebar solo ofrece Proyectos, Catálogo y Esta máquina.
  - `p09` (con proyecto): aparece un conmutador de proyecto arriba (nombre y ruta) y las entradas de proyecto solo ahí. Debajo del título van la ruta y la rama.

##### Hallazgos

###### NAV-01 · Bloqueante · Shell/sidebar · Los grupos "Proyecto" y "Esta máquina" se muestran sin proyecto elegido
- Evidencia: `shell/Navegacion.tsx:109-129` (mapea `GRUPOS` sin condición), `shell/rutas.ts:45-50` (6 rutas de proyecto en el grupo `proyecto`), `shell/Distribucion.tsx:159-181` (no recibe ni muestra proyecto).
- Actual: la sidebar siempre ofrece Resumen, Trabajo, Sesiones, Fundación, Arneses y Documentos aunque nadie haya elegido proyecto. Cada una abre una pantalla con su aviso de "elegí un proyecto". Nada en el marco indica qué proyecto está activo.
- Esperado (propuesta p01/p09): sin proyecto, solo Proyectos, Catálogo y Esta máquina. Con proyecto, un conmutador de proyecto (nombre y carpeta) y debajo sus 6 entradas. Fundación, Trabajo, Sesiones, Arneses y Documentos pertenecen SIEMPRE a un proyecto.
- Arreglo: añadir a `Ruta` un campo `requiereProyecto` (derivable de `grupo === "proyecto"`). Crear un contexto `ProyectoActivo` (id, nombre, ruta, estado validado). `Navegacion` oculta o deshabilita el grupo si no hay proyecto. Añadir un bloque "Proyecto activo" (nombre, ruta, "Cambiar") entre la marca y los grupos. Renombrar el grupo "Proyecto" al nombre del proyecto activo.

###### NAV-02 · Bloqueante · Shell/App · La selección de proyecto activo es implícita, sin validar y no visible
- Evidencia: `screens/proyectosApi.ts:25-31` (sessionStorage, sin validación ni evento de cambio); `RegistroProyectos.tsx:121` (agregar o crear selecciona en silencio el nuevo); `RegistroProyectos.tsx:122-124` (tras abrir una carpeta solo navega a `#/proyectos`); `RegistroProyectos.tsx:249-252` (la lista no marca cuál es el activo).
- Actual: no hay código que autoseleccione al cargar. Lo que parece "autoselección" (p. ej. `EjemploUI`) es el id que quedó guardado en la pestaña por un alta o clic previo. `sessionStorage` sobrevive a recargas pero no a pestañas nuevas, así que el comportamiento es distinto entre pestañas. Un id borrado o inválido solo da el error genérico "No se pudo leer el proyecto" (`harnesses/Proyecto.tsx:204`) y no se limpia. La persona nunca "eligió", y la UI no lo dice.
- Esperado: elección explícita y visible; si el id guardado ya no existe en el registro, se descarta; el estado es compartible.
- Arreglo: guardar el proyecto activo en `localStorage` o en la ruta (ver NAV-04). Validarlo contra `crearApiProyectos().listar()` al arrancar. Mostrarlo en el conmutador. En la lista, marcar el activo y ofrecer "Abrir" (no "seleccionar" implícito). Tras "Agregar al panel" ir a `#/p/<id>/resumen`.

###### NAV-03 · Bloqueante · Onboarding · No hay primer uso que obligue a elegir o crear proyecto
- Evidencia: `shell/rutas.ts:36` (`RUTA_INICIAL = "proyectos"`, bien) pero no hay ninguna guarda: `shell/Pantalla.tsx:296-345` renderiza cada pantalla de proyecto con `id = null`. `RegistroProyectos.tsx:243-253` solo da un `<p>` "Todavía no hay proyectos registrados".
- Actual: el estado vacío es texto plano con dos enlaces chicos. Las pantallas de proyecto muestran 5 avisos distintos para lo mismo: `harnesses/Proyecto.tsx:93` ("Elegí un proyecto registrado…" + "Ver proyectos"), `Trabajo.tsx:37,93` ("Seleccioná un proyecto…" + "Ver proyectos"), `SesionesTerminal.tsx:91`, `FundacionProyecto.tsx:293,405` ("Ir a Proyectos"), `DocumentosProyecto.tsx:23` ("Ir a Proyectos" / "Go to Projects").
- Esperado (p01): una pantalla de bienvenida con la acción principal "Crear tu primer proyecto" (Abrir, Crear o Clonar). El resto de la app queda bloqueado hasta tener un proyecto activo.
- Arreglo: componente único `RequiereProyecto` en `Pantalla.tsx` que envuelve las rutas con `grupo: "proyecto"`. Sin proyecto muestra el onboarding o redirige a `#/proyectos`. Texto y acción únicos (clave i18n compartida). Si hay 0 proyectos, mostrar el asistente Agregar directamente.

###### NAV-04 · Mayor · Rutas/hash · El proyecto no forma parte de la URL
- Evidencia: `shell/rutas.ts:45-50` (`resumen`, `trabajo`, … sin id); `shell/Pantalla.tsx:297-308` (`key={id}` sale de sessionStorage).
- Actual: `#/fundacion` significa cosas distintas según el estado oculto de la pestaña. No se puede compartir ni marcar un enlace a un proyecto. Dos pestañas con proyectos distintos se pisan la intención. Recargar en otra pestaña da "sin proyecto". La propuesta modela "Un proyecto → sus 6 pantallas" como jerarquía.
- Esperado: `#/proyectos/<id>/resumen|trabajo|sesiones|fundacion|arneses|documentos`.
- Arreglo: reemplazar la tabla plana por rutas con parámetro. `buscarRuta` debe resolver `proyectos/:id/<seccion>`. La sidebar arma los enlaces con el id activo. Mantener alias (`#/resumen` redirige al proyecto activo si existe).

###### NAV-05 · Mayor · Fundación · No dice a qué proyecto ni a qué carpeta pertenece
- Evidencia: `shell/Pantalla.tsx:320-327` (h1 = "Fundación" fijo); `screens/FundacionProyecto.tsx:411-446` (ningún nombre ni ruta; el payload de proyecto no se pide); `screens/FundacionProyecto.tsx:335` (solo recibe el id).
- Actual: la pantalla muestra fases y un formulario "Pedir fase" sin decir qué proyecto y qué carpeta se van a tocar. Lo mismo ocurre en Trabajo, Sesiones y Documentos: el h1 es el nombre de sección y no se identifica el proyecto (`Pantalla.tsx:301-309,338-345`).
- Esperado: encabezado común de proyecto en todas las pantallas del grupo (nombre, ruta absoluta, rama, como en `p09`), por ejemplo: "EjemploUI · E:\...\EjemploUI · Fundación".
- Arreglo: un `EncabezadoProyecto` (breadcrumb "Proyectos › EjemploUI › Fundación" + ruta con botón copiar) en `Pantalla` para todas las rutas de proyecto, alimentado por el contexto de NAV-01.

###### NAV-06 · Mayor · Fundación · No se puede revisar el pedido de cada fase antes de pedirlo; se descarta información que el backend ya entrega
- Evidencia: `screens/FundacionProyecto.tsx:264-273` (el tipo `Fase` trae `skill`, `purpose`, `requirements`, `variants`, `action`); ninguno se muestra (`FundacionProyecto.tsx:417-420` solo nombre y estado). El comando solo aparece en un modal tras "Revisar pedido" (`FundacionProyecto.tsx:435-446`) y solo de la fase del `<select>`. `required` tampoco se usa.
- Actual: la lista de fases es un `<dl>` pasivo (nombre y estado). Para ver qué pide cada fase hay que seleccionarla en un `<select>` y abrir el modal. Roadmap queda sin pedido y la explicación es una línea secundaria (`:431`).
- Esperado: cada fase es una fila expandible con propósito, requisitos, skill y variantes, y su pedido (comando) visible/copiable con acción "Pedir al agente" por fila.
- Arreglo: fusionar los dos paneles: lista de fases con `<details>` o tarjeta por fase (propósito, requisitos, comando), botón por fase, y el selector de agente único arriba. Renderizar `purpose`/`requirements`/`variants`. Marcar obligatorias con `required`.

###### NAV-07 · Mayor · Selector de carpeta · Confinado a la carpeta de usuario, sin "subir" efectivo, sin unidades
- Evidencia: back-end `internal/gui/providers/projects_http.go:21-64` (`directorySelection` resuelve todo relativo a `r.home` y abre un `os.Root` en el home); `projects_http.go:331-335` (`validProjectName` descarta carpetas que empiezan con "." y las que contienen `:`). Front-end `screens/RegistroProyectos.tsx:191-208` (diálogo propio) y `:195` (el botón "Subir un nivel" solo existe si `carpeta.path` es no vacío, es decir nunca en la raíz = home).
- Actual: el diálogo arranca en el home y no puede salir de él: no hay "subir" desde la raíz, no hay otras unidades (`E:\`), no hay campo para pegar una ruta, no hay migas navegables ni "carpeta nueva" para el origen Crear. Un proyecto en `E:\ESCRITORIO\...` es inalcanzable.
- Esperado: el explorador nativo de Windows (y su equivalente en macOS y Linux).
- Arreglo: nuevo endpoint autenticado `POST /api/v1/projects/pick-directory` que abre el diálogo nativo en el servidor local (127.0.0.1) y devuelve la ruta elegida, que se registra como carpeta confiable (la lectura posterior sigue confinada a carpetas registradas, tal como pide la propuesta, línea 549).
  - Windows: `IFileOpenDialog` con `FOS_PICKFOLDERS`, vía COM o PowerShell.
  - macOS: `osascript`.
  - Linux: `zenity` o `kdialog`.
  - Respaldo cuando no hay GUI: el selector actual con raíces (unidades en Windows), migas, "Subir" siempre activo, campo de ruta y carpetas ocultas opcionales.
  - Governance ALTO: el servidor debe validar `Origin` y `Host` y no aceptar rutas sin la interacción nativa.

###### NAV-08 · Mayor · Arneses/Resumen · Duplicación: pestaña "Arneses" dentro de Resumen y entrada "Arneses" en la sidebar
- Evidencia: `harnesses/Proyecto.tsx:175-218` (misma pantalla `VistaProyecto` para `resumen` y `arneses`; barra de pestañas `:206-209` con los dos enlaces); `shell/rutas.ts:45,49` (ambas rutas en la sidebar); `shell/Pantalla.tsx:296-299`.
- Actual: "Resumen" y "Arneses" aparecen a la vez como entradas de la sidebar y como pestañas dentro de la misma pantalla. Además, el h1 es `datos.name` en ambas vistas (`Proyecto.tsx:201`), así que dos pantallas distintas tienen el mismo título. Se suma el "Catálogo" global (`rutas.ts:44`), que son los arneses de la máquina, y la sección "Heredados de la máquina" dentro de Arneses de proyecto (`Proyecto.tsx:213-215`): tres vistas de "arneses" con ámbito poco claro.
- Esperado: Arneses vive solo como entrada del proyecto, con h1 "Arneses" y subtítulo con el proyecto; Catálogo queda claramente como "todos los disponibles en esta máquina".
- Arreglo: quitar la barra de pestañas (`Proyecto.tsx:206-209`). Dividir en `ResumenProyecto` y `ArnesesProyecto`. Cambiar el h1 por la sección y poner el nombre del proyecto en el encabezado común (NAV-05). Renombrar Catálogo a "Catálogo de arneses (máquina)" y enlazar desde Arneses ("Ver catálogo completo").

###### NAV-09 · Mayor · Sidebar · No se puede colapsar a solo íconos; los ítems no se expanden
- Evidencia: `shell/Distribucion.module.css:80-104` (iconos-solamente solo por `@media` de ancho 48-64rem) y `:106-137` (móvil con botón "Menú"); `shell/Distribucion.tsx:147,166-175` (el único estado es `abierto` para móvil). No hay estado persistente ni botón de colapsar.
- Actual: en escritorio la barra lateral siempre ocupa el ancho completo con 17 entradas (3 grupos); el modo de íconos depende del ancho de ventana. No existen ítems principales con subitems expandibles.
- Esperado: botón "Contraer" persistente (localStorage) que lleva a solo íconos con tooltip. Estructura jerárquica: ítem principal "Proyecto activo" (expansible con sus 6 secciones) y "Esta máquina" (expansible con sus 5 pantallas), más Proyectos y Catálogo.
- Arreglo: añadir estado `colapsada` (con `aria-expanded` y `aria-label`) y clase `.colapsada` que reutilice las reglas del bloque de ancho medio. Convertir cada grupo en un `<details>` o botón de acordeón con `aria-expanded`. En modo ícono, abrir un flyout o expandir al enfocar. Persistir en `localStorage` (con try/catch).

###### NAV-10 · Mayor · Esta máquina · Los h1 de la sección no coinciden con la entrada de la sidebar
- Evidencia: `shell/Pantalla.tsx:247-272` (Actualizaciones, Operaciones, Agentes y Backups usan `t("nav.grupo.maquina")` = "Esta máquina" como h1).
- Actual: al entrar en "Backups", "Agentes", "Actualizaciones" u "Operaciones" el título dice "Esta máquina". La persona pierde el "dónde estoy". Hay además dos pantallas distintas (Operaciones y Configuración) con ícono idéntico (`rutas.ts:53,55`, "engranaje").
- Esperado: el h1 es el nombre de la entrada (Backups, Agentes…) con migas "Esta máquina › Backups".
- Arreglo: usar `t(ruta.texto)` como h1 y un breadcrumb corto de grupo. Dar a Operaciones un ícono propio.

###### NAV-11 · Mayor · Esta máquina/Agentes/Backups · Pestañas internas duplican las entradas de la sidebar
- Evidencia: `screens/Maquina.tsx:36-86` (pestañas Agentes, Dependencias, Backups dentro de la misma pantalla) y `:99` (`inicial={mostrarBackups ? 2 : 0}`); `shell/Pantalla.tsx:265-272` (`key={ruta.ruta}` fuerza remontar al cambiar entre las dos rutas).
- Actual: "Agentes" y "Backups" son rutas de la sidebar y también pestañas de un mismo panel. Al elegir la pestaña "Backups" dentro de "Agentes" la URL no cambia, así que el enlace no es compartible. Tampoco hay ruta propia para "Dependencias". `UsoAgentes` (pantalla de máquina) lee el proyecto activo (`screens/UsoAgentes.tsx:83`), mezclando ámbitos.
- Esperado: una entrada = una pantalla, sin pestañas redundantes; Dependencias dentro de Agentes o en Actualizaciones.
- Arreglo: separar `Maquina` en `AgentesMaquina` y `BackupsMaquina`. Quitar `Pestanas` o limitarlas a subvistas de la misma ruta con hash propio. Aclarar en `UsoAgentes` que lo del proyecto es un filtro opcional.

###### NAV-12 · Menor · Sidebar · El resaltado `aria-current` solo coincide con la ruta exacta
- Evidencia: `shell/Navegacion.tsx:119` (`r.ruta === actual`); rutas sin entrada propia: `rutas.ts:42-43,56`.
- Actual: en "Agregar proyecto", "¿Qué querés resolver?" y "Modelos por fase" no se resalta nada en la sidebar. La persona pierde la orientación.
- Arreglo: resaltar por prefijo o por `padre` declarado en `Ruta` (`proyectos/nuevo` → `proyectos`; `maquina/configuracion/modelos` → `maquina/configuracion`).

###### NAV-13 · Menor · Sidebar · El grupo "Interfaz" es jerga y no existe en la propuesta
- Evidencia: `i18n/es.ts:6` ("Interfaz"), `shell/rutas.ts:25,41-44`; la propuesta (línea 275-296) usa la raíz "Active Stack" con Proyectos, Catálogo y Esta máquina.
- Actual: un grupo "Interfaz" con Proyectos y Catálogo. "Interfaz" no dice nada a quien usa la herramienta.
- Arreglo: sin título de grupo para Proyectos y Catálogo, o llamarlo "Active Stack". Dejar los otros dos como "Proyecto activo (nombre)" y "Esta máquina".

###### NAV-14 · Mayor · Estados vacíos y "No disponible" sin explicación
- Evidencia: `harnesses/Proyecto.tsx:151-152` (rama y worktrees "No disponible"); `:156,159` (fundación); `:164-168` (la lista "Estado en la carpeta" usa "No disponible" para archivos que simplemente no existen: Roadmap, OpenSpec, Memoria, Handoffs, Diseño); `:214-215` (arneses heredados "No disponible" sin causa); `screens/SeleccionCarpeta.tsx:284`.
- Actual: la misma etiqueta "No disponible" se usa para tres cosas distintas: "no existe en la carpeta", "no se pudo leer" y "la fuente no está implementada". Nadie puede distinguir entre un archivo ausente y un fallo. Tampoco ofrece una acción (p. ej. "Iniciar fundación" cuando falta).
- Esperado (propuesta: "Ningún dato se muestra sin una fuente real" + causa): "Sin detectar" para ausencia, "No se pudo leer" + motivo para error, y un siguiente paso.
- Arreglo: separar los tres estados con claves i18n distintas y un componente `ValorOEstado`. Añadir una línea de causa (`title` o texto secundario) y un enlace de acción ("Crear con Fundación").

###### NAV-15 · Menor · Estados vacíos · Lista de proyectos pobre y sin acciones de gestión
- Evidencia: `screens/RegistroProyectos.tsx:243-253`.
- Actual: la lista es un `<ul>` de enlaces con la ruta en pequeño; no hay estado, equipo, fundación ni "sin Git" (la propuesta lo prevé: línea 705), ni "quitar del panel", ni "abrir carpeta en el explorador". Los dos enlaces de acción ("Agregar proyecto", "Empezar por un problema") son texto suelto, no botones.
- Arreglo: tarjetas con nombre, ruta, rama y etiquetas; acción primaria "Agregar proyecto" como `Boton` y secundaria "Empezar por un problema".

###### NAV-16 · Menor · Agregar proyecto · Después de abrir una carpeta se vuelve a la lista sin abrir el proyecto
- Evidencia: `screens/RegistroProyectos.tsx:122-124`.
- Actual: se selecciona el proyecto en silencio (NAV-02) y se navega a `#/proyectos`. La persona no sabe si quedó "abierto".
- Arreglo: ir a `#/proyectos/<id>/resumen` (o a Fundación si no tiene `foundation`), con un aviso de confirmación.

###### NAV-17 · Mayor · i18n · Casi todos los textos de pantalla viven en diccionarios locales y hay textos fijos
- Evidencia: diccionarios `const texto(s) = {es, en}` locales en 13 archivos: `harnesses/Proyecto.tsx:91`, `screens/RegistroProyectos.tsx:10`, `FundacionProyecto.tsx:288`, `DocumentosProyecto.tsx`, `Trabajo.tsx`, `SesionesTerminal.tsx`, `IntencionGUI.tsx`, `SeleccionCarpeta.tsx`, `ConfiguracionGUI.tsx`, `ModelosFase.tsx`, `ObjetivoSesion.tsx`, `GuardarSesion.tsx`, `agents/ChatAgente.tsx`, `generic/chat/PermisoPendiente.tsx`. Los textos fijos aparecen en `RegistroProyectos.tsx:177-179` ("Git", "OpenSpec" y un ternario `idioma === "es" ? "Fundación" : "Foundation"`), `Proyecto.tsx:164` ("Roadmap", "CHANGES.md"), `Maquina.tsx:55,64` ("Active Stack") y `Catalogo.tsx:56` ("Starters").
- Actual: `i18n/es.ts` y `i18n/en.ts` tienen claves tipadas (`ClaveTexto`), pero el resto de las pantallas queda fuera del chequeo de paridad. Los mismos términos ("Fundación", "Arneses", "Resumen", "Ver proyectos"/"Ir a Proyectos") están definidos varias veces con variantes ("Seleccioná" vs "Elegí").
- Arreglo: migrar los diccionarios locales a `i18n/es.ts` / `en.ts` por prefijo (`proyecto.*`, `fundacion.*`, `registro.*`) y reutilizar `ruta.*` para los títulos. Un test que compare las claves de ambos idiomas.

###### NAV-18 · Menor · Títulos/breadcrumbs · No hay migas ni título de documento
- Evidencia: `shell/Distribucion.tsx:182-187` (la barra superior solo trae el selector de idioma); `shell/Pantalla.tsx` (cada ruta pinta su h1 a mano, 12 repeticiones del mismo bloque); no hay `document.title`.
- Actual: la pestaña del navegador no cambia con la pantalla ni con el proyecto, y no hay migas.
- Arreglo: un `<EncabezadoPantalla>` que reciba `ruta`, proyecto y grupo, y que actualice `document.title` ("Fundación · EjemploUI · Active Stack").

###### NAV-19 · Menor · Rutas · La pantalla provisoria de "Todavía no está disponible" es código muerto y las rutas desconocidas no ofrecen contexto
- Evidencia: `shell/Pantalla.tsx:347-356` (todas las rutas de `RUTAS` ya tienen pantalla; el cierre es inalcanzable); `Pantalla.tsx:227-241` (404 vuelve a "inicio" = `proyectos`).
- Arreglo: eliminar el marcador o convertirlo en el contenedor de rutas por tabla (`componente` en `Ruta`). Eso quita el `if` en cadena de 12 ramas y facilita NAV-04.

##### Resumen por severidad

- Bloqueante: 3 (NAV-01, 02, 03)
- Mayor: 10 (NAV-04, 05, 06, 07, 08, 09, 10, 11, 14, 17)
- Menor: 6 (NAV-12, 13, 15, 16, 18, 19)
- Total: 19

##### Orden de arreglo sugerido

1. Contexto de proyecto activo + URL con id (NAV-02, NAV-04) → habilita todo lo demás.
2. Guarda `RequiereProyecto`, onboarding y sidebar condicional con conmutador (NAV-01, NAV-03).
3. Encabezado común de proyecto con ruta (NAV-05, NAV-18) y limpieza de duplicados (NAV-08, NAV-10, NAV-11).
4. Selector de carpeta nativo (NAV-07, governance alto: pedir revisión).
5. Fundación con detalle por fase (NAV-06).
6. Sidebar colapsable y jerárquica (NAV-09, NAV-12, NAV-13).
7. Estados "No disponible" explicados e i18n unificado (NAV-14, NAV-17).

##### Notas y límites de la auditoría

- No se ejecutó la app: la causa de "EjemploUI autoseleccionado" se deduce del código (id guardado en `sessionStorage` por un alta o un clic previo). Conviene confirmarlo en el navegador con `sessionStorage.getItem("active-stack.current-project")`.
- No se revisó el comportamiento real de `Pestanas` ni el CSS de foco; solo la estructura.
- El back-end de proyectos (`internal/gui/providers/projects_http.go`) se leyó solo para NAV-07.


---

#### Anexo C. Sistema visual

#### Auditoría del sistema visual — frontend Active Stack

Alcance: worktree `.../scratchpad/ui-wt` (solo lectura). `web/src/ui`, `styles`, `shell`, todos los `*.module.css` de `screens`, `harnesses`, `agents`, `generic`; `design-system/` (README, tokens.css, components.html, brand.md, logo.svg); capturas `docs/gui/img/*` y `design-system/previews/*`.
Limitación: `web/dist` está vacío, así que no se renderizó la app. Los hallazgos salen de leer código y de comparar con las capturas de Figma (486 px de ancho, baja resolución: las medidas de Figma son aproximadas). Rutas relativas a `web/src/` salvo que se indique.

##### Diagnóstico general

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

##### Hallazgos

###### VIS-01 — CRÍTICA — Contenido que se corta a la derecha
- **Archivo**: `shell/Distribucion.module.css:73-78` (`.principal`).
- **Actual**: `display:grid; gap; align-content:start` sin `grid-template-columns`. La columna implícita es `auto`, o sea `minmax(auto, auto)`: su mínimo es el min-content del hijo más ancho. Un `pre`, un terminal xterm (`SesionesTerminal.module.css:29`, `width:100%` sobre un contenedor que crece), una tabla (`Maquina.module.css:16`), una ruta larga o una lista de pestañas en `flex` sin `wrap` (`ui/Pestanas.module.css:1-4`) ensanchan la columna más allá de `.contenido` (que ya tiene `min-width:0`). Resultado: el contenido desborda y se corta a la derecha, o aparece scroll horizontal del body.
- **Esperado**: toda pantalla cabe en el ancho disponible; solo scrollean internamente tablas, `pre` y terminal.
- **Arreglo**: `.principal { grid-template-columns: minmax(0, 1fr); }` y `min-width:0` en `.contenido`/`.principal`. Añadir `body{overflow-x:clip}` solo como red de seguridad, no como arreglo. En `.lista` de Pestanas agregar `flex-wrap:wrap` o `overflow-x:auto`.

###### VIS-02 — CRÍTICA — Logo con chip "PROVISORIO" recortado e ilegible
- **Archivo**: `design-system/assets/logo.svg:5-6`; uso en `shell/Distribucion.tsx:31` y `Distribucion.module.css:25-28`.
- **Actual**: viewBox 40x40; `PROVISORIO` en Inter 7 px, 700, 10 caracteres. El texto mide aprox. 45 unidades y el viewBox 40, así que se corta en ambos bordes. Con `height:2rem` (32 px) la escala es 0,8 y queda en 5,6 px. El chip ocupa el 25 % inferior y tapa la base de las letras "AS". `#16181d` sobre `#e08a00` da 6,6:1, pero a 5,6 px no se lee. El defecto ya está en la captura aprobada `design-system/previews/components-1440x900.png`. En el riel de 56 px (padding 8 px) quedan 40 px de ancho y el logo de 32 px queda pegado a los bordes.
- **Esperado**: Figma muestra un cuadrado violeta "AS" limpio y, al lado, nombre y subtítulo en dos líneas. El carácter provisorio se comunica con texto fuera del icono.
- **Arreglo**: quitar la franja del SVG (cuadrado violeta con "AS", sin chip). Mostrar el "provisorio" como texto accesible: `<title>` más un `Insignia tono="atencion"` "MVP · datos de ejemplo" en la barra superior, como en Figma. Convertir el texto de la "AS" a trazos (path) para no depender de la fuente dentro de `<img>`. Subtítulo bajo el nombre ("Panel local"). Si el logo debe seguir diciendo provisorio, usar 8–9 unidades con `textLength` y un chip de 14 unidades.

###### VIS-03 — ALTA — Sidebar demasiado ancha y sin modo angosto elegible
- **Archivo**: `shell/Distribucion.module.css:3` y `81-104`; `design-system/tokens.css:94-96`.
- **Actual**: 220 px fijos (`--as-side-width: 13.75rem`) por encima de 1024 px. Solo se pasa a riel de 56 px por media query (769–1024 px). No hay botón para plegar. El riel no es sticky: `.lateral` no tiene `position:sticky; top:0; height:100vh`, así que en pantallas largas se va con el scroll y arrastra el pie.
- **Esperado**: Figma usa texto sin íconos en el estado expandido (aprox. 17 % del ancho en las capturas) y un riel de íconos de unos 44 px en la pantalla de sesiones (`p13a.jpg`). El usuario pide poder tenerla angosta (solo íconos) a voluntad.
- **Arreglo**: añadir un botón plegar/expandir (`aria-expanded`, `aria-controls`) que fije el modo en `data-nav="riel"` del `.app`; persistir en `localStorage` con `try/catch`. Usar `grid-template-columns: var(--as-side-width) 1fr` según el atributo y no solo por media query. Bajar el ancho expandido a 13rem (208 px) o menos. Hacer el aside sticky y con `overflow-y:auto`. Auto-plegar en pantallas de sesión como en `p13a`.

###### VIS-04 — ALTA — Pie de la sidebar: monoespaciado cortado
- **Archivo**: `shell/Distribucion.module.css:42-51` (`.local`) y `Distribucion.tsx:45-48`.
- **Actual**: `font-family: var(--as-font-mono)` a 11 px (`--as-text-xs`), `display:flex` sin `flex-wrap` ni `min-width:0`, sobre `side-muted` (#8a92a0, 5,77:1 sobre `side-bg`, pasa). Ancho útil: 220 − 24 − 16 = 180 px. En el riel `justify-content:center` y el texto queda en clip; con "Solo en esta máquina" más cualquier ampliación (puerto, versión, `127.0.0.1`) no cabe. La fuente mono se carga desde node_modules y, si falla, cae a `Consolas` con otro ancho.
- **Esperado**: Figma muestra punto verde, texto en sans y debajo una línea mono más pequeña (dirección y versión), con `overflow-wrap:anywhere`.
- **Arreglo**: dos filas: estado (sans, `text-sm`) y detalle mono con `overflow-wrap:anywhere; min-width:0`. En el riel dejar solo el punto con `title`. Subir el tamaño a `--as-text-sm` (12 px).

###### VIS-05 — ALTA — `<button>` crudos fuera del componente `Boton`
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

###### VIS-06 — ALTA — Variantes y tamaños de `Boton` insuficientes
- **Archivo**: `ui/Boton.tsx:3-5` y `ui/Boton.module.css:1-38`.
- **Actual**: solo `primario | secundario`, un único tamaño (alto ≈ 35,5 px: padding 8 px + línea 19,5 px). No hay variante destructiva ni terciaria/ícono. Por eso "Borrar historial" se hace primario violeta en `screens/GuardarSesion.tsx:56`, y `SesionesTerminal.tsx:153-156` usa `Boton` como pestaña/toggle de sesión (primario = activa) con `aria-pressed`, mezclando acción y selección. Figma tiene botones chicos de fila ("Desinstalar", "Terminar", "Revisar diff", "Aprobar") y botones de peligro.
- **Esperado**: variantes `primario | secundario | peligro | fantasma`, tamaños `md | sm`, y soporte de ícono.
- **Arreglo**: añadir `variante="peligro"` con `danger-bg-strong`/`danger` (par de 8,7:1 sobre surface) y `tamano="sm"` (padding `space-1 space-3`). Usar peligro en confirmaciones de borrado/reemplazo. Pasar las sesiones al nuevo `Segmentado` o a Pestanas.

###### VIS-07 — ALTA — Foco invisible dentro de contenedores con `overflow:hidden`
- **Archivos**: `shell/SelectorIdioma.module.css:1-6`, `screens/Catalogo.module.css:13-21` y `37-39`; foco global en `design-system/tokens.css:100-105`.
- **Actual**: el foco se dibuja con `box-shadow` (anillo exterior) y `outline: transparent`. Los botones del selector de idioma y de los filtros están pegados a un padre con `overflow:hidden`, que recorta todo el anillo (queda fuera del borde del hijo). En Catalogo `outline-offset:-4px` con outline transparente no cambia nada, salvo en alto contraste. Resultado: el foco por teclado **no se ve** (WCAG 2.4.7 y 2.4.13).
- **Esperado**: anillo visible en cualquier control (3:1 mínimo, 2 px).
- **Arreglo**: `.opcion:focus-visible, .filtros button:focus-visible { box-shadow: inset 0 0 0 2px var(--as-color-accent-bright); outline-offset:-2px }` o quitar `overflow:hidden` y redondear los extremos con `border-radius` en primer/último hijo. Mejor aún: definir `--as-focus-ring-inset` en tokens. También: `RegistroProyectos.module.css:31-34` usa `box-shadow` para el estado `aria-pressed` y el foco global lo pisa (se pierde el borde de selección al enfocar).

###### VIS-08 — ALTA — Pestañas ambiguas, tipo botón
- **Archivos**: `screens/Maquina.module.css:48-64`; base en `ui/Pestanas.module.css:1-20`.
- **Actual**: el componente base es subrayado (conforme a `design-system/components.html:42-44`), pero Maquina, su único consumidor, lo reescribe como botones con borde `line` (#e3e6eb sobre blanco = 1,25:1), `gap:0`, esquinas rectas y activa con relleno violeta. Resultado: parece una fila de botones sueltos, sin vínculo con el panel de abajo, y la pestaña inactiva casi no tiene borde visible. Además hay 5 patrones de selección distintos: tabs (Maquina), filtros segmentados (Catalogo), enlaces píldora (`harnesses/Proyecto.module.css:7-19`, `Resumen/Arneses`), toggles `Boton` (Sesiones) y tarjetas de origen (Registro).
- **Esperado**: Figma (`p05`, `p08`) muestra una fila de chips con borde nítido y la activa rellena, pero con separación visible y dentro de un mismo patrón. El sistema debe tener un patrón de pestañas y no cinco.
- **Arreglo**: decidir uno. Recomendado: pestañas con subrayado de 2 px en `accent` (como en el sistema), texto `text-secondary` en inactivas, hover con fondo `surface-sunken`, y un `border-bottom` continuo `line-strong`. Quitar el override de Maquina. Para Proyecto (`Resumen`/`Arneses`) usar el mismo componente con `role=tablist` o `nav`.

###### VIS-09 — ALTA — Tarjetas "No disponible" sin jerarquía
- **Archivos**: `harnesses/Proyecto.module.css:50-61` y `harnesses/Proyecto.tsx:80-98`; `screens/SeleccionCarpeta.tsx:64`; `screens/Trabajo.module.css:31-34`.
- **Actual**: `.panel dd { font-weight: var(--as-weight-bold) }` para todos los valores, incluido "No disponible". Un valor ausente tiene el mismo peso y color (`text`) que uno real. `dl div` es `grid 1fr 1fr` fijo: etiqueta y valor ocupan la mitad cada uno aunque la etiqueta sea corta. Los `h2` de los paneles quedan a 19,5 px (ver VIS-11), casi igual al `h1`, así que el título de la tarjeta compite con el de la página. No usa `Insignia` (que está disponible).
- **Esperado**: Figma (`p09`) muestra "Estado en la carpeta" con una insignia por fila ("Listo", "Revisar") y el valor en texto secundario mono. Un dato ausente es un estado atenuado, no un dato.
- **Arreglo**: `dd` en peso medium y `text`; ausente = `Insignia tono="neutro"` ("No disponible") o texto `text-muted` con ícono. `dl` como `grid-template-columns: minmax(8rem, max-content) 1fr`. Añadir `shadow-card` a `.panel`.

###### VIS-10 — MEDIA — Falta el tono neutro en `Insignia` y `Aviso`; se usa "info" para ausencias
- **Archivos**: `ui/tipos.ts:1`; `agents/EstadosAgente.tsx:23,28,33`; `screens/Maquina.tsx:73`; `screens/OperacionesMaquina.tsx:154`.
- **Actual**: `Tono = ok | atencion | error | info`. "No instalado", "No detectado" y "Sin sesión" se muestran en azul `info`, que significa "información" y no "ausente". Mismo tono para SDD/ODD (decisión de la revisión 2) y para estados vacíos, así que el azul pierde significado.
- **Esperado**: Figma usa gris para etiquetas de tipo ("Skill", "Config") y reserva el azul para información.
- **Arreglo**: añadir `neutro` con `surface-sunken` + `text-secondary` (ver contraste en la tabla de abajo). Migrar los 5 usos de ausencia. Añadir token `--as-color-neutral-bg` si se quiere distinto de sunken.

###### VIS-11 — ALTA — Jerarquía tipográfica plana: h2 y h3 sin estilo global
- **Archivo**: `styles/global.css:20-24` (solo `h1`).
- **Actual**: `h1` 20 px (`text-xl`). `h2` sin regla: el navegador aplica `1.5em` de 13 px = **19,5 px**, casi igual que el h1. `h3` = 1,17em = 15,2 px. Solo `VistaCatalogo.module.css:28-31` fuerza `text-lg`. `design-system/components.html:31` define `h2{font-size:text-lg}` y las pantallas no lo heredan. Los paneles (Maquina, Fundación, Modelos, Operaciones, Proyecto) muestran títulos de tarjeta del mismo tamaño que el de página. Tokens `--as-text-2xl` y `--as-space-7` nunca se usan.
- **Esperado**: h1 22–26 px, h2 15 px/medium (como Figma), h3 13 px/bold.
- **Arreglo**: en `global.css` añadir `h2{font-size:var(--as-text-lg);line-height:var(--as-leading-tight);margin:0 0 var(--as-space-3)}` y `h3{font-size:var(--as-text-md)}`. Subir `h1` a `--as-text-2xl` en pantallas de primer nivel. Eliminar los `margin-top:0` repetidos en 8 módulos.

###### VIS-12 — ALTA — Controles de formulario sin estilo global; 7 versiones distintas
- **Archivos**: `screens/IntencionGUI.module.css:19-28`, `RegistroProyectos.module.css:59-68`, `FundacionProyecto.module.css:36-45`, `ModelosFase.module.css:26-35`, `OperacionesMaquina.module.css:25-35`, `UsoAgentes.module.css:26-30`, `SesionesTerminal.module.css:27`, `agents/ChatAgente.module.css:39-44`.
- **Actual**: no hay reglas globales de `input/select/textarea`. Cada pantalla lo repite con diferencias: borde `line` (1,25:1) o `line-strong` (1,46:1); radio `sm` o `md`; fondo `surface`, `bg` o nada; padding `space-2` o `space-2 space-3`. UsoAgentes, SesionesTerminal y el textarea del chat solo heredan la fuente y quedan nativos (borde y fondo del navegador). Checkboxes y radios sin `accent-color` (solo lo tiene `<progress>` en DocumentosProyecto.module.css:84): azul nativo del sistema, no violeta. Ningún control tiene `:focus` propio, estado inválido ni `:disabled` coherente (solo `IntencionGUI.module.css:29`).
- **Esperado**: Figma (`p08`, `p11`) muestra selects con chevron, borde nítido y altura uniforme.
- **Arreglo**: crear `ui/Campo` y un bloque global `input,select,textarea{...}` con token `--as-color-control-border` (ver VIS-13), `accent-color: var(--as-color-accent)` en `:root`, `min-height: 2.25rem`, flecha propia para `select`. Borrar los 7 duplicados.

###### VIS-13 — MEDIA — Bordes de control y de tarjeta bajo el 3:1 de contraste no textual
- **Archivos**: `design-system/tokens.css:17-18`; usos en todos los controles (VIS-12).
- **Actual**: `line` = 1,25:1 sobre `surface`; `line-strong` = 1,46:1. El borde es la única pista de un input, de un botón secundario o de una pestaña. WCAG 1.4.11 pide 3:1 para el borde de los controles que lo necesitan para identificarse.
- **Esperado**: 3:1 en bordes de control (aprox. `#8a92a0` sobre blanco da 3,3:1). Los bordes de tarjeta decorativos pueden seguir en `line`.
- **Arreglo**: añadir `--as-color-control-border: #8a92a0` (o más oscuro) y usarlo en controles y `Boton` secundario. Extender `styles/contraste.test.ts` con este par a 3:1.

###### VIS-14 — MEDIA — Selector ES/EN en fila propia, sin ancla visual, y pegado al borde
- **Archivos**: `shell/Distribucion.module.css:67-71` (`.barra`), `Distribucion.tsx:51-53`; `SelectorIdioma.module.css`.
- **Actual**: una fila `header` completa (alto ≈ 40 px + 16 px de padding) contiene solo el selector, alineado a la derecha con `padding: space-4 space-5 0`. El borde `line-strong` (1,46:1) casi no se ve, con lo cual el control parece suelto. En móvil el margen derecho baja a 16 px y queda junto al borde del viewport; si hay desborde horizontal (VIS-01) se corta. Botones de ≈ 27 px de alto (`padding: space-1 space-3`) y sin foco visible (VIS-07). Esa fila no está en Figma, que no muestra selector de idioma en la barra de contenido.
- **Arreglo**: mover el selector a la barra lateral (junto al pie) o a una barra superior sticky con título de página y acciones, con alto 2,25 rem y `margin-inline-end: var(--as-space-5)`. Si queda en la barra, darle `min-height: 2rem` por botón y borde de control (VIS-13).

###### VIS-15 — MEDIA — Selección activa y hover de la barra lateral casi indistinguibles
- **Archivo**: `shell/Navegacion.module.css:31-39` (reales; el archivo empieza en la 1) y `design-system/tokens.css:30-31`.
- **Actual**: hover = `side-raised` #272b38; seleccionado = `side-selected` #2a2e3b (diferencia de luminancia ≈ 1,04:1 entre ambos). Seleccionado vs fondo de la barra = 1,34:1. En el riel de íconos la única diferencia entre "actual" y el resto es ese fondo (1,34:1) y un icono blanco vs gris `b9bfcb` (7,3:1 vs 11:1, ambos legibles pero sin cue visual de selección). WCAG 1.4.11 y 1.4.1.
- **Esperado**: un indicador que no dependa del color de fondo.
- **Arreglo**: barra de acento de 3 px a la izquierda (`box-shadow: inset 3px 0 0 var(--as-color-accent-bright)`) en `[aria-current=page]`; aclarar `side-selected` o oscurecer `side-raised`. `accent-bright` sobre `side-bg` da 3,98:1 (pasa 3:1).

###### VIS-16 — MEDIA — Breakpoints incoherentes y no tokenizados
- **Archivos**: `Distribucion.module.css:81,107`; `Navegacion.module.css:47,65`; `Catalogo.module.css:55,59`; `Actualizaciones.module.css:55`; `OperacionesMaquina.module.css:73`; `SeleccionCarpeta.module.css:63`; `Maquina.module.css:70`; `Trabajo.module.css:37`; el resto de pantallas con 48rem / 43.75rem.
- **Actual**: 9 valores distintos: 600 px, 700 px, 43.75rem (700), 800 px, 850 px, 48rem (768), 65.625rem (1050), 64rem (1024), y `--as-bp-narrow:48rem` definido pero no usable en `@media` (las variables no entran en consultas). Una pantalla puede estar en una columna mientras otra en dos, en el mismo ancho. El riel (≤1024) y el cambio a una columna de contenido (≤700–850) ocurren a anchos distintos.
- **Arreglo**: fijar 3 puntos: 48rem (móvil), 64rem (riel), 80rem (escritorio ancho). Documentarlos en `design-system/README.md` y usar `@custom-media` (o PostCSS) en vez de números sueltos. Añadir un test en `revisarEstilos.ts` que rechace `@media` fuera de la lista.

###### VIS-17 — MEDIA — Medidas fuera del linter: anchos, alturas y tamaños construidos con tokens de espaciado
- **Archivos**: `Distribucion.module.css:25-28` (`.logo height: var(--as-space-6)`); `Navegacion.module.css:41-44` (`.icono` 16 px = `space-4`); `VistaCatalogo.module.css:12` (`min-height: calc(space-6 * 5)`) y `:37` (`calc(space-6 + space-2)` = 40 px); `SesionesTerminal.module.css:32` (`calc(space-6 * 8)` = 256 px); `Boton.module.css:40-41`; `FundacionProyecto.module.css:6` (`68rem`), `ModelosFase.module.css:11` (`60rem`), `RegistroProyectos.module.css:5` (`59.375rem`), `ChatAgente.module.css:19` (`32rem`), `PermisoPendiente.module.css:11` (`36vh`), `Trabajo.module.css:33` (`font-weight:600`, no es un token), `Navegacion.module.css:8` (`letter-spacing: 0.06em`).
- **Actual**: `revisarEstilos.ts:19-33` solo revisa `padding|margin|gap|border-radius` y colores. Todo lo demás pasa. El espaciado se usa para dimensiones de ícono y de caja, lo que acopla el tamaño del ícono a la escala de espaciado. 3 anchos máximos distintos para contenido.
- **Arreglo**: tokens `--as-size-icon: 1rem`, `--as-size-avatar: 2.5rem`, `--as-size-control: 2.25rem`, `--as-content-max: 68rem`, `--as-tracking-caps: 0.06em`, `--as-weight-semibold`. Ampliar el linter a `width|height|min-*|max-*|font-size|letter-spacing|font-weight`.

###### VIS-18 — MEDIA — Radios y sombras: tokens de sombra sin usar; superficie plana frente a Figma
- **Archivos**: `design-system/tokens.css:82-83`; todos los módulos de panel.
- **Actual**: `--as-shadow-card` y `--as-shadow-pop` no se referencian en ningún CSS de la app (sí en `components.html`, línea 26). Los diálogos (`.dialogo` en 8 pantallas) no tienen sombra ni `::backdrop` propio, y `GuardarSesion.tsx:51` ni siquiera tiene clase (`<dialog>` con estilo nativo: borde negro de 3 px del navegador, sin padding de token). Los paneles son planos con borde 1,25:1; Figma muestra tarjetas con sombra suave.
- **Radios**: `lg` (12 px) para paneles, `md` (8 px) para controles y `sm` solo en selects de Fundación y Modelos (inconsistentes con los de IntencionGUI, que usan `md`).
- **Arreglo**: `.panel/.tarjeta { box-shadow: var(--as-shadow-card) }`, `.dialogo { box-shadow: var(--as-shadow-pop) }`, `dialog::backdrop { background: rgb(22 24 29 / 40%) }` global y crear `ui/Panel` y `ui/Dialogo` para cerrar la duplicación de 12 reglas `.panel,.dialogo`.

###### VIS-19 — MEDIA — Estados `:active`, `:hover` y `disabled` incompletos
- **Archivos**: `ui/Boton.module.css:16-33`; `Navegacion.module.css:31`; ninguno en `.opcion`, `.filtros button`, `.origenes button`, `.arbol button`, `.pestana`.
- **Actual**: no existe `:active` en ningún componente. `.pestana` no tiene hover. Los segmentados no tienen hover ni disabled. Botón deshabilitado = `opacity:.5` (primario queda a 2,6:1; secundario a 3,4:1: legible a duras penas, aunque WCAG exime a los deshabilitados). `aria-busy` baja la opacidad a .85 pero conserva el hover (usa `aria-disabled` y no `disabled`) y el cursor `progress`. El spinner usa `border-top-color: on-accent` y solo funciona sobre primario; en secundario (blanco) el giro es blanco sobre blanco: invisible. Ver `Boton.module.css:40-47` y el uso de `enCurso` en `Catalogo`/`Actualizaciones` con secundario.
- **Arreglo**: añadir `:active` (translateY o `accent-deep`), `hover` en pestañas/segmentados, color de giro `currentColor` con `border-top-color: transparent`, y deshabilitado con color propio (`text-faint` sobre `surface-sunken`) en vez de opacidad.

###### VIS-20 — MEDIA — Movimiento: reduced-motion cubre transiciones pero el spinner queda estático, sin sustituto
- **Archivos**: `design-system/tokens.css:107-116`; `ui/Boton.module.css:40-47`; `ui/EstadoCarga.module.css`.
- **Actual**: `prefers-reduced-motion` fuerza `animation-duration:0.01ms` e `iteration-count:1`: el spinner queda congelado en un cuarto de giro, parece un arco decorativo. `EstadoCarga` conserva el texto (bien); `Boton enCurso` no muestra texto alternativo salvo `aria-busy`. Únicas transiciones: `background` en botón y enlace (120 ms). No hay animación de plegado del riel, apertura de menú ni diálogo.
- **Arreglo**: en reduced-motion mostrar un indicador estático distinto (puntos "…" o barra) en vez del arco; añadir `transition` de ancho al riel (con `--as-motion-base`); `@keyframes girar` está duplicado en `Boton.module.css:49-53` y `EstadoCarga.module.css:19-23` (se puede mover a `global.css`).

###### VIS-21 — MEDIA — Íconos: conjunto mínimo, duplicados y sin tamaño de token
- **Archivos**: `ui/Icono.tsx:1-35`; `shell/rutas.ts:32,34,35`.
- **Actual**: 13 trazos provisorios dibujados a mano ("se exportan de Figma (TBD)"). `engranaje` se repite en Operaciones, Configuración y Modelos por fase: tres entradas con el mismo ícono, indistinguibles en el riel de solo íconos (VIS-03). `robot` y `casa` ambiguos; `chat` ya usado para Sesiones. No hay íconos en botones (Aprobar, Reintentar, Descargar), ni de estado en `Aviso`. `strokeWidth=1.6` y tamaño 16 px fijo en CSS. Figma muestra en el riel puntos y cuadrados de color (provisorios también).
- **Arreglo**: ícono distinto para Operaciones (`herramienta`) y Configuración (`ajustes`); decidir si Figma lleva íconos en el estado expandido (hoy no los tiene, ver Diferencias); `--as-size-icon`; añadir `Icono` a `Aviso` por tono (también aporta señal no cromática).

###### VIS-22 — MEDIA — Densidad: base de 13 px y áreas táctiles bajo 44 px
- **Archivos**: `styles/global.css:10-18`; `Boton.module.css:1-14`; `SelectorIdioma.module.css:12`.
- **Actual**: cuerpo 13 px / 1,5, pie y badges 11 px (`text-xs`), `text-sm` 12 px. `Boton` ≈ 35,5 px de alto; selector de idioma ≈ 27 px; entradas de nav ≈ 35,5 px; filtros ≈ 35,5 px. Pasan WCAG 2.5.8 (24 px) pero no el objetivo de 44 px en móvil. Figma es igual de denso en escritorio; el móvil no existe en Figma.
- **Arreglo**: `@media (pointer: coarse)` para subir controles a 44 px; mantener 13 px en escritorio.

###### VIS-23 — MEDIA — Foco global usa anillo blanco interno que se ve duro sobre la barra lateral
- **Archivo**: `design-system/tokens.css:86` y `100-105`.
- **Actual**: `--as-focus-ring` = 2 px `surface` (blanco) + 2 px `accent-bright`. Sobre `side-bg` el anillo blanco de 2 px es muy agresivo y `accent-bright` sobre `side-selected` da 2,97:1 (bajo 3:1). El `outline` transparente solo existe para alto contraste (bien).
- **Arreglo**: variable `--as-focus-gap` que cambie por contexto (`side-bg` en la barra lateral); o `outline: 2px solid accent-bright; outline-offset:2px` y quitar `box-shadow`, que evita el recorte de VIS-07 (también `accent-bright` sobre `bg` 4,17:1, sobre `surface` 4,55:1).

###### VIS-24 — MEDIA — Barra lateral sin separación entre grupos en el riel; títulos como `h2`
- **Archivo**: `shell/Navegacion.module.css:5-12` y `47-63`; `Navegacion.tsx:78`.
- **Actual**: en el riel se ocultan los títulos de grupo ("INTERFAZ / PROYECTO / ESTA MÁQUINA") y los 13 íconos quedan en una pila sin separadores, 3 de ellos repetidos. Los títulos son `h2` dentro de `nav`: añaden 3 niveles de encabezado de página que compiten con el `h1` y con los `h2` de contenido, y heredan 19,5 px hasta que `.titulo` los reduce.
- **Arreglo**: en el riel dejar un `hr` de `side-line` entre grupos; usar `<p>` o `<span role="presentation">` con `aria-label` en cada `<ul>`.

###### VIS-25 — MEDIA — Insignias del sistema sin padding vertical y con texto de 11 px
- **Archivo**: `ui/Insignia.module.css:1-8`.
- **Actual**: `padding: 0 space-2` (sin vertical), `text-xs` 11 px, altura final 16,5 px (línea 1,5). En `Aviso` + título esto produce pastillas apretadas (se ven en la captura de componentes). El contraste de pares sí pasa (verificado abajo).
- **Arreglo**: `padding: 1px space-2`, `line-height: 1.3`, `min-height: 1.25rem`.

###### VIS-26 — MEDIA — `Aviso` sin icono ni borde; mismo fondo a ancho completo
- **Archivo**: `ui/Aviso.module.css:1-28`.
- **Actual**: bloque de color a ancho completo, `flex-wrap`, sin icono ni borde lateral; la señal es solo color + título opcional. Figma usa fondo suave con borde sutil y compacto.
- **Arreglo**: `border-inline-start: 3px solid currentColor` y un `Icono` por tono; `max-width:60rem` para que no se estire a 1200 px.

###### VIS-27 — BAJA — `EstadoVacio` no admite acción ni ícono; `descripcion` va sin etiqueta
- **Archivo**: `ui/EstadoVacio.tsx:3-9`, `EstadoVacio.module.css`.
- **Actual**: `<strong>` + texto suelto, sin `p`, sin acción. Borde punteado `line-strong`.
- **Arreglo**: slot `accion` y `<p>` para la descripción.

###### VIS-28 — BAJA — `.tipo` en tarjetas del catálogo sin jerarquía
- **Archivo**: `generic/VistaCatalogo.module.css:34-62`.
- **Actual**: `.iniciales` es un cuadro azul `info` con las 2 primeras letras del id (como Figma, pero todos del mismo azul; Figma varía el color). `.tipo` es una píldora gris de 12 px que no usa `Insignia`. `.agentes` mono 12 px `text-muted`. `min-height: 10 rem` genera huecos en tarjetas cortas. Layout de 3 columnas con `gap: space-5 space-6` (24/32 px), mayor que el de otras pantallas (16 px).
- **Arreglo**: reutilizar `Insignia tono="neutro"`; color de iniciales derivado del tipo (token por tipo); usar un solo `gap`.

###### VIS-29 — BAJA — Documentos: botones de árbol y enlace no siguen hover/seleccionado de la nav
- **Archivo**: `screens/DocumentosProyecto.module.css:28-49`.
- **Actual**: seleccionado = borde `accent` + fondo `sunken` + negrita; sin hover. El enlace-botón (`.enlace`) es texto subrayado en `accent` (7,87:1, pasa), pero sin foco propio.
- **Arreglo**: mismo patrón que la nav (VIS-15) y que el segmentado (VIS-05).

###### VIS-30 — BAJA — `design-system/` y `docs` desalineados con lo entregado
- **Archivos**: `design-system/README.md:20-24`; `components.html:42-44`; `design-system/brand.md:5`.
- **Actual**: el README declara "Revisión 2, aprobada" con pestañas subrayadas e insignias SDD/ODD azules, pero la app las reescribe (VIS-08). `components.html` no incluye los componentes que existen en la app: `Segmentado`, formulario, `Panel`, `Dialogo`, tabla, `Aviso` con icono, estado deshabilitado de pestañas. El mockup aprobado ya mostraba el logo recortado (VIS-02) y nadie lo detectó, lo que indica que la revisión visual no se hizo sobre pantallas reales.
- **Arreglo**: ampliar `components.html` con todos los componentes reales y volver a renderizar las capturas 390/1440; sumar una captura por pantalla en el verify de cada ficha (`mockups/verify/`).

###### VIS-31 — BAJA — Fuentes y tema
- **Archivos**: `styles/fuentes.css:1-17`; `design-system/tokens.css:1-3,6`.
- **Actual**: Inter y JetBrains Mono variables, solo subconjunto latino (cubre ES/EN). Sin `color-scheme` ni modo oscuro (TBD declarado). `font-display: swap` produce un salto de ancho en el pie y en el nav (Consolas → JetBrains Mono, +6 % de ancho).
- **Arreglo**: `size-adjust` en el `@font-face` de la mono o `font-display: optional` para la mono del pie; declarar `color-scheme: light` en `:root` para que controles nativos y scrollbars no mezclen temas con la barra oscura.

---

##### Contraste (WCAG 2.2, calculado)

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

##### Diferencias concretas contra Figma, por pantalla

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

##### Plan de arreglo sugerido (orden)

1. **Ya mismo (bloquean uso)**: VIS-01 (contenido cortado), VIS-02 (logo), VIS-05 (botón crudo de Trabajo), VIS-07 (foco invisible), VIS-04 (pie).
2. **Sistema**: VIS-11, VIS-12, VIS-13, VIS-06, VIS-10, VIS-08 (h2/h3 globales, formularios, borde de control, variantes de botón, tono neutro, un solo patrón de pestañas).
3. **Shell**: VIS-03, VIS-14, VIS-15, VIS-24 (riel elegible, selector de idioma, indicador de selección).
4. **Pulido**: VIS-09, VIS-16–23 y 25–31.
5. **Evitar regresión**: ampliar `revisarEstilos.ts` (VIS-17), `contraste.test.ts` (VIS-13/15/23) y exigir captura de cada pantalla a 390/768/1440 px en el verify de cada ficha.


---

#### Anexo D. Sesiones, terminal y agentes

#### Auditoría: Sesiones, Terminal, Chat, Agentes, Arneses y Uso

Alcance: solo lectura sobre el worktree `ui-wt`. Rutas relativas a la raíz del worktree. Los números de línea son los del worktree auditado. Lo que no se pudo comprobar sin ejecutar la app se marca como **(hipótesis)**.

Referencias de diseño: `docs/gui/propuesta.md` (P5, P9, P11, P12, P13, P15) e imágenes `docs/gui/img/p13a.jpg` (composer abajo con Agente / Modelo / Esfuerzo y «Enviar», panel derecho Acción/Detalles, pestañas de sesión con estado), `p11.jpg` (Fundación con casillas, variante, estado y botón «Pedir fase» por fila), `p15.jpg` (barras de uso restante).

Archivos abreviados: `ST` = `web/src/screens/SesionesTerminal.tsx`, `TV` = `web/src/screens/TerminalViewport.tsx`, `STcss` = `web/src/screens/SesionesTerminal.module.css`, `CA` = `web/src/agents/ChatAgente.tsx`, `mgr` = `internal/gui/session/manager.go`.

---

##### Resumen

| Sev. | Cantidad |
|---|---|
| Alta | 11 |
| Media | 9 |
| Baja | 4 |

Total: 24 hallazgos (más 3 observaciones de contexto al final).

---

##### A. Terminal embebida

###### SES-01 · Terminal sin tema (negra, «linuxera») · Alta
- **Archivo:** `TV:75-80`, `STcss:29-37`.
- **Síntoma:** la terminal se ve negro puro con texto blanco de xterm por defecto, sin relación con la paleta de Claude/Codex ni con los tokens de la GUI.
- **Causa raíz:** `new Terminal({...})` solo recibe `disableStdin`, `fontFamily`, `scrollback` y `cursorBlink`. No hay `theme`, `fontSize`, `lineHeight` ni `letterSpacing`. El CSS `.terminal` pone `background: var(--as-color-side-bg)`, pero xterm 6 pinta su propio fondo en `.xterm-viewport`/`.xterm-screen` (por defecto `#000000`) y lo tapa por completo. Además `padding` está en el contenedor, así que el fit calcula mal el espacio útil (ver SES-04).
- **Esperado:** colores de fondo, texto, cursor, selección y paleta ANSI (16 colores) tomados de los tokens de `design-system/tokens.css`. Para parecerse a Claude/Codex hace falta que respeten `COLORFGBG`/modo claro-oscuro y que el cursor y los colores 256 se vean bien.
- **Arreglo:** definir `theme: {background, foreground, cursor, cursorAccent, selectionBackground, black…brightWhite}` leyendo `getComputedStyle(document.documentElement)` de los tokens `--as-*` al crear la terminal, y reaplicarlo al cambiar el tema claro/oscuro. Fijar `fontSize` 13-14, `lineHeight` ~1.2, `allowTransparency: false`. Mover el padding a un wrapper externo.
- **Decisión de producto:** sí. Hay que decidir la paleta (¿tema fijo oscuro tipo Claude Code o seguir el tema de la GUI?). El proyecto no tiene definidas las variables `--as-term-*` y `--as-font-mono` está marcada `(TBD)` en `design-system/tokens.css:55`.

###### SES-02 · Fuente: `var(--as-font-mono)` pasada como `fontFamily` de xterm · Media **(hipótesis)**
- **Archivo:** `TV:77`.
- **Síntoma:** posible fuente de reemplazo del navegador (serif o proporcional) o glifos desalineados.
- **Causa raíz:** xterm recibe la cadena literal `"var(--as-font-mono)"`. En xterm 6 con renderizador DOM la regla CSS puede resolverla, pero la medición de celda y cualquier renderizador de canvas no resuelven `var()`. Además `JetBrains Mono` no se carga con `@font-face` (solo está en la pila), así que en máquinas sin esa fuente cae a `ui-monospace`/`Consolas`.
- **Esperado:** una pila monoespaciada concreta y medida.
- **Arreglo:** leer el valor con `getComputedStyle(...).getPropertyValue('--as-font-mono')` y pasar la cadena resuelta, o fijar una pila literal. Esperar `document.fonts.ready` antes de `fit()`.
- **Decisión de producto:** sí, junto con la fuente `(TBD)` del sistema de diseño.

###### SES-03 · Pantalla negra al abrir una sesión en modo terminal · Alta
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

###### SES-04 · Terminal pequeña · Alta
- **Archivo:** `STcss:32` (`height: calc(var(--as-space-6) * 8)` = 16 rem = 256 px), `STcss:7-10` (`.columnas` 2fr / 1fr), `STcss:34-37` (padding).
- **Síntoma:** unas 14 filas visibles y solo ~2/3 del ancho de la pantalla; una TUI de agente casi no cabe.
- **Causa raíz:** altura fija en rem, independiente de la ventana, dentro de una grilla de dos columnas con un panel lateral estático. El `fit` calcula filas sobre esa altura.
- **Esperado:** la terminal ocupa todo el alto disponible de la vista (viewport menos cabecera y pestañas), con el panel Acción plegable (como `p13a.jpg`).
- **Arreglo:** `height: calc(100dvh - <cabecera>)` o un contenedor flex con `min-height: 0; flex: 1`, panel lateral colapsable y modo «pantalla completa». Mantener un mínimo de 24 filas.
- **Decisión de producto:** parcial: si el panel Acción es colapsable por defecto en modo terminal.

###### SES-05 · Al entrar a una sesión se recarga todo el contenido de arriba abajo · Alta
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

###### SES-06 · Entrada de teclado y datos binarios mal tratados · Media
- **Archivo:** `TV:90-99`.
- **Síntoma:** pegados grandes o teclas con bytes no UTF-8 (selección con ratón en TUIs, `onBinary`) no llegan o llegan mal; secuencias largas de Unicode pueden fallar.
- **Causa raíz:** solo se usa `onData`, no `onBinary`; `btoa(String.fromCharCode(...bloque))` revienta con bloques grandes en algunos motores (límite de argumentos del spread, aquí 4096 es seguro); no se envía modo de pegado entre corchetes.
- **Arreglo:** manejar `onBinary`, cargar `@xterm/addon-clipboard` y `web-links`, `unicode11`.
- **Decisión de producto:** no.

###### SES-07 · Sin teclas/atajos de la app y sin recuperación de foco · Baja
- **Archivo:** `TV:113` (no hay `tabIndex`, `attachCustomKeyEventHandler`, ni `focus`).
- **Síntoma:** al hacer clic fuera de la terminal se pierde el teclado y las teclas de la aplicación (Ctrl+L, Esc) compiten con atajos del navegador.
- **Arreglo:** `terminal.focus()` al seleccionar la pestaña, manejador de eventos para dejar pasar `Ctrl+Tab`/atajos propios.
- **Decisión de producto:** no.

---

##### B. Gestión de sesiones (pestañas)

###### SES-08 · No se pueden cerrar sesiones abiertas (falta la X) · Alta
- **Archivo:** `ST:152-158` (tira de pestañas), `ST:202` (único botón «Cerrar terminal»).
- **Síntoma:** las pestañas son botones sin cierre. El único cierre es un botón al pie del panel y solo para la sesión activa.
- **Causa raíz:** `Boton` simple con `aria-pressed`, sin elemento de cierre por pestaña. El diseño (`p13a.jpg`) muestra pestañas con indicador de estado y tamaño compacto; no hay una X dibujada, pero la propuesta pide «Pestañas y nueva sesión» (P13).
- **Esperado:** cada pestaña con una X (accesible, con confirmación si el proceso sigue en marcha).
- **Arreglo:** componente `PestanaSesion` con botón de cierre propio (`aria-label="Cerrar sesión <agente> · n"`), cierre con botón central y atajo.
- **Decisión de producto:** sí: confirmar al cerrar una sesión viva (se mata el proceso).

###### SES-09 · Tras cerrar una sesión, la siguiente solo dice «Sesión anterior» y no se puede cerrar · Alta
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

###### SES-10 · Estados de pestaña del diseño no implementados · Media
- **Archivo:** `ST:152-158`.
- **Síntoma:** solo hay un botón primario/secundario. El diseño (`p13a.jpg` y la sección «Estados que muestran las pestañas») prevé iniciando, activa, cerrada, conexión caída, captura parcial, agente y ficha.
- **Causa raíz:** el estado vive en avisos dentro del panel de la sesión seleccionada (`desconectada`, `incompleta`, `ST:196-199`), no por pestaña; una sesión en segundo plano que murió no se nota.
- **Arreglo:** punto de color por pestaña alimentado por un sondeo liviano de `/sessions` (o evento push) y etiqueta con ficha/rama.
- **Decisión de producto:** no (ya está en el diseño).

###### SES-11 · Cambiar de pestaña desde el chat mata el chat · Alta
- **Archivos:** `ST:154` (`setChat(undefined)` en cada clic de pestaña), `CA:131-135` (cleanup del efecto: `/close`).
- **Síntoma:** si hay un chat con contexto y se hace clic en una pestaña de terminal, el chat se destruye junto con la conversación (los eventos están solo en estado local, `CA:91`).
- **Causa raíz:** el chat no es una sesión de la lista: es un estado único (`chat`) que se desmonta al cambiar; ese desmontaje llama a `/api/v1/chat/close`. El botón «Nueva sesión» queda deshabilitado mientras hay chat (`ST:157`), así que solo puede existir **un** chat y no aparece en la tira de pestañas.
- **Esperado:** el chat es una sesión más (pestaña), con varias en paralelo y con historial recuperable.
- **Arreglo:** unificar `lista` y `chats` bajo un mismo modelo `Sesion {tipo: 'terminal'|'chat'}` en `GET /sessions`; mantener montados los chats ocultos; no cerrar en el desmontaje sino por acción explícita.
- **Decisión de producto:** sí (alcance del Hito C).

###### SES-12 · «Modo de trabajo» SDD/ODD elegido a mano en el formulario · Media
- **Archivos:** `ST:177-179` (select), `ST:53`-estado `modo`, `internal/gui/session/manager.go` (`modeAllowed`), `ST:206-215` (panel Acción), `ST:104-105` (en chat no se envía).
- **Síntoma:** el formulario de nueva sesión pide «Modo de trabajo» SDD/ODD como dato libre, con valor por defecto SDD.
- **Causa raíz:** el modo se trata como preferencia de sesión, pero es un atributo de la **ficha** (campo `Modo` en `CHANGES.md`, y lo decide la skill `active-delivery`). El backend solo valida que sea `SDD`/`ODD` y lo reenvía a la UI; no hay ningún efecto real: el panel «Acción» muestra textos fijos («Vinculá un change…», «Revisá los criterios…», `ST:212-214`). En el chat el modo ni siquiera se envía (`abrir` no lo pasa a `chat/start`, `ST:106`).
- **Esperado (propuesta, P13 y F5):** el modo sale de la ficha o del flujo `active-delivery` (que ya acuerda ODD/SDD con la persona); una sesión sin ficha no presenta el selector; el panel SDD nunca aparece en una ficha ODD.
- **Arreglo:** quitar el select; crear la sesión desde una ficha de «Trabajo» (hoy `Trabajo.tsx:112-119` solo la lista, sin botón «Abrir sesión»); derivar `mode` leyendo la ficha (`delivery.py`) y mostrarlo como dato, no como control. Para sesiones sin ficha, ofrecer «Sesión libre» sin modo.
- **Decisión de producto:** sí.

###### SES-13 · Panel «Acción» con contenido estático, sin fuente · Media
- **Archivo:** `ST:206-215`.
- **Síntoma:** muestra «Modo: SDD» y una frase fija, sin progreso del change, sin tareas, sin fase ni etiqueta de governance.
- **Causa raíz:** falta el proveedor (`openspec status --json`, ficha). Incumple la regla de AGENTS.md §5 «Ningún dato se muestra sin una fuente real».
- **Arreglo:** o conectar el proveedor o ocultar el panel hasta que exista.
- **Decisión de producto:** sí (prioridad frente a F6).

###### SES-14 · Un solo directorio / carpeta compartida: el error se pierde · Baja
- **Archivos:** `ST:122-132` y `internal/gui/providers/foundation.go:232` (`StartWithPrompt` siempre `DirectoryCurrent`, `allowShared=false`).
- **Síntoma:** al pedir una fase de Fundación con otra sesión viva en la misma carpeta, el servidor responde 409 `shared_directory` y la UI solo dice «No se pudo cargar la fundación o comenzar el pedido».
- **Causa raíz:** el flujo de Fundación no maneja `ErrCarpetaCompartida` ni ofrece worktree aislado.
- **Arreglo:** replicar el diálogo de `SeleccionCarpeta` (o forzar `isolated` cuando haya cambios).
- **Decisión de producto:** no.

---

##### C. Chat

###### SES-15 · El chat no se parece al Figma; el input se expande y los tamaños son grandes · Alta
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

###### SES-16 · El chat Claude arranca sin skills, hooks ni MCP · Media
- **Archivo:** `internal/gui/drivers/claude/claude.go:62-70`.
- **Síntoma:** en el chat no funcionan `/opsx:*`, `/sdd-orchestrator`, Engram ni las skills del proyecto; el botón «Comandos OPSX» del diseño no tendría efecto.
- **Causa raíz:** el driver lanza `claude --print` con `--setting-sources ""`, `--disable-slash-commands`, `--strict-mcp-config --mcp-config {"mcpServers":{}}` y `"disableAllHooks":true`, además de `--tools ""` (solo lectura) o `Edit,Write` con permiso. Es una decisión de seguridad deliberada, pero anula el flujo SDD/OPSX en el chat.
- **Esperado:** documentar la limitación en la UI o permitir un perfil «con skills» tras verificación.
- **Decisión de producto:** sí (es una tensión entre seguridad y utilidad; governance ALTO).

###### SES-17 · Codex: no se puede elegir modelo ni en configuración ni en el chat · Alta
- **Archivos:** `internal/gui/preferences/preferences.go:46-51` (`Models` devuelve solo alias de Claude), `web/src/screens/ConfiguracionGUI.tsx:77-84` (select deshabilitado si no hay modelos y texto «Esta interfaz no permite ajustar el modelo…»), `internal/gui/drivers/codex/driver.go:239-241` (`thread/start` sin `model`), `internal/gui/drivers/codex/driver.go:229-250` (el modelo es solo lectura: `started.Model`), `mgr:251-253` (`--model` solo si hay preferencia).
- **Síntoma:** para Codex la lista de modelos es vacía; el campo queda inactivo con el aviso de que no se puede.
- **Causa raíz:** `preferences.Models(agent)` está cableada a `claude` (`if agent == "claude"`); no hay fuente de modelos de Codex. El driver de chat de Codex tampoco acepta `StartWithModel` (no implementa la interfaz que `chat.go:112-116` busca), así que aun con la preferencia guardada no se aplicaría. En terminal, además, `start()` solo inyecta `--model` si `len(args)==0` (se ignora en sesiones de Fundación).
- **Esperado:** elegir modelo (y esfuerzo) por agente, incluido Codex y OpenCode, desde una fuente real.
- **Arreglo:** (a) obtener la lista en caliente: `codex app-server` expone listado de modelos (verificar el nombre exacto del método, **hipótesis** `model/list`) y `opencode models`; (b) cachearla con caducidad; (c) `thread/start` con `"model"` y `"effort"`; (d) `codex --model <id>` en terminal; (e) validar contra la lista dinámica en lugar de `slices.Contains` estático.
- **Decisión de producto:** sí: ¿lista cerrada mantenida por Active Stack o consultada en vivo a cada CLI?

###### SES-18 · El chat no persiste ni recupera conversación · Media
- **Archivo:** `CA:78-136`, `CA:91` (`slice(-128)`).
- **Síntoma:** recargar la página pierde la conversación; solo se guardan los últimos 128 eventos en memoria de React.
- **Causa raíz:** el efecto crea siempre una sesión nueva (`/start`) y el cleanup la cierra; no hay reanudación por cursor, aunque la propuesta pide «Reconexión sin pérdidas… secuencia y cursor».
- **Decisión de producto:** sí (alcance F6).

---

##### D. Agentes y arneses

###### SES-19 · Los arneses no muestran versión (ni instalada, ni última) · Media
- **Archivos:** `web/src/harnesses/Proyecto.tsx:9-15` (el tipo `Arnés` no tiene versión) y `:63-75`, `internal/gui/providers/project_summary.go:63-70` (`ProjectHarness` sin versión), `internal/gui/providers/catalog.go:20-34`, `internal/model/harness.go:132-150` (el catálogo no tiene campo de versión), `internal/update/state.go` (estado de instalación sin versión por arnés).
- **Síntoma:** las tarjetas muestran nombre y descripción, nada más. Tampoco aparece la versión de cada programa agente en `Maquina.tsx:40-61` (la propuesta P5 la pide: «Programa instalado y versión»).
- **Causa raíz:** no existe el dato: el catálogo YAML no declara versión, `installation.json` no la registra por arnés y `machine.go` solo hace `exec.LookPath` (sin `--version`).
- **Esperado a futuro:** mostrar «instalada» y «última»; en rojo si está desactualizada.
- **Arreglo propuesto:**
  1. Modelo: `version`/`source_ref` en cada `Harness` del catálogo (skills: hash o tag del `Source`; MCP: versión fijada como `@playwright/mcp@0.0.83`; externos: `--version`) y registrar la versión instalada en el estado.
  2. Backend: `latest` desde `internal/update/release.go` (ya hay chequeo de releases) con caché y modo sin conexión («no disponible»).
  3. UI: insignia con la versión y estado `ok / desactualizada (rojo) / desconocida`, con texto además del color (accesibilidad) y acción «Actualizar» que reutiliza `update`.
- **Decisión de producto:** sí: qué es «versión» de un arnés que es un archivo de configuración (¿hash del paquete, versión del binario de Active Stack, versión del skill?) y con qué frecuencia se consulta la red.

###### SES-20 · Configuración de la máquina: solo Claude tiene modelos por fase · Media
- **Archivos:** `web/src/screens/ModelosFase.tsx` (líneas 217-376 del volcado: aliases de Claude, texto `other`), `internal/harness/config/model_assignments.go:57-66`.
- **Síntoma:** «El ajuste por fase no está disponible para los demás agentes».
- **Causa raíz:** la tabla de delegación solo se escribe para Claude (propuesta P8: «la entrega nativa de Codex omite la tabla»).
- **Decisión de producto:** sí (aceptado como limitación; falta decidir si Codex tendrá equivalente).

###### SES-21 · Programas agentes sin detalle y sin acciones · Baja
- **Archivo:** `web/src/screens/Maquina.tsx:49-60`.
- **Síntoma:** tabla con tres insignias, sin versión, sin acción «Iniciar sesión», sin «Probar», sin enlace a la guía oficial (el diseño P5 incluye acciones y panel de modo/permisos).
- **Decisión de producto:** no (ya diseñado).

---

##### E. Uso

###### SES-22 · `/api/v1/usage` sin definir: sin fuente para terminal ni para Claude · Alta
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

###### SES-23 · La pantalla de Uso mezcla ideas y no sigue el diseño · Baja
- **Archivo:** `web/src/screens/UsoAgentes.tsx:147-215`.
- **Síntoma:** lista de pares dt/dd y un formulario de evidencia, sin las tarjetas de «Uso restante por agente» de `p15.jpg`.
- **Causa raíz:** el diseño es «solo referencia, falta diseñarla» (propuesta P15). El componente se construyó para el contrato de evidencia, no para la imagen.
- **Decisión de producto:** sí (diseñar P15).

---

##### F. Fundación

###### SES-24 · Fundación no muestra la carpeta ni deja revisar el pedido de cada fase · Alta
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

##### Observaciones de contexto (no son hallazgos independientes)

1. **Trabajo ↔ Sesiones desconectados** (`web/src/screens/Trabajo.tsx:112-119`): la propuesta F5 dice «abrir una sesión desde una ficha»; hoy no hay botón. Es la raíz de SES-12.
2. **Objetivo de proyecto → chat solo para Claude** (`ST:276-282`): `setUsarChat(agenteObjetivo.id === "claude")`. Código atado al nombre del agente, contra la regla de AGENTS.md §5 «Las pantallas no preguntan por nombres de agente».
3. **Duplicación del chat y la terminal** en `ST` (formulario, selección y cierre mezclados en un componente de 220 líneas) y estado repetido (`chat`, `usarChat`, `mostrando`): conviene extraer `useSesiones()` antes de implementar SES-08/09/11.

---

##### Prioridad sugerida

1. SES-05 + SES-03 (replay y tamaño inicial: el mismo cambio de arquitectura, sin eso la terminal no es usable).
2. SES-09 + SES-08 (historial y cierre de sesiones).
3. SES-01 + SES-04 (tema y tamaño).
4. SES-15 (composer del chat), SES-11 (chat como sesión).
5. SES-12 (modo desde la ficha) con SES-24 (Fundación) y SES-22 (Uso, tras decidir fuente).

Sin cambios de código ni build, como se pidió.


---

## Anexo B. Informe de Matías (QA-01 a QA-22)

### Informe de Matías: Auditoría QA de Active Stack GUI (transcripción íntegra, reordenada)

#### Metadatos

- Título: Active Stack GUI — Auditoría QA y tickets | 2 de diciembre de 2026
- Subtítulo interno: Comparación con Fusión y revisión de MEJORAS | 2 de diciembre de 2026
- Autor (propietario del Drive): matysantitorres@gmail.com (Matías)
- Creado: 2026-12-02 13:11 UTC. Modificado: 2026-12-02 13:22 UTC
- URL: https://docs.google.com/document/d/1tsUd3YCXByaanoVbqdS9bBknt1eA7EBCh56nLLy7HQs/edit
- Tamaño: ~2 MB (contiene imágenes)
- Pestañas: una sola. Comentarios del documento: el lector con includeComments=true no devolvió ninguna marca de comentario; no se encontraron comentarios.
- Commit auditado: 50998b6 (main-UI). Binario local active-stack-panel con vcs.modified=true.
- Entorno: macOS, Chrome con Playwright, 1440 × 900 y una pasada a 390 × 844. HOME temporal, repo Git de prueba (Proyecto-QA) y configuración desechable de Codex para el escenario de fallo. Las capturas provienen de la interfaz ejecutada.
- Referencias: Fusión · Active Stack UI https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=57-625 ; MEJORAS https://docs.google.com/document/d/1XvbycsGGoEJ5goER6u0dOh_cKQlXyn3uTgY-iA6zX0A/edit?tab=t.0
- Nota del doc: "El MCP identificó Fusión (57:625) y luego alcanzó el límite del plan. La inspección continuó desde Chrome en los marcos globales, de proyecto y en las variantes v2 de Fusión. Fusión incluye variantes de navegación. La comparación de la barra se refiere a los dos marcos v2."

#### Alcance y resultado (texto original)

"22 hallazgos y tickets en la GUI de main-UI, commit 50998b6. Las prioridades P1 son el historial que restaura otro proyecto (QA-19), la identificación del destino en Fundación (QA-04) y la recuperación del chat de Codex (QA-06). Los contrastes visuales incluyen seis capturas directas de Fusión."

#### Ítems (M-xx corresponde a QA-xx del documento; cada uno trae hallazgo y ticket)

##### M-01 / QA-01 · Proyecto nuevo pide decisiones técnicas antes de empezar (ticket P2: Dar prioridad a la consigna en Proyecto nuevo)
Hallazgo. Reproducción: Proyectos → Empezar por un problema. Esperado según «02 · Proyecto nuevo v2 — ¿Qué querés resolver?»: formulario centrado con consigna y botón Empezar, tres ejemplos como tarjetas y accesos secundarios para abrir carpeta o clonar. Actual: desplegable de ejemplos, nombre y carpeta visibles en el primer paso, y panel lateral de agente con un aviso de modelos. Impacto: la persona debe conocer datos de configuración antes de avanzar con la consigna. Evidencia 1. Figura 1: Alta por intención en la GUI a 1440 × 900.
Ticket (P2). Alcance: entrada por intención. Aceptación: a 1440 × 900 se reconoce el campo principal, Empezar y los tres ejemplos de Figma; abrir carpeta y clonar siguen accesibles; los datos de destino se piden antes de escribir en disco. A 390 × 844 la pantalla conserva el orden y el foco de teclado. Evidencia 1.
Lámina comparativa "Inicio por intención": "En el marco, la secuencia es consigna → Empezar → ejemplos → opciones avanzadas. En la GUI, el recorrido pasa por ejemplos desplegables, nombre y carpeta, y presenta un panel técnico a la derecha. La propuesta y el formulario comparten la pregunta principal." (Imágenes: Diseño de Fusión · Inicio por intención; GUI ejecutada · Inicio por intención.)

##### M-02 / QA-02 · La navegación expandida ocupa 220 px en los flujos v2 (ticket P2: Implementar la barra compacta de los flujos v2)
Hallazgo. Reproducción: abrir el alta por intención o Sesiones a 1440 × 900. Los dos marcos v2 muestran una barra de 66 px con iconos. La GUI mantiene etiquetas y tres grupos completos, con una barra de 220 px. Esto resta 154 px al contenido principal frente a esa variante. A 390 px sí entra en modo Menú y la página mide 390 px de ancho. Relacionado con el bloque de navegación del paper. Evidencia 1 y figura 2. Figura 2: Sesiones conserva la barra expandida y pide SDD/ODD en el formulario.
Ticket (P2). Alcance: Proyecto nuevo v2 y Sesiones v2. Aceptación: validar 66 px en escritorio según los marcos v2, nombres accesibles y estado activo; al expandir se distinguen las rutas globales y las del proyecto. A 390 × 844 conservar el acceso por Menú. Evidencias 1 y 2.

##### M-03 / QA-03 · El selector de carpetas termina en HOME (ticket P2: Seleccionar repositorios fuera de HOME)
Hallazgo (Pruebas funcionales). Reproducción: Proyectos → Agregar proyecto → Abrir carpeta existente → Elegir carpeta. Entrar a Proyecto-QA y volver con Subir un nivel. Actual: el botón aparece dentro de la subcarpeta y desaparece al regresar a HOME. El campo de ruta es de solo lectura y el selector se abre dentro de la GUI. Esperado según MEJORAS: poder registrar una carpeta accesible fuera de HOME mediante una selección explícita. Impacto: un repositorio en un volumen o carpeta hermano queda fuera del flujo. El uso del explorador nativo en Windows queda pendiente de validación en ese sistema. Figura 3: Raíz del selector en el HOME de prueba.
Ticket (P2). Alcance: selector de origen de proyectos. Aceptación: registrar una carpeta autorizada dentro de HOME y otra fuera mediante selección explícita; manejar cancelación y permisos insuficientes; conservar inspección Git y confirmación antes de registrar. Validar macOS y Windows, incluido el diálogo nativo si se adopta. Evidencia 3.

##### M-04 / QA-04 · Fundación omite el nombre y la ruta del proyecto (ticket P1: Mostrar el proyecto de Fundación antes de abrir una sesión)
Hallazgo. Reproducción: registrar Proyecto-QA, entrar a Arneses y comprobar el encabezado Proyecto-QA. Abrir Fundación y hacer clic en Revisar pedido con Discovery. Actual: Fundación y la vista previa muestran fase y consigna, pero la identidad y ruta del proyecto quedan fuera de ambas vistas. Esperado: confirmar el destino antes de Abrir terminal. Impacto: al alternar repositorios, el operador carece de una comprobación visual del destino. El pedido de Discovery sí se previsualiza en este estado. Figura 4: Vista previa de Discovery sin nombre ni carpeta del proyecto.
Ticket (P1). Alcance: encabezado de Fundación y diálogo Pedido al agente. Aceptación: registrar dos repositorios de prueba, alternar entre ellos y comprobar que nombre y ruta cambian juntos en ambas vistas; el diálogo permite revisar fase, agente y carpeta de ejecución antes de continuar. Evidencia 4.

##### M-05 / QA-04b · Documentos y Resumen (alcance adicional de QA-04)
"Con Proyecto-QA registrado, Resumen muestra el nombre del proyecto, la rama main y un worktree. En Documentos se lee README.md y su título «Guía de QA», pero el encabezado y la ruta relativa del archivo no identifican el repositorio. Dos repositorios pueden tener el mismo nombre de archivo. Recargar la página conservó la selección y el contenido. La dificultad reproducida es identificar el origen mientras se lee." Evidencia QA-04b: Lector abierto en el README del proyecto de prueba. "Extender la aceptación de QA-04 al lector y a dos archivos homónimos de repositorios distintos."

##### M-06 / QA-05 · El alta de sesión adelanta la decisión SDD/ODD (ticket P2: Resolver SDD/ODD dentro del flujo de Active Delivery)
Hallazgo. Reproducción: Sesiones → Nueva sesión. Actual: Modo de trabajo ofrece SDD y ODD antes de revisar la carpeta o entrar en la sesión. El paper ubica esa decisión en Active Delivery. El marco «05 · Sesiones v2 — SDD (Acción)» muestra el modo como contexto de la unidad dentro de la sesión y lo presenta como confirmado. Impacto: se le pide al operador decidir el método antes de que exista ese contexto. Evidencia 2. "Tratar como brecha de flujo que requiere acordar el contrato de Active Delivery."
Ticket (P2). Alcance: contrato entre el alta de sesión y la unidad de trabajo. Aceptación: el formulario inicial deja elegir agente, interfaz y carpeta; el flujo de entrega permite revisar y confirmar SDD u ODD y la sesión refleja la decisión confirmada. Verificar ambos modos y la reapertura de una sesión existente. Evidencia 2.

##### M-07 / QA-06 · El error de arranque del chat de Codex no aporta un diagnóstico accionable (ticket P1: Recuperar un chat que falla al iniciar)
Hallazgo. Reproducción: con CODEX_HOME de prueba, sin enviar mensajes, abrir Nueva sesión → Codex → Chat → carpeta actual → Revisar y continuar → Abrir sesión. Playwright observó HTTP 409 en /api/v1/chat/start y el panel mostró «El agente no pudo continuar el chat. Podés abrir la terminal». El botón Abrir en terminal vuelve al formulario con Terminal elegida y pide revisar la misma carpeta otra vez. Esperado: explicar el fallo inicial, indicar un paso de recuperación y hacer explícito si la acción prepara o abre una sesión. Impacto: obliga a repetir pasos y el mensaje sugiere una conversación previa aunque se trata de un primer arranque. El 409 en el entorno aislado no determina la causa del fallo en una cuenta configurada. Figura 5: Estado de error inicial, sin compositor ni indicación del siguiente paso de diagnóstico. Figura 6: Resultado de Abrir en terminal. Se vuelve a mostrar la revisión de carpeta.
Ticket (P1). Alcance: arranque del chat, error 409 y transición a terminal. Aceptación: simular rechazo al iniciar y distinguirlo de una conversación interrumpida; ofrecer una acción concreta según la causa disponible; conservar agente, proyecto y carpeta confirmados sin abrir procesos inesperados. Playwright verifica el primer arranque fallido y la recuperación. Evidencias 5 y 6.

##### M-08 / QA-07 · Configuración: Codex detectado, modelo inicial bloqueado (ticket P2: Permitir elegir el modelo inicial de Codex)
Hallazgo (Segunda pasada). "En Esta máquina → Configuración, elegir Codex explícitamente como agente predeterminado. El selector Modelo inicial tiene una única opción, «Predeterminado del agente», y está deshabilitado. El mensaje atribuye la limitación a la interfaz. La prueba confirma el punto del paper para la configuración inicial; los modelos por fase constituyen otro control. Una instalación de Codex detectada basta para reproducir la limitación del selector." Evidencia QA-07: Estado del control tras seleccionar Codex.
Ticket (P2). "Reproducir con Codex detectado en Configuración. Consultar capacidades reales del agente, conservar la opción predeterminada y permitir seleccionar una alternativa admitida. Si el proveedor no expone modelos, explicar dónde configurarlo. Verificar persistencia al reabrir el panel y el modelo efectivo en la siguiente sesión."

##### M-09 / QA-08 · Proyectos registrados (ticket P2)
Hallazgo. "Abrir Proyectos después de registrar Proyecto-QA. La lista muestra nombre y ruta. Fusión presenta cuatro métricas, búsqueda, filtros Todos/Te necesitan/Equipo y tarjetas con rama, fase, sesión y contexto de equipo. También reserva una bandeja para pedidos que requieren atención. En esta ejecución había un único repositorio; el hallazgo es la ausencia de controles y estructura en esa vista, no el número de pendientes." Marco: https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=57-774 . Evidencia QA-08: Proyectos registrados en la GUI ejecutada.
Lámina comparativa "Proyectos registrados": "La tarjeta de registro permite identificar el repositorio por nombre y ruta. Frente al tablero de Fusión faltan mecanismos para ordenar el trabajo por atención o equipo. La diferencia de cantidad de proyectos corresponde al fixture." (Diseño de Fusión · Proyectos registrados; GUI ejecutada · Proyectos registrados.)
Ticket (P2). "Hacer visible qué proyecto requiere atención sin entrar uno por uno. Probar dos repositorios con estados distintos, filtrar por equipo y por necesidad de intervención, y navegar desde un pendiente a su contexto. Con cero pendientes, presentar un estado vacío explícito."

##### M-10 / QA-09 · Inspección al registrar carpeta (ticket P2)
Hallazgo. "Elegir Abrir carpeta existente, seleccionar Proyecto-QA y confirmar Usar esta carpeta. La GUI inspecciona Git, OpenSpec y Fundación como detectado/sin detectar. El diseño presenta cinco comprobaciones e identifica las fuentes, incluida la rama y cambios de Git, el roadmap CHANGES.md y las reglas AGENTS.md. El operador pierde información para distinguir un repositorio Git simple de uno ya preparado para el método." Marco: https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=57-907 .
Resultado real (sección "Alta de carpeta · resultado real de la inspección QA-09"): "Con Git inicializado, el resultado muestra Git detectado, OpenSpec y Fundación sin detectar. La comprobación se realizó antes de agregar al panel. Comparar con la lámina del marco 57-907." Lámina: "Marco 57-907. Comparar sus cinco comprobaciones con el recorrido QA-09."
Ticket (P2). "Crear dos fixtures con y sin roadmap y reglas. Antes de agregar, mostrar el estado de las cinco comprobaciones, fuente o ruta, rama y cambios sin modificar la carpeta. Diferenciar archivo ausente de lectura fallida."

##### M-11 / QA-10 · Resumen de proyecto (ticket P2)
Hallazgo. "Abrir el repositorio registrado. La GUI confirma main, un worktree, un estado de Fundación y cinco conceptos sin datos. El diseño identifica ruta, ofrece accesos desde Sesiones y Fundación y permite volver a leer el estado. La pantalla observada prioriza el inventario, pero no ofrece desde allí la misma transición al trabajo ni una actualización explícita." Marco: https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=57-1321 . Evidencia QA-10: Resumen de proyecto en la GUI ejecutada.
Ticket (P2). "Con un proyecto inicializado y otro vacío, mostrar ruta y acciones de navegación con destino correcto. Tras modificar un archivo de estado en el fixture, Volver a leer debe reflejarlo. Verificar estados ausentes y accesibles."

##### M-12 / QA-11 · Fundación por fase (ticket P2)
Hallazgo. "Con proyecto sin estado, la GUI enumera diez fases como Sin registrar. Para revisar una se usa un segundo selector y luego Revisar pedido. Fusión asocia descripción, archivo, obligatoriedad, estado y variante a la fila, y sitúa la acción en la fase que la admite. En la GUI el operador debe relacionar manualmente el listado con el selector. Roadmap sí indica por qué se coordina aparte." Marco: https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=57-1551 . Evidencia QA-11: Fundación por fase en la GUI ejecutada.
Lámina comparativa "Fundación": "En Fusión, estado, explicación y acción están asociados a la fase. En el panel el listado y el selector están separados. La barra contextual del proyecto y su nombre ayudan en el diseño a identificar dónde se ejecutará la fase." (Diseño de Fusión · Fundación; GUI ejecutada · Fundación.)
Ticket (P2). "Mostrar en cada fase los datos reales disponibles y la acción aplicable. Recorrer Discovery, una fase diferida y Roadmap. La revisión debe identificar la misma fase y explicar las excepciones; verificar que cancelar no abra una sesión."

##### M-13 / QA-12 · Agentes y acciones por máquina (ticket P2)
Hallazgo. "Abrir Agentes. Codex y OpenCode aparecen instalados y se diferencian programa, sesión y estado de Active Stack. Fusión dispone acciones de instalación por fila y contexto de modo/permisos. En la GUI el enlace Operaciones lleva a una pantalla separada donde deben elegirse acción y agente. Las operaciones existen; cambia el punto de entrada y se puede perder el agente que se estaba inspeccionando." Marco: https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=57-1051 . Evidencia QA-12.
Ticket (P2). "Entrar desde la fila de un agente instalado y de uno ausente. La revisión del plan debe conservar el agente y mostrar sólo acciones aplicables. Cancelar la revisión sin aplicar cambios."

##### M-14 / QA-13 · Backups en estado vacío (ticket P2)
Hallazgo. "Abrir Backups con HOME sin respaldos. Se lee «No hay respaldos» y se ofrece Operaciones a nivel de pantalla. Fusión incluye una acción de creación en la vista y explica el respaldo previo a restaurar. El camino real pasa por Operaciones → Crear respaldo. No se ejercitó una restauración ni se infieren defectos de datos en filas pobladas." Marco: https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=57-1191 . Evidencia QA-13.
Ticket (P2). "Desde cero respaldos ofrecer una acción que conduzca al plan de creación. Cuando exista uno, indicar antes de restaurar qué se preserva y verificar que cancelar no altere los archivos."

##### M-15 / QA-14 · Terminal de Codex en escritorio (ticket P2)
Hallazgo. "Abrir una sesión en Terminal con Codex 0.173.0. El prompt real aparece sobre fondo negro. El área medida fue de 721 × 252 px en un viewport de 1440 × 900: ocupa aproximadamente la mitad del ancho y el 28 % del alto. La vista probada carece de un control para ampliar. El color de fondo por sí solo no reproduce una terminal bloqueada." Evidencia QA-14.
Ticket (P2). "Permitir ampliar y restaurar el terminal; redimensionar filas y columnas del PTY al cambiar el área. Probar salida de varias páginas, entrada por teclado, vuelta desde otra vista y dos sesiones sucesivas."

##### M-16 / QA-15 · Menú móvil y teclado (ticket P3)
Hallazgo. "A 390 × 844, abrir Menú en Catálogo y pulsar Escape. El menú continúa visible, con aria-expanded=true, y ocupa unos 366 × 595 px. La acción esperada de cierre por teclado mejoraría el retorno al contenido. Es una mejora de interacción, sin atribuirle incumplimiento normativo." Evidencia QA-15.
Ticket (P3). "Con teclado, abrir Menú, navegar entre enlaces, pulsar Escape y comprobar que el menú se oculta, aria-expanded cambia a false y el foco vuelve al control. Mantener el cierre manual."

##### M-17 / QA-16 · Volver a una terminal activa vuelve a solicitar la salida desde cero (ticket P2: Retomar el cursor de salida de la terminal)
Hallazgo (Sesiones y arneses con datos controlados). "Abrir Codex en Terminal, esperar el prompt, navegar a Fundación y regresar a la misma sesión. Antes de salir, la consulta de salida usaba offset=1143. Al volver, Playwright registró /api/v1/sessions/output con offset=0 y después 1143. El sistema volvió a solicitar el historial ya entregado. Con este historial corto se demuestra la relectura; la duración del salto visual con una conversación larga queda por medir." Evidencia QA-16: "Terminal después del retorno. La secuencia de offsets respalda el diagnóstico de red, que una captura estática por sí sola no muestra."
Ticket (P2). "Volver a una sesión con historial corto y largo. Verificar que la consulta retoma el último offset entregado y preserva la posición visible; usar una relectura explícita sólo cuando el búfer o la sesión lo exijan. Comprobar también dos sesiones alternadas."

##### M-18 / QA-17 · Una carpeta vacía basta para listar kb-creator como propio (ticket P2: Identificar la fuente de detección de un arnés)
Hallazgo. "En Proyecto-QA crear únicamente knowledge-base/ vacía y abrir Arneses → Propios del proyecto. Aparece kb-creator. Descripción muestra el propósito del arnés, pero omite el archivo o carpeta que motivó la detección. En este fixture no se instaló la skill. El diseño de Arneses (57-1716) separa instalado de activo y explica la procedencia; presentar una coincidencia por carpeta sin esa distinción puede llevar a interpretar que el arnés está instalado o disponible para una sesión." Evidencia QA-17/18.
Ticket (P2). "Probar carpeta vacía, proyecto con artefactos y skill instalada. La UI debe distinguir coincidencia inferida, instalación verificada y uso activo. Mostrar ruta o fuente que justifica cada estado."

##### M-19 / QA-18 · La ficha de arnés no informa versión ni disponibilidad de ese dato (ticket P2: Mostrar la versión y su procedencia)
Hallazgo. "Expandir kb-creator en el mismo fixture. No hay campo de versión ni indicación de que la versión instalada es desconocida. La petición de mostrar versión y comparar con la última procede del paper; el marco de Figma tampoco muestra una versión. Esta prueba demuestra la omisión del estado desconocido. Falta probar comparaciones con dos versiones reales y una instalación verificada."
Ticket (P2). "Cubrir fuente disponible, versión desconocida y catálogo remoto inaccesible. Comparar sólo versiones verificables. Si hay actualización, indicarla con texto y una señal visual. Nunca inventar un número de versión."

##### M-20 / QA-19 · Atrás recupera la ruta pero muestra el proyecto equivocado (ticket P1: Restaurar el proyecto correcto al navegar por el historial)
Hallazgo. "Registrar A=Proyecto-QA y B=Proyecto-B. Abrir A, volver a Proyectos, abrir B y pulsar Atrás dos veces. La entrada histórica correspondiente a A muestra Proyecto-B. Los dos enlaces usan #/resumen y la identidad seleccionada se obtiene de sessionStorage, que conserva B. El encabezado revela la sustitución; si se continúa a otra pantalla de proyecto, existe riesgo de actuar sobre el contexto equivocado. No se realizó ninguna escritura sobre B." Evidencia QA-19: Resultado después del segundo Atrás.
Ticket (P1). "Hacer inequívoca la identidad del proyecto en cada entrada navegable. Verificar A → listado → B → Atrás dos veces = A y Adelante dos veces = B. Cubrir acceso en otra pestaña y proyecto eliminado; este último debe pedir una selección explícita."

##### M-21 / QA-20 · Elegir un ejemplo descarta la consigna propia (ticket P2: Conservar el borrador al probar ejemplos)
Hallazgo. "En Empezar por un problema, escribir una consigna, elegir Revisar copias de seguridad y luego Sin ejemplo. La consigna inicial desaparece; queda el texto del ejemplo aun cuando el selector ya indica Sin ejemplo. La sustitución no pidió confirmación y el formulario no ofrece recuperar el texto original. El cambio de idioma en el mismo formulario sí conservó nombre y consigna." Evidencia QA-20: Estado final después de retirar el ejemplo.
Ticket (P2). "Introducir texto propio, alternar dos ejemplos y volver a Sin ejemplo. Conservar o restaurar el borrador y advertir antes de cualquier sustitución irreversible. El texto activo y la opción elegida deben ser coherentes."

##### M-22 / QA-21 · En móvil, el menú cerrado reserva más de un tercio del alto (ticket P2: Ajustar la cabecera móvil al contenido visible)
Hallazgo. "A 390 × 844 con dos proyectos registrados, cerrar Menú. El elemento lateral convertido en cabecera ocupa 303,27 px y el contenido principal comienza en y=348,77, el 41 % de la pantalla. La persona ve menos proyectos y controles antes de desplazarse. El exceso es vertical: ninguna de las doce rutas muestreadas presentó desborde horizontal del documento." Evidencia QA-21: Proyectos con el menú cerrado a 390 × 844.
Ticket (P2). "Verificar 390 × 844 con cero, uno y dos proyectos. Con menú cerrado, el contenido principal comienza después de los controles visibles, sin una fila vacía expandida. Al abrir y cerrar el menú se mantiene el acceso a la lista."

##### M-23 / QA-22 · Las preferencias se reparten entre pantallas y el agente (ticket P2: Alinear el alcance de las preferencias con el diseño)
Hallazgo. "Con Configuración abierta, el panel muestra el agente predeterminado, el modelo inicial y Guardar preferencias. Modelos por fase abre otra vista y el texto de idioma deriva la configuración al agente. En Fusión (57-1239), el idioma es un selector, las asignaciones están a la derecha y existe Restablecer. Esta es una diferencia de alcance y organización: para exponer ajustes que pertenecen al agente se necesita definir qué puede delegarse y qué puede cambiarse en la GUI." Evidencia QA-22: Alcance actual de las preferencias de máquina.
Ticket (P2). "Acordar qué ajustes puede gestionar cada driver. Reunir o enlazar explícitamente las preferencias iniciales y por fase; identificar opciones delegadas al agente y su destino. Probar guardar, volver a abrir y restablecer preferencias con confirmación cuando corresponda."

#### Secciones transversales del documento (texto original)

##### Contraste con el paper MEJORAS
"Reproducidos o contrastados: barra lateral expandida en los flujos v2, límite del selector en HOME, falta de proyecto y carpeta en Fundación y SDD/ODD en el alta de sesión. Dentro del HOME, Subir un nivel funciona. La previsualización de Discovery funciona en un proyecto sin estado de fundación.

La segunda pasada verificó tamaño y tema de xterm, relectura del historial, cierre consecutivo de dos terminales y bloqueo del selector de modelo de Codex. Quedan pendientes el chat autenticado con mensajes reales, el impacto visual de la relectura con historiales largos, cierres simultáneos, versiones en instalaciones verificadas y fases de Fundación ya ejecutadas. En el HOME aislado, Arneses muestra estados vacíos y Uso muestra tokens, costo y cupo sin datos. Las propuestas AgentAPI y hooks son opciones de implementación del paper. La pasada móvil de alta por intención no mostró desborde horizontal."

##### Comparación detallada por recorrido (nota)
"Cada referencia 57-… identifica un marco dentro de Fusión. Los valores del diseño representan ejemplos. Las pruebas usan un repositorio local y datos de máquina reales o aislados según el caso. Los estados vacíos no permiten juzgar filas pobladas."

##### Qué se pudo descartar en esta corrida
"Se abrieron y cerraron dos terminales consecutivas con Cerrar terminal. Sesión anterior identificaba la archivada. El fondo negro mostró un prompt real, por lo que ese color no demuestra un bloqueo. En Fundación también se previsualizó Base de conocimiento con $active-orchestrator kb. El caso de fases ya ejecutadas sigue abierto."

##### Láminas comparativas · diseño y ejecución
"Las primeras dos láminas de cada comparación muestran los marcos de Figma y las capturas del panel. Las escalas de exportación pueden variar. La evaluación usa la estructura, los controles y los destinos de las acciones."
Láminas de "Alta de carpeta y variantes de Sesiones":
- Marco 57-907: comparar sus cinco comprobaciones con el recorrido QA-09.
- Marco 48-625, Sesiones v2 SDD: "La sesión seleccionada, carpeta, rama, compositor y controles de acción comparten la vista."
- Marco 53-625, Sesiones v2 ODD: "La unidad cambia y se mantiene el chat como área principal. La prueba QA-06 alcanzó el estado de error de chat, mientras QA-14 y QA-16 evaluaron el PTY real. Esos estados no permiten afirmar paridad o defecto del compositor en una conversación exitosa."

##### Cobertura y límites de las conclusiones
- Catálogo (57-978): "el diseño agrupa tipos, starters y tarjetas. La prueba verificó que nombres de filtros y descripciones se traducen al cambiar de idioma. No se estableció una diferencia de contenido para cada elemento del catálogo."
- Trabajo (57-1469): "el marco incluye identidad, Mías/Todas, fichas y revisiones. La captura inicial de la ejecución alcanzó Consultando trabajo. Ese estado transitorio no constituye evidencia de carga bloqueada ni de ausencia de revisiones."
- Actualizaciones (57-1130): "en el panel se observaron versión Active Stack dev, Buscar actualizaciones, Registro y Verificar, en línea con las áreas del diseño. Backups y Operaciones se recorrieron hasta la preparación de acciones, sin restaurar archivos del usuario."
- Configuración (57-1239): "el marco reúne agentes, actualizaciones, backups y configuración, y presenta en paralelo las asignaciones por fase. En el panel, Configuración por fase abre otra ruta; el idioma de respuestas se delega al agente y la pantalla observada no ofrece Restablecer. En Arneses (57-1716) las categorías propios/heredados sí coinciden. En Uso no se contrastaron porcentajes reales de suscripción con facturación del proveedor."
- "Prioridad de regresión sugerida: historial entre proyectos (QA-19), confirmación del destino (QA-04), recuperación del chat (QA-06) y preservación del borrador (QA-20). El resto de los tickets distingue errores reproducidos, brechas de Figma y decisiones de producto."

#### Resumen de prioridades indicadas
- P1: QA-06, QA-04, QA-19
- P2: QA-01, 02, 03, 05, 07, 08, 09, 10, 11, 12, 13, 14, 16, 17, 18, 20, 21, 22
- P3: QA-15

#### Lo que no se pudo leer
- Imágenes/capturas: el lector devolvió solo texto. Quedan sin ver las figuras 1 a 6, las "Evidencia QA-xx" (07, 04b, 08, 10, 11, 12, 13, 14, 15, 16, 17/18, 19, 20, 21, 22) y las láminas comparativas (Fusión vs GUI). El documento pesa ~2 MB por ellas.
- Figma (Fusión) no se abrió; solo se anotan sus enlaces y IDs de marcos.
- Comentarios: no aparecieron en la salida (puede no haber ninguno).
- Texto del doc "Evidencia 1 a 6" se refiere a esas figuras; la numeración exacta de imágenes no es recuperable desde el texto.


---

## Anexo C. Informe de Gianfranco (G-01 a G-62)

### Informe de mejoras de la interfaz de Active Stack (transcripción íntegra)

#### Metadatos
- Título: Informe de mejoras de la interfaz de Active Stack
- Autor/propietario: gianfrancocanciani00@gmail.com (Gianfranco)
- Fecha de creación: 2026-12-02 13:21 UTC; última modificación 2026-12-02 13:22 UTC
- Google Doc ID: 1SbmTpU0vZGLMfEHjWo2LCZbD9iQBDGTJED5JSvxgJGY (una sola pestaña, 19.728 bytes)
- Comentarios del documento: la lectura con includeComments=true no devolvió ningún comentario (ni marcas en el texto). Probablemente no hay.
- Interfaz revisada: rama main-UI, commit 50998b6, ejecutada en local (panel gui).
- Repositorio: https://github.com/Group-Active-IA/active-stack/tree/main-UI
- Figma de referencia: https://www.figma.com/design/ZVXxBdfM2sW1raeVDIy9XC/Interfaz-Active-Stack?node-id=0-1&p=f&t=2LYhB6yYVrYa2GHb-0
- Conclusión del informe: la interfaz implementada no sigue el Figma. Funciona, pero se ve como una versión sin diseñar: botones sin estilo, sesiones sin la estructura del diseño y una navegación que no distingue entre lo general y lo de cada proyecto.
- Contenido declarado: 1) qué define el Figma, 2) problemas observados, 3) comparación pantalla por pantalla, 4) propuesta de fichas, 5) orden y decisiones pendientes, 6) qué se verificó y qué no.

#### 1. Qué define el Figma
Sección «Fusión · Active Stack UI», pantallas a 1440 px:
| Zona | Pantallas |
|---|---|
| General | Proyectos (vacío y con datos), Agregar proyecto, Catálogo |
| Esta máquina | Agentes, Actualizaciones, Backups, Configuración |
| Proyecto | Resumen, Trabajo, Fundación, Arneses, Sesiones (variantes SDD y ODD) |
| Variantes v2 | Sesiones v2 (SDD y ODD, con panel «Acción») y Proyecto nuevo v2 («¿Qué querés resolver?») |

Reglas de diseño deducidas:
1. Dos barras laterales distintas. «Barra lateral global» (Proyectos, Catálogo, Esta máquina) y «Barra lateral de proyecto» (Resumen, Trabajo, Sesiones, Fundación, Arneses). La de proyecto solo existe dentro de un proyecto.
2. La barra de proyecto muestra el proyecto. Arriba tiene el enlace «Todos los proyectos», el avatar con el nombre y un rótulo «PROYECTO» que agrupa los ítems. Abajo, «Solo en esta máquina» con la dirección local.
3. Hay una variante con la barra angosta, solo con íconos (Sesiones v2).
4. La ruta del proyecto se ve siempre. En Resumen aparece bajo el título, con la rama y los worktrees. En Sesiones hay una barra con la ruta de la carpeta, la rama y «N archivos sin commitear».
5. Sesiones tiene estructura propia:
   - Pestañas de sesión con unidad de trabajo, modo (SDD/ODD), agente y estado, por ejemplo «R-07 SDD · Claude Code · Espera tu aprobación», más «+ Nueva sesión».
   - Chat con burbujas, tarjeta de subagente y bloque de diff con la gobernanza («Governance ALTO») y los botones «Pedir cambios» y «Aprobar escritura».
   - Caja de entrada con selectores de agente, modelo del coordinador y esfuerzo, y botón «Enviar».
   - Panel derecho: «Esperan tu autorización», «Unidad de trabajo», OpenSpec, Orquestador SDD, «Modelos por fase», «Evidencia para cerrar». En la v2 se organiza con pestañas «Acción» y «Detalles».
6. El modo SDD/ODD aparece como etiqueta de la unidad de trabajo, no como una elección al crear la sesión.

#### 2. Problemas observados (lista numerada G-xx)

##### Visual y botones
- G-01: Hay botones sin el estilo de la interfaz: `<button>` sueltos en Catalogo.tsx, DocumentosProyecto.tsx, RegistroProyectos.tsx, Trabajo.tsx, Distribucion.tsx, SelectorIdioma.tsx y Pestanas.tsx, aunque existe ui/Boton.tsx.
- G-02: Los botones no son armónicos entre sí: faltan variantes y estados unificados.

##### Barra lateral y contexto del proyecto
- G-03: Es la misma barra en todas las pestañas. Debería haber una global y otra de proyecto, y la de proyecto solo cuando hay un proyecto elegido.
- G-04: En las pantallas de proyecto debe verse siempre el nombre y la ruta. En las generales y de configuración no debe mostrarse, y lo que muestran debe ser ordenado y coherente.
- G-05: No se entiende que hay una pestaña por proyecto. Dentro de un proyecto («Ejemplo»), los arneses y la fundación deben ser **del proyecto**, no los globales.
- G-06: Todo debe aclarar a qué proyecto y carpeta pertenece (por ejemplo la Fundación).
- G-07: La barra debe poder contraerse a íconos, con los ítems principales y las opciones desplegables al hacer clic.

##### Sesiones
- G-08: Chat: los recuadros no siguen el estilo de la interfaz y el contenido se sale del espacio delimitado.
- G-09: Los recuadros que contienen la terminal o el chat deben poder ampliarse, y su contenido debe agrandarse acorde sin desbordar.
- G-10: La entrada del chat no debe ser expansible.
- G-11: Terminal: pantalla negra al abrir; debe ser clara y verse como la de cada agente (por ejemplo Claude), no «linuxera». El Terminal de xterm se crea sin theme (TerminalViewport.tsx). La terminal es chica y las sesiones de terminal «no se ven amenas».
- G-12: Cada vez que se entra a la sesión en modo terminal se recarga todo de arriba hacia abajo.
- G-13: No se pueden cerrar las sesiones abiertas (falta una X). Al cerrar una, la siguiente no se puede cerrar y solo dice «Sesión anterior».
- G-14: Falta la estructura del Figma: pestañas por sesión, barra de ruta y rama, panel de autorizaciones, selectores de agente, modelo y esfuerzo.
- G-15: «Modo de trabajo» no debe estar al crear la sesión; debe seguir el flujo de trabajo de Active Delivery.

##### Carpetas y proyectos
- G-16: No se debe estar obligado a trabajar dentro de la carpeta de usuario: el selector del panel no tiene «subir».
- G-17: Al abrir una carpeta debería usarse el explorador nativo del sistema.

##### Arneses, agentes y uso
- G-18: No se muestran las versiones de los arneses. Primero mostrar la versión; después compararla con la última y marcar en rojo la desactualizada.
- G-19: Codex: arreglar la configuración para poder elegir modelo.
- G-20: Uso de la suscripción (/api/usage): falta resolverlo (ver ficha 14).

#### 3. Comparación pantalla por pantalla contra el Figma
Se capturó cada pantalla de main-UI a 1440×900 y se comparó con su frame. Las pantallas de proyecto se vieron con un proyecto descartable sin fundación ni modo equipo, así que muchos datos aparecen vacíos («No disponible», «Sin registrar»). Eso es contenido, no diseño: se señala solo la estructura y el estilo.

##### Comunes a todas las pantallas (Figma -> Implementado)
- G-21: Barra global (Proyectos, Catálogo, Esta máquina) y barra de proyecto (Resumen, Trabajo, Sesiones, Fundación, Arneses) como dos barras distintas -> Una sola barra con tres grupos siempre visibles: «INTERFAZ», «PROYECTO» y «ESTA MÁQUINA» (14 ítems).
- G-22: La barra de proyecto muestra «Todos los proyectos», el avatar y el nombre del proyecto -> No hay encabezado de proyecto en la barra.
- G-23: Cabecera con «Active Stack · Panel local · v0.9.2» -> Solo «Active Stack», sin versión.
- G-24: Títulos grandes con una línea de descripción debajo -> Títulos más chicos; la descripción falta o queda separada.
- G-25: Pestañas dentro de la pantalla como un conjunto agrupado y con un solo estilo -> Pestañas con estilo propio por pantalla.
- G-26: Fondo claro con tarjetas blancas de borde suave -> Se parece, con espaciados y tamaños de título distintos.

##### Por pantalla (Figma -> Hoy)
- G-27 Resumen: Título con ruta, rama y worktrees; botones «Quitar del panel» y «Volver a leer»; tarjetas de Sesiones y Fundación; «Estado en la carpeta» con «Listo/Revisar»; selector de memoria Engram -> Título sin ruta; tarjetas «Repositorio» y «Fundación»; «Estado en la carpeta» como lista de «No disponible»; sin botones de acción; sin tarjeta de Sesiones.
- G-28 Trabajo: Subtítulo de modo equipo; interruptor «Mías/Todas»; tarjeta «¿Quién sos en este proyecto?»; «Mis fichas» con etiqueta SDD/ODD, estado y «Abrir sesión»; «Revisiones que te piden» -> Tarjetas «Mis fichas», «Identidad» y «Revisiones pedidas», con texto de estado vacío. Sin interruptor «Mías/Todas». A veces queda «Consultando trabajo» varios segundos.
- G-29 Fundación: «Ruta y fundación»: fases con casilla, etiqueta Opcional/Obligatoria, ruta del archivo, selector de variante, estado, «Ejecutar fase» y barra de «Fundación completa» -> «Fases» como tabla de dos columnas con «Sin registrar» y una tarjeta «Pedir fase» con dos selectores. Sin etiquetas, variantes, rutas ni casillas.
- G-30 Arneses: «Propios del proyecto» y «Heredados de la máquina», con tarjetas de ícono, etiqueta de tipo y agentes -> Mantiene los dos grupos, pero sin ícono ni etiqueta de tipo, y con un desplegable «Descripción» por tarjeta. No se muestra la versión.
- G-31 Catálogo: Tarjetas con ícono de dos letras, etiqueta de tipo, agentes y descripción; pestañas de filtro -> Es la más parecida. Diferencias menores de tamaño y títulos largos que se cortan.
- G-32 Esta máquina · Agentes: Un título «Esta máquina» con cuatro pestañas; lista de agentes con estado y botones Desinstalar, Reinstalar, Instalar; panel «Instalación» con modo (lite, full, custom) y permisos -> Cada pestaña es un ítem aparte de la barra. «Agentes» es una tabla de estados sin botones; las acciones están en «Operaciones». Pestañas Agentes/Dependencias/Backups distintas de las del Figma.
- G-33 Esta máquina · Actualizaciones: «Active Stack v0.9.2» con «Buscar actualizaciones»; «Registro» con historial; «Verificación» con lista OK/Aviso -> «Active Stack dev» sin versión; «Registro» vacío; «Verificación» solo con un botón y sin lista.
- G-34 Esta máquina · Backups: «Crear backup ahora»; cada backup con nombre, fecha, archivos y botones Renombrar, Borrar, Restaurar -> Una fila con nombre y fecha, sin botones.
- G-35 Esta máquina · Configuración: «Sesiones nuevas» (agente, modelo del coordinador, idioma) y «Modelos por fase» con un selector por fase; «Restablecer» y «Guardar» -> «Sesiones nuevas» con agente y modelo inicial (deshabilitado) y «Guardar preferencias» apagado; «Configuración por fase» solo con un enlace y un texto sobre el idioma.
- G-36 Sesiones: Ver sección 1 -> Una tarjeta «Conversación» con un cuadro de texto y una tarjeta lateral «Sesión». Nada de lo del Figma.

Lo que sí coincide: la estructura general (barra oscura a la izquierda, contenido claro con tarjetas blancas), el Catálogo, la separación «Propios/Heredados» en Arneses y los botones primarios violetas.

Sobran o faltan respecto del Figma:
- G-37: Sobran en la barra «Documentos», «Operaciones» y «Uso», que no tienen frame comparable.
- G-38: Faltan el encabezado de proyecto, la versión del producto y los botones de acción de Esta máquina (instalar, reinstalar, restaurar, crear backup).
- G-39: A 1024 px la barra colapsa sola a íconos; en pantallas anchas no hay forma de contraerla.

#### 4. Propuesta de fichas (según el informe: «Propuesta, no definitiva»)
Los IDs quedan (por asignar) en CHANGES.md. Rama sugerida: uiNN-<descripcion>-UI, PR a main-UI, nunca a main. Gobernanza según el nivel del proyecto: BAJO (autonomía si pasan los tests), MEDIO (checkpoints), ALTO (proponer y esperar revisión). Cada ficha visual respeta la política del sistema de diseño del proyecto (mockup antes de implementar, si la política lo exige) y cierra con build y tests de web/, panel levantado, capturas de escritorio y móvil, sin errores en consola y PR con la evidencia.

Dependencias: ficha 4 depende de la 1. Ficha 5 depende de 1, 2, 3, 4 y 9. Ficha 7 depende de la 6. Fichas 10, 11, 12 y 15 dependen de la 6.

##### Ficha 1. Botones unificados (G-40)
- Gobernanza: BAJO. Depende de: nada.
- Alcance: todos los botones usan el mismo componente, variantes (primario, secundario, peligro, enlace) y estados (hover, foco, deshabilitado, presionado). Reemplazar los `<button>` sueltos de la sección 2 y buscar también `<input type="button|submit">`.
- Aceptación: 1) Ningún botón con estilo del navegador, en ninguna pantalla. 2) Mismas variantes, radios, alturas y estados en toda la interfaz; foco visible. 3) Se conservan aria-pressed y aria-current. 4) Una prueba falla si aparece un `<button>` sin el componente o la clase acordada.

##### Ficha 2. Terminal clara y marco de la sesión de terminal (G-41)
- Gobernanza: BAJO. Depende de: nada.
- Alcance: terminal con tema claro tomado de los tokens, y sesión con marco, encabezado y espaciado acordes al estilo. Archivos: TerminalViewport.tsx, SesionesTerminal.module.css.
- Aceptación: 1) El tema lee las variables --as-color-*; sin colores fijos. 2) Los 16 colores ANSI cumplen contraste AA sobre fondo claro; cursor y selección legibles. 3) Programas con colores (por ejemplo claude, git diff) se leen bien. 4) Sin pantalla negra al abrir la sesión.

##### Ficha 3. Ciclo de vida de las sesiones (G-42)
- Gobernanza: MEDIO. Depende de: nada.
- Alcance: poder cerrar sesiones, que el cierre no rompa a las demás y que volver a una no recargue todo. Hay que **reproducir** el rótulo «Sesión anterior» y la recarga antes de corregir.
- Aceptación: 1) Cada pestaña de sesión tiene una X que la cierra. 2) Al cerrar una sesión, la siguiente sigue siendo cerrable y su rótulo es correcto. 3) Al volver a una sesión en modo terminal no se redibuja de arriba hacia abajo. 4) Prueba que abre tres sesiones, cierra la del medio y verifica el estado de las otras dos.

##### Ficha 4. Chat de sesión: recuadros acordes y contenidos (G-43)
- Gobernanza: BAJO. Depende de: ficha 1.
- Alcance: recuadros del estilo de la interfaz, contenido que no se sale, recuadros ampliables cuyo contenido se agranda sin desbordar, entrada de alto fijo. Archivos: agents/claude/ChatClaude.tsx y CSS, SesionesTerminal.module.css.
- Aceptación: 1) Con mensajes largos, código y diffs, nada se sale del recuadro (390 px y 1440 px). 2) Al ampliar el recuadro, el contenido se adapta. 3) La entrada tiene alto fijo, no expansible. 4) Burbujas y bloques con el estilo del Figma.

##### Ficha 5. Pantalla de Sesiones según el Figma (G-44)
- Gobernanza: MEDIO. Depende de: fichas 1, 2, 3, 4 y 9.
- Alcance: pestañas por sesión, barra de ruta y rama, panel «Esperan tu autorización» y caja de entrada con selectores de agente, modelo y esfuerzo.
- Aceptación: 1) Pestañas por sesión con unidad de trabajo, agente y estado. 2) Barra de ruta y rama siempre visible. 3) Panel de autorizaciones con «Revisar diff» y «Aprobar». 4) Selectores conectados a datos reales; los datos de ejemplo del Figma no se muestran como reales. 5) Capturas lado a lado con el frame elegido.
- (TBD): frame a seguir, «Proyecto · Sesiones» (barra completa) o «Sesiones v2» (barra de íconos y panel «Acción»).

##### Ficha 6. Barras laterales global y de proyecto, y contexto del proyecto (G-45)
- Gobernanza: MEDIO. Depende de: nada.
- Alcance: barra global siempre visible; barra de proyecto solo con proyecto elegido; en pantallas de proyecto, nombre y ruta siempre visibles; en las generales y de configuración, no. Archivo: shell/Distribucion.tsx y rutas.
- Aceptación: 1) Sin proyecto elegido no aparece la barra de proyecto. 2) Con proyecto elegido, cada pestaña de proyecto muestra nombre y ruta de la carpeta. 3) Las pantallas generales y de configuración no muestran proyecto ni ruta. 4) La barra de proyecto lleva «Todos los proyectos» y el avatar con el nombre. 5) Cada pantalla de proyecto aclara a qué proyecto y carpeta pertenece. 6) La cabecera muestra la versión del producto.
- (TBD): destino de «Documentos», «Operaciones» y «Uso».

##### Ficha 7. Barra lateral contraíble a íconos (G-46)
- Gobernanza: BAJO. Depende de: ficha 6.
- Alcance: botón para contraer la barra a íconos en cualquier ancho, con los ítems principales y las opciones desplegables al hacer clic.
- Aceptación: 1) Se contrae y expande con un botón; la preferencia se recuerda. 2) Contraída muestra íconos con nombre accesible y tooltip. 3) Los grupos se expanden al hacer clic y se cierran con el teclado.

##### Ficha 8. Carpetas: sin límite del usuario y explorador nativo (G-47)
- Gobernanza: ALTO (servidor local y sistema de archivos). Depende de: nada; requiere revisión de seguridad.
- Alcance: poder elegir una carpeta fuera del usuario y usar el explorador nativo del sistema.
- Aceptación: 1) Se puede elegir una carpeta en cualquier unidad o ruta. 2) Windows abre su selector nativo; macOS y Linux, el suyo, con alternativa si no hay. 3) El servidor sigue escuchando solo en 127.0.0.1, valida Origin y Host, y no expone rutas arbitrarias a otros orígenes. 4) Una ruta inválida o sin permiso devuelve un error claro.
- (TBD): mecanismo para abrir el selector nativo desde el servidor local.

##### Ficha 9. Modo de trabajo fuera del formulario (G-48)
- Gobernanza: MEDIO. Depende de: definición del flujo con Active Delivery.
- Alcance: quitar «Modo de trabajo» del formulario de nueva sesión; el modo (SDD/ODD) pasa a ser etiqueta de la unidad de trabajo.
- Aceptación: 1) El formulario de nueva sesión no tiene el desplegable. 2) La etiqueta SDD/ODD aparece en la ficha de trabajo y en la pestaña de sesión. 3) Una sesión sin unidad de trabajo no muestra un modo inventado.
- (TBD): cómo se elige el modo dentro del flujo.

##### Ficha 10. «Esta máquina» como en el Figma (G-49)
- Gobernanza: MEDIO para instalar, desinstalar, reinstalar, restaurar y borrar backups (tocan la config de los agentes; backup previo obligatorio); BAJO para el resto. Depende de: ficha 6.
- Alcance: un único ítem «Esta máquina» con cuatro pestañas (Agentes, Actualizaciones, Backups, Configuración) y sus acciones.
- Aceptación: 1) Pestañas únicas con el mismo estilo; sin enlace «Operaciones» suelto. 2) Agentes con Instalar, Desinstalar y Reinstalar, y panel de instalación con modo (lite, full, custom) y permisos. 3) Actualizaciones con versión, registro de operaciones y lista OK/Aviso en Verificación. 4) Backups con «Crear backup ahora», Renombrar, Borrar y Restaurar; las acciones destructivas piden confirmación. 5) Configuración con las dos tarjetas del Figma, Restablecer y Guardar.

##### Ficha 11. Fundación según el Figma (G-50)
- Gobernanza: MEDIO. Depende de: ficha 6.
- Alcance: «Ruta y fundación» con fases (casilla, etiqueta Opcional/Obligatoria, ruta del archivo, variante y estado), «Ejecutar fase» y barra de fundación completa.
- Aceptación: 1) Cada fase muestra etiqueta, variante, estado y ruta real del archivo. 2) «Ejecutar fase» pide confirmación y solo aparece en fases omitidas o diferidas. 3) La pantalla indica a qué proyecto y carpeta pertenece.

##### Ficha 12. Arneses: versión y fidelidad al Figma (G-51)
- Gobernanza: BAJO. Depende de: ficha 6.
- Alcance: mostrar la versión de cada arnés; luego compararla con la última y marcar en rojo los desactualizados. Tarjetas con ícono, etiqueta de tipo y agentes.
- Aceptación: 1) Paso 1: cada arnés muestra su versión instalada. 2) Paso 2: se compara con la última y los desactualizados se marcan en rojo, con texto además del color. 3) Si no se puede consultar la última versión, se dice, sin inventarla. 4) Dentro del proyecto se ven los arneses propios y los heredados, rotulados.
- (TBD): fuente de la «última versión».

##### Ficha 13. Codex: elegir modelo (G-52)
- Gobernanza: MEDIO. Depende de: nada.
- Alcance: corregir la configuración para poder elegir modelo desde el lado de Codex.
- Aceptación: 1) El selector lista los modelos reales de Codex y guarda la elección. 2) Si no hay modelos disponibles, se explica por qué.

##### Ficha 14. Uso de la suscripción (G-53)
- Gobernanza: ALTO si se usan hooks (se escribe en ~/.claude/settings.json, config del usuario). Depende de: nada.
- Alcance: endpoint /api/usage con el consumo de la suscripción (ventana de 5 horas y semanal).
- Opciones: AgentAPI: correr `agentapi server -- claude`, enviar /usage y capturar los porcentajes. Hooks de Claude Code: un hook Stop que escribe el gasto y los tokens en un usage.json que el panel lee.
- Aceptación: 1) Con datos, porcentajes y fecha de renovación; sin datos, «No disponible», sin inventar. 2) Si se escribe un hook: backup previo, marcadores idempotentes y sin leer ni guardar credenciales. 3) Prueba de que reinstalar no duplica el hook.
- (TBD): elegir una opción. Los hooks son más simples pero tocan la config del usuario.

##### Ficha 15. Resumen y Trabajo según el Figma (G-54)
- Gobernanza: BAJO. Depende de: ficha 6.
- Alcance: acercar Resumen y Trabajo a sus frames.
- Aceptación: 1) Resumen con ruta, rama y worktrees; «Quitar del panel» y «Volver a leer»; tarjeta de Sesiones; «Estado en la carpeta» con Listo/Revisar. 2) Trabajo con interruptor «Mías/Todas», confirmación de identidad y fichas con etiqueta SDD/ODD y «Abrir sesión». 3) Sin el aviso «MVP navegable · datos de ejemplo», que es propio del Figma.

#### 5. Orden sugerido y decisiones pendientes
Orden:
1. Primera tanda (independientes): fichas 1, 2, 3 y 13.
2. Segunda: fichas 4 y 6.
3. Tercera: fichas 7, 10, 11, 12 y 15, en cualquier orden.
4. Cuarta: ficha 9 y luego la 5.
5. Aparte, con revisión de seguridad: fichas 8 y 14.

Decisiones pendientes que bloquean fichas:
- G-55: Frame de Sesiones a seguir (barra completa o v2 con íconos) -> ficha 5.
- G-56: Cómo se elige el modo SDD/ODD en el flujo de Active Delivery -> ficha 9.
- G-57: Destino de «Documentos», «Operaciones» y «Uso» -> ficha 6.
- G-58: Mecanismo del selector nativo de carpetas -> ficha 8.
- G-59: Opción para el uso de la suscripción (AgentAPI o hooks) -> ficha 14.
- G-60: Fuente de la «última versión» de cada arnés -> ficha 12.

Dudas abiertas:
- G-61: En la lista original de «Arneses» quedó un ítem vacío. ¿Falta algo?
- G-62: ¿Existe la PWA que se menciona en el bloque de uso, o es una idea futura? Cambia dónde se muestra el dato.

#### 6. Qué se verificó y qué no (según el informe)
- Verificado: contenido y estructura de las pantallas del Figma (nombres, barras laterales y capturas); el panel main-UI levantado en local, con sus 14 rutas cargando sin errores de consola; la comparación visual de Resumen, Trabajo, Fundación, Arneses, Catálogo, Agentes, Actualizaciones, Backups, Configuración y Sesiones, cada una capturada a 1440×900; el código de la terminal y de los botones.
- No verificado: las pantallas de Proyectos y Agregar proyecto, «Proyecto nuevo v2», Documentos, Operaciones y Uso. Los puntos que provienen de observaciones del equipo y no se reprodujeron: la pantalla negra de la terminal, la recarga al volver a la sesión, el «Sesión anterior» y que el chat se salga del recuadro.
- Límite: los datos de las pantallas de proyecto estaban vacíos porque el proyecto de prueba no tiene fundación ni modo equipo. Esas diferencias se señalaron solo como estructura.

#### Lo que no pude leer
- El conector devolvió solo texto: no hay imágenes embebidas ni capturas en el contenido (no se vio ninguna referencia a imágenes).
- No se devolvió ningún comentario del documento (includeComments=true); no se puede distinguir entre "sin comentarios" y "no soportado/no devuelto".
- Los enlaces (repo y Figma) no se abrieron; el Figma requiere autorización (plugin:figma sin autenticar).
- Numeración G-xx asignada por mí: G-01..G-20 problemas de la sección 2; G-21..G-39 comparación de la sección 3; G-40..G-54 fichas 1..15 (G-40 = ficha 1, etc.); G-55..G-60 decisiones; G-61..G-62 dudas.


---

## Anexo D. Informe de Giuliano (Discrepancias GUI vs Figma)

### Informe de Giuliano: Discrepancias GUI vs Figma + bugs de estado

Fuente: archivo HTML local exportado del artefacto (texto extraído; las 11 imágenes incrustadas no se transcribieron). Commit auditado: main-UI @ 50998b6.

Discrepancias GUI vs Figma

Discrepancias GUI vs Figma + bugs de estado

main-UI @ 50998b6 · Figma "Interfaz Active Stack" · seccion "Fusion - Active Stack UI"

Indice

 0. Bug: contexto de proyecto fantasma/obsoleto en la barra lateral -- el que pediste revisar

 0b. Inconsistencia: solo 2 de 6 pantallas de proyecto muestran que proyecto es

 1. Pantalla Proyectos -- brecha de contenido

 2. Pantalla Sesiones . SDD (chat) -- brecha funcional

 3. Pantalla Sesiones (terminal) -- tampoco coincide

 4. Bug: CSP bloquea xterm.js

 5. Inconsistencia en los estados vacios por proyecto

 6. Bug menor: favicon 401 - 404

 Contexto del roadmap

 0. Bug: la barra lateral muestra pestanas de un proyecto sin que haya uno seleccionado bug confirmado

 Esto es justo lo que senalaste. Reproducido en dos variantes:

 a) Recien abierta la app, sin haber entrado nunca a un proyecto

 [imagen]Estas en "Proyectos" (la lista global). La seccion "PROYECTO" ya muestra Resumen / Trabajo / Sesiones / Fundacion / Arneses / Documentos como si hubiera un proyecto activo.
 [imagen]Si entras a una de esas pestanas sin haber elegido proyecto, cada pantalla improvisa su propio estado vacio.

 El Figma si separa dos barras laterales distintas: una global ("Barra lateral global / Proyectos", nodo 57:764, con solo Proyectos/Catalogo/Esta maquina) y otra de proyecto ("Barra lateral de proyecto / Sesiones", nodo 57:706, con las seis pestanas). La implementacion colapso esto en una sola barra que siempre muestra las seis pestanas de proyecto, elegido o no.

 b) Despues de haber visitado un proyecto y volver a la lista

 [imagen]Volviste a "Proyectos" (resaltado correctamente como la pantalla activa)...
 ...pero si navegas directo a #/sesiones (sin volver a clickear el proyecto), la pantalla muestra las sesiones de gui20-disposable-project tal cual, sin volver a pedir seleccion ni avisar de que proyecto son.

 Verificado programaticamente: seleccione el proyecto, fui a Sesiones, volvi a "Proyectos" (sin deseleccionar nada visible), navegue directo a #/sesiones por URL, y la pantalla devuelve el mismo contenido de gui20-disposable-project ("Claude Code . 1/2/3", la carpeta, el historial), igual que si lo hubiera elegido recien. El estado de "proyecto actual" queda pegado en memoria/URL y la barra lateral nunca refleja si en verdad hay uno activo.

 0b. Inconsistencia: solo 2 de 6 pantallas de proyecto dicen de que proyecto se trata bug confirmado

 [imagen]Resumen y Arneses si muestran el nombre del proyecto como titulo (aca: "gui20-disposable-project").
 [imagen]Sesiones no lo muestra en ningun lado del encabezado -- el unico rastro es la ruta de carpeta, enterrada dentro del panel de terminal.

 Pantalla | Muestra el nombre del proyecto? | 

 Resumen | Si -- como titulo principal | 

 Arneses | Si -- como titulo principal | 

 Trabajo | No -- titulo generico "Trabajo" | 

 Sesiones | No -- solo aparece la ruta de carpeta, dentro del panel de terminal | 

 Fundacion | No -- titulo generico "Fundacion" | 

 Documentos | No -- titulo generico "Documentos" | 

 Combinado con el bug anterior (0a), el resultado es que en 4 de las 6 pantallas podes estar mirando datos de un proyecto arbitrario sin ninguna pista visual de cual es.

 1. Pantalla Proyectos brecha de contenido

 [imagen]Figma -- dashboard con metricas, filtros, tarjetas y panel "Te necesitan"
 [imagen]Implementacion real -- lista plana de links, sin metricas ni panel

 Faltan los 4 tiles de metricas (Proyectos / Sesiones abiertas / Te necesitan / Agentes instalados).

 Falta el buscador y los filtros (Todos / Te necesitan / Equipo).

 Las tarjetas de proyecto no muestran badges de gobernancia, rama ni sesiones activas por agente.

 Falta el panel lateral "Te necesitan" con acciones directas (revisar diff, confirmar identidad, revisar PR).

 2. Pantalla Sesiones . SDD (modo Chat) brecha funcional

 [imagen]Figma -- chat con diff inline, aprobacion y panel SDD completo
 [imagen]Implementacion real -- chat sin herramientas de escritura, sin panel SDD

 No hay bloques de diff ni botones "Aprobar escritura" / "Pedir cambios": el texto dice literalmente Chat sin herramientas de escritura. La edicion dirigida requiere verificacion con esta CLI.

 Falta por completo el panel derecho de Figma: "Esperan tu autorizacion", "Unidad de trabajo", "OpenSpec", "Orquestador SDD" (acciones explore/propose/apply/verify/archive), "Modelos por fase" y "Evidencia para cerrar".

 3. Pantalla Sesiones (modo Terminal) modo alternativo, tampoco coincide

 [imagen]Figma -- mismo mockup de referencia (chat)
 [imagen]Implementacion real -- terminal embebida, paneles minimos

 El modo por defecto al abrir una sesion es una terminal embebida (xterm.js), una experiencia completamente distinta a la de chat que muestra el mockup de referencia.

 El panel derecho solo tiene "Guardado de la sesion" y "Accion" (modo de trabajo + placeholder de OpenSpec) -- ninguno de los paneles ricos del mockup SDD.

 4. Bug funcional: CSP bloquea xterm.js bug confirmado

 Al abrir cualquier sesion en modo Terminal, la consola del navegador muestra entre 20 y 37 errores identicos (se repite en cada sesion nueva):

 Applying inline style violates the following Content Security Policy directive 'default-src 'self''...
blocked. @ .../assets/xterm-BMsy1fDS.js

 La politica CSP del panel (default-src 'self', sin style-src ni nonce) bloquea los estilos inline que xterm.js inyecta para el cursor y el tamano de celda. No es una discrepancia de Figma, pero degrada el terminal y conviene corregirlo.

 5. Inconsistencia en los estados vacios por proyecto nit

 Cuando no hay proyecto seleccionado, cada una de las seis pantallas de proyecto improvisa su propio mensaje y su propio call-to-action, sin un componente compartido:

 Pantalla | Texto del enlace de vuelta | 

 Resumen | "Ver proyectos" | 

 Trabajo | "Ver proyectos" | 

 Sesiones | "Ver proyectos" | 

 Arneses | "Ver proyectos" | 

 Fundacion | "Ir a Proyectos" (mayuscula distinta) | 

 Documentos | "Ir a Proyectos" (mayuscula distinta, ademas con saltos de linea extra alrededor del mensaje) | 

 Son seis implementaciones separadas del mismo estado vacio en lugar de un unico componente reutilizado -- fuente probable de mas inconsistencias futuras.

 6. Bug menor: el favicon responde 401 y despues 404 nit

 En cada carga nueva de la app aparecen, en este orden:

 [ERROR] Failed to load resource: the server responded with a status of 401 (Unauthorized) @ /favicon.ico
[ERROR] Failed to load resource: the server responded with a status of 404 (Not Found) @ /favicon.ico

 El navegador pide el favicon dos veces y el servidor responde distinto cada vez: primero lo bloquea por falta de autenticacion (como si fuera una ruta protegida de la API) y la segunda vez directamente no lo encuentra. Senala que el middleware de auth se aplica a una ruta estatica que no deberia necesitarlo.

 Contexto

 CHANGES.md marca GUI-12/13/15/21 como "pendiente", pero esas ramas (ui15...ui27) ya estan mergeadas en main-UI segun git log. El roadmap no esta reconciliado con el estado real: probablemente estas fichas se dieron por cerradas sin terminar de portar el alcance visual completo del mockup aprobado, y sin las dos variantes de barra lateral (global vs. proyecto) que separa el Figma.

---

## Anexo E. Informe de Emiliano (Prueba de la interfaz contra el Figma)

### Informe de Emiliano: Prueba de la interfaz Active Stack contra el Figma

Fuente: archivo HTML local exportado del artefacto (texto extraído; las 20 imágenes incrustadas no se transcribieron). Commit auditado: main-UI @ 50998b6. Prueba en Windows 11.

Prueba de la interfaz Active Stack

 Contenido

 Resumen

 El mensaje de la consola

 Hallazgos por prioridad

 Prueba botón por botón

 Figma contra la interfaz

 Documento MEJORAS

 Por qué no salió como el Figma

 Mejoras propuestas y probadas

 Qué arreglar primero

 Qué no se probó

 main-UI · 50998b6 · prueba del 2 de diciembre de 2026 · Windows 11
 Prueba de la interfaz Active Stack contra el Figma

 Se probaron todas las pantallas y botones del panel con datos reales de esta máquina. Se compararon con el archivo de Figma «Interfaz Active Stack» y con el documento «MEJORAS». Cada hallazgo indica dónde está la causa en el código.

 Resumen

 17pantallas y vistas recorridas

 4bloqueantes

 12importantes

 17 de 23cambios archivados con «Visual verify: differences»

 Funcionalmente, el panel responde: todas las pantallas cargan, el servidor contesta bien todos los pedidos y las 134 pruebas de la web pasan. El problema es otro: la interfaz se parece poco al Figma, y la terminal, que es el centro del trabajo con agentes, se ve rota.

 La causa principal de la terminal es la política de seguridad del servidor (CSP): bloquea los estilos que necesita la librería de terminal. Por eso la consola del navegador muestra unos 190 errores y la terminal sale negra, con las líneas encimadas. La diferencia con el Figma tiene otra causa: los mockups HTML de cada ficha reemplazaron al Figma como referencia, y 17 de los 23 cambios se archivaron aunque la verificación visual había encontrado diferencias.

 Qué significa el mensaje que te abrió

 Dirección del panel: http://127.0.0.1:7420/#code=msoTi3AX…
La dirección sirve una sola vez y vence en 2 minutos. Para apagarlo, Ctrl+C.
Se canjeó el código de acceso al panel.

 Es lo que muestra la ventana del panel al arrancar. No es un error. Línea por línea:

 Dirección del panel: el comando abre un servidor que solo atiende a tu propia máquina (127.0.0.1), en el puerto 7420. Lo que va después de #code= es una contraseña de un solo uso.

 Sirve una sola vez y vence en 2 minutos: si nadie la usa en 2 minutos, deja de valer. Si alguien la vuelve a usar, el panel corta el acceso como medida de seguridad (internal/gui/server/access.go:15).

 Se canjeó el código: tu navegador ya entró. Desde ese momento la pestaña queda autorizada con una cookie y una clave guardada en esa pestaña (sessionStorage). Si abrís 127.0.0.1:7420 en otra pestaña, no tenés acceso. Para entrar de nuevo hay que reiniciar el panel.

 Efecto secundario de cómo se arrancó

 El panel lo arranqué desde Claude Code, así que heredó sus variables de entorno. Por eso el Claude que se abre adentro avisa Transcript saving is off — inherited CLAUDE_CODE_CHILD_SESSION marker y no guarda el historial. Para usarlo en serio, arrancalo desde tu propia terminal: go run ./cmd/active-stack gui. A la hora de cerrar este informe el panel del puerto 7420 estaba apagado.

 Hallazgos por prioridad

 Bloqueante: impide usar la función principal. Importante: funciona, pero distinto de lo diseñado o con errores visibles. Menor: detalle.

 BloqueanteB1La terminal se ve negra, con líneas encimadas y sin colores

 DóndeSesiones, modo Terminal, a 1440×900.
 Qué se veUn cuadro negro de unos 170 px de alto. Al abrir Claude, el logo y las líneas se pisan, los caracteres se desalinean y la última línea queda cortada. La consola del navegador acumuló 191 errores del tipo Applying inline style violates the following Content Security Policy directive 'default-src 'self'', todos desde xterm.js.
 Causainternal/gui/server/controls.go:12 define default-src 'self' sin una regla style-src, y eso bloquea los estilos que xterm inyecta para medir filas y colores. Además, web/src/screens/TerminalViewport.tsx:75 crea la terminal sin theme (por eso es negra) y con fontFamily: "var(--as-font-mono)", que xterm no resuelve al medir caracteres.
 ReproducirProyecto → Sesiones → Nueva sesión → Claude Code · Terminal → Abrir sesión.

 [imagen]Actual. Claude Code dentro del panel.
 [imagen]Actual. Sesión anterior: cuadro negro vacío.

 BloqueanteB2Las sesiones anteriores no se pueden cerrar

 Qué pasaAl cerrar una sesión, la selección salta a la primera pestaña. Si esa pestaña es de una ejecución anterior del panel, solo dice «Sesión anterior» y no tiene botón para cerrarla. En test-interfaz quedaron 4 pestañas así («Claude Code · 1» a «· 4») que no hay forma de sacar. Las pestañas tampoco tienen una X.
 Causaweb/src/screens/SesionesTerminal.tsx:202 muestra «Cerrar terminal» solo si la sesión no está archivada (!sesion.archived), y no hay otra forma de borrar una sesión archivada. En la línea 143, después de cerrar, se selecciona siguientes[0], que puede ser una archivada.

 BloqueanteB3El modo chat no permite editar archivos y queda lejos del diseño

 Qué pasaEl chat de Claude abre con el aviso «Chat sin herramientas de escritura. La edición dirigida requiere verificación con esta CLI». Muestra un cuadro de mensaje que se puede agrandar (resize: both) y dos botones. Mientras el chat está abierto, la pestaña marcada como activa es «Claude Code · 1», que es otra sesión, y «Nueva sesión» queda deshabilitado.
 FigmaUna conversación con burbujas; el panel «Acción / Detalles» con el pedido de permiso, «Revisar diff» y «Aprobar»; el progreso del change; tiempo, costo y tokens; y abajo los selectores de agente, modelo y esfuerzo.
 CausaLa edición está apagada por defecto. Solo se activa si el panel arranca con la variable ACTIVE_STACK_CLAUDE_VERIFY_PERMISSIONS=1 (internal/gui/session/chat.go:53). Sin ella, Claude corre con --permission-mode plan --tools "". Probado: con la variable activada, el aviso desaparece y el chat queda habilitado para pedir aprobación de Edit y Write. El diseño del Figma, además, no se tradujo a la pantalla (ver la sección de causas).

 [imagen]Figma. Sesión SDD con aprobación.
 [imagen]Actual. Chat de Claude Code.

 BloqueanteB4El chat con Codex y con OpenCode no arranca

 Qué pasaCon cualquiera de los dos, «Abrir sesión» en modo Chat termina en «El agente no pudo continuar el chat. Podés abrir la terminal».
 Causa (Codex)internal/gui/drivers/codex/driver.go:21 exige que codex --version sea exactamente codex-cli 0.171.0-alpha.13.2, una versión alfa. Esta máquina tiene la 0.167.1, así que el driver se da por no disponible (línea 52). Por lo mismo fallan el cupo (M4) y cualquier lista de modelos de Codex.
 Causa (OpenCode)Probable: internal/gui/drivers/acp/acp.go:281 solo acepta agentes cuya versión empiece con 2, y OpenCode está en 1.18.34. Falta confirmarlo con el registro del intercambio ACP (TBD).
 Por qué no se vioLa verificación de esos cambios se hizo con la versión exacta instalada en la máquina de quien los implementó. Cualquier otra versión, más vieja o más nueva, queda afuera.

 [imagen]Actual. Chat con Codex.

 ImportanteM1La barra lateral no sabe en qué proyecto estás

 Qué pasaLos tres grupos (Interfaz, Proyecto, Esta máquina) se ven siempre, con 15 entradas fijas. No aparece el nombre del proyecto abierto, y ninguna pantalla dice a qué proyecto y carpeta pertenece (Fundación, por ejemplo).
 FigmaFuera de un proyecto, la barra tiene tres entradas: Proyectos, Catálogo y Esta máquina. Dentro de uno, cambia: «Todos los proyectos», el nombre y la rama del proyecto, y solo sus secciones. En Sesiones es una barra angosta de íconos.
 CausaLa tabla de rutas de GUI-04 (web/src/shell/rutas.ts) armó una navegación global y fija, con marcadores que cada ficha reemplazó por su pantalla. Ninguna ficha tuvo a cargo la barra que cambia según el proyecto.

 ImportanteM2Proyectos es una lista simple

 Qué pasaMuestra el título, dos enlaces de texto («Agregar proyecto», «Empezar por un problema») y los nombres con su ruta.
 FigmaContadores (proyectos, sesiones abiertas, «Te necesitan», agentes instalados), tarjetas por proyecto con insignias (Equipo, Fundación completa), buscador, filtros Todos / Te necesitan / Equipo, la bandeja «Te necesitan» y el botón «+ Proyecto nuevo».

 [imagen]Figma. Proyectos.
 [imagen]Actual. Proyectos.

 ImportanteM3No se puede elegir modelo para Codex ni OpenCode

 Qué pasaEn Configuración, al elegir Codex u OpenCode, el «Modelo inicial» queda deshabilitado y solo ofrece «Predeterminado del agente». Para Claude ofrece haiku, sonnet y opus.
 Causainternal/gui/preferences/preferences.go:46: Models() devuelve la lista solo cuando el agente es claude; para el resto devuelve una lista vacía. Probado: codex app-server responde a model/list con 3 modelos (gpt-6-luna, el predeterminado; gpt-5.6-terra y gpt-5.6-luna) y sus niveles de esfuerzo. El dato está disponible; falta usarlo.

 ImportanteM4Uso no muestra el cupo de ningún agente

 Qué pasaTokens, cupo y costo dicen «No disponible». El selector solo ofrece Codex. «Consultar cupo» devuelve {"primary":null,"secondary":null}.
 Figma (nodo 13-19)Un widget «Usage» con Claude 58 % (3 d 5 h), Codex 3 % (14 d 1 h), vista Detallada o Compacta, y una barra fija «Usado» al pie de la barra lateral. Es la referencia de Orca anotada como «Visualización de uso por modelos de IA».
 CausaClaude no se consulta por diseño: la propuesta dice que el cupo no se muestra sin autorización. En Codex el dato existe: consultado directamente, account/rateLimits/read devolvió usedPercent: 3, una ventana de 30 días y la fecha de renovación, igual que el Figma. El panel nunca lo pide porque el driver descarta a Codex por la versión (B4). El error se traga en internal/gui/session/usage_http.go:53, que responde vacío en lugar de explicar qué pasó.

 [imagen]Figma. Nodo 13-19, «Uso».
 [imagen]Actual. Uso.

 ImportanteM5Al volver a una sesión se repinta todo desde arriba

 Causaweb/src/screens/TerminalViewport.tsx:30 arranca con offset = 0 cada vez que se monta la vista. Al cambiar de pestaña y volver, se pide y se vuelve a escribir toda la salida desde el principio, sondeando cada 120 ms.

 ImportanteM6El selector de carpetas no sale de tu carpeta de usuario

 Qué pasaEl cuadro «Elegir carpeta» arranca en C:\Users\Emiliano y ahí no aparece «Subir un nivel». No se puede elegir D:\ ni otra carpeta fuera del usuario, y no se abre el explorador de Windows.
 CausaEs una decisión de seguridad: internal/gui/providers/projects_http.go:46 abre la carpeta del usuario con os.OpenRoot(home) y confina ahí todas las búsquedas. Una página web no puede abrir el explorador nativo; tendría que abrirlo el servidor (por ejemplo, el diálogo de carpetas de Windows) y es governance ALTO.

 ImportanteM7Fundación muestra menos que el diseño y no dice en qué carpeta trabaja

 Qué pasaHay una lista de fases con su estado y un formulario «Pedir fase» con fase y agente. «Revisar pedido» muestra el comando (por ejemplo /active-orchestrator kb) y «Abrir terminal», que abre una sesión de terminal nueva cada vez. No figuran el proyecto ni la carpeta. El Roadmap no se puede pedir por separado.
 Figma«Ruta y fundación»: casilla por fase, descripción, insignia Obligatoria u Opcional, desplegable de variante, estado y botón «Ejecutar fase», más el aviso final «Fundación completa… Empezar a trabajar».

 [imagen]Figma. Fundación.
 [imagen]Actual. Fundación.

 ImportanteM8Arneses sin versión

 Qué pasaLas 23 tarjetas muestran nombre, descripción y «Descripción» desplegable. No aparece ningún número de versión.
 CausaEl catálogo que entrega el servidor (internal/gui/providers/catalog.go) no trae versión por arnés, y el modelo Harness no tiene ese campo. Las versiones reales viven en el registro de instalación (embebida, SHA clonado o binario externo).

 ImportanteM9Agentes y Backups solo muestran datos; las acciones quedaron en Operaciones

 Qué pasaAgentes es una tabla de lectura. Backups lista los respaldos sin Renombrar, Borrar ni Restaurar. Instalar, reinstalar, desinstalar, cambiar permisos, crear y restaurar respaldo están juntos en Operaciones, con tres desplegables.
 FigmaCada agente trae botones Desinstalar y Reinstalar, con un panel «Instalación» (Lite, Full, Custom y permisos). Cada respaldo trae Renombrar, Borrar y Restaurar, más el botón «Crear backup ahora».
 Dato raroAntigravity aparece como «No instalado» y a la vez «Configurado».

 [imagen]Figma. Agentes.
 [imagen]Actual. Agentes.

 ImportanteM10Resumen y Trabajo sin el contenido del diseño

 ResumenMuestra la rama, los worktrees, la fundación y el estado de la carpeta. Faltan las sesiones del proyecto con «+ Nueva sesión», los botones «Abrir carpeta» y «Ver en GitHub», y el selector de memoria.
 TrabajoSolo dice «Este proyecto no está configurado en modo equipo» y muestra la identidad de GitHub. El Figma tiene «¿Quién sos en este proyecto?» con confirmación, las fichas con su estado y «Abrir sesión», y las revisiones con «Revisar».

 [imagen]Figma. Resumen.
 [imagen]Actual. Resumen.

 ImportanteM11Botones y campos con estilos distintos

 Qué pasaConviven botones del componente común con enlaces que hacen de botón («Cancelar», «Agregar proyecto»). Hay desplegables nativos sin estilo en Sesiones y Uso, y cuadros de texto que se pueden agrandar (Intención y Chat).
 CausaHay 65 usos de <Boton>, pero también 8 <button> sueltos y 17 <select> nativos repartidos en 7 pantallas. No hay un componente de campo común.

 ImportanteM12Las cinco propuestas nuevas del Figma no están

 Qué esEn el Figma hay cinco propuestas numeradas, cada una con su mini-pantalla: 1) «¿Qué querés crear?», empezar por lo que la persona quiere resolver; 2) «Revisá antes de aplicar»; 3) «¿Qué datos va a recibir el agente?»; 4) «Claude está cerca del límite», el aviso de cupo; 5) «Prepará tu asistente», la guía de primer uso.
 EstadoSolo la 1 existe, en parte: «¿Qué querés resolver?» tiene el objetivo, un ejemplo, el nombre y la carpeta, pero no las tarjetas de ejemplo con datos ficticios. Las otras cuatro no están.

 [imagen]Figma. Las cinco propuestas y sus notas.

 Menorm1–m7Detalles

 CelularA 390 px, la barra oscura de arriba ocupa casi 300 px vacíos antes del contenido.
 ÍconoFalta favicon.ico (error 404 en cada carga).
 EsperaAgentes y Operaciones tardan unos 10 s cada vez que se entra, porque vuelven a detectar la máquina.
 VerificarMuestra identificadores técnicos (external:mcp-config:context7:antigravity). Marca «No disponible» en config:sdd-orchestrator:claude y external:mcp-endpoint:context7.
 TextoCon «Usar la carpeta actual», la confirmación igual dice «El worktree y la rama se conservan al cerrar la sesión».
 VersiónMuestra «Active Stack dev» y «No hay una actualización disponible», lo esperable en una compilación local.
 Formulario«Modo de trabajo SDD / ODD» sigue en el formulario de sesión nueva; el documento pide sacarlo.

 Prueba botón por botón

 Pruebas hechas en un panel aparte (puerto 7421) para no cortar el tuyo. Proyectos usados: active-stack y test-interfaz. No se aplicó ningún cambio a la máquina.

 Pantalla | Control | Resultado | Qué pasó | 

 General | 

 Barra lateral | 15 enlaces | Anda | Todas las rutas abren su pantalla. | 

 Encabezado | ES / EN | Anda | Cambia todos los textos sin recargar. | 

 Celular | Menú | Anda | Abre la navegación; ver m1. | 

 Proyectos | 

 Proyectos | Agregar proyecto | Anda | Abre el formulario con tres orígenes. | 

 Agregar | Abrir carpeta existente → Elegir carpeta | Parcial | Navega e inspecciona: detectó Git, OpenSpec y Fundación. No sale de la carpeta del usuario (M6). | 

 Agregar | Agregar al panel | Anda | Respondió 201 y el proyecto aparece en la lista. | 

 Agregar | Crear carpeta nueva / Clonar repositorio | Anda | Cambian el formulario a nombre y carpeta, o URL y destino. No se ejecutaron. | 

 Proyectos | Empezar por un problema | Parcial | Formulario con objetivo, ejemplo, nombre, carpeta y agente. Faltan las tarjetas de ejemplo del Figma (M12). | 

 Proyectos | Clic en un proyecto | Anda | Lo marca como actual y abre Resumen. | 

 Catálogo | Todos, Skill, Config, External, Command, Starters | Anda | 60 arneses: 46 + 4 + 4 + 1 + 5, coincide con el total. | 

 Proyecto | 

 Resumen | Pestañas Resumen / Arneses | Anda | Rama, worktrees, fundación y estado de la carpeta (M10). | 

 Arneses | Descripción (desplegable) | Anda | Separa los propios del proyecto de los heredados. Sin versión (M8). | 

 Trabajo | Pantalla | Parcial | Identidad @cachi001. Sin fichas porque el proyecto no está en modo equipo. | 

 Documentos | Árbol y lector | Anda | Lee Markdown y muestra el avance de tareas (4 de 9). | 

 Fundación | Revisar pedido / Volver | Anda | Arma el comando correcto para cada fase (kb, design). | 

 Fundación | Abrir terminal | No probado | Ejecuta la fase con un agente real; no se corrió. | 

 Sesiones | Nueva sesión → Revisar y continuar → Abrir sesión (Terminal) | Falla | La sesión arranca y Claude responde, pero se ve rota (B1). | 

 Sesiones | Cambiar de pestaña y volver | Parcial | Vuelve a pintar toda la salida (M5). | 

 Sesiones | Cerrar terminal | Parcial | Cierra el proceso y salta a una sesión anterior que no se puede cerrar (B2). | 

 Sesiones | Abrir sesión (Chat) / Cerrar chat | Parcial | Abre y cierra. Sin edición y con la pestaña marcada equivocada (B3). No se mandaron mensajes. | 

 Sesiones | Crear un worktree separado | No probado | Crea una rama y una carpeta en el repo. | 

 Sesiones | Guardar copia del contenido | No probado | Escribe un archivo JSONL en el proyecto. | 

 Esta máquina | 

 Agentes | Pestañas Agentes / Dependencias / Backups | Anda | git, curl, node, npm, go y openspec detectados. Tarda unos 10 s. | 

 Operaciones | Revisar plan (Instalar · Claude Code · Lite) | Anda | Muestra los pasos y 16 destinos sin escribir nada. Se canceló. | 

 Operaciones | Aplicar plan | No probado | Modifica la configuración de la máquina. | 

 Actualizaciones | Buscar actualizaciones | Anda | «No hay una actualización disponible» (versión dev). | 

 Actualizaciones | Verificar | Anda | Unos 60 chequeos; 2 «No disponible» (ver m4). | 

 Configuración | Agente y Modelo inicial | Parcial | Para Codex y OpenCode el modelo queda deshabilitado (M3). | 

 Configuración | Modelos por fase | Anda | 7 fases con haiku, sonnet y opus; aplica solo a Claude. | 

 Uso | Consultar cupo (Codex) | Parcial | Responde 200 con datos vacíos (M4). | 

 Figma contra la interfaz

 El archivo «Interfaz Active Stack» tiene dos zonas. La de la derecha, «Fusión · Active Stack UI», trae las pantallas del producto: barras laterales, pantallas globales, pantallas dentro de un proyecto, sesiones y componentes. La de la izquierda trae referencias de otras apps (Orca, OpenCode) con notas del equipo y las cinco propuestas.

 Lo que piden las notas de la zona de referencias

 Uso: «Visualización de uso por modelos de IA». No está (M4).

 PR / revisión / control: «Ver los PR del repo, revisores, tener más control y estar notificado». En Trabajo solo hay «Revisiones pedidas», y únicamente en modo equipo con origen de GitHub.

 Creación de proyecto: «Ventana para agregar un proyecto y empezar desde una carpeta», como ventana emergente. Hoy es una página completa.

 Agentes: «Selector de ejecución de agentes, para trabajar en chat o terminal». Existe como desplegable en el formulario de sesión.

 Lector Markdown: está (Documentos) y se parece.

 [imagen]Figma. Referencias y notas.
 [imagen]Figma. Sección «Fusión».

 Pantalla | Parecido | Qué falta respecto del Figma | 

 Barra lateral | Bajo | Cambiar según el proyecto, nombre y rama del proyecto, barra de íconos en Sesiones, barra «Usado». | 

 Proyectos | Bajo | Contadores, tarjetas, filtros, buscador, «Te necesitan», botón principal. | 

 Agregar proyecto | Medio | La inspección muestra 3 filas; el Figma, 6 (Git, Fundación, Roadmap, Diseño, Workspace OpenSpec, Reglas de agente) con «Listo» o «Falta». | 

 Catálogo | Alto | Coinciden los filtros y las tarjetas. | 

 Resumen | Medio | Las sesiones del proyecto, los botones de cabecera y la memoria. | 

 Trabajo | Medio | La confirmación de identidad, las acciones por ficha y el filtro Mías / Todas. | 

 Fundación | Bajo | Las casillas, las variantes, «Ejecutar fase» y el aviso de cierre. | 

 Arneses | Alto | Faltan las versiones. | 

 Documentos | Alto | Coinciden el árbol, el lector y el avance de tareas. | 

 Sesiones | Bajo | La conversación, el panel «Acción / Detalles», las aprobaciones con diff, los selectores de agente, modelo y esfuerzo, y las métricas. | 

 Esta máquina | Medio | Las acciones están en Operaciones en vez de en cada fila; falta el panel de instalación. | 

 Uso | Bajo | Los porcentajes por agente, la ventana de renovación y la barra al pie. | 

 Documento MEJORAS, punto por punto

 Cada punto del documento, contrastado con lo que se vio en la prueba y con el código.

 Bloque 1 · Armonía visual y botones

 ConfirmadoBotones con estilos distintos (M11). La terminal sale negra porque no tiene tema y la CSP bloquea sus estilos (B1). Antes de cambiar colores hay que arreglar la CSP: si no, ningún tema se aplica.

 Bloque 2 · Navegación y barra lateral

 ConfirmadoLa barra no es angosta ni de íconos, no se adapta al proyecto y las pantallas no dicen a qué proyecto y carpeta pertenecen (M1).

 Bloque 3 · Carpetas y proyectos

 ConfirmadoNo hay «subir» por encima de la carpeta del usuario: es el límite de os.OpenRoot(home). El explorador nativo tendría que abrirlo el servidor (M6). Cambiarlo toca la seguridad del servidor: governance ALTO.

 Bloque 4 · Ciclo de vida de las sesiones

 ConfirmadoNo hay X para cerrar, y las «Sesión anterior» no se pueden cerrar (B2). Al entrar se recarga todo desde arriba (M5).

 Bloque 5 · Terminal

 ConfirmadoLa pantalla negra y el aspecto «linuxero» tienen la misma causa (B1). Para agrandarla, el cuadro mide unos 170 px; tendría que ocupar el alto disponible.

 Bloque 6 · Chat

 ConfirmadoQueda lejos del Figma, y el cuadro de mensaje se puede agrandar (resize: both) (B3).

 Bloque 7 · Flujo con Active Delivery

 Confirmado«Modo de trabajo SDD / ODD» sigue en el formulario de sesión. Antes de tocarlo hay que decidir cómo se conecta con Active Delivery (TBD).

 Bloque 8 · Agentes, arneses y uso

 ArnesesSin versión: el catálogo no la trae (M8).

 CodexNo se puede elegir modelo: la lista está escrita solo para Claude (M3). Además, el driver exige una versión alfa exacta (B4).

 UsoNinguna de las dos opciones del documento resuelve los porcentajes de Claude: el hook Stop no recibe datos de cupo, y AgentAPI lee la pantalla de /usage como texto. Ver la propuesta P5 (M4).

 Fundación (fuera de los bloques)

 ConfirmadoNo muestra la carpeta. Cada pedido abre una terminal nueva. No se puede revisar el pedido de cada fase después de lanzarlo (M7).

 Por qué no salió como el Figma

 La política del proyecto obliga a hacer mockups (design-system/README.md: Mode: system-and-mockups, revisión 2, aprobada el 1 de diciembre). El proceso se cumplió en lo formal, pero hubo cinco puntos donde se perdió el diseño:

 El mockup de cada ficha reemplazó al Figma.Cada cambio armó su propio HTML (mockups/GUI-NN/index.html) y ese HTML fue el criterio de aceptación. Algunos citan el Figma como «referencia», pero la verificación se hizo contra el mockup, que ya era una versión simplificada.

 Se archivó con diferencias.17 de los 23 cambios de la fase 2 dicen Visual verify: differences y aun así se archivaron. Solo 3 dicen passed, y con diferencias menores (documentos, registro de proyectos y la base de GUI-04).

 Todo se aprobó en un día y por una sola persona.Los 23 cambios se archivaron el 1 de diciembre de 2026. Los mockups de casi todas las fichas figuran aprobados por la misma persona, que además implementó esas fichas. Nadie más miró la parte visual antes del archivo.

 La verificación no se hizo con agentes reales en Windows.Por ejemplo, Sesiones se verificó en macOS con «un programa local en un perfil temporal», no con Claude Code real. Con un programa que imprime poco texto y sin colores, el problema de la CSP con xterm no se nota. Con Claude Code en Windows salta enseguida.

 Nadie tuvo a cargo la estructura de la navegación.La base (GUI-04) dejó una tabla de rutas global con marcadores, y cada ficha solo reemplazó el suyo. La barra que cambia según el proyecto, que el Figma resuelve en la sección «Componentes · barra lateral», no quedó en ninguna ficha. Además, las referencias de Orca, el widget de uso y las cinco propuestas parecen posteriores a las fichas (TBD confirmar las fechas en Figma).

 Mejoras propuestas y probadas

 Cada propuesta se respalda con una prueba real en esta máquina o con la documentación oficial. Las pruebas se hicieron sin cambiar el código del repositorio: en un panel aparte (puerto 7421), arrancado sin las variables heredadas de Claude Code, y modificando la respuesta del servidor desde el navegador cuando hizo falta. Nada de esto está implementado todavía.

 ProbadaP1 · B1, bloques 1 y 5Permitir los estilos de xterm en la CSP y darle tema, fuente y alto

 CambioEn internal/gui/server/controls.go:12, agregar style-src 'self' 'unsafe-inline' a la política. En TerminalViewport.tsx, pasar un theme con los colores del sistema de diseño, un nombre de fuente concreto ("JetBrains Mono", Consolas, monospace) en lugar de la variable CSS, y dar al cuadro el alto disponible.
 Prueba realCon la CSP modificada desde el navegador, los errores pasaron de 191 a 0. Claude Code se ve con sus colores (logo naranja, aviso de permisos en rojo) y las columnas alineadas. Al darle al cuadro calc(100vh - 260px), xterm se reajustó solo y Claude se redibujó ocupando todo el alto.
 DocumentaciónEl código de xterm (DomRenderer.ts) crea elementos <style> con contenido dinámico y pone atributos style en cada celda. No admite nonce, así que con una CSP estricta sin 'unsafe-inline' no tiene forma de funcionar.
 Riesgo'unsafe-inline' solo en estilos, no en scripts, es un riesgo bajo: los scripts siguen limitados a 'self'. Igual es la seguridad del servidor: governance ALTO, hay que proponerlo y esperar revisión.

 [imagen]Prueba. Con la CSP corregida.
 [imagen]Prueba. Con el alto disponible.

 ProbadaP2 · B4, M3, M4Aceptar las versiones de Codex por rango y leer modelos y cupo de app-server

 CambioReemplazar la igualdad exacta de VerifiedVersion por una versión mínima del protocolo, o por comprobar que initialize responde bien. Llenar preferences.Models("codex") con model/list. Hacer que usage_http.go devuelva el motivo cuando falla.
 Prueba realUn script de solo lectura habló con codex app-server 0.167.1. initialize respondió bien. model/list devolvió 3 modelos con sus esfuerzos (low a ultra). account/rateLimits/read devolvió 3 % usado, una ventana de 43.200 minutos y el plan free. La versión que el panel rechaza funciona.
 DocumentaciónSegún la documentación de Codex App Server, el protocolo es JSON-RPC por stdio con initialize e initialized, y el esquema de cada versión se obtiene con codex app-server generate-json-schema. El PR openai/codex #5302 agregó account/rateLimits/read.

 ProbadaP3 · B3Encender la edición del chat de Claude por defecto

 CambioUsar claude.NewPermissionVerification por defecto en internal/gui/session/chat.go:52, o como opción en Configuración, en lugar de depender de una variable de entorno que nadie conoce.
 Prueba realCon ACTIVE_STACK_CLAUDE_VERIFY_PERMISSIONS=1, el chat abrió sin el aviso «Chat sin herramientas de escritura». No se mandaron mensajes, así que el flujo de aprobación con diff queda por probar.

 ProbadaP4 · ArranqueLimpiar las variables de Claude Code al lanzar agentes

 CambioAntes de lanzar cada agente, quitar las variables CLAUDECODE y CLAUDE_CODE_* del entorno, igual que ya se filtran otras en subscriptionEnv().
 Prueba realCon el panel arrancado sin esas variables, Claude dentro de la terminal dejó de mostrar Transcript saving is off — inherited CLAUDE_CODE_CHILD_SESSION marker. Con ellas, el aviso aparece siempre. Es lo que va a pasar cada vez que alguien abra el panel desde una sesión de Claude Code.

 DocumentadaP5 · M4, bloque 8Cupo de Claude: leerlo de la statusline, no del hook Stop

 PropuestaClaude Code le pasa a la statusline un JSON con rate_limits.five_hour.used_percentage y rate_limits.seven_day.used_percentage, cada uno con su resets_at. Un script de statusline, instalado como arnés con backup y markers, puede escribir esos dos números en ~/.active-stack/usage.json, y el panel los lee. Así se obtiene el «58 % · 3 d 5 h» del Figma sin pedir credenciales.
 Por qué no las opciones del documentoEl hook Stop recibe la sesión y la ruta del transcript, no el cupo: sirve para tokens, no para porcentajes. AgentAPI maneja la interfaz de texto de Claude y habría que leer la pantalla de /usage, que cambia de formato entre versiones.
 CuidadoLa documentación aclara que cada ventana puede faltar, y el issue anthropics/claude-code #45133 reporta que el campo desapareció en una versión. El panel tiene que mostrar «sin dato» cuando falta. Toca la configuración del usuario: governance ALTO. No se probó en vivo (TBD).

 Revisada en el códigoP6 · B2, M5, bloque 4Cerrar cualquier sesión y no repintar al volver

 CambioPoner una X en cada pestaña, también en las «Sesión anterior», que borre sus metadatos (~/.active-stack/gui/). Después de cerrar, seleccionar la sesión activa más cercana y no una archivada. Guardar el offset por sesión fuera del componente (por ejemplo, un mapa en el módulo) para retomar desde donde se dejó.
 BaseReproducido en la prueba: el botón se esconde en SesionesTerminal.tsx:202, la selección va a siguientes[0] en la línea 143, y offset = 0 está en TerminalViewport.tsx:30.

 DocumentadaP7 · M6, bloque 3Explorador nativo abierto por el servidor

 PropuestaUn endpoint local que abre el diálogo de carpetas del sistema (en Windows, System.Windows.Forms.FolderBrowserDialog desde PowerShell; en macOS, osascript choose folder) y devuelve la ruta elegida. El confinamiento a la carpeta del usuario pasa a ser «la carpeta que la persona eligió en el diálogo», que es una decisión explícita.
 Por qué no en la páginaUn navegador no entrega rutas absolutas desde <input webkitdirectory> ni desde showDirectoryPicker, y el panel necesita la ruta real para registrar el proyecto.
 EstadoNo se probó para no abrir ventanas en tu escritorio. Cambia el modelo de seguridad del servidor: governance ALTO.

 DiseñoP8 · M1, M2, M7, bloques 2, 6 y 7Una ficha por pantalla, verificada contra el Figma

 PropuestaPrimero la barra lateral que cambia según el proyecto: fuera de un proyecto, tres entradas; dentro, «Todos los proyectos», el nombre y la rama del proyecto, sus secciones, y una barra angosta de íconos en Sesiones. Después Proyectos, Fundación, Sesiones (chat) y Uso. Cada ficha con dos condiciones nuevas: comparar la captura contra el nodo de Figma, no contra un mockup propio, y que la apruebe otra persona.
 Decisiones previasDónde va «Modo de trabajo» dentro de Active Delivery (bloque 7), y si las acciones de agentes y backups vuelven a cada fila como en el Figma o quedan en Operaciones (TBD).

 Qué arreglar primero

 La terminal (P1). Es un cambio chico y ya probado. Desbloquea los bloques 1 y 5. La CSP es governance ALTO: hay que proponer el cambio y esperar revisión.

 Los agentes que hoy no arrancan (P2, P3, P4). Aceptar las versiones de Codex por rango, revisar el control de versión de OpenCode, encender la edición de Claude y limpiar las variables heredadas. Con eso funcionan el chat, los modelos y el cupo de Codex.

 El ciclo de vida de las sesiones (B2, M5). Agregar la X para cerrar y la opción de descartar sesiones anteriores, y guardar el offset para no repintar todo.

 La barra lateral según el proyecto (M1). Es la base de los bloques 2 y 3 y cambia la lectura de todas las pantallas.

 Una ficha de alineación con el Figma por pantalla (Proyectos, Fundación, Sesiones y Uso primero), cada una con verificación contra el Figma y no solo contra el mockup. Que la revise otra persona.

 Decisiones pendientes: elegir la fuente del cupo (AgentAPI o hook), decidir dónde va «Modo de trabajo» y si el servidor puede abrir el explorador nativo.

 Qué no se probó, y por qué

 «Aplicar plan», «Restaurar respaldo», «Crear carpeta nueva» y «Clonar»: escriben en la máquina o en el disco.

 Mandar mensajes a Claude o a Codex, y aprobar o rechazar un cambio: gastan cupo y modifican el proyecto. Sí se abrieron chats con los tres agentes, sin mandar mensajes.

 El cupo de Claude por la statusline (P5) y el explorador nativo (P7): respaldados por documentación, sin prueba en vivo.

 Las sesiones con worktree y «Guardar copia del contenido»: crean ramas y archivos en el repositorio.

 OpenCode y Antigravity en sesión: no se abrieron.

 El Figma se revisó en el navegador porque la conexión de Figma con Claude alcanzó el límite del plan gratuito. Las comparaciones usan capturas del archivo y las que están en docs/gui/img (30 de noviembre).

 Generado el 2 de diciembre de 2026 a partir de main-UI 50998b6. Pruebas de la web: 134 de 134. Capturas del panel a 1440×900 y 390×844. Versiones: Claude Code 2.1.319, Codex CLI 0.167.1, OpenCode 1.18.34.

 Fuentes: xterm.js DomRenderer · Codex App Server · openai/codex #5302 · Claude Code statusline · anthropics/claude-code #45133