package codex

import (
	"errors"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

func isolatedMachineConfigAbsent() bool {
	caller, err := user.Current()
	if err != nil || !filepath.IsLocal(caller.Username) {
		return false
	}
	const domain = "com.openai.codex.plist"
	for _, path := range []string{
		"/etc/codex",
		filepath.Join("/Library/Preferences", domain),
		filepath.Join("/Library/Managed Preferences", domain),
		filepath.Join("/Library/Managed Preferences", caller.Username, domain),
	} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			return false
		}
	}
	return true
}

func isolateScheduledProcess(proc *exec.Cmd) {
	proc.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	proc.Cancel = func() error {
		err := unix.Kill(-proc.Process.Pid, unix.SIGKILL)
		if errors.Is(err, unix.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
}

func isolatedProcessGroupGone(proc *exec.Cmd) bool {
	return errors.Is(unix.Kill(-proc.Process.Pid, 0), unix.ESRCH)
}
