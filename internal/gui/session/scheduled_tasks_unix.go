//go:build darwin || linux || freebsd || netbsd || openbsd || dragonfly || illumos || solaris

package session

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func lockScheduledState(file *os.File) error {
	for {
		err := unix.Flock(int(file.Fd()), unix.LOCK_EX)
		if !errors.Is(err, unix.EINTR) {
			return err
		}
	}
}

func syncScheduledStateDir(root *os.Root) error {
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
