package launchproc

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

func detach(cmd *exec.Cmd) error {
	// CREATE_NO_WINDOW (not DETACHED_PROCESS) so the worker still owns a real,
	// merely invisible console. DETACHED_PROCESS leaves it with none at all,
	// which forces Windows to allocate a fresh, visible console for every
	// further console-subsystem child it spawns without its own creation
	// flags (git, agent-detection probes, the claude/codex drivers) — one
	// flashing window per call, cascading all the way down the process tree.
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_NO_WINDOW | windows.CREATE_NEW_PROCESS_GROUP,
	}
	return nil
}
