//go:build !windows

package providers

import "os"

// POSIX paths have no drive aliases. os.Root and SameFile protect the selected
// identity independently of the filesystem's mount point.
func nativeLocalPath(string, *os.Root) bool { return true }

func distinctProjectVolumes(string, string) bool { return false }
