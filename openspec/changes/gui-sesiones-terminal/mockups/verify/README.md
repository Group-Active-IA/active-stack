# Verificación visual de Sesiones

2026-12-01. Chromium sobre el binario darwin/amd64, producto `0420cb3`. El agente de prueba fue un programa local en un perfil temporal. No usó credenciales.

| Modo | 1440 × 900 | 390 × 844 |
|---|---|---|
| SDD | [Escritorio](sdd-desktop.png) | [Móvil](sdd-mobile.png) |
| ODD | [Escritorio](desktop.png) | [Móvil](mobile.png) |

Las capturas se compararon con el [HTML aprobado](../GUI-15/index.html) y las [capturas](../README.md). Ambas variantes muestran una consola y un panel de acción, en dos columnas en escritorio y una en móvil. Se corrigió el desborde de xterm durante el cambio de viewport.

Reproducción: abrir proyecto temporal, entrar a Sesiones, iniciar un agente compatible y escribir en la consola. Ambas variantes recibieron la respuesta del proceso y al cerrar la terminal desaparecieron el proceso y la sesión visible. ODD muestra criterios y SDD muestra OpenSpec. No se inventó progreso de un change.

Diferencias menores: el shell y título son los del panel general. El nombre de la pestaña se deriva de la CLI y el cuadro de terminal ocupa más alto para entrada interactiva. La carpeta se toma del registro, el modo se elige al abrir y hay un botón de cierre explícito.
