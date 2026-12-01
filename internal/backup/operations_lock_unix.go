//go:build darwin || linux || freebsd || netbsd || openbsd || dragonfly || illumos || solaris

package backup

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func acquireOperationFile(file *os.File, write bool) error {
	mode := unix.LOCK_SH
	if write {
		mode = unix.LOCK_EX
	}
	for {
		err := unix.Flock(int(file.Fd()), mode)
		if !errors.Is(err, unix.EINTR) {
			return err
		}
	}
}
