# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Personas que usan Active Stack para configurar su máquina, entender el estado de sus proyectos y trabajar con agentes de IA desde una interfaz local. En proyectos de equipo, quienes tienen fichas o revisiones pendientes necesitan saber qué les toca y qué requiere su aprobación.

## Product Purpose

Active Stack reúne la administración de la instalación, la lectura del estado de proyectos y el trabajo con agentes. La interfaz debe permitir completar esas tareas sin memorizar comandos ni editar la configuración a mano.

## Positioning

La GUI presenta los arneses del catálogo y los flujos del instalador de Active Stack. La terminal admite agentes con CLI. El chat usa drivers por agente y muestra los cambios propuestos para que la persona pueda revisarlos antes de autorizar escrituras.

## Operating Context

- La aplicación se ejecuta en la máquina de la persona y se abre en el navegador.
- El proyecto aporta su carpeta, estado de fundación, fichas y documentos. Documentos ofrece lectura.
- La administración de instalación, desinstalación y restauración sigue el flujo de vista previa y backup del instalador.

## Capabilities and Constraints

- Los datos deben tener una fuente real. La interfaz indica «No disponible» cuando corresponde.
- Abrir un proyecto no escribe en su carpeta. La GUI no lee, guarda ni transmite credenciales de agentes.
- Los agentes pueden enviar contenido a su proveedor. La interfaz debe distinguir ese comportamiento del funcionamiento local de Active Stack.
- Recargar durante un turno debe conservar los eventos sin perderlos ni duplicarlos.

## Brand Commitments

El producto se llama Active Stack y usa un cuadrado violeta con las iniciales blancas «AS». La interfaz tiene textos en español e inglés.

## Evidence on Hand

- Alcance, recorridos y criterios de aceptación en [propuesta de la GUI](docs/gui/propuesta.md).
- Sistema de diseño aprobado en [design-system](design-system/README.md).
- Hallazgos y comprobaciones de la fase en [Estado](docs/gui/Estado.md).
