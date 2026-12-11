# Arquitectura y calidad de la interfaz (Sesiones y arneses)

> **Estado:** aprobado por el responsable (2026-12-04). Las reglas de las secciones 1 a 7 aplican a todo módulo nuevo de Sesiones. La sección 8 se aplicó como **Revisión 4** del sistema de diseño (controles de 28 px, chat sin cajas, botones sin movimiento); el aviso «Qué datos recibe el agente» se mantiene visible por su función de transparencia y solo se compactó. Lo que no está decidido lleva `(TBD)`.
>
> Antes de implementar un módulo (M6 en adelante) se lee este documento. Si algo del módulo lo contradice, se corrige el documento primero, no el módulo a escondidas.

## 1. Por qué existe

Active Stack es un conjunto de **arneses independientes** (`internal/catalog/harnesses.yaml`): cada uno sabe cómo se instala, de qué depende (`DependsOn`) y en qué agentes aplica (`Agents`; vacío = todos, ver `Harness.SupportsAgent`). La interfaz tiene que reflejar esa forma. Si Sesiones crece como una pantalla que conoce a todos, cada arnés nuevo obliga a editarla y se rompe lo que ya andaba. Eso es lo que hay que evitar.

## 2. Núcleo y arneses

| | Núcleo de la sesión | Módulo de arnés |
|---|---|---|
| Qué es | Lo que hace que una sesión exista: la conversación o la terminal, la franja de contexto y el panel de información de la sesión. | Una capacidad con vida propia: fundación, memoria (Engram), una skill ejecutada, etc. |
| Quién lo conoce | `SesionesTerminal` | Solo el registro (sección 4) |
| Se puede ocultar | No (perdería su estado) | Sí |
| Cuántos hay | Fijos | Los que apliquen a ese proyecto, esa sesión y ese agente |

## 3. Contrato de un módulo de arnés

Cada arnés vive en su carpeta `web/src/arneses/<id>/` y expone un único manifiesto:

```ts
interface ModuloArnes {
  id: string;               // el mismo id del catálogo: «engram», «design-system»...
  ambito: "proyecto" | "sesion";
  titulo: ClaveTexto;       // texto propio del módulo
  celda: { w: number; h: number; minW: number; minH: number };
  Panel: ComponentType<ContextoModulo>;   // carga diferida (lazy)
}
interface ContextoModulo { proyecto: Proyecto; sesion?: Sesion }
```

Reglas del módulo:

1. **Datos propios.** El módulo pide sus datos por su cuenta. Nunca los recibe de `SesionesTerminal` ni los pide otro módulo.
2. **Sin dato, sin bloque.** Un módulo declara si tiene qué mostrar. Si no hay fuente real (por ejemplo, lo ejecutado dentro de una sesión mientras no exista el registro), **no aparece**; no se dibuja un bloque vacío con «Sin dato». Qué arneses podrían mostrarse y no se muestran se ofrece en un menú «Agregar bloque» (TBD).
3. **No conoce nombres de agente.** Si un arnés no aplica a un agente, lo decide el catálogo (`Agents`/`SupportsAgent`), que llega por la API. Ninguna pantalla escribe «claude» o «codex» a mano.
4. **Falla aislada.** Cada módulo va dentro de un límite de error y de carga: si uno falla o tarda, los demás y el núcleo siguen andando.
5. **Textos propios.** Sus claves de i18n llevan el prefijo del módulo (`arneses.<id>.*`).
6. **Pruebas propias.** Un módulo se prueba solo, con datos simulados.

## 4. Registro y anfitrión

- `web/src/arneses/registro.ts` es una lista de manifiestos. **Agregar un arnés = agregar su carpeta y una línea en el registro.** No se edita `SesionesTerminal`.
- El anfitrión de la sesión recibe `{ proyecto, sesion?, agente }`, arma los bloques así y los pasa a `GrillaBloques`:
  1. los del núcleo;
  2. cada módulo del registro cuyo `ambito` encaje, que esté instalado en el proyecto y cuyo catálogo admita a ese agente.
