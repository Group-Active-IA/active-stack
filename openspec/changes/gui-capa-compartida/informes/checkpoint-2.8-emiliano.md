# Checkpoint 2.8 — revisión de Emiliano Caceres

2026-12-01. Revisión sobre la rama `ui03-gui-capa-compartida-UI` en el commit `171c396`
(el SHA de los goldens sigue siendo `6039e4b`, sin cambios). **Aprobado**, sin pedir
cambiar ningún golden. Texto completo recibido de Emiliano:

> **Checkpoint 2.8: aprobado.** Giuliano, podés seguir con el grupo 3. Los goldens están
> bien y no hace falta cambiar ninguno antes de mover el código a `internal/app/`. Abajo
> van las cosas que vi, ninguna bloquea.
>
> Revisé la rama `ui03-gui-capa-compartida-UI` en el commit `171c396`.
>
> ## Lo que comprobé
>
> - Los tests de `headless` pasan y `go vet` no marca nada.
> - Alteré un valor en un golden a propósito y el test falló. Después lo restauré.
> - Solo se agregaron los dos archivos de test y los 82 goldens. No cambia código de
>   producción ni ninguna prueba que ya existía.
> - Ningún golden tiene rutas de la máquina ni datos personales. Todo sale como
>   `<HOME>`, `<PROJECT>` y `<TS>`.
> - Borré los 82 goldens en una copia descartable y dejé que los tests los regeneraran.
>   Salieron los mismos 82, byte a byte iguales a los del commit. Así que cada golden lo
>   produce un test, no hay ninguno huérfano y la salida es determinista (también con
>   `-shuffle=on`).
> - Leí el contenido de los 82. Cada familia (options, uninstall-options, starters,
>   backups, detect, instalación y desinstalación en texto y en JSON) coincide con lo
>   que dice `tasks.md`: orden de eventos, glifos, `Rollback: succeeded|failed`,
>   `success` solo en los éxitos, es/en, `null` frente a `[]`.
>
> ## Cosas para anotar (no bloquean)
>
> 1. `manifest_path` sale siempre con `/` en el golden [...]. Una sola aserción sin
>    normalizar (solo en Windows) lo cubriría.
> 2. `display_label` no se traduce al español [...]. Está bien fijarlo así, pero si
>    después se traduce, ese golden va a cambiar y conviene que quede anotado como
>    esperado.
> 3. Fallar en instalación y en desinstalación se informa distinto [...]. Es el
>    comportamiento actual, solo hay que moverlo sin unificarlo.
> 4. El defecto de `restore` en Windows está fijado como si fuera correcto [...].
>    Conviene abrirlo, o dejarlo anotado como deuda, para que no se pierda.
> 5. Hay un cambio sobrante en `.active-stack/roadmap-state.json` [...]. Fijate si era
>    intencional.
>
> Con esto la tarea 2.8 queda revisada. El SHA que fija el punto de retorno sigue siendo
> `6039e4b`, porque no pedí cambiar ningún golden.

## Disposición de cada nota

1. **`manifest_path` sin aserción cruda en Windows** — queda como deuda de la tarea 2.8
   para el grupo 3: agregar una aserción sin normalizar (solo bajo `GOOS=windows`) antes
   de mover el código que la produce, para que un cambio de separador en el move se note.
2. **`display_label` no traducido** — comportamiento actual, se mueve tal cual. Anotado
   aquí para que si se traduce más adelante (fuera de GUI-03), se sepa que ese golden
   cambia a propósito y no es una regresión.
3. **`install_finished` vs `uninstall_finished` informan distinto** — comportamiento
   actual de `headless`, confirmado por diseño (D del change): se mueve sin unificar.
4. **Defecto de `restore` en Windows** — decisión ya tomada con el responsable
   (2026-11-30): va a un change propio en `main`, no en GUI-03. Sigue sin abrirse;
   queda registrado como deuda explícita a abrir después de cerrar GUI-03 (o antes, si
   el responsable lo prioriza).
5. **`.active-stack/roadmap-state.json` (`at`: `20:41` → `22:58`)** — intencional:
   observación del roadmap al tomar la ficha GUI-03, parte del commit `abb34bd`
   (propose). No es un cambio sobrante.

## Próximo paso

Arrancar el grupo 3 (`internal/app` y regla de dependencias), incorporando la aserción
cruda de `manifest_path` en Windows (nota 1) a la tarea correspondiente antes de mover
ese código.
