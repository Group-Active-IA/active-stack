// Package app es la capa de aplicación compartida de Active Stack: expone las
// operaciones del motor (detección de máquina y agentes, opciones de
// instalación y desinstalación, starters, backups e instalación/
// desinstalación) sin JSON, sin flags de línea de comandos y sin
// os.Stdout/os.Stdin. La consumen hoy, o la consumirán, los transportes:
// cmd/active-stack/headless (contrato de Windows) e internal/gui (GUI-02 en
// adelante). internal/tui no se migra en este change (design.md D10).
//
// # Regla de dependencia de un solo sentido
//
// internal/app importa SOLO internal/{model,install,uninstall,backup,
// pipeline,system,verify,i18n} y la biblioteca estándar. internal/app NO
// importa, directa ni transitivamente:
//
//   - cmd/active-stack
//   - cmd/active-stack/headless
//   - internal/tui (ni sus subpaquetes)
//   - internal/gui (ni sus subpaquetes)
//
// Esta regla es de un solo sentido: los transportes (headless, gui, la raíz
// de composición en package main) importan internal/app, pero internal/app
// nunca importa de vuelta hacia ellos. La verificación automática vive en
// deps_test.go (TestAppPackageHasNoForbiddenImports), que corre
// `go list -deps -f '{{.ImportPath}}' .` sobre este paquete y falla si
// aparece alguno de los paquetes prohibidos, comparando por segmento
// completo de ruta (design.md D1).
//
// # Operaciones previstas
//
// Lectura y resolución, sin efectos:
//
//   - DetectAgents    — agentes del sistema detectados, sin filtrar por adaptador.
//   - DetectMachine   — detección de sistema y dependencias, con detector inyectable.
//   - InstallOptions  — universo del selector de instalación, localizado.
//   - UninstallOptions — modos de instalación y estrategias de desinstalación, localizados.
//   - ListStarters        — catálogo de starters, localizado.
//   - ResolveStarterInstall — arneses y MCP que resuelve un starter para los agentes dados.
//   - ListBackups     — backups de las ranuras install y uninstall, localizado.
//
// Ejecución, con efectos sobre la configuración del agente (siempre con
// snapshot y reversión a cargo del motor):
//
//   - BackupAction — restaurar, borrar o renombrar un backup por id.
//   - Install       — armar el plan, correr la guarda de dependencias, ejecutar y revertir ante fallo.
//   - Uninstall     — armar el plan, ejecutar y revertir ante fallo.
//
// Los nombres y firmas definitivos de estas funciones y de sus tipos de
// entrada y salida (InstallRequest, UninstallRequest, InstallOutcome,
// UninstallOutcome, InstallOptionSet, UninstallOptionSet, BackupInfo,
// StarterInfo, Machine, MachineDeps, StarterCatalog) se cierran en la fase
// RED de los grupos 4 y 5 de tasks.md, sin lógica real todavía en este grupo
// (design.md D3).
package app

import (
	"errors"

	"github.com/Group-Active-IA/active-stack/internal/install"
	"github.com/Group-Active-IA/active-stack/internal/pipeline"
)

// Observer recibe el avance de Install o Uninstall mientras corre el plan.
// Es la única vía por la que app emite eventos durante la ejecución; todo lo
// demás (plan fallido, dry-run, guarda, fallo y reversión) se devuelve en el
// Outcome correspondiente (design.md D3, D4).
type Observer interface {
	OnProgress(event pipeline.ProgressEvent)
}

// DownloadObserver es una interfaz OPCIONAL que un Observer puede implementar
// además de Observer para recibir los eventos de descarga de un arnés
// externo. app.Install solo asigna la devolución de descarga del motor
// (opts.OnDownload) cuando el Observer recibido también implementa
// DownloadObserver; si no la implementa, esa devolución queda nula, igual
// que hoy en la ruta de terminal (design.md D3, "Descargas").
type DownloadObserver interface {
	OnDownload(event install.DownloadEvent)
}

// StepRef identifica un paso del plan por su etapa y su id, sin más datos.
// Los Outcome de Install y Uninstall lo usan para listar los pasos
// previstos, sin texto (design.md D3).
type StepRef struct {
	Stage string
	ID    string
}

// BackupListError envuelve el error de leer el almacén de backups. El
// transporte (headless) lo reconstruye como el mensaje "list backups: %v"
// (design.md D8). No lleva lógica propia más allá de envolver y desenvolver
// el error original.
type BackupListError struct {
	Err error
}

func (e *BackupListError) Error() string {
	if e == nil || e.Err == nil {
		return "list backups"
	}
	return "list backups: " + e.Err.Error()
}

func (e *BackupListError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// ErrBackupNotFound y ErrUnknownBackupAction son las otras dos familias de
// error de BackupAction (design.md D8): un id de backup inexistente
// (ErrBackupNotFound) gana sobre una acción desconocida (ErrUnknownBackupAction)
// cuando ambas condiciones se dan a la vez, igual que hoy en
// windows_backups_action.go. BackupAction puede devolver además el error
// crudo de restaurar, borrar o renombrar, sin envolver en ninguno de estos
// dos.
var (
	ErrBackupNotFound      = errors.New("backup not found")
	ErrUnknownBackupAction = errors.New("unknown backup action")
)
