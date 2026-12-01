# Verificación visual de GUI-04

Fecha: 2026-12-01
Design system revision: 2
Mockups comparados: `../navegacion.html` y `../estados.html` (aprobados el 2026-12-01)
Visual verify: passed (con diferencias menores, abajo)

## Cómo se verificó

Servidor de desarrollo de Vite en `127.0.0.1:5173` (detenido al terminar) y Playwright, con capturas a tamaño real. En cada captura se comprobó: sin errores ni avisos en la consola, sin pedidos de red a otro origen, sin respuestas con error (salvo el favicon, que no existe) y sin scroll horizontal. La fuente Inter cargó desde el propio paquete.

## Revisión del build con la CSP de GUI-02

El 2026-12-01, se sirvió la salida de `npm run build` desde un servidor HTTP estático en `127.0.0.1` con la cabecera exacta de `internal/gui/server/controls.go`.

```http
Content-Security-Policy: default-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'; object-src 'none'
```

- Chrome 158, mediante Playwright, a 390 × 844 y 1440 × 900 en la ruta Sesiones. El logo se vio en ambas capturas, cargado como SVG del mismo origen con HTTP 200 y ancho natural mayor a cero.
- No hubo eventos ni mensajes de consola de violación de CSP ni pedidos a otro origen. La única advertencia observada fue el 404 del favicon.
- En móvil, al elegir Sesiones con el menú abierto, el menú se cerró y el foco volvió a su botón.
- `ACTIVE_STACK_REQUIRE_WEB=1 go test -count=1 ./web/...` falló con la salida original porque un JS embebido contenía `data:image/`. Pasó al recompilar con `build.assetsInlineLimit: 0`; el chequeo recorre los HTML, JS y CSS embebidos.

## Pantallas revisadas

| Captura | Qué muestra | Resultado |
|---|---|---|
| `nav-1440x900-sesiones.png` | Escritorio: íconos con texto, entrada actual marcada, aviso de pantalla pendiente, selector ES/EN | Igual al mockup |
| `nav-1440x900-ingles.png` | Esta máquina, Backups, tras elegir EN | Todo en inglés sin recargar |
| `nav-1440x900-404.png` | Ruta inexistente | Aviso de error y enlace al inicio |
| `nav-1020x768-medio.png` | Ancho medio: solo íconos | Igual al mockup; el texto sigue disponible para lectores de pantalla |
| `nav-390x844-cerrado.png` | Móvil con la navegación plegada y botón Menú | Igual al mockup |
| `nav-390x844-menu-abierto.png` | Móvil con el menú abierto: las 13 entradas | Igual al mockup |

No revisado por captura: los estados de los componentes base (botón, insignia, pestañas, aviso, vacío y carga) se verifican con pruebas automáticas (`npm test`) y están en `mockups/estados.html`; todavía no hay una pantalla de la aplicación que los muestre.

## Recorrido por teclado (Tab real)

- Escritorio: 15 paradas en el orden del contenido: las 13 entradas, luego ES y EN.
- Móvil: 16 paradas, empezando por Menú.
- Todos los controles mostraron el foco y ninguno quedó oculto.
- Defecto encontrado y corregido durante la verificación: al cargar la página el foco saltaba al título y el primer Tab se salteaba la navegación. Ahora el foco pasa al título solo cuando cambia la ruta (hay una prueba).

## Diferencias con el mockup

| Prioridad | Diferencia | Motivo |
|---|---|---|
| Menor | No aparece la línea «Estás en … · Mockup con datos de ejemplo» sobre el título | Era del mockup, no del producto |
| Menor | El grupo se llama «Proyecto», sin «(active-stack-GUI)» | El nombre era un dato de ejemplo |
| Menor | La tipografía es Inter real; el mockup usaba la fuente del sistema | El mockup no cargaba la fuente |

Blockers: ninguno. Majors: ninguno.

## Límites

- Íconos y logo siguen siendo provisorios (TBD).
- Se verificó en un solo navegador (Chromium de Playwright).
- Alto contraste de Windows: el foco usa contorno transparente, verificado en el CSS pero no probado en ese modo.
