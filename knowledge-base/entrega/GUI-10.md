# GUI-10 · Instalar, reinstalar, desinstalar y permisos desde la interfaz

- Referencia: [propuesta](../../docs/gui/propuesta.md), fase F2 (hito A) · [CHANGES.md](../../CHANGES.md) · [reglas](../../docs/reglas-para-trabajar-en-la-ui.md)
- Estado: Fusionado en `main-UI` en `4fde3c0` ([PR #125](https://github.com/Group-Active-IA/active-stack/pull/125)); archivo pendiente.
- Change de OpenSpec: `gui-maquina-acciones`.
- Rama: `ui10-gui-maquina-acciones-UI` desde `main-UI`, PR a `main-UI`.

## Campos de equipo

- **Resultado:** Instalar, reinstalar, desinstalar y permisos desde la interfaz.
- **Depende de:** GUI-07, GUI-08, GUI-09.
- **Zona:** `internal/gui/`, `web/src/screens/`.
- **Modo:** SDD
- **Responsable:** Matías Torres (`MatyAlts`)
- **Revisa:** Emiliano Caceres (`cachi001`)
- **Governance:** alto.

## Criterios de aceptación

- [ ] Toda escritura muestra vista previa y crea backup.
- [ ] Un fallo provocado a mitad de instalación deja todo restaurado.
- [ ] La interfaz y la TUI producen el mismo `installation.json`.
- [ ] M2 de GUI-02 resuelto: una cookie de sesión recibida por otro servidor local no alcanza para usar la API.
- [ ] M3 de GUI-02 resuelto para equipos compartidos: quien canjee antes el código de acceso no conserva una sesión sin que la persona se entere.

## Hallazgos de seguridad heredados de GUI-02

La revisión de GUI-02 ([PR #107](https://github.com/Group-Active-IA/active-stack/pull/107)) aprobó el servidor, que solo lee la versión, con dos hallazgos abiertos que hay que resolver antes de las funciones de escritura (2026-12-01). Los resuelve la primera ficha que llegue, esta o [GUI-12](GUI-12.md); la otra enlaza la evidencia y comprueba que sigue valiendo. No se fusiona ninguna de las dos sin eso.

- **M2:** las cookies no se separan por puerto. Otro servidor local que la persona visite recibe la sesión y puede usarla fuera del navegador. Solución propuesta, sin aprobar: un segundo secreto en una cabecera para `/api/*`.
- **M3:** el código de acceso queda en los argumentos del proceso que abre el navegador. Si otro usuario lo canjea antes, la terminal no avisa y conserva la sesión hasta que se cierre el panel. Solución propuesta, sin aprobar: avisar en la terminal al canjear y revocar la sesión si vuelve a llegar un código ya consumido.

## Cómo retomar

1. Leé esta ficha, el [índice](../../docs/gui/index.md) y las [reglas](../../docs/reglas-para-trabajar-en-la-ui.md). Compará con `git` antes de dar algo por hecho.
2. Confirmá que las dependencias estén fusionadas.
3. Creá la rama indicada arriba y proponé el change `gui-maquina-acciones`.

## Uso y cierre

Evidencia de tiempo, tokens y costo: pendiente.
