//go:build windows

package drivers

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// HideConsole stops Windows from allocating a new console window for cmd when
// it has no console of its own to inherit, which happens whenever the panel
// itself was launched detached. The child's stdio is already redirected
// through pipes, so the allocated console would only ever show up empty.
func HideConsole(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
}
