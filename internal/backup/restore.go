package backup

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Group-Active-IA/active-stack/internal/filemerge"
)

type RestoreService struct{}

type rollbackGuard struct {
	expected [sha256.Size]byte
	restored bool
	absent   bool
}

// GuardRollback associates a live install snapshot with the bytes written by
// the installer. A manually loaded snapshot has no live rollback guards.
func (m *Manifest) GuardRollback(path string, expected [sha256.Size]byte) {
	if m.rollbackGuards == nil {
		m.rollbackGuards = make(map[string]*rollbackGuard)
	}
	m.rollbackGuards[filepath.Clean(path)] = &rollbackGuard{expected: expected}
}

// GuardRollbackAbsent protects a removed file against a later recreation.
func (m *Manifest) GuardRollbackAbsent(path string) {
	if m.rollbackGuards == nil {
		m.rollbackGuards = make(map[string]*rollbackGuard)
	}
	m.rollbackGuards[filepath.Clean(path)] = &rollbackGuard{absent: true}
}

// AlreadyRestored reports whether an earlier rollback step that shares this
// snapshot put the guarded file back.
func (m *Manifest) AlreadyRestored(path string) bool {
	guard := m.rollbackGuards[filepath.Clean(path)]
	return guard != nil && guard.restored
}

// TrackInstallerWrites lets a later step of the same install write a guarded
// file. Call the returned function when the step ends: the files that were as
// the installer had left them take their new content as the expected one. A file
// that the user changed before the step stays protected.
func (m *Manifest) TrackInstallerWrites() func() {
	var untouched []string
	for path, guard := range m.rollbackGuards {
		if guard.matches(path) {
			untouched = append(untouched, path)
		}
	}
	return func() {
		for _, path := range untouched {
			raw, err := os.ReadFile(path)
			switch {
			case err == nil:
				m.GuardRollback(path, sha256.Sum256(raw))
			case os.IsNotExist(err):
				m.GuardRollbackAbsent(path)
			}
		}
	}
}

func (g *rollbackGuard) matches(path string) bool {
	raw, err := os.ReadFile(path)
	if g.absent {
		return os.IsNotExist(err)
	}
	return err == nil && sha256.Sum256(raw) == g.expected
}

// Step is a rollback step of the pipeline.
type Step interface {
	ID() string
	Run() error
	Rollback() error
}

// Track returns the step, telling the shared snapshot that what it writes comes
// from the installer. Several steps write the same file (AGENTS.md,
// config.toml), and without this the rollback takes the second write for an edit
// of the user.
func (m *Manifest) Track(step Step) Step { return &trackedStep{step, m} }

type trackedStep struct {
	Step
	manifest *Manifest
}

func (s *trackedStep) Run() error {
	defer s.manifest.TrackInstallerWrites()()
	return s.Step.Run()
}

// GuardPersistentRestore protects a file using the expected post-install bytes.
// Persist the manifest after every successfully recorded installation operation.
func (m *Manifest) GuardPersistentRestore(path string, expected [sha256.Size]byte) {
	if m.RestoreGuards == nil {
		m.RestoreGuards = make(map[string][sha256.Size]byte)
	}
	m.RestoreGuards[filepath.Clean(path)] = expected
	m.RestoreGuardVersion = 1
}

func (s RestoreService) Restore(manifest Manifest) error {
	if manifest.RestoreGuardVersion != 0 || manifest.RestoreGuards != nil {
		return s.restoreProtected(manifest)
	}
	entries := manifest.Entries
	var conflicts error
	if len(manifest.rollbackGuards) != 0 {
		entries = make([]ManifestEntry, 0, len(manifest.Entries))
		excluded := make(map[string]bool)
		for path, guard := range manifest.rollbackGuards {
			if !guard.restored && !guard.matches(path) {
				conflicts = errors.Join(conflicts, fmt.Errorf("preserved %q because it changed after installation; backup at %q", path, manifest.RootDir))
				excluded[path] = true
			} else if guard.restored {
				excluded[path] = true
			}
		}
		for _, entry := range manifest.Entries {
			path := filepath.Clean(entry.OriginalPath)
			skip := excluded[path]
			if entry.IsDir && !entry.Existed {
				for protected := range excluded {
					skip = skip || strings.HasPrefix(protected, path+string(filepath.Separator))
				}
			}
			if !skip {
				entries = append(entries, entry)
			}
		}
	}
	manifest.Entries = entries
	var err error
	if manifest.Compressed {
		err = s.restoreCompressed(manifest)
	} else {
		err = s.restorePlain(manifest)
	}
	return errors.Join(conflicts, err)
}

