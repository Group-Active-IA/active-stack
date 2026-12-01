//go:build !windows && !darwin && !linux && !freebsd && !netbsd && !openbsd && !dragonfly && !illumos && !solaris

package backup

import (
	"errors"
	"os"
)

func acquireOperationFile(_ *os.File, write bool) error {
	if write {
		return errors.New("backup mutations require OS file locking support")
	}
	return nil
}