- **Un bloque por arnés y por agente:** un arnés que el agente no admite no genera bloque. La disposición se guarda por proyecto **y por agente**, porque los bloques disponibles difieren.
- Un arnés de **ámbito sesión** puede tener varias ejecuciones en una misma sesión (por ejemplo, la misma skill dos veces): sigue siendo **un bloque por arnés**, con la lista de ejecuciones adentro. `(TBD: depende de la fuente de datos, ver sección 9.)`
- Un arnés de **ámbito proyecto** muestra lo mismo en todas las sesiones del proyecto.

## 5. Capas y dependencias

```
ui  ←  grilla  ←  arneses/<id>  ←  anfitrión (screens/Sesiones…)
```

- Un módulo importa solo de `ui/`, `grilla/`, `generic/` e `i18n/`. **Nunca de otro módulo ni de `screens/`.**
- `grilla/` no conoce a ningún arnés. `ui/` no conoce a `grilla/`.
- Una prueba (a escribir en el módulo que lo introduzca) recorre los imports y falla si se rompe esta dirección. Una regla sin prueba se pierde.

## 6. Reglas de la grilla

1. **Mover** arrastrando la barra de título (se acopla a otro lado o se agrupa como pestaña); **redimensionar** por los divisores. Ocultar, mostrar, maximizar y restablecer funcionan con teclado. `(TBD: mover un bloque solo con teclado; dockview no lo trae y hay que construirlo con su API.)`
2. **Ocultar** desmonta el bloque; **colapsar** deja solo la barra de título y lo mantiene montado. El núcleo no se oculta ni se desmonta; puede colapsarse.
3. **Maximizar** (botón de la barra de título) reemplaza a «Ampliar conversación»; el mismo botón lo devuelve. Hecho.
4. Una decisión pendiente (por ejemplo un permiso) **fuerza** el bloque a la vista (`siempreVisible`).
5. La disposición se versiona en el almacenamiento (`v1`); si cambia el conjunto de bloques, vuelve al diseño por defecto, nunca a uno roto. Siempre hay «Restablecer».
6. Un bloque jamás se reubica solo por algo que pasa dentro de otro.

## 7. Cómo se trabaja un módulo

**Regla de oro (responsable, 2026-12-04): nada se resuelve «como salga».** Antes de implementar cada módulo o decisión de interacción se **investiga cómo lo resuelven herramientas profesionales** (VS Code, JetBrains, Linear, Figma, GitHub, etc., o las guías de sus equipos de diseño), se contrastan al menos dos alternativas **probándolas** en una carpeta aparte, y se elige con evidencia. Se deja escrito en este documento (o en el del módulo): qué se miró, qué se probó, qué se eligió y por qué, con las fuentes. Si no hay referencia profesional que respalde una decisión, se marca `(TBD)` y se consulta al responsable. Ejemplos ya hechos: layout de bloques (sección 10) y controles con tooltip.

Antes de escribir: una nota corta de qué hace, qué datos usa (fuente real) y qué archivos toca. Al cerrar: pruebas del módulo y de la dirección de dependencias, `npm run typecheck`, `npm test`, y revisión en el navegador de escritorio a **1280, 1440 y 1920 px** de ancho (la interfaz es solo para computadoras; no se optimiza para celular). Sin Figma ni mockups.

## 8. Calidad de interacción (propuesta de Revisión 4 del sistema de diseño)

Los colores y la paleta **no se tocan**. Lo que hoy hace que la interfaz se sienta de poca calidad no es el color: es la densidad, el ritmo y la respuesta. Diagnóstico sobre el código actual:

