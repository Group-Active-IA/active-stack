package tui

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/cmd/active-stack/headless"
	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/uninstall"
	tea "github.com/charmbracelet/bubbletea"
)

// runUninstallScreens drives the real screens: agent, mode, strategy, confirm.
func runUninstallScreens(t *testing.T, home string, strategy uninstall.Strategy) (view string, got *headless.ParsedUninstallFlags) {
	t.Helper()
	m := newModel(ModelDeps{
		HomeDir:         home,
		BackupDir:       filepath.Join(home, ".active-stack", "backups"),
		AvailableAgents: []model.Agent{model.AgentClaude},
		RunUninstall: func(flags headless.ParsedUninstallFlags, _ io.Writer) int {
			got = &flags
			return 0
		},
	})
	m.Screen = ScreenUninstallAgents
	keys := []tea.KeyType{tea.KeySpace, tea.KeyEnter, tea.KeyEnter}
	if strategy == uninstall.StrategyRestore {
		keys = append(keys, tea.KeyDown)
	}
	var state tea.Model = m
	var cmd tea.Cmd
	for _, key := range append(keys, tea.KeyEnter) {
		state, _ = state.Update(tea.KeyMsg{Type: key})
	}
	view = state.View()
	state, cmd = state.Update(tea.KeyMsg{Type: tea.KeyEnter})
	for cmd != nil {
		msg := cmd()
		if msg == nil {
			break
		}
		state, cmd = state.Update(msg)
	}
	return view, got
}

func TestUninstallFromTheMenuUsesTheHomeDirectory(t *testing.T) {
	home := t.TempDir()
	_, got := runUninstallScreens(t, home, uninstall.StrategyTargeted)
	if got == nil || got.HomeDir != home {
		t.Fatalf("flags = %+v, want home %q", got, home)
	}
}

func TestRestoreFromTheMenuUsesTheOriginalCopyAndShowsItsDate(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".active-stack", "backups", backup.OriginalSlot)
	path := filepath.Join(dir, backup.ManifestFilename)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	created := time.Date(2026, 3, 4, 15, 6, 0, 0, time.Local)
	if err := backup.WriteManifest(path, backup.Manifest{ID: backup.OriginalSlot, CreatedAt: created, RootDir: dir}); err != nil {
		t.Fatal(err)
	}
	view, got := runUninstallScreens(t, home, uninstall.StrategyRestore)
	if !contains(view, "2026-03-04 15:06") || !contains(view, dir) {
		t.Errorf("the confirmation must show the date and path of the copy:\n%s", view)
	}
	if got == nil || got.RestoreManifestPath != path {
		t.Errorf("flags = %+v, want manifest %q", got, path)
	}
}

func TestRestoreFromTheMenuWithoutAnOriginalCopyDoesNotRun(t *testing.T) {
	view, got := runUninstallScreens(t, t.TempDir(), uninstall.StrategyRestore)
	if !contains(view, "cannot be restored") {
		t.Errorf("the confirmation must say there is no copy:\n%s", view)
	}
	if got != nil {
		t.Errorf("uninstall ran with %+v", got)
	}
}
