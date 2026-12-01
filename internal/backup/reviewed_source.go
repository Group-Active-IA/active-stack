package backup

import "path/filepath"

// ReviewedSourcePaths returns the manifest and data the restore will read.
// Use a manifest returned by Operations.List.
func (o Operations) ReviewedSourcePaths(m Manifest) ([]string, error) {
	if err := o.checkSource(m); err != nil {
		return nil, err
	}
	paths := []string{filepath.Join(m.RootDir, ManifestFilename)}
	if m.Compressed {
		return append(paths, filepath.Join(m.RootDir, ArchiveFilename)), nil
	}
	for _, entry := range m.Entries {
		if entry.Existed && !entry.IsDir {
			paths = append(paths, entry.SnapshotPath)
		}
	}
	return paths, nil
}
