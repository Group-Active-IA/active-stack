## 1. Revisión del contrato

- [x] 1.1 Obtener aprobación humana de las decisiones de gobernanza ALTO de `design.md`. Registrar en el diseño quién aprobó el alcance del canal local, la identidad, el cierre, las carreras de procesos y el reemplazo por actualización.
- [x] 1.2 Obtener aprobación del alcance de instalación administrada antes de agregar o escribir archivos en la configuración de agentes. Registrar en el diseño el flujo autorizado y los casos de archivos propios del usuario.

## 2. Lanzador CLI y ciclo de vida

- [x] 2.1 Implementar validación de flags, salida JSON y diagnóstico por frontend ausente en ES/EN. Verificar salida única, combinaciones inválidas y error antes de abrir el listener en un binario sin frontend.
- [x] 2.2 Implementar arranque con confirmación privada y apertura del navegador desde el binario. Verificar en pruebas de proceso que el comando retorna, el servidor sigue vivo, el fallo y el timeout se informan, y la salida omite los secretos. Cubrir stdin cerrado, puerto predeterminado ocupado y puerto explícito ocupado.
- [x] 2.3 Implementar exclusión por perfil, publicación atómica del estado, canal local y `--status`/`--stop`. Probar arranques concurrentes, estado obsoleto, PID reutilizado, identidad ajena, cierre comprobado y una segunda apertura con sesiones existentes.
- [x] 2.4 Conectar el reinicio de actualización al mismo ciclo de vida administrado. Probar transferencia tras arranque sano, restauración ante fallo, y que el cierre anterior no borra el estado del sucesor. Mantener verdes las pruebas de acceso, revocación y frontera del servidor.
- [x] 2.5 Verificar en Windows con build embebido y perfil descartable, probar el lanzador en CI de Windows y Linux e integrar el PR en `main-UI` tras revisión independiente. Registrar evidencia de apertura, segunda invocación, estado y apagado.
- [ ] 2.6 Verificar arranque y apagado en un macOS real con GUI embebida y perfil descartable. El usuario aprobó integrar el primer PR dejando esta prueba nativa pendiente. La compilación cruzada queda como evidencia de build.

## 3. Accesos por agente

- [x] 3.1 Agregar skill `active-ui`, comandos de Claude y OpenCode y entradas bilingües del catálogo. Validar con `catalog.Load()` y pruebas de materialización Lite/Full, y verificar que los wrappers usan los flags del CLI sin procesar el código de acceso.
- [x] 3.2 Documentar y comprobar la incorporación explícita en instalaciones existentes. Probar instalación nueva y existente y repetición en perfiles descartables, permisos de propiedad, respaldo de conflicto y rutas resueltas por los adaptadores.
- [ ] 3.3 Comprobar variantes de apertura ES/EN en Claude y Codex, comandos explícitos en Claude y OpenCode, consulta y apagado, y diagnóstico con binario sin flags. Integrar el PR de accesos en `main-UI` tras revisión y checks.

## Workflow follow-up

- Verificar la integración de ambos PR en `main-UI` y validar la evidencia de tiempo y consumo de `active-delivery` antes de archivar por OpenSpec.
