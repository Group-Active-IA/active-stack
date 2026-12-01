package headless

import (
	"encoding/json"
	"io"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/app"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
)

// windowsBackupEntry is one entry in the "windows backups list" response
// (design D4).
type windowsBackupEntry struct {
	ID           string `json:"id"`
	CreatedAt    string `json:"created_at"`
	Source       string `json:"source"`
	Description  string `json:"description"`
	FileCount    int    `json:"file_count"`
	Pinned       bool   `json:"pinned"`
	Compressed   bool   `json:"compressed"`
	DisplayLabel string `json:"display_label"`
	ManifestPath string `json:"manifest_path"`
}

type windowsBackupsListResponse struct {
	Backups []windowsBackupEntry `json:"backups"`
}

// RunWindowsBackupsList delegates to app.ListBackups and emits
// {"backups":[...]} (design D4). Read-only; internal/backup is untouched.
// The backup-slot rule (only "install" and "uninstall", missing slots
// omitted, manifest read directly rather than via backup.ListManifests) now
// lives in app.ListBackups — see its doc comment and
// app.backupSlots for the full rationale (design.md D8, tasks.md 5.1/5.2).
// A missing or empty store yields {"backups":[]}.
func RunWindowsBackupsList(homeDir string, lang i18n.Lang, w io.Writer) error {
	backups, err := app.ListBackups(homeDir, lang)
	if err != nil {
		return err
	}

	resp := windowsBackupsListResponse{Backups: make([]windowsBackupEntry, 0, len(backups))}
	for _, b := range backups {
		resp.Backups = append(resp.Backups, windowsBackupEntry{
			ID:           b.ID,
			CreatedAt:    b.CreatedAt.UTC().Format(time.RFC3339),
			Source:       b.Source,
			Description:  b.Description,
			FileCount:    b.FileCount,
			Pinned:       b.Pinned,
			Compressed:   b.Compressed,
			DisplayLabel: b.DisplayLabel,
			ManifestPath: b.ManifestPath,
		})
	}

	return json.NewEncoder(w).Encode(resp)
}
