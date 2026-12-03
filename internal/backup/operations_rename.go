package backup

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/Group-Active-IA/active-stack/internal/filemerge"
)

// CanRename reports whether the backup is a manual GUI snapshot.
func (o Operations) CanRename(m Manifest) bool {
	return m.Source == BackupSourceManual && filepath.IsLocal(m.ID) && filepath.Base(m.ID) == m.ID &&
		m.RootDir == filepath.Join(o.root(), "snapshots", m.ID)
}

// NormalizeBackupName validates the display name without interpreting it as a path.
func NormalizeBackupName(name string) (string, error) {
	if strings.ContainsFunc(name, unicode.IsControl) {
		return "", errors.New("backup name contains a control character")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("backup name is empty")
	}
	return name, nil
}

// RenameReviewed updates the display name under the store lock while preserving
// the backup identity and other manifest fields, including fields from newer versions.
func (o Operations) RenameReviewed(id, name string, validate func() error) (err error) {
	name, err = NormalizeBackupName(name)
	if err != nil {
		return err
	}
	release, err := o.lockOperations(true)
	if err != nil {
		return err
	}
	defer release()
	m, err := o.findSnapshot(id)
	if err != nil {
		return errors.Join(ErrReviewedBackupChanged, err)
	}
	if !o.CanRename(m) || validate == nil {
		return ErrReviewedBackupChanged
	}
	if err := validate(); err != nil {
		return err
	}
	if m.Description == name {
		return nil
	}
	path := filepath.Join(m.RootDir, ManifestFilename)
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	if fields == nil {
		return errors.New("backup manifest has no fields")
	}
	fields["description"], err = json.Marshal(name)
	if err != nil {
		return err
	}
	content, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	record, err := o.begin("rename", id)
	if err != nil {
		return err
	}
	defer func() { err = o.finish(record, err) }()
	_, err = filemerge.WriteFileAtomicPreservingParent(path, append(content, '\n'), info.Mode().Perm())
	return err
}
