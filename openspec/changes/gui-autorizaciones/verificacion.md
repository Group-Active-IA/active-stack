# Verificación de GUI-21 · Autorizaciones

- 2026-12-01. [Mockup aprobado](mockups/README.md), sistema rev. 2.
- Fixture local en el servidor real con un perfil temporal. Se abrió el chat y se vio el reemplazo de texto en README.md con la advertencia de permisos amplios. Después de rechazar se verificó que el archivo conservó exactamente su contenido. Chromium sin errores de JavaScript y sin desborde horizontal.
- [Escritorio, 1440×900](mockups/verify/desktop.png). La conversación y el permiso quedan en columnas 2:1. El producto conserva encabezado Sesiones, compositor y controles de sesión. El diff incluye ambas líneas y la hora de vencimiento.
- [Móvil, 390×844](mockups/verify/mobile-top.png). La vista apila las secciones. Diferencia de disposición respecto del prototipo: la navegación y el compositor desplazan la autorización por debajo del primer viewport. Al desplazar se ven [diff y acciones](mockups/verify/mobile.png) completos. Reproducir abriendo Sesiones a 390×844 y esperando una solicitud después de enviar el mensaje.
- El fixture se identifica en el mensaje de prueba. El perfil de Claude Code real sigue siendo conversacional. Prueba 6 de enforcement nativo por ruta pendiente, D16 informativa.
- Go aislado completo, excepto el caso que modifica el PATH de usuario. Race en session/drivers, vet y build. 111 pruebas web, typecheck y build embebido. OpenSpec estricto.
