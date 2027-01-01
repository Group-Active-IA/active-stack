package backup

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// BeforeRestoreSlot keeps the files that the last restore replaced or deleted.
const BeforeRestoreSlot = "before-restore"

// SaveCurrent copies what restoring m is about to replace or delete, because the
// user may have worked on those files since. backupsDir holds the backup slots.
func SaveCurrent(m Manifest, backupsDir string) error {
	dir := filepath.Join(backupsDir, BeforeRestoreSlot)
	if SamePath(dir, m.RootDir) {
		return nil // undoing a restore: do not overwrite the copy being read
	}
	paths := make([]string, 0, len(m.Entries))
	for _, entry := range m.Entries {
		paths = append(paths, entry.OriginalPath)
		if !entry.Owned || entry.Existed {
			continue
		}
		err := filepath.WalkDir(entry.OriginalPath, func(path string, file os.DirEntry, err error) error {
			if err == nil && file.Type().IsRegular() {
				paths = append(paths, path)
			}
			return err
		})
		if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("not restoring: list %q: %w", entry.OriginalPath, err)
		}
	}
	saved, err := NewSnapshotter().Create(dir, paths)
	if err == nil {
		saved.Source = BackupSourceRestore
		err = WriteManifest(filepath.Join(dir, ManifestFilename), saved)
	}
	if err != nil {
		return fmt.Errorf("not restoring: save the current files: %w", err)
	}
	return nil
}

// SamePath compares two paths that can be written differently: one can be
// relative, and Windows ignores letter case.
func SamePath(a, b string) bool {
	if absolute, err := filepath.Abs(a); err == nil {
		a = absolute
	}
	if absolute, err := filepath.Abs(b); err == nil {
		b = absolute
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}
