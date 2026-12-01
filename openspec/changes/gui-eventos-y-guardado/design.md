# Diseño

## Context

GUI-15 posee las terminales nativas y una lectura acotada por posición. Una desconexión del navegador no cambia la vida del proceso.

## Goals / Non-Goals

- Recuperar la selección y la salida, mostrar interrupción o finalización, y permitir volver a conectar.
- Mantener metadatos fuera de la carpeta del proyecto y salida en disco solo con consentimiento.
- No tratar una sesión anterior como proceso en ejecución.

## Decisions

- La selección se guarda por proyecto en sessionStorage. Una nueva instancia de xterm reconstruye el búfer una sola vez desde su inicio disponible.
- Una interrupción conserva xterm y el último cursor, y Reconectar reanuda la misma lectura. Un indicador avisa si se descartaron bytes.
- El perfil de Active Stack posee directorios aislados por ID de proyecto, bajo una raíz confinada. La copia de salida está limitada a 256 KiB por sesión desde la activación.
- El borrado deshabilita la captura y quita los archivos de salida. Los metadatos de sesiones permanecen. No se conservan respaldos de la copia borrada.

```mermaid
flowchart LR
  B[Navegador] -->|cursor de salida| S[Gestor de terminal]
  P[Pseudoterminal] --> S
  S --> M[Búfer acotado en memoria]
  S --> R[Metadatos del perfil]
  S -->|con consentimiento| C[Copia acotada del proyecto]
  B -->|borrar y desactivar| C
```

## Risks / Trade-offs

- La copia acotada no promete conservar todo el historial. La UI explica el límite.
- Al reiniciarse el servidor, un historial persistido está archivado. La UI puede mostrar su metadata y la copia que aún exista, sin recrear el proceso.

## UI Mockups

Design system revision: 2.
Decision: yes (2026-12-01).
Mockups: [HTML y capturas](mockups/README.md).
Approval: approved (2026-12-01, by Matías Torres).
Preview: rendered (2026-12-01, 390 × 844 y 1440 × 900).
Visual verify: differences (2026-12-01, [comparación](mockups/verify/README.md)).