// restoreCompressed handles backups where Compressed==true.
// It extracts the tar.gz archive into a temp directory, then restores each
// entry by resolving the relative SnapshotPath inside that temp directory.
func (s RestoreService) restoreCompressed(manifest Manifest) error {
	tempDir, err := os.MkdirTemp("", "active-stack-restore-*")
	if err != nil {
		return fmt.Errorf("create temp restore dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	archivePath := filepath.Join(manifest.RootDir, ArchiveFilename)
	if _, err := ExtractArchive(archivePath, tempDir); err != nil {
		return fmt.Errorf("extract archive %q: %w", archivePath, err)
	}

	return s.restoreEntries(manifest, func(entry ManifestEntry) (string, error) {
		// SnapshotPath must be relative inside the archive (e.g. "files/.config/foo.json").
		// An absolute path would cause filepath.Join to ignore tempDir, reading from
		// the live filesystem instead of the extraction directory.
		if filepath.IsAbs(entry.SnapshotPath) {
			return "", fmt.Errorf("manifest entry %q has absolute SnapshotPath %q, expected relative", entry.OriginalPath, entry.SnapshotPath)
		}
		return filepath.Join(tempDir, filepath.FromSlash(entry.SnapshotPath)), nil
	})
}

// restorePlain handles old-style backups where Compressed==false.
// SnapshotPath is an absolute path to a plain file on disk.
func (s RestoreService) restorePlain(manifest Manifest) error {
	return s.restoreEntries(manifest, func(entry ManifestEntry) (string, error) { return entry.SnapshotPath, nil })
}

// restoreEntries restores every entry it can. One that fails does not stop the
// others, and the error names all of them.
func (s RestoreService) restoreEntries(manifest Manifest, snapshotOf func(ManifestEntry) (string, error)) error {
	var shared []string
	var failed error
	for _, entry := range manifest.Entries {
		guard := manifest.rollbackGuards[filepath.Clean(entry.OriginalPath)]
		var err error
		switch {
		case entry.Existed && entry.IsDir:
			// Preexisting directory → NO-OP.
			// SAFETY: never remove a directory that existed before the install.
			// Its individual files are restored by their own ManifestEntry records.

		case entry.Existed:
			// Preexisting file → restore content.
			if entry.SnapshotPath, err = snapshotOf(entry); err == nil {
				err = restoreEntry(entry, guard != nil)
			}

		case entry.IsDir && !entry.Owned:
			// Directory created by the install.
			shared = append(shared, entry.OriginalPath)

		case entry.IsDir:
			if err = os.RemoveAll(entry.OriginalPath); err != nil {
				err = fmt.Errorf("remove-all path %q: %w", entry.OriginalPath, err)
			}

		default:
			// File created by the install → remove it.
			if err = os.Remove(entry.OriginalPath); os.IsNotExist(err) {
				err = nil
			} else if err != nil {
				err = fmt.Errorf("remove path %q: %w", entry.OriginalPath, err)
			}
		}
		if err != nil {
			failed = errors.Join(failed, err)
		} else if guard != nil {
			guard.restored = true
		}
	}
	return errors.Join(failed, removeEmptyDirs(shared))
}

// removeEmptyDirs removes the shared directories that the restore left empty,
// deepest first. One that still has files keeps them: they are the user's.
func removeEmptyDirs(dirs []string) error {
	sort.Slice(dirs, func(i, j int) bool { return len(dirs[i]) > len(dirs[j]) })
	for _, dir := range dirs {
		content, err := os.ReadDir(dir)
		if os.IsNotExist(err) || len(content) > 0 {
			continue
		}
		if err != nil {
			return fmt.Errorf("read directory %q: %w", dir, err)
		}
		if err := os.Remove(dir); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove empty directory %q: %w", dir, err)
		}
	}
	return nil
}

func restoreEntry(entry ManifestEntry, preserveParent bool) error {
	content, err := os.ReadFile(entry.SnapshotPath)
	if err != nil {
		return fmt.Errorf("read snapshot file %q: %w", entry.SnapshotPath, err)
	}

	writer := filemerge.WriteFileAtomic
	if preserveParent {
		writer = filemerge.WriteFileAtomicPreservingParent
	}
	if _, err := writer(entry.OriginalPath, content, os.FileMode(entry.Mode)); err != nil {
		return fmt.Errorf("restore path %q: %w", entry.OriginalPath, err)
	}
	// The writer keeps the permissions of an existing file; a restore brings back
	// the recorded ones.
	if mode := os.FileMode(entry.Mode).Perm(); mode != 0 {
		if err := os.Chmod(entry.OriginalPath, mode); err != nil {
			return fmt.Errorf("restore permissions of %q: %w", entry.OriginalPath, err)
		}
	}

	return nil
}
