package backup

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/filemerge"
)

// Operations manages explicit configuration backups for the GUI.
type Operations struct {
	home string
}

type OperationRecord struct {
	ID         string    `json:"id"`
	Action     string    `json:"action"`
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at,omitzero"`
	Status     string    `json:"status"`
	BackupID   string    `json:"backup_id,omitempty"`
	RecoveryID string    `json:"recovery_id,omitempty"`
}

func NewOperations(home string) Operations {
	return Operations{home: home}
}

func (o Operations) store() string {
	return filepath.Join(o.home, ".active-stack", "backups")
}

func (o Operations) root() string {
	return filepath.Join(o.store(), "gui")
}

// List returns the GUI restore points and the installer and uninstaller slots.
func (o Operations) List() ([]Manifest, error) {
	release, err := o.lockOperations(false)
	if err != nil {
		return nil, err
	}
	defer release()
	return o.list()
}

func (o Operations) list() ([]Manifest, error) {
	if err := o.checkPath(o.root(), true, true); err != nil {
		return nil, err
	}
	snapshots := filepath.Join(o.root(), "snapshots")
	if err := o.checkPath(snapshots, true, true); err != nil {
		return nil, err
	}
	backups, err := ListManifests(snapshots)
	if err != nil {
		return nil, err
	}
	for i := range backups {
		if !filepath.IsLocal(backups[i].ID) || filepath.Base(backups[i].ID) != backups[i].ID ||
			filepath.Join(snapshots, backups[i].ID) != backups[i].RootDir {
			return nil, fmt.Errorf("invalid GUI backup identity %q", backups[i].ID)
		}
	}
	for _, slot := range []string{"install", "uninstall"} {
		dir := filepath.Join(o.store(), slot)
		path := filepath.Join(dir, ManifestFilename)
		if err := o.checkPath(path, false, true); err != nil {
			return nil, err
		}
		m, err := ReadManifest(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if m.RootDir != dir {
			return nil, fmt.Errorf("invalid backup slot %q", slot)
		}
		backups = append(backups, m)
	}
	sort.SliceStable(backups, func(i, j int) bool {
		return backups[i].CreatedAt.After(backups[j].CreatedAt)
	})
	return backups, nil
}

func (o Operations) Create(paths []string, description string) (m Manifest, err error) {
	release, err := o.lockOperations(true)
	if err != nil {
		return m, err
	}
	defer release()

	record, err := o.begin("create", "")
	if err != nil {
		return m, err
	}
	defer func() { err = o.finish(record, err) }()

	if len(paths) == 0 {
		return m, errors.New("select at least one configuration file")
	}
	for _, path := range paths {
		if err := o.checkPath(path, false, false); err != nil {
			return m, err
		}
	}
	m, err = o.snapshot(paths, nil, BackupSourceManual, description)
	record.BackupID = m.ID
	return m, err
}

// Restore returns the retained pre-restore backup, including when applying the
// selected backup fails and recovery has to be attempted.
func (o Operations) Restore(id string) (recovery Manifest, err error) {
	release, err := o.lockOperations(true)
	if err != nil {
		return recovery, err
	}
	defer release()

	record, err := o.begin("restore", id)
	if err != nil {
		return recovery, err
	}
	defer func() { err = o.finish(record, err) }()

	backups, err := o.list()
	if err != nil {
		return recovery, err
	}
	for _, m := range backups {
		if m.ID != id {
			continue
		}
		var paths []string
		dirs := make(map[string]bool)
		for _, e := range m.Entries {
			if err := o.checkPath(e.OriginalPath, e.IsDir, false); err != nil {
				return recovery, err
			}
			paths = append(paths, e.OriginalPath)
			dirs[filepath.Clean(e.OriginalPath)] = e.IsDir
		}
		if err := o.checkSource(m); err != nil {
			return recovery, err
		}
		recovery, err = o.snapshot(paths, dirs, BackupSourcePreRestore, "")
		if err != nil {
			return recovery, err
		}
		record.RecoveryID = recovery.ID
		if err := o.writeRecord(record); err != nil {
			return recovery, err
		}
		if err := restoreConfiguration(m); err != nil {
			recoverErr := restoreConfiguration(recovery)
			if recoverErr != nil {
				err = errors.Join(err, fmt.Errorf("recover from backup %s: %w", recovery.ID, recoverErr))
			}
			return recovery, err
		}
		return recovery, nil
	}
	return recovery, fmt.Errorf("backup %q not found", id)
}

func (o Operations) checkSource(m Manifest) error {
	if m.Compressed {
		for _, e := range m.Entries {
			if !e.Existed || e.IsDir {
				continue
			}
			if !filepath.IsLocal(filepath.FromSlash(e.SnapshotPath)) || e.SnapshotPath == "." {
				return fmt.Errorf("invalid compressed snapshot path %q", e.SnapshotPath)
			}
		}
		return o.checkPath(filepath.Join(m.RootDir, ArchiveFilename), false, true)
	}
	for _, e := range m.Entries {
		if !e.Existed || e.IsDir {
			continue
		}
		rel, err := filepath.Rel(m.RootDir, e.SnapshotPath)
		if err != nil || !filepath.IsLocal(rel) || rel == "." {
			return fmt.Errorf("snapshot file outside backup %q", m.ID)
		}
		if err := o.checkPath(e.SnapshotPath, false, true); err != nil {
			return err
		}
	}
	return nil
}

func restoreConfiguration(m Manifest) error {
	files := make([]ManifestEntry, 0, len(m.Entries))
	var directories []ManifestEntry
	for _, e := range m.Entries {
		if e.IsDir {
			directories = append(directories, e)
		} else {
			files = append(files, e)
		}
	}
	sort.SliceStable(directories, func(i, j int) bool {
		return len(directories[i].OriginalPath) < len(directories[j].OriginalPath)
	})
	for _, e := range directories {
		if e.Existed && m.Source == BackupSourcePreRestore {
			if err := os.MkdirAll(e.OriginalPath, os.FileMode(e.Mode).Perm()); err != nil {
				return err
			}
		}
	}
	m.Entries = files
	if err := (RestoreService{}).Restore(m); err != nil {
		return err
	}
	for i := len(directories) - 1; i >= 0; i-- {
		e := directories[i]
		if !e.Existed {
			info, err := os.Lstat(e.OriginalPath)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return err
			}
			if !info.IsDir() {
				return fmt.Errorf("restore destination is no longer a directory %q", e.OriginalPath)
			}
			// Removing only empty directories preserves unrelated files.
			if err := os.Remove(e.OriginalPath); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
	}
	return nil
}

func (o Operations) snapshot(paths []string, hints map[string]bool, source BackupSource, description string) (Manifest, error) {
	root := filepath.Join(o.root(), "snapshots")
	if err := o.checkPath(root, true, true); err != nil {
		return Manifest{}, err
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return Manifest{}, err
	}
	dir, err := os.MkdirTemp(root, string(source)+"-")
	if err != nil {
		return Manifest{}, err
	}
	uniquePaths := make([]string, 0, len(paths))
	seen := make(map[string]bool)
	for _, path := range paths {
		path = filepath.Clean(path)
		if !seen[path] {
			uniquePaths = append(uniquePaths, path)
			seen[path] = true
		}
	}
	m, err := NewSnapshotter().CreateWithDirHints(dir, uniquePaths, hints)
	if err == nil {
		m.Source, m.Description = source, description
		for i, e := range m.Entries {
			if e.Existed && e.IsDir {
				info, statErr := os.Stat(e.OriginalPath)
				if statErr != nil {
					err = statErr
					break
				}
				m.Entries[i].Mode = uint32(info.Mode())
			}
		}
	}
	if err == nil {
		err = WriteManifest(filepath.Join(dir, ManifestFilename), m)
	}
	if err != nil {
		return Manifest{}, errors.Join(err, os.RemoveAll(dir))
	}
	return m, nil
}

// checkPath rejects writable targets outside home, traversal through symbolic
// links, special files and configuration targets overlapping the backup store.
func (o Operations) checkPath(path string, directory, storePath bool) error {
	if !filepath.IsAbs(o.home) || !filepath.IsAbs(path) {
		return fmt.Errorf("backup paths must be absolute: %q", path)
	}
	rel, err := filepath.Rel(o.home, path)
	if err != nil || !filepath.IsLocal(rel) || rel == "." {
		return fmt.Errorf("path outside backup home: %q", path)
	}
	if !storePath {
		inStore, err := filepath.Rel(o.store(), path)
		parent, parentErr := filepath.Rel(path, o.store())
		if (err == nil && filepath.IsLocal(inStore)) || (parentErr == nil && filepath.IsLocal(parent)) {
			return fmt.Errorf("path overlaps backup store: %q", path)
		}
	}
	for current := filepath.Clean(path); current != filepath.Clean(o.home); current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		wantDir := current != filepath.Clean(path) || directory
		if (wantDir && !info.IsDir()) || (!wantDir && !info.Mode().IsRegular()) {
			return fmt.Errorf("unsupported backup path %q", current)
		}
	}
	return nil
}

