//go:build unix

package providers

import "golang.org/x/sys/unix"

// Reject final symlinks and avoid waiting on a FIFO that replaced a checked file.
const projectReadFlags = unix.O_NOFOLLOW | unix.O_NONBLOCK
