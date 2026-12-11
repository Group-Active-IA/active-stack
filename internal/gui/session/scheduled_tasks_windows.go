package session

import (
	"os"

	"golang.org/x/sys/windows"
)

func lockScheduledState(file *os.File) error {
	var offset windows.Overlapped
	return windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, &offset)
}

// The staged file is flushed before the rooted NT rename. Windows does not
// support fsync of a directory handle opened by os.Root.
func syncScheduledStateDir(_ *os.Root) error { return nil }
