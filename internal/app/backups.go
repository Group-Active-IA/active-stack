package app

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
)

// backupSlots are the only backup slots ListBackups and BackupAction
// surface: the ones internal/install/plan.go and internal/uninstall/plan.go
// write to. <home>/.active-stack/backups also holds several OTHER, unrelated
// per-harness/per-adapter scratch backup dirs used purely as internal
// rollback state for a single install run (e.g. "sdd-orchestrator-claude",
// "engram-claude-mcp" — see internal/harness/config install.go and
// internal/install/plan.go's skillStep/commandStep backupDir). Those must
// never be listed here: they are not meaningful restore points to a user,
// and scanning the whole backups/ dir picks them up as noise. Moved verbatim
// from cmd/active-stack/headless/windows_backups.go's windowsBackupSlots
// (design.md D8, tasks.md 5.1).
var backupSlots = []string{"install", "uninstall"}

// BackupInfo is one backup slot's localized, JSON-tag-free description,
// mirroring headless.windowsBackupEntry minus the wire tags (design.md D3,
// D8). ManifestPath keeps the OS-native path separator produced by
// filepath.Join, exactly as headless returned it before this move — it is
// NOT normalized here; only the golden test's normalizer rewrites separators
// for comparison (tasks.md 5.1-bis).
type BackupInfo struct {
	ID           string
	CreatedAt    time.Time
	Source       string
	Description  string
	FileCount    int
	Pinned       bool
	Compressed   bool
	DisplayLabel string
	ManifestPath string
}

// ListBackups reads the manifest for each backupSlots entry under
// <home>/.active-stack/backups and returns one BackupInfo per slot that
// actually exists, localized via lang. A missing or empty store yields a
// non-nil empty slice. Moved from headless.RunWindowsBackupsList
// (windows_backups.go:60-82; design.md D8, tasks.md 5.1).
//
// Unlike headless.RunWindowsBackupsAction's *BackupListError, the error
// returned here is the RAW, unwrapped error from reading the store: the
// "list backups: %v" prefix is transport that belongs to BackupAction only
// (design.md D8); the Windows "backups list" command never added that prefix
// (cmd/active-stack/windows_dispatch.go just does "error: %v").
func ListBackups(homeDir string, lang i18n.Lang) ([]BackupInfo, error) {
	manifests, err := readBackupSlots(homeDir)
	if err != nil {
		return nil, err
	}

	out := make([]BackupInfo, 0, len(manifests))
	for _, m := range manifests {
		out = append(out, BackupInfo{
			ID:           m.ID,
			CreatedAt:    m.CreatedAt,
			Source:       localizedBackupSource(lang, m.Source.Label()),
			Description:  m.Description,
			FileCount:    m.FileCount,
			Pinned:       m.Pinned,
			Compressed:   m.Compressed,
			DisplayLabel: m.DisplayLabel(),
			ManifestPath: filepath.Join(m.RootDir, backup.ManifestFilename),
		})
	}
	return out, nil
}

// readBackupSlots reads the manifest for each backupSlots entry that
// actually exists under <home>/.active-stack/backups, skipping any slot
// that hasn't been written yet (e.g. "uninstall" before the first uninstall
// ever ran). Shared by ListBackups and BackupAction so the two cannot drift.
// Moved from headless.readWindowsBackupSlots (windows_backups.go:89-104).
func readBackupSlots(homeDir string) ([]backup.Manifest, error) {
	root := filepath.Join(homeDir, ".active-stack", "backups")

	var manifests []backup.Manifest
	for _, slot := range backupSlots {
		m, err := backup.ReadManifest(filepath.Join(root, slot, backup.ManifestFilename))
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, err
		}
		manifests = append(manifests, m)
	}
	return manifests, nil
}

// findBackupManifest looks up the manifest whose ID matches id among the
// known backup slots (readBackupSlots, shared with ListBackups). Moved from
// headless.findWindowsBackupManifest (windows_backups_action.go:61-72).
func findBackupManifest(homeDir, id string) (backup.Manifest, bool, error) {
	manifests, err := readBackupSlots(homeDir)
	if err != nil {
		return backup.Manifest{}, false, err
	}
	for _, m := range manifests {
		if m.ID == id {
			return m, true, nil
		}
	}
	return backup.Manifest{}, false, nil
}

// BackupAction locates the manifest by id among the known backup slots, then
// dispatches restore/delete/rename on it using ONLY the public
// internal/backup API: RestoreService{}.Restore, DeleteBackup, RenameBackup
// (internal/backup is NOT modified — governance ALTO, callers only). Moved
// from headless.RunWindowsBackupsAction (windows_backups_action.go:24-55;
// design.md D8, tasks.md 5.1).
//
// Error families, matching the current check order (an id lookup failure or
// a nonexistent id wins over an unknown action — windows_backups_action.go:
// 24-33 ran the lookup before the switch):
//   - a store read failure returns *BackupListError (message "list backups: %v");
//   - an id not found among the slots returns ErrBackupNotFound;
//   - an unrecognized action (with a KNOWN id) returns ErrUnknownBackupAction;
//   - restore/delete/rename's own failure is returned RAW, unwrapped
//     (headless renders it with err.Error() as today).
// nil means the action succeeded.
func BackupAction(homeDir, action, id, description string) error {
	manifest, found, err := findBackupManifest(homeDir, id)
	if err != nil {
		return &BackupListError{Err: err}
	}
	if !found {
		return ErrBackupNotFound
	}

	switch action {
	case "restore":
		return (backup.RestoreService{}).Restore(manifest)
	case "delete":
		return backup.DeleteBackup(manifest)
	case "rename":
		return backup.RenameBackup(manifest, description)
	default:
		return ErrUnknownBackupAction
	}
}

// localizedBackupSource maps a backup.Source.Label() value (e.g. "install",
// "sync", "upgrade", "unknown source") through the i18n "backup.source.*"
// tables (design.md D6, D8). i18n.T's own missing-key fallback returns the
// composed key itself, which is not a usable label; when no
// "backup.source.<label>" key is registered (e.g. "unknown source",
// deliberately unregistered), this falls back to the raw label string
// exactly as internal/backup returns it. Moved verbatim from
// headless.localizedBackupSource (windows_backups.go:113-120).
func localizedBackupSource(lang i18n.Lang, rawLabel string) string {
	key := "backup.source." + rawLabel
	localized := i18n.T(lang, key)
	if localized == key {
		return rawLabel
	}
	return localized
}
