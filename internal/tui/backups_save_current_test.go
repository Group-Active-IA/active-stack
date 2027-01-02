package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	tea "github.com/charmbracelet/bubbletea"
)

func TestBackups_RestoreCanBeUndoneFromTheSameScreen(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "settings.json")
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("old")
	backups := filepath.Join(root, "backups")
	if _, err := backup.NewSnapshotter().Create(filepath.Join(backups, "install"), []string{file}); err != nil {
		t.Fatal(err)
	}
	write("current")

	opened, _ := newModel(ModelDeps{BackupDir: backups}).enterBackups()
	restore := func(id string) {
		t.Helper()
		state := opened.(Model)
		state.Cursor = -1
		for i, m := range state.backups.manifests {
			if m.ID == id {
				state.Cursor = i
			}
		}
		if state.Cursor < 0 {
			t.Fatalf("backup %q is not listed", id)
		}
		opened, _ = state.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
		opened, _ = opened.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	for _, step := range []struct{ id, want string }{{"install", "old"}, {backup.BeforeRestoreSlot, "current"}} {
		restore(step.id)
		if raw, err := os.ReadFile(file); err != nil || string(raw) != step.want {
			t.Errorf("after restoring %s: %q, %v; want %q", step.id, raw, err, step.want)
		}
	}
	if view := opened.(Model).viewBackups(); !contains(view, "before restore") {
		t.Errorf("the saved copy cannot be told apart:\n%s", view)
	}
}
