package filemerge

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

type WriteResult struct {
	Changed bool
	Created bool
}

// WriteFileAtomic creates or replaces a file. perm applies to a new file only: an
// existing one keeps its permissions, and so does the parent directory, except
// that the owner gets write access to it when it is missing.
func WriteFileAtomic(path string, content []byte, perm fs.FileMode) (WriteResult, error) {
	if info, err := os.Stat(path); err == nil {
		perm = info.Mode().Perm()
	}
	return writeFileAtomic(path, content, perm, true)
}

// WriteFileAtomicPreservingParent leaves existing directory permissions intact.
// Missing parent directories are created privately, subject to the process umask.
func WriteFileAtomicPreservingParent(path string, content []byte, perm fs.FileMode) (WriteResult, error) {
	return writeFileAtomic(path, content, perm, false)
}

func writeFileAtomic(path string, content []byte, perm fs.FileMode, repairParent bool) (WriteResult, error) {
	if perm == 0 {
		perm = 0o644
	}

	created := false
	existing, err := os.ReadFile(path)
	if err == nil {
		if bytes.Equal(existing, content) {
			return WriteResult{}, nil
		}
	} else if !os.IsNotExist(err) {
		return WriteResult{}, fmt.Errorf("read existing file %q: %w", path, err)
	} else {
		created = true
	}

	dir := filepath.Dir(path)
	parentPerm := fs.FileMode(0o700)
	if repairParent {
		parentPerm = 0o755
	}
	if err := os.MkdirAll(dir, parentPerm); err != nil {
		return WriteResult{}, fmt.Errorf("create parent directories for %q: %w", path, err)
	}
	// Ensure the owner can write in the directory — it may have been created with
	// restricted permissions by a previous installer version. Nobody else gains
	// access: the user may have made the directory private.
	if repairParent {
		info, err := os.Stat(dir)
		if err != nil {
			return WriteResult{}, fmt.Errorf("read permissions of directory for %q: %w", path, err)
		}
		if mode := info.Mode(); mode.Perm()&0o300 != 0o300 {
			if err := os.Chmod(dir, mode|0o300); err != nil {
				return WriteResult{}, fmt.Errorf("set write permission on directory for %q: %w", path, err)
			}
		}
	}

	tmp, err := os.CreateTemp(dir, ".active-stack-*.tmp")
	if err != nil {
		return WriteResult{}, fmt.Errorf("create temp file for %q: %w", path, err)
	}

	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(content); err != nil {
		_ = tmp.Close()
		return WriteResult{}, fmt.Errorf("write temp file for %q: %w", path, err)
	}

	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return WriteResult{}, fmt.Errorf("set permissions on temp file for %q: %w", path, err)
	}

	if err := tmp.Close(); err != nil {
		return WriteResult{}, fmt.Errorf("close temp file for %q: %w", path, err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return WriteResult{}, fmt.Errorf("replace %q atomically: %w", path, err)
	}

	cleanup = false
	return WriteResult{Changed: true, Created: created}, nil
}