| Qué se percibe | Causa en el código | Cómo lo resuelven las herramientas reales | Propuesta |
|---|---|---|---|
| Todo es grande y «de juguete» | Cada botón y pestaña tiene `min-height: 2.75rem` (44 px, medida táctil de celular) y el «compacto» mide 36 px. | Las herramientas de escritorio (VS Code, JetBrains, Linear) usan controles de 24 a 32 px y densidad alta. | Controles de **28 px** (compacto 24 px). El tamaño táctil de 44 px se retira porque no hay celular. |
| Espacio de sobra entre mensajes | Cada mensaje es una tarjeta con borde, relleno y 12 px de separación, también el del agente. | Los chats profesionales dejan el texto del asistente **sin caja**; solo el del usuario lleva un fondo suave. Separan más entre turnos que dentro de un turno, y repiten el nombre del autor solo cuando cambia. | Asistente sin borde ni tarjeta; usuario con fondo suave; 16 px entre turnos, 4 a 8 px dentro; autor solo al cambiar. |
| «Qué datos recibe el agente» ocupa un cuarto del chat | Es un panel abierto por defecto sobre el cuadro de texto. | Los avisos persistentes van en una línea o un ícono con detalle a demanda. | Una sola línea con «Ver detalle» (plegada por defecto). |
| Los botones se sienten pesados | Todos tienen borde de contraste 3:1, `transform` al apretar y transición solo de fondo. | Botones secundarios casi sin borde, con un cambio de fondo claro al pasar el mouse, sin movimiento. | Secundario con borde tenue; hover y presionado con un paso de fondo; sin `translateY`; foco con anillo solo con teclado. |
| No hay respuesta inmediata | Sin estado intermedio al tocar. | Toda acción responde en menos de 100 ms (estado presionado); si tarda más de 300 ms, progreso en el mismo lugar. | Regla de respuesta (abajo). |

Reglas de feeling, aplicables a todo módulo:

1. **Grilla de 4 px.** Todo relleno, separación y altura es múltiplo de 4.
2. **Una sola jerarquía visual por vista:** un botón primario como máximo.
3. **Superficie:** borde **o** sombra, no ambos. Radio uniforme (`md`).
4. **Movimiento:** solo color y opacidad, 100 a 150 ms, curva suave. Nunca `all`, nunca cambios de layout al tocar.
5. **Reversible no pide confirmación:** se hace y se ofrece «Deshacer». El diálogo se reserva para lo irreversible.
6. **Chat:** el cuadro de texto crece de 1 a 8 líneas y queda fijo abajo; si no estás al final, aparece «Ir al último»; no se mueve el scroll mientras leés.
7. **Vacío:** un estado vacío dice qué falta y ofrece **una** acción.
8. **Información que se repite:** un dato aparece una vez por vista.

Cambios de tokens aplicados: `--as-size-touch` 44→28 px, `--as-size-control-compact` 36→24 px, el espaciado actual ya es múltiplo de 4 y se conserva, borde de control tenue. Se sube a `Revision: 4` y se renuevan las referencias del catálogo.

### Fuentes de búsqueda de Codex

