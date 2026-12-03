//go:build windows

package drivers

import (
	"os/exec"
	"testing"

	"golang.org/x/sys/windows"
)

func TestHideConsoleSetsCreateNoWindow(t *testing.T) {
	cmd := exec.Command("cmd")
	HideConsole(cmd)
	attr := cmd.SysProcAttr
	if attr == nil || attr.CreationFlags&windows.CREATE_NO_WINDOW == 0 {
		t.Fatalf("SysProcAttr = %+v", cmd.SysProcAttr)
	}
}
