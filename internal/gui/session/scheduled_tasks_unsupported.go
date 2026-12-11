//go:build !darwin && !linux && !windows && !freebsd && !netbsd && !openbsd && !dragonfly && !illumos && !solaris

package session

import "os"

func lockScheduledState(_ *os.File) error    { return ErrUnavailable }
func syncScheduledStateDir(_ *os.Root) error { return ErrUnavailable }