Se tomó como referencia el ciclo de búsqueda del App Server y sus acciones de abrir y buscar dentro de una página. Se reprodujo el flujo en una instancia del App Server instalada, con una respuesta sintética y Chrome. La tarjeta conserva la atribución del dominio y la apertura explícita de la fuente, incluso si el host omite las fuentes en otras búsquedas del turno. [Referencia de búsqueda de OpenAI](https://developers.openai.com/api/docs/guides/tools-web-search) · [Verificación de GUI-40](../../openspec/changes/gui-codex-navegador/verification.md)

### Artefactos en el chat de Codex

El visor de medios de Active Stack presenta las imágenes que Codex entrega en línea junto a la herramienta que las produjo. Cada imagen se sirve con el ID opaco de la conversación. Los recursos embebidos compatibles se previsualizan y se pueden abrir como texto plano. Se probó con el App Server instalado y una herramienta MCP de solo lectura que entregó una imagen, un CSV y una referencia a un PDF. [Diseño y formatos admitidos](../../openspec/changes/gui-codex-artefactos/design.md) · [Verificación](../../openspec/changes/gui-codex-artefactos/verification.md)

## 9. Pendientes (TBD)

1. **Fuente de los arneses de sesión.** Hoy no existe un registro de qué skill o arnés se ejecutó dentro de una sesión. Sin eso, los módulos de ámbito sesión no pueden mostrar datos reales. Hay que decidir de dónde sale (TBD).
2. Menú «Agregar bloque» para los arneses disponibles sin datos todavía.
3. Maximizar bloque (sección 6.3).
4. Si la disposición también se comparte entre agentes cuando coinciden los bloques.
5. Paleta de comandos y atajos globales: fuera de alcance por ahora.

## 10. Layout sin espacio vacío y controles (investigación, 2026-12-04)

**Hallazgo.** Una grilla libre (react-grid-layout) deja huecos cuando se oculta o se achica un bloque. Las herramientas profesionales (VS Code, JetBrains) no usan una grilla libre: usan **paneles acoplados** (divisiones que siempre suman el 100 %). Si un panel se cierra, sus vecinos lo ocupan; los paneles se redimensionan por divisores, se maximizan y la disposición se guarda. Las vistas de un contenedor se pueden mostrar u ocultar desde un menú y reordenar.

**Regla.** En Sesiones **nunca hay espacio vacío**: ocultar, colapsar o achicar un bloque reparte su espacio entre los vecinos de forma automática. Esto descarta la grilla libre como base. **Modelo elegido (2026-12-04, responsable): dockview** (`dockview-react` 8.11.1, versión exacta), con el aspecto de los tokens `--as-*`. Reemplaza a react-grid-layout.

**Controles.**

1. Las acciones secundarias son **botones de ícono** (28 px) con nombre accesible (`aria-label`) y **tooltip** al pasar el mouse **y** al enfocar con teclado, con el mismo texto. El tooltip se puede descartar con Escape y no desaparece al mover el mouse sobre él (WCAG 1.4.13). Nunca se usa solo `title`.
2. Las acciones del bloque van en su **barra de título**: colapsar, maximizar, ocultar. Las del conjunto («Restablecer disposición», mostrar bloques ocultos) van en **un menú «⋯» de la franja superior**, no en botones con texto largo.
3. Un botón solo lleva texto si es la acción principal de la vista.
4. Reversible no pide confirmación: se ofrece «Deshacer».

**Fuentes.** [Guías de UX de VS Code](https://code.visualstudio.com/api/ux-guidelines/overview), [dockview](https://github.com/mathuo/dockview), [react-resizable-panels](https://www.npmjs.com/package/react-resizable-panels), [WCAG 1.4.13](https://www.w3.org/WAI/WCAG21/Understanding/content-on-hover-or-focus.html).

## 11. Terminal en el espacio de bloques (M6, 2026-12-04)

**Referencias.** La terminal integrada de VS Code (xterm.js) reajusta el tamaño del terminal cuando cambia el panel; las guías de uso de xterm.js advierten que (a) una terminal creada en un contenedor oculto mide mal, y (b) `fit()` modifica el elemento observado, por lo que un `ResizeObserver` sin control se dispara en cadena. Un incidente de VS Code en Windows (ConPTY) muestra salida repetida al arrastrar el borde de un panel. Fuentes: [VS Code, Working with xterm.js](https://www.github.com/microsoft/vscode/wiki/Working-with-xterm.js), [VS Code #247385](https://github.com/microsoft/vscode/issues/247385), [xterm.js, discusión 4578](https://github-redirect.dependabot.com/xtermjs/xterm.js/discussions/4578).

**Decisiones.**
1. La terminal es un **bloque no ocultable**; el panel de información, ocultable. Cada sesión de terminal tiene su propio espacio de bloques y se mantiene montado aunque no esté a la vista (el proceso y la salida no se pierden).
2. El tamaño del PTY se reajusta **una vez por pausa** del redimensionado (100 ms), no por cada cuadro: evita el reflujo y la salida repetida en Windows.
3. No se ajusta mientras el bloque está oculto (ya estaba resuelto con `visible`).

**Verificado** en navegador con xterm real: 99 columnas con el panel de información, 151 al ocultarlo, vuelve a 99 al mostrarlo, y se ajusta al maximizar y al restaurar. No verificado con un proceso real ni en Windows con ConPTY.

## 12. Detalles, datos repetidos y permisos (M7, 2026-12-04)

**Referencias.** VS Code separa la barra de estado en elementos del espacio de trabajo (izquierda) y del archivo activo (derecha), y pide no mostrar nada que el usuario no necesite ([guías de la barra de estado](https://code.visualstudio.com/api/ux-guidelines/status-bar)). Claude Code muestra el modo de permisos de forma **permanente** en su barra de estado, con un aviso visual cuando es «bypass permissions» ([modos de permisos](https://code.claude.com/docs/en/permission-modes)). Heurística de Nielsen: diseño minimalista, sin información repetida.

**Reparto, un dato en un solo lugar:**

| Dato | Dónde vive |
|---|---|
| Fundación, estado, rama, ficha, modo, espacio de trabajo, permisos | Franja de contexto (arriba, siempre visible) |
| Proveedor, modelo, agente, carpeta (chat) | «Qué datos recibe el agente», junto al cuadro de texto: es la divulgación de privacidad y debe verse al enviar |
| Esfuerzo, protocolo, y proveedor/modelo si se cierra el aviso | Panel «Información de la sesión», pestaña Detalles |
| Agente y carpeta (terminal, que no tiene aviso) | Panel «Información de la sesión», pestaña Detalles |

**Permisos amplios** pasan de un texto dentro de la pestaña Acción a una **insignia permanente** en la franja («Amplios, sin pedir aprobación»). Los permisos pendientes siguen en la pestaña Acción y fuerzan el panel a la vista.

**Pendiente (TBD):** el modo de permisos de las sesiones de terminal no tiene fuente de datos; no se muestra.

### Inspector de subagentes de Codex

La referencia funcional es la delegación entre hilos de Codex Desktop registrada en la auditoría de paridad y el inspector Agentes compartido con Claude. En la verificación con App Server 0.176.0-alpha.10, un turno padre abrió dos hijos y el inspector mostró el resultado del primero y el estado del segundo. Abrir un hijo muestra las respuestas observadas durante ese intento. Volver a Agentes conserva la conversación padre y recupera el foco de la acción.

La vista usa el identificador de tarea que Codex informa y distingue cada intento. Antes de proyectar mensajes de un hijo, el driver comprueba el padre y el directorio de trabajo en sus metadatos. [Diseño y verificación de GUI-38](../../openspec/changes/gui-codex-subagentes/design.md)

## 13. Formulario «Nueva sesión» (M8, 2026-12-04)

**Referencias.** La terminal de VS Code crea con **un clic** usando el perfil predeterminado y ofrece las variantes en un menú aparte ([perfiles de terminal](https://code.visualstudio.com/docs/terminal/profiles)). Copilot Chat deja el modelo y el modo como selectores compactos junto a la entrada, con una opción «Auto» por defecto ([elegir el modelo de chat](https://docs.github.com/en/copilot/how-tos/use-ai-models/change-the-chat-model)). Patrón común: **lo habitual a la vista, lo avanzado plegado** (divulgación progresiva).

**Decisión.** El formulario muestra en una fila el **agente** y la **clase** (terminal o chat); **modelo, esfuerzo y cupo compartido** van plegados en «Más opciones», que solo aparece si hay algo que elegir. **Carpeta de trabajo (2026-12-04, responsable): automática.** Una sesión trabaja en una carpeta fijada al arrancar y dos agentes en la misma se pisan; por eso ya no se pregunta cada vez. Primera sesión: carpeta del proyecto. Con una sesión corriendo en esa carpeta: worktree separado, con un aviso. «Dónde trabajar» queda en «Más opciones». Sin git y con la carpeta ocupada (no hay worktree posible) se conserva la confirmación a mano. Referencias: Claude Code (`--worktree`) y los agentes paralelos de Cursor usan worktrees (fuentes de terceros, sin confirmar con la documentación oficial). Pendiente (TBD): recordar la última elección y crear con un clic; hoy sigue siendo un formulario con confirmación.

## 14. Pestaña Fundación (2026-12-04)

**Referencias (investigación acotada).** Una búsqueda sobre listas de pasos con estados confirma que el estado no puede transmitirse solo con color: debe sumar texto o forma, y quedar expuesto a lectores de pantalla ([WebAIM, lista WCAG](https://webaim.org/standards/wcag/checklist), [American Express, progress tracker](https://designinternet-qaeusw1green.americanexpress.com/components/feedback-and-status/progress-tracker/accessibility), [Oracle, alternativas al color](https://docs.oracle.com/cd/G10809_01/pt861pbr4/eng/pt/tacs/ProvidingAlternativestoColorCodingtoConveyMeaning-ba7fc3.html)). No encontré una fuente sobre el patrón «paso bloqueado con motivo»; la solución se apoya en `aria-describedby` hacia el motivo visible **(TBD: contrastar con las prácticas de autoría de WAI-ARIA)**. No se hizo la prueba de dos alternativas en carpeta aparte que pide la regla de oro: queda **(TBD)** y se declara como deuda.

**Decisión.** Lista ordenada de las 10 fases con estado en **texto + insignia** (Presente, Falta, Bloqueada, Omitida, En curso, Falló, Sin soporte), archivos con ✓/✗ más texto oculto, motivo «Necesita primero: …» visible, avisos de deriva (registrada pero faltan archivos) y de hallada sin registro, progreso de obligatorias, y recarga al volver a la ventana. El estado «bloqueada» **se deriva en el backend** (`providers/foundation_state.go`) con una tabla de dependencias duras en Go, no en `phase-catalog.json` (atado al pin del orquestador). `Request` rechaza lo bloqueado con **409** y acepta la acción `init` aunque no haya fundación. La pestaña **nunca escribe**: la verdad queda en el estado del orquestador.

## 15. Reglas del proyecto en el chat de Claude (2026-12-04) `[revisar]` aprobado

**Spike con el binario real (Claude Code 2.1.335).** Con los flags exactos del chat (`--setting-sources ""`, `--disable-slash-commands`, `--tools ""`, `--no-session-persistence`), un `CLAUDE.md` con una regla centinela en la carpeta **no se obedece**: queda confirmada la causa. Con `--append-system-prompt-file <archivo>` y los mismos flags, la regla centinela **sí se obedece**. Se descartó `--setting-sources project`, que ampliaría la superficie a reglas de permisos y hooks del proyecto.

**Decisión (aprobada por el responsable).** La GUI lee `CLAUDE.md` de la carpeta **de la sesión** con `os.Root` (sin seguir enlaces simbólicos, tope 64 KiB, recorte en límite de carácter), lo copia a un archivo 0600 en un directorio temporal propio y lo pasa con `--append-system-prompt-file`; el directorio se borra al terminar el chat. El contenido del repo pasa a ser instrucción de confianza: por eso solo se hace con el chat de Claude, se declara en «Qué datos recibe» y el chat sigue sin settings, hooks ni MCP. Los `@imports` de `CLAUDE.md` no se resuelven. La interfaz muestra «Reglas del proyecto: CLAUDE.md · N KB · en uso» o «Sin CLAUDE.md». **Pendiente (TBD):** un «Ver» de solo lectura del contenido enviado; Codex lee `AGENTS.md` por su cuenta y no se probó.

## 16. Cambiar modelo y esfuerzo con la sesión abierta (2026-12-05)

**Problema.** El modelo y el esfuerzo solo se elegían al crear la sesión y después se mostraban como texto. El chat de Claude ni siquiera pasaba `--effort`, y la terminal mostraba el modelo del arranque aunque la persona lo cambiara con `/model`.

**Referencia (probada con el binario real, Claude Code 2.1.335).** La referencia es el propio Claude Code, que cambia de modelo a mitad de una conversación con `/model` y acepta `--effort low|medium|high|xhigh|max`. No se hizo búsqueda web: se probaron dos alternativas con el binario.

| Alternativa | Resultado |
|---|---|
| A. Pedidos de control por stream-json: `set_model` y `apply_flag_settings {effortLevel}` | Responden `success` y el cambio vale desde el turno siguiente, **sin perder la conversación**. Se verificó: Haiku → Opus en el mismo proceso, y la respuesta anterior seguía en el historial. `set_effort` no existe (`unsupported_request`). |
| B. Reiniciar el proceso con `--resume <id> --model --effort` | Funciona y conserva la memoria de la conversación, pero corta el turno en curso y exige que ya exista una conversación guardada (`No conversation found` si no se escribió nada). |

**Decisión.** Chat: A (en caliente). Terminal de Claude: B, porque no hay canal de control; el reinicio se rechaza **antes de detener la pestaña** si no hay conversación guardada, para no perderla. El modelo y el esfuerzo del chat se muestran solo después de que el CLI confirmó el cambio; en la terminal el modelo se rotula «Modelo al iniciar», porque `/model` dentro de la terminal no se puede observar.

**Hallazgo al verificar.** Tras un `set_model` el CLI emite un aviso `{"type":"user","message":{"content":"<local-command-stdout>Set model to …"}}` con `content` como **texto**, no lista. El decodificador lo tomaba por protocolo roto y cerraba el chat («El agente no pudo completar la respuesta»). Ahora un `content` de texto se lee como vacío. Hay prueba.

**Codex.** El modelo y el esfuerzo se aplican en el siguiente `turn/start` del mismo hilo; la GUI los valida contra el catálogo vivo y rechaza un esfuerzo sin modelo. Si hay un turno en curso, responde «ocupado».

**Dónde va el control (corrección del mismo día).** La primera versión lo puso en la franja de contexto, lejos de donde se escribe, y no parecía un chat. La referencia que señaló el responsable (ChatGPT, Claude Code, OpenCode) es poner todo lo del chat **junto al cuadro de texto**. Decisión: el chat muestra el modelo y el esfuerzo como dos selectores compactos justo debajo del cuadro de texto; cada elección vale desde el próximo mensaje, sin botón «Aplicar», y si falla vuelve al valor anterior con un aviso. El catálogo de Codex se pide recién cuando la persona toca un selector, para no abrir un proceso por cada chat. La terminal, que no tiene cuadro de texto, conserva el control en la franja con su confirmación. No se hizo búsqueda web: la referencia es la que indicó el responsable.

**Pendiente (TBD).** Los chats de OpenCode/ACP no cambian en caliente (no implementan `ConfigurableSession`); el control no se ofrece. No se probó Codex en vivo.

## Dictado editable en el chat de Codex

El compositor sigue la secuencia observada en Codex Desktop de dictar, revisar el texto y enviar. En Active Stack la voz se habilita cuando el navegador confirma el motor y el paquete de idioma locales. Se comprobó en Chrome 159 con el compositor real y voz sintética. El navegador de prueba tenía los dos paquetes disponibles para descargar. Con esa disponibilidad, el compositor ofrece el dictado del teclado y devuelve el foco al borrador. [Verificación de GUI-43](../../openspec/changes/gui-codex-dictado/verification.md) · [Web Speech API local](https://developer.mozilla.org/en-US/docs/Web/API/Web_Speech_API/Using_the_Web_Speech_API)

## 17. Plan de Codex

El compositor ofrece el modo Plan cuando el App Server anuncia los modos de colaboración necesarios. La referencia funcional es el flujo de Codex con lista de pasos, preguntas estructuradas y propuesta explícita. Se probó con Codex App Server 0.176.0-alpha.10 en un directorio temporal. El agente pidió elegir un lenguaje mediante una pregunta estructurada y devolvió la propuesta tras recibir la respuesta. [Documentación del App Server](https://learn.chatgpt.com/docs/app-server)

La interfaz muestra los pasos y la propuesta del turno en la conversación junto a la tarjeta de preguntas compartida. Los pasos tienen estados en texto. Durante Plan, el driver aplica solo lectura y deniega solicitudes de escritura. El botón «Pasar a implementación» recupera el perfil de permisos elegido para el próximo mensaje. [Diseño de GUI-33](../../openspec/changes/gui-codex-modo-plan/design.md)