func (o Operations) begin(action, id string) (OperationRecord, error) {
	history := filepath.Join(o.root(), "history")
	if err := o.checkPath(history, true, true); err != nil {
		return OperationRecord{}, err
	}
	if err := os.MkdirAll(history, 0o700); err != nil {
		return OperationRecord{}, err
	}
	f, err := os.CreateTemp(history, "operation-*.json")
	if err != nil {
		return OperationRecord{}, err
	}
	if err := f.Close(); err != nil {
		return OperationRecord{}, errors.Join(err, os.Remove(f.Name()))
	}
	record := OperationRecord{
		ID: filepath.Base(f.Name()), Action: action, BackupID: id,
		StartedAt: time.Now().UTC(), Status: "started",
	}
	if err := o.writeRecord(record); err != nil {
		return OperationRecord{}, errors.Join(err, os.Remove(f.Name()))
	}
	return record, nil
}

func (o Operations) finish(record OperationRecord, err error) error {
	record.Status = "succeeded"
	if err != nil {
		record.Status = "failed"
	}
	record.FinishedAt = time.Now().UTC()
	return errors.Join(err, o.writeRecord(record))
}

func (o Operations) writeRecord(record OperationRecord) error {
	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}
	_, err = filemerge.WriteFileAtomicPreservingParent(filepath.Join(o.root(), "history", record.ID), raw, 0o600)
	return err
}

func (o Operations) History() ([]OperationRecord, error) {
	release, err := o.lockOperations(false)
	if err != nil {
		return nil, err
	}
	defer release()

	dir := filepath.Join(o.root(), "history")
	if err := o.checkPath(dir, true, true); err != nil {
		return nil, err
	}
	files, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return []OperationRecord{}, nil
	}
	if err != nil {
		return nil, err
	}
	history := make([]OperationRecord, 0, len(files))
	for _, f := range files {
		if !f.Type().IsRegular() || filepath.Ext(f.Name()) != ".json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, f.Name()))
		if err != nil {
			return nil, err
		}
		if len(raw) == 0 {
			continue // A process stopped before writing its attempt.
		}
		var record OperationRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return nil, err
		}
		history = append(history, record)
	}
	sort.SliceStable(history, func(i, j int) bool { return history[i].StartedAt.Before(history[j].StartedAt) })
	return history, nil
}
