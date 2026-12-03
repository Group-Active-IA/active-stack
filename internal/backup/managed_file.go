package backup

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ManagedFileSnapshot records a single artifact observed by its installer.
// A nil Before or After means the artifact is absent in that state.
type ManagedFileSnapshot struct {
	Harness string
	Path    string
	Before  []byte
	After   []byte
	Mode    fs.FileMode
}

// ManagedSnapshotDir returns the store used by the GUI backup and restore flow.
func ManagedSnapshotDir(base string) string {
	return filepath.Join(base, ".active-stack", "backups", "gui", "snapshots")
}

// SnapshotManagedFile creates a restore point from bytes already read by the
// caller. The original path is used only as a restore target.
func SnapshotManagedFile(base, snapshotDir string, file ManagedFileSnapshot) error {
	if !filepath.IsLocal(file.Harness) || filepath.Base(file.Harness) != file.Harness {
		return fmt.Errorf("invalid managed harness %q", file.Harness)
	}
	relative, err := filepath.Rel(base, snapshotDir)
	if err != nil || !filepath.IsLocal(relative) || !filepath.IsAbs(file.Path) {
		return fmt.Errorf("invalid managed snapshot paths %q and %q", snapshotDir, file.Path)
	}
	root, err := openSnapshotRoot(base, relative)
	if err != nil {
		return err
	}
	defer root.Close()
	id := file.Harness + "-" + rand.Text()
	if err := root.Mkdir(id, 0700); err != nil {
		return err
	}
	snapshot, err := openSnapshotDirectory(root, id, false)
	if err != nil {
		return err
	}
	defer snapshot.Close()
	dir := filepath.Join(snapshotDir, id)
	entry := ManifestEntry{OriginalPath: file.Path, Existed: file.Before != nil, Mode: uint32(file.Mode)}
	manifest := Manifest{
		ID: id, RootDir: dir, CreatedAt: time.Now().UTC(),
		Description: "Active Stack " + file.Harness,
	}
	if entry.Existed {
		manifest.FileCount = 1
		const filename = "previous"
		entry.SnapshotPath = filepath.Join(dir, filename)
		if err := writeSnapshotFile(snapshot, filename, file.Before); err != nil {
			return err
		}
	}
	manifest.Entries = []ManifestEntry{entry}
	if file.After != nil {
		manifest.Source = BackupSourceInstall
		manifest.GuardPersistentRestore(file.Path, sha256.Sum256(file.After))
	}
	raw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	const pending = "manifest.tmp"
	if err := writeSnapshotFile(snapshot, pending, append(raw, '\n')); err != nil {
		return err
	}
	defer snapshot.Remove(pending)
	return snapshot.Rename(pending, ManifestFilename)
}

func openSnapshotRoot(base, relative string) (*os.Root, error) {
	root, err := os.OpenRoot(base)
	if err != nil {
		return nil, err
	}
	if relative == "." {
		return root, nil
	}
	for _, part := range strings.Split(relative, string(filepath.Separator)) {
		child, err := openSnapshotDirectory(root, part, true)
		root.Close()
		if err != nil {
			return nil, err
		}
		root = child
	}
	return root, nil
}

func openSnapshotDirectory(root *os.Root, name string, create bool) (*os.Root, error) {
	info, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) && create {
		if err := root.Mkdir(name, 0700); err != nil && !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		info, err = root.Lstat(name)
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("invalid snapshot directory %q", name)
	}
	child, err := root.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	actual, err := child.Stat(".")
	if err != nil || !os.SameFile(info, actual) {
		child.Close()
		return nil, fmt.Errorf("snapshot directory %q changed while opening", name)
	}
	return child, nil
}

func writeSnapshotFile(root *os.Root, name string, content []byte) error {
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(content)
	return errors.Join(writeErr, file.Close())
}
