package command

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const maxManagedCommandBytes = 256 << 10

var errUnmanaged = errors.New("command file is not managed by Active Stack or was edited")

// The footer leaves the Markdown and frontmatter intact, while its digest lets
// upgrades recognize previous bundled content and preserve user edits.
func managedFooter(id string, content []byte) []byte {
	return fmt.Appendf(nil, "\n<!-- active-stack:command:%s sha256=%x -->\n", id, sha256.Sum256(content))
}

func managedContent(id string, content []byte) []byte {
	return append(bytes.Clone(content), managedFooter(id, content)...)
}

func hasManagedContent(id string, content []byte) bool {
	start := bytes.LastIndex(content, []byte("\n<!-- active-stack:command:"+id+" sha256="))
	return start >= 0 && bytes.Equal(content[start:], managedFooter(id, content[:start]))
}

func readManagedCommand(root *os.Root, relPath string) ([]byte, fs.FileMode, error) {
	info, err := root.Lstat(relPath)
	if err != nil {
		return nil, 0, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxManagedCommandBytes {
		return nil, 0, errUnmanaged
	}
	file, err := root.Open(relPath)
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()
	actual, err := file.Stat()
	if err != nil {
		return nil, 0, err
	}
	if !os.SameFile(info, actual) || !actual.Mode().IsRegular() {
		return nil, 0, errUnmanaged
	}
	content, err := io.ReadAll(io.LimitReader(file, maxManagedCommandBytes+1))
	if len(content) > maxManagedCommandBytes {
		return nil, 0, errUnmanaged
	}
	return content, info.Mode().Perm(), err
}

func installManaged(id, variant, commandsDir, relPath, backupDir string, content []byte) (Result, func() error, error) {
	dest := filepath.Join(commandsDir, relPath)
	result := Result{CommandPath: dest}
	if err := os.MkdirAll(commandsDir, 0700); err != nil {
		return Result{}, nil, err
	}
	root, err := os.OpenRoot(commandsDir)
	if err != nil {
		return Result{}, nil, err
	}
	defer root.Close()

	wanted := managedContent(id, content)
	current, mode, err := readManagedCommand(root, relPath)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if err := root.MkdirAll(filepath.Dir(relPath), 0700); err != nil {
			return Result{}, nil, err
		}
		if err := writeNewCommand(root, relPath, wanted, 0644); err != nil {
			return Result{}, nil, err
		}
		return result, undoManaged(commandsDir, relPath, wanted, nil, 0), nil
	case err != nil:
		return Result{}, nil, fmt.Errorf("read command %q: %w", dest, err)
	case bytes.Equal(current, wanted):
		result.AlreadyInstalled = true
		return result, nil, nil
	case !hasManagedContent(id, current):
		return Result{}, nil, fmt.Errorf("refusing to overwrite %q: %w", dest, errUnmanaged)
	}

	if err := snapshotCommandFile(backupDir, dest, variant); err != nil {
		return Result{}, nil, err
	}
	if err := replaceManaged(root, relPath, current, wanted, mode); err != nil {
		return Result{}, nil, err
	}
	return result, undoManaged(commandsDir, relPath, wanted, current, mode), nil
}

func replaceManaged(root *os.Root, relPath string, expected, wanted []byte, mode fs.FileMode) error {
	tmp := filepath.Join(filepath.Dir(relPath), ".active-stack-command-"+rand.Text()+".tmp")
	if wanted != nil {
		if err := writeNewCommand(root, tmp, wanted, mode); err != nil {
			return err
		}
		defer root.Remove(tmp)
	}
	latest, _, err := readManagedCommand(root, relPath)
	if err != nil || !bytes.Equal(latest, expected) {
		return fmt.Errorf("command %q changed before replacement", relPath)
	}
	if wanted == nil {
		return root.Remove(relPath)
	}
	return root.Rename(tmp, relPath)
}

func undoManaged(commandsDir, relPath string, expected, previous []byte, mode fs.FileMode) func() error {
	return func() error {
		root, err := os.OpenRoot(commandsDir)
		if err != nil {
			return err
		}
		defer root.Close()
		if expected == nil {
			// Exclusive creation preserves a file put there after our removal.
			return writeNewCommand(root, relPath, previous, mode)
		}
		return replaceManaged(root, relPath, expected, previous, mode)
	}
}

func rollbackChanges(cause error, changes []func() error) error {
	for i := len(changes) - 1; i >= 0; i-- {
		if err := changes[i](); err != nil {
			cause = errors.Join(cause, fmt.Errorf("rollback command: %w", err))
		}
	}
	return cause
}

func writeNewCommand(root *os.Root, relPath string, content []byte, mode fs.FileMode) error {
	file, err := root.OpenFile(relPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	info, _ := file.Stat()
	_, err = file.Write(content)
	err = errors.Join(err, file.Close())
	if err != nil && info != nil {
		// Only clean up the inode created by this invocation on a failed write.
		if current, statErr := root.Lstat(relPath); statErr == nil && os.SameFile(info, current) {
			_ = root.Remove(relPath)
		}
	}
	return err
}

// RemoveManaged removes a bundled file only if its ownership footer still
// matches its contents. It preserves missing, unrelated and user-edited files.
func RemoveManaged(id, commandsDir, relPath string) error {
	_, err := removeManaged(id, commandsDir, relPath)
	return err
}

// RemoveManagedForAdapters rolls back earlier removals if a later client fails.
func RemoveManagedForAdapters(id, homeDir string, adapters []AgentAdapter) error {
	var changes []func() error
	for _, adapter := range adapters {
		dir := adapter.CommandsDir(homeDir)
		rel := RelPathForHarness(id, adapter.VariantKey())
		if dir == "" || rel == "" {
			continue
		}
		undo, err := removeManaged(id, dir, rel)
		if err != nil {
			return rollbackChanges(fmt.Errorf("agent %q: %w", adapter.Agent(), err), changes)
		}
		if undo != nil {
			changes = append(changes, undo)
		}
	}
	return nil
}

func removeManaged(id, commandsDir, relPath string) (func() error, error) {
	if id != GUICommand || (relPath != RelPathForHarness(id, "claude") && relPath != RelPathForHarness(id, "opencode")) {
		return nil, fmt.Errorf("command file %q does not belong to managed harness %q", relPath, id)
	}
	root, err := os.OpenRoot(commandsDir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()

	content, mode, err := readManagedCommand(root, relPath)
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, errUnmanaged):
		return nil, nil
	case err != nil:
		return nil, err
	case !hasManagedContent(id, content):
		return nil, nil
	}
	if err := replaceManaged(root, relPath, content, nil, 0); err != nil {
		return nil, err
	}
	return undoManaged(commandsDir, relPath, nil, content, mode), nil
}
