package headless

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/Group-Active-IA/active-stack/internal/app"
)

// windowsBackupActionResponse is the response shape for
// "windows backups restore|delete|rename" (design D5).
type windowsBackupActionResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	ID      string `json:"id"`
}

// RunWindowsBackupsAction dispatches "windows backups restore|delete|rename"
// (design D5) by delegating to app.BackupAction and reconstructing the exact
// transport messages: "Backup restored successfully.", "Backup deleted
// successfully.", "Backup renamed successfully.", "backup %q not found",
// "list backups: %v" (via *app.BackupListError.Error()), "unknown backup
// action %q", and the raw error text of restore/delete/rename itself
// (design.md D8, tasks.md 5.2). internal/backup is NOT modified (governance
// ALTO — callers only).
func RunWindowsBackupsAction(homeDir, action, id, description string, w io.Writer) int {
	err := app.BackupAction(homeDir, action, id, description)
	if err == nil {
		return encodeWindowsBackupAction(w, true, windowsBackupActionSuccessMessage(action), id)
	}

	var listErr *app.BackupListError
	switch {
	case errors.As(err, &listErr):
		return encodeWindowsBackupAction(w, false, listErr.Error(), id)
	case errors.Is(err, app.ErrBackupNotFound):
		return encodeWindowsBackupAction(w, false, fmt.Sprintf("backup %q not found", id), id)
	case errors.Is(err, app.ErrUnknownBackupAction):
		return encodeWindowsBackupAction(w, false, fmt.Sprintf("unknown backup action %q", action), id)
	default:
		return encodeWindowsBackupAction(w, false, err.Error(), id)
	}
}

// windowsBackupActionSuccessMessage is the exact per-action success text,
// moved verbatim from the inline strings in the pre-move
// RunWindowsBackupsAction switch.
func windowsBackupActionSuccessMessage(action string) string {
	switch action {
	case "restore":
		return "Backup restored successfully."
	case "delete":
		return "Backup deleted successfully."
	case "rename":
		return "Backup renamed successfully."
	default:
		// Unreachable: app.BackupAction returns a non-nil
		// ErrUnknownBackupAction for any action outside these three, so err
		// == nil here implies action is one of them.
		return ""
	}
}

func encodeWindowsBackupAction(w io.Writer, success bool, message, id string) int {
	_ = json.NewEncoder(w).Encode(windowsBackupActionResponse{Success: success, Message: message, ID: id})
	if success {
		return 0
	}
	return 1
}
