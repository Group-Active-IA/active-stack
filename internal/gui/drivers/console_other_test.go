//go:build !windows

package drivers

import (
	"os/exec"
	"testing"
)

func TestHideConsoleIsNoopOutsideWindows(t *testing.T) {
	cmd := exec.Command("true")
	HideConsole(cmd)
	if cmd.SysProcAttr != nil {
		t.Fatalf("SysProcAttr = %+v", cmd.SysProcAttr)
	}
}
