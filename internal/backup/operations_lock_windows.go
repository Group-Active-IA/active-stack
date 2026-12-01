package backup

import (
	"os"

	"golang.org/x/sys/windows"
)

func acquireOperationFile(file *os.File, write bool) error {
	var flags uint32
	if write {
		flags = windows.LOCKFILE_EXCLUSIVE_LOCK
	}
	var offset windows.Overlapped
	return windows.LockFileEx(windows.Handle(file.Fd()), flags, 0, 1, 0, &offset)
}
