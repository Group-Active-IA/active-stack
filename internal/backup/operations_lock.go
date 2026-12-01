package backup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const operationsLockFile = "operations.lock"

// Keep a stable lock file. Removing it would allow processes that opened the
// previous inode to hold a different lock from future callers.
func (o Operations) lockOperations(write bool) (func(), error) {
	if err := o.checkPath(o.root(), true, true); err != nil {
		return nil, err
	}
	relative, err := filepath.Rel(o.home, o.root())
	if err != nil {
		return nil, err
	}
	home, err := os.OpenRoot(o.home)
	if !write && errors.Is(err, os.ErrNotExist) {
		return func() {}, nil
	}
	if err != nil {
		return nil, err
	}
	defer home.Close()
	if write {
		if err := home.MkdirAll(relative, 0o700); err != nil {
			return nil, err
		}
	}
	dir, err := home.OpenRoot(relative)
	if !write && errors.Is(err, os.ErrNotExist) {
		return func() {}, nil
	}
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	info, err := dir.Lstat(operationsLockFile)
	if err == nil && !info.Mode().IsRegular() {
		return nil, errors.New("backup operation lock is not a regular file")
	}
	if !errors.Is(err, os.ErrNotExist) && err != nil {
		return nil, err
	}
	flags := os.O_RDONLY
	if write {
		flags = os.O_CREATE | os.O_RDWR
	}
	file, err := dir.OpenFile(operationsLockFile, flags, 0o600)
	if !write && errors.Is(err, os.ErrNotExist) {
		return func() {}, nil
	}
	if err != nil {
		return nil, err
	}
	opened, err := file.Stat()
	current, currentErr := dir.Lstat(operationsLockFile)
	if err != nil || currentErr != nil || !opened.Mode().IsRegular() || !os.SameFile(opened, current) {
		file.Close()
		return nil, errors.New("backup operation lock changed while opening")
	}
	if err := acquireOperationFile(file, write); err != nil {
		file.Close()
		return nil, fmt.Errorf("lock backup operations: %w", err)
	}
	return func() { _ = file.Close() }, nil
}
