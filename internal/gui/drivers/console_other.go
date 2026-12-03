//go:build !windows

package drivers

import "os/exec"

// HideConsole is a no-op outside Windows: no other supported OS pops up a
// console window for a child process whose stdio is already redirected.
func HideConsole(cmd *exec.Cmd) {}
