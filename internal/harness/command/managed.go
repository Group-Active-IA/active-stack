package command

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/backup"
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

func installManaged(id, base, commandsDir, relPath, backupBase, backupDir string, content []byte) (Result, func() error, error) {
	dest := filepath.Join(commandsDir, relPath)
	result := Result{CommandPath: dest}
	root, leaf, err := openCommandParent(base, dest, true)
	if err != nil {
		return Result{}, nil, fmt.Errorf("open command %q: %w", dest, err)
	}
	defer root.Close()

	wanted := managedContent(id, content)
	current, mode, err := readManagedCommand(root, leaf)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if err := snapshotManaged(backupBase, backupDir, dest, nil, 0, wanted); err != nil {
			return Result{}, nil, err
		}
		info, err := writeNewCommand(root, leaf, wanted, 0644)
		if err != nil {
			return Result{}, nil, err
		}
		return result, undoManaged(base, dest, info, wanted, nil, 0), nil
	case err != nil:
		return Result{}, nil, fmt.Errorf("read command %q: %w", dest, err)
	case bytes.Equal(current, wanted):
		result.AlreadyInstalled = true
		return result, nil, nil
	case !hasManagedContent(id, current):
		return Result{}, nil, fmt.Errorf("refusing to overwrite %q: %w", dest, errUnmanaged)
	}

	if err := snapshotManaged(backupBase, backupDir, dest, current, mode, wanted); err != nil {
		return Result{}, nil, err
	}
	info, err := replaceManaged(root, leaf, current, wanted, mode)
	if err != nil {
		return Result{}, nil, err
	}
	return result, undoManaged(base, dest, info, wanted, current, mode), nil
}

func replaceManaged(root *os.Root, relPath string, expected, wanted []byte, mode fs.FileMode) (fs.FileInfo, error) {
	tmp := filepath.Join(filepath.Dir(relPath), ".active-stack-command-"+rand.Text()+".tmp")
	var info fs.FileInfo
	if wanted != nil {
		var err error
		info, err = writeNewCommand(root, tmp, wanted, mode)
		if err != nil {
			return nil, err
		}
		defer root.Remove(tmp)
	}
	latest, _, err := readManagedCommand(root, relPath)
	if err != nil || !bytes.Equal(latest, expected) {
		return nil, fmt.Errorf("command %q changed before replacement", relPath)
	}
	if wanted == nil {
		return nil, root.Remove(relPath)
	}
	return info, root.Rename(tmp, relPath)
}

func undoManaged(base, dest string, identity fs.FileInfo, expected, previous []byte, mode fs.FileMode) func() error {
	return func() error {
		root, leaf, err := openCommandParent(base, dest, false)
		if err != nil {
			return err
		}
		defer root.Close()
		if expected == nil {
			info, err := root.Stat(".")
			if err != nil || !os.SameFile(info, identity) {
				return fmt.Errorf("preserved replacement directory for %q", dest)
			}
			_, err = writeNewCommand(root, leaf, previous, mode)
			return err
		}
		info, err := root.Lstat(leaf)
		if err != nil || !os.SameFile(info, identity) {
			return fmt.Errorf("preserved changed command %q", dest)
		}
		_, err = replaceManaged(root, leaf, expected, previous, mode)
		return err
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

func writeNewCommand(root *os.Root, relPath string, content []byte, mode fs.FileMode) (fs.FileInfo, error) {
	file, err := root.OpenFile(relPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return nil, err
	}
	info, statErr := file.Stat()
	_, writeErr := file.Write(content)
	err = errors.Join(statErr, writeErr, file.Close())
	if err != nil && info != nil {
		// Only clean up the inode created by this invocation on a failed write.
		if current, statErr := root.Lstat(relPath); statErr == nil && os.SameFile(info, current) {
			_ = root.Remove(relPath)
		}
	}
	return info, err
}

// RemoveManaged removes a bundled file only if its ownership footer still
// matches its contents. It preserves missing, unrelated and user-edited files.
func RemoveManaged(id, commandsDir, relPath string) error {
	_, err := removeManaged(id, filepath.Dir(commandsDir), commandsDir, relPath, "")
	return err
}

// RemoveManagedWithRollback backs up actual removals and returns their guarded inverse.
func RemoveManagedWithRollback(homeDir string, adapters []AgentAdapter) (func() error, error) {
	var changes []func() error
	for _, adapter := range adapters {
		dir := adapter.CommandsDir(homeDir)
		rel := RelPathForHarness(GUICommand, adapter.VariantKey())
		if dir == "" || rel == "" {
			continue
		}
		undo, err := removeManaged(GUICommand, homeDir, dir, rel, ManagedBackupDir(homeDir))
		if err != nil {
			return nil, rollbackChanges(fmt.Errorf("agent %q: %w", adapter.Agent(), err), changes)
		}
		if undo != nil {
			changes = append(changes, undo)
		}
	}
	return func() error { return rollbackChanges(nil, changes) }, nil
}

func removeManaged(id, base, commandsDir, relPath, backupDir string) (func() error, error) {
	if id != GUICommand || (relPath != RelPathForHarness(id, "claude") && relPath != RelPathForHarness(id, "opencode")) {
		return nil, fmt.Errorf("command file %q does not belong to managed harness %q", relPath, id)
	}
	dest := filepath.Join(commandsDir, relPath)
	root, leaf, err := openCommandParent(base, dest, false)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errUnmanaged) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()

	content, mode, err := readManagedCommand(root, leaf)
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, errUnmanaged):
		return nil, nil
	case err != nil:
		return nil, err
	case !hasManagedContent(id, content):
		return nil, nil
	}
	identity, err := root.Stat(".")
	if err != nil {
		return nil, err
	}
	if backupDir != "" {
		if err := snapshotManaged(base, backupDir, dest, content, mode, nil); err != nil {
			return nil, err
		}
	}
	if _, err := replaceManaged(root, leaf, content, nil, 0); err != nil {
		return nil, err
	}
	return undoManaged(base, dest, identity, nil, content, mode), nil
}

