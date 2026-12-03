//go:build darwin || linux

package session

import (
	"os"

	"golang.org/x/sys/unix"
)

func tryClaudeQuotaWriteLock(f *os.File) bool {
	return unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB) == nil
}
