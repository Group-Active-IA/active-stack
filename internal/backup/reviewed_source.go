package backup

import (
	"errors"
	"path/filepath"
)

// ReviewSnapshot lets a caller capture a preview from the selected manifest
// while other backup operations are excluded by the store lock.
func (o Operations) ReviewSnapshot(id string, review func(Manifest) error) error {
	release, err := o.lockOperations(false)
	if err != nil {
		return err
	}
	defer release()
	m, err := o.findSnapshot(id)
	if err != nil {
		return err
	}
	return review(m)
}

func (o Operations) findSnapshot(id string) (Manifest, error) {
	if !filepath.IsLocal(id) || filepath.Base(id) != id {
		return Manifest{}, errors.New("invalid backup identity")
	}
	items, err := o.list()
	if err != nil {
		return Manifest{}, err
	}
	var found Manifest
	for _, item := range items {
		if item.ID != id {
			continue
		}
		if found.ID != "" {
			return Manifest{}, errors.New("ambiguous backup identity")
		}
		found = item
	}
	if found.ID == "" {
		return Manifest{}, errors.New("backup not found")
	}
	return found, nil
}

// ReviewedSourcePaths returns the manifest and data the restore will read.
// Use a manifest returned by Operations.List.
func (o Operations) ReviewedSourcePaths(m Manifest) ([]string, error) {
	manifest := filepath.Join(m.RootDir, ManifestFilename)
	if err := o.checkPath(manifest, false, true); err != nil {
		return nil, err
	}
	if err := o.checkSource(m); err != nil {
		return nil, err
	}
	paths := []string{manifest}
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

// ReviewedRestorePaths returns the validated destinations and backup data a
// restore would use. Use a manifest supplied by ReviewSnapshot.
func (o Operations) ReviewedRestorePaths(m Manifest) (targets, sources []string, err error) {
	for _, entry := range m.Entries {
		if err := o.checkPath(entry.OriginalPath, entry.IsDir, false); err != nil {
			return nil, nil, err
		}
		targets = append(targets, entry.OriginalPath)
	}
	sources, err = o.ReviewedSourcePaths(m)
	return targets, sources, err
}
