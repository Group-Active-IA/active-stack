package backup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// BeforeRestoreSlot keeps the files that the last restore replaced or deleted.
const BeforeRestoreSlot = "before-restore"

// maxSetAside is how many earlier before-restore copies are kept, with their date.
const maxSetAside = 5

// SaveCurrent copies what restoring m is about to replace or delete, because the
// user may have worked on those files since. backupsDir holds the backup slots.
func SaveCurrent(m Manifest, backupsDir string) error {
	dir := filepath.Join(backupsDir, BeforeRestoreSlot)
	if SamePath(dir, m.RootDir) {
		dir = datedSlot(dir) // undoing a restore: do not overwrite the copy being read
	} else if err := setAside(dir, m.RootDir); err != nil {
		return fmt.Errorf("not restoring: keep the previous copy: %w", err)
	}
	// Directories are recorded as such even when they are not there now: undoing
	// the restore must not take them for files.
	dirs := map[string]bool{}
	paths := make([]string, 0, len(m.Entries))
	for _, entry := range m.Entries {
		paths = append(paths, entry.OriginalPath)
		if entry.IsDir {
			dirs[filepath.Clean(entry.OriginalPath)] = false
		}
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
	saved, err := NewSnapshotter().CreateWithDirHints(dir, paths, dirs)
	if err == nil {
		saved.Source = BackupSourceRestore
		err = WriteManifest(filepath.Join(dir, ManifestFilename), saved)
	}
	if err != nil {
		return fmt.Errorf("not restoring: save the current files: %w", err)
	}
	return nil
}

func datedSlot(dir string) string {
	return dir + "-" + time.Now().UTC().Format("20060102-150405.000000000")
}

// setAside gives the copy at dir a name with its date, so that a second restore
// does not replace the only copy of what the user had. It removes the oldest
// ones, except a pinned one or the one being restored.
func setAside(dir, restoring string) error {
	manifest, err := ReadManifest(filepath.Join(dir, ManifestFilename))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	dated := datedSlot(dir)
	if err := os.Rename(dir, dated); err != nil {
		return err
	}
	manifest.ID, manifest.RootDir = filepath.Base(dated), dated
	if err := WriteManifest(filepath.Join(dated, ManifestFilename), manifest); err != nil {
		return err
	}
	slots, err := os.ReadDir(filepath.Dir(dir)) // sorted by name, so by date
	if err != nil {
		return err
	}
	var kept []string
	for _, slot := range slots {
		if slot.IsDir() && strings.HasPrefix(slot.Name(), filepath.Base(dir)+"-") {
			kept = append(kept, filepath.Join(filepath.Dir(dir), slot.Name()))
		}
	}
	for i := 0; i < len(kept)-maxSetAside; i++ {
		old, err := ReadManifest(filepath.Join(kept[i], ManifestFilename))
		if err != nil || old.Pinned || SamePath(kept[i], restoring) {
			continue
		}
		if err := os.RemoveAll(kept[i]); err != nil {
			return err
		}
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
