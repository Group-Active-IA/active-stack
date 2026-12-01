# Diseño

El driver normaliza una creación de archivo o reemplazo de texto específico. El gestor verifica ruta relativa, archivo regular y texto anterior único y acotado. Si hay aprobación, se valida de nuevo; un driver puede seguir sujeto a carreras entre esa comprobación y su propia escritura. La decisión se consume antes del transporte para que una repetición o un fallo no la reintente. Se usa una ventana de 45 segundos y una sola solicitud activa detrás de las rutas de chat autenticadas. El registro acotado en memoria tiene la decisión y el resultado, sin el contenido del diff.

La prueba 6 de control del agente real por ruta sigue sin verificar. D16 queda informativo: la validación aplica a los cambios mediados por la GUI. El driver decide sus propios permisos y si declara permisos amplios, el panel lo indica. Claude Code conserva su perfil conversacional. Se comprueba el flujo con un fixture explícito y aislado.

## UI Mockups

- Design system revision: 2
- Decision: yes (2026-12-01)
- Mockups: [Autorización](mockups/README.md), Fusión.
- Approval: approved (2026-12-01, by Matías Torres).
- Preview: rendered (2026-12-01, [desktop](mockups/GUI-21/previews/desktop.png), [mobile](mockups/GUI-21/previews/mobile.png)).
- Visual verify: differences (2026-12-01), [capturas y evaluación](verificacion.md).
