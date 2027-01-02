package backup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// OriginalSlot is the directory, next to the "install" one, that keeps the
// configuration as it was before the first installation.
const OriginalSlot = "install-original"

// LegacySlot keeps the last backup of a version that had no OriginalSlot. Each
// install takes from it only the files of its own agents, and overwrites the
// "install" one, so the rest would be lost.
const LegacySlot = "install-legacy"

// KeepLegacy copies the backup at dir to LegacySlot, next to it. It does nothing
// when there is no backup, or when a copy or an original is already there.
func KeepLegacy(dir string) error {
	backups := filepath.Dir(dir)
	legacy := filepath.Join(backups, LegacySlot)
	for _, slot := range []string{OriginalSlot, LegacySlot} {
		if _, err := os.Stat(filepath.Join(backups, slot, ManifestFilename)); !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	manifest, err := ReadManifest(filepath.Join(dir, ManifestFilename))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read the previous backup: %w", err)
	}
	next := legacy + ".new"
	if err := os.RemoveAll(next); err != nil {
		return fmt.Errorf("clean %q: %w", next, err)
	}
	if err := os.MkdirAll(next, 0o755); err != nil {
		return fmt.Errorf("create %q: %w", next, err)
	}
	if manifest.Compressed {
		archive, err := os.ReadFile(filepath.Join(dir, ArchiveFilename))
		if err != nil {
			return fmt.Errorf("read the previous backup: %w", err)
		}
		if err := os.WriteFile(filepath.Join(next, ArchiveFilename), archive, 0o600); err != nil {
			return fmt.Errorf("keep the previous backup: %w", err)
		}
	}
	manifest.ID, manifest.RootDir, manifest.Pinned = LegacySlot, legacy, true
	if err := WriteManifest(filepath.Join(next, ManifestFilename), manifest); err != nil {
		return err
	}
	if err := os.Rename(next, legacy); err != nil {
		return fmt.Errorf("keep the previous backup: %w", err)
	}
	return nil
}

// RecoverOriginal puts the copy back in its place when KeepOriginal was
// interrupted between moving the old one away and the new one in.
func RecoverOriginal(dir string) error {
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Rename(dir+".old", dir); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("recover original backup: %w", err)
	}
	return nil
}

// KeepOriginal adds to the copy at dir every path of the snapshot that it does
// not have yet. A path already there is never replaced: later snapshots contain
// what the installer wrote, not what the user had.
//
// The new copy is prepared next to dir and swapped in, so an interruption does
// not leave a partial one.
func KeepOriginal(snapshot Manifest, dir string) error {
	if len(snapshot.Entries) == 0 {
		return nil
	}
	if err := RecoverOriginal(dir); err != nil {
		return err
	}
	original, err := ReadManifest(filepath.Join(dir, ManifestFilename))
	exists := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read original backup: %w", err)
	}
	if !exists {
		original = Manifest{CreatedAt: snapshot.CreatedAt, Source: BackupSourceInstall, CreatedByVersion: snapshot.CreatedByVersion}
	}

	known := make(map[string]bool, len(original.Entries))
	for _, entry := range original.Entries {
		known[filepath.Clean(entry.OriginalPath)] = true
	}
	// Files inside a directory of the installer were captured with it. The ones
	// that show up later are what an install wrote there.
	var ownedDirs []string
	for _, entry := range original.Entries {
		if entry.Owned {
			ownedDirs = append(ownedDirs, filepath.Clean(entry.OriginalPath)+string(filepath.Separator))
		}
	}
	inOwned := func(path string) bool {
		for _, dir := range ownedDirs {
			if strings.HasPrefix(path, dir) {
				return true
			}
		}
		return false
	}
	added := map[string]bool{}
	for _, entry := range snapshot.Entries {
		if path := filepath.Clean(entry.OriginalPath); !known[path] && !inOwned(path) {
			known[path] = true
			original.Entries = append(original.Entries, entry)
			added[filepath.ToSlash(entry.SnapshotPath)] = true
		}
	}
	if exists && len(added) == 0 {
		return nil
	}

	temp, err := os.MkdirTemp("", "active-stack-original-*")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(temp)

	var files []ArchiveEntry
	if exists && original.Compressed {
		files, err = ExtractArchive(filepath.Join(dir, ArchiveFilename), filepath.Join(temp, "old"))
		if err != nil {
			return fmt.Errorf("extract original backup: %w", err)
		}
	}
	if snapshot.Compressed {
		fresh, err := ExtractArchive(filepath.Join(snapshot.RootDir, ArchiveFilename), filepath.Join(temp, "new"))
		if err != nil {
			return fmt.Errorf("extract install backup: %w", err)
		}
		for _, file := range fresh {
			if added[filepath.ToSlash(file.RelPath)] {
				files = append(files, file)
			}
		}
	}

	next := dir + ".new"
	if err := os.RemoveAll(next); err != nil {
		return fmt.Errorf("clean %q: %w", next, err)
	}
	if err := os.MkdirAll(next, 0o755); err != nil {
		return fmt.Errorf("create %q: %w", next, err)
	}
	original.ID, original.RootDir, original.Pinned = OriginalSlot, dir, true
	original.FileCount, original.Compressed, original.Checksum = len(files), len(files) > 0, ""
	if original.Compressed {
		if err := CreateArchive(filepath.Join(next, ArchiveFilename), files); err != nil {
			return fmt.Errorf("write original backup: %w", err)
		}
	}
	if err := WriteManifest(filepath.Join(next, ManifestFilename), original); err != nil {
		return err
	}

	previous := dir + ".old"
	if exists {
		if err := os.RemoveAll(previous); err != nil {
			return fmt.Errorf("clean %q: %w", previous, err)
		}
		if err := os.Rename(dir, previous); err != nil {
			return fmt.Errorf("replace original backup: %w", err)
		}
	}
	if err := os.Rename(next, dir); err != nil {
		if exists {
			err = errors.Join(err, os.Rename(previous, dir))
		}
		return fmt.Errorf("replace original backup: %w", err)
	}
	if exists {
		_ = os.RemoveAll(previous) // the new copy already contains it
	}
	return nil
}