// openCommandParent walks real directories below the chosen home/project root.
// Every opened directory is checked against the entry observed without following links.
func openCommandParent(base, dest string, create bool) (*os.Root, string, error) {
	rel, err := filepath.Rel(base, dest)
	if err != nil || !filepath.IsLocal(rel) || rel == "." {
		return nil, "", fmt.Errorf("command path %q is outside %q", dest, base)
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return nil, "", err
	}
	parts := strings.Split(rel, string(filepath.Separator))
	for _, part := range parts[:len(parts)-1] {
		child, err := openCommandDirectory(root, part, create)
		root.Close()
		if err != nil {
			return nil, "", err
		}
		root = child
	}
	return root, parts[len(parts)-1], nil
}

func openCommandDirectory(root *os.Root, part string, create bool) (*os.Root, error) {
	info, err := root.Lstat(part)
	if errors.Is(err, fs.ErrNotExist) && create {
		if err := root.Mkdir(part, 0700); err != nil && !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		info, err = root.Lstat(part)
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("command directory %q: %w", part, errUnmanaged)
	}
	child, err := root.OpenRoot(part)
	if err != nil {
		return nil, err
	}
	actual, err := child.Stat(".")
	if err != nil || !os.SameFile(info, actual) {
		child.Close()
		return nil, fmt.Errorf("command directory %q changed while opening", part)
	}
	return child, nil
}

// ManagedBackupDir stores command snapshots alongside the GUI's restore points.
func ManagedBackupDir(home string) string {
	return filepath.Join(home, ".active-stack", "backups", "gui", "snapshots")
}

// ManagedTargets reports command paths for review without opening the files.
func ManagedTargets(base string, adapters []AgentAdapter) []string {
	var paths []string
	for _, adapter := range adapters {
		dir := adapter.CommandsDir(base)
		rel := RelPathForHarness(GUICommand, adapter.VariantKey())
		if dir != "" && rel != "" {
			paths = append(paths, filepath.Join(dir, rel))
		}
	}
	return paths
}

// snapshotManaged persists the bytes already read by the confined reader.
// OriginalPath is a restore destination only. It is never reopened to back up.
func snapshotManaged(base, backupDir, dest string, previous []byte, mode fs.FileMode, expected []byte) error {
	id := "ui-command-" + rand.Text()
	dir := filepath.Join(backupDir, id)
	root, leaf, err := openCommandParent(base, filepath.Join(dir, backup.ManifestFilename), true)
	if err != nil {
		return fmt.Errorf("open backup for %q: %w", dest, err)
	}
	defer root.Close()
	entry := backup.ManifestEntry{OriginalPath: dest, Existed: previous != nil, Mode: uint32(mode)}
	m := backup.Manifest{
		ID: id, RootDir: dir, CreatedAt: time.Now().UTC(),
		Description: "Active Stack GUI command", Entries: []backup.ManifestEntry{entry},
	}
	if entry.Existed {
		m.FileCount = 1
		m.Entries[0].SnapshotPath = filepath.Join(dir, "command.md")
		if _, err := writeNewCommand(root, "command.md", previous, 0600); err != nil {
			return err
		}
	}
	if expected != nil {
		m.Source = backup.BackupSourceInstall
		m.GuardPersistentRestore(dest, sha256.Sum256(expected))
	}
	content, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if _, err := writeNewCommand(root, "manifest.tmp", append(content, '\n'), 0600); err != nil {
		return err
	}
	defer root.Remove("manifest.tmp")
	return root.Rename("manifest.tmp", leaf)
}
