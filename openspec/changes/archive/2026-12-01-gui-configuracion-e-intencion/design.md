# Diseño

La pantalla de intención reutiliza el selector y la confirmación de proyectos; el alta sigue entrando por el API autenticado y usa el registro existente. El objetivo es un borrador efímero en sessionStorage, por proyecto y pestaña. Abrir carpeta no abre agentes. Preparar una sesión preselecciona el agente; el chat compatible ofrece el objetivo como texto editable y espera Enviar. Las demás sesiones permiten copiarlo sin inyectarlo en la terminal.

El servidor guarda las preferencias GUI en `.active-stack/gui-preferences.json` con snapshot previo y publicación atómica. Los modelos aceptados se obtienen del catálogo de alias usado por GUI-26. La GUI aplica el modelo inicial sólo a nuevas sesiones de Claude Code en terminal o chat, y el agente guardado sólo si el programa está disponible. Los demás modelos y el idioma de respuesta se indican como no configurables aquí. Las preferencias de modelos por fase mantienen su propia ruta y guardado.

## UI Mockups

- Design system revision: 2
- Decision: yes (2026-12-01)
- Mockups: [Entrada por problema](mockups/README.md), Fusión.
- Approval: approved (2026-12-01, by Matías Torres).
- Preview: rendered (2026-12-01, [desktop](mockups/GUI-27/previews/desktop.png), [mobile](mockups/GUI-27/previews/mobile.png)).
- Visual verify: differences (2026-12-01), [capturas y evaluación](verificacion.md).
