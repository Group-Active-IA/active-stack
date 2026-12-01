// Package app — RED tests for ListBackups and BackupAction (tasks.md 5.1,
// 5.1-bis). Fabricates backup slots directly via the public internal/backup
// API only (governance ALTO — callers only; internal/backup is never
// modified here). Mirrors the fixtures in
// cmd/active-stack/headless/windows_backups_test.go and
// windows_backups_action_test.go so the two consumers stay provably
// equivalent (design.md D8, D11 "Consumidores equivalentes").
package app

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/backup"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
)

// fabricateManifest writes a manifest.json directly under
// <home>/.active-stack/backups/<sub>/manifest.json (sub is "install" or
// "uninstall"), the real shape the snapshotter produces (see the headless
// test file's doc comment for the full rationale). Uses ONLY
// backup.WriteManifest.
func fabricateManifest(t *testing.T, home, sub string, m backup.Manifest) backup.Manifest {
	t.Helper()
	rootDir := filepath.Join(home, ".active-stack", "backups", sub)
	m.ID = sub
	m.RootDir = rootDir
	if err := backup.WriteManifest(filepath.Join(rootDir, backup.ManifestFilename), m); err != nil {
		t.Fatalf("fabricate manifest %s: %v", sub, err)
	}
	return m
}

func TestListBackups_EmptyStore(t *testing.T) {
	home := t.TempDir()

	got, err := ListBackups(home, i18n.LangEN)
	if err != nil {
		t.Fatalf("ListBackups() error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("ListBackups() = %+v, want empty", got)
	}
}

func TestListBackups_InternalScratchDirDoesNotShowUp(t *testing.T) {
	home := t.TempDir()

	created := time.Date(2026, 3, 15, 10, 30, 0, 0, time.UTC)
	fabricateManifest(t, home, "install", backup.Manifest{
		CreatedAt: created,
		Source:    backup.BackupSourceInstall,
		FileCount: 2,
	})

	// An internal per-harness scratch backup dir, NOT one of the two fixed
	// slots (design.md D8 inventory note; windowsBackupSlots doc comment).
	internalDir := filepath.Join(home, ".active-stack", "backups", "sdd-orchestrator-claude")
	if err := os.MkdirAll(internalDir, 0o755); err != nil {
		t.Fatalf("mkdir internal scratch dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(internalDir, "manifest.json"), []byte(`{"id":"sdd-orchestrator-claude"}`), 0o644); err != nil {
		t.Fatalf("write internal scratch manifest: %v", err)
	}

	got, err := ListBackups(home, i18n.LangEN)
	if err != nil {
		t.Fatalf("ListBackups() error = %v", err)
	}
	if len(got) != 1 || got[0].ID != "install" {
		t.Fatalf("ListBackups() = %+v, want exactly one entry with id=install (internal dir must not appear)", got)
	}
}

func TestListBackups_MissingSlotIsOmittedNotErrored(t *testing.T) {
	home := t.TempDir()
	fabricateManifest(t, home, "install", backup.Manifest{Source: backup.BackupSourceInstall})
	// "uninstall" slot absent on purpose.

	got, err := ListBackups(home, i18n.LangEN)
	if err != nil {
		t.Fatalf("ListBackups() error = %v", err)
	}
	if len(got) != 1 || got[0].ID != "install" {
		t.Fatalf("ListBackups() = %+v, want exactly one entry with id=install", got)
	}
}

func TestListBackups_UnreadableManifest(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".active-stack", "backups", "install")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	// Malformed JSON: readable file, unmarshal fails.
	if err := os.WriteFile(filepath.Join(dir, backup.ManifestFilename), []byte("{"), 0o644); err != nil {
		t.Fatalf("write malformed manifest: %v", err)
	}

	_, err := ListBackups(home, i18n.LangEN)
	if err == nil {
		t.Fatal("ListBackups() error = nil, want unmarshal error")
	}
	if !strings.Contains(err.Error(), "unmarshal manifest") {
		t.Fatalf("ListBackups() error = %q, want it to mention 'unmarshal manifest'", err.Error())
	}
	// ListBackups returns the RAW error, unwrapped: the "list backups: %v"
	// prefix belongs to BackupAction's *BackupListError (design.md D8); the
	// Windows "backups list" transport path never adds that prefix
	// (cmd/active-stack/windows_dispatch.go just does "error: %v").
	var le *BackupListError
	if errors.As(err, &le) {
		t.Fatalf("ListBackups() error is *BackupListError (%v); want the raw unmarshal error, unwrapped", err)
	}
}

func TestListBackups_LocalizedSourceWithRawFallback(t *testing.T) {
	home := t.TempDir()
	fabricateManifest(t, home, "install", backup.Manifest{Source: backup.BackupSourceInstall})
	fabricateManifest(t, home, "uninstall", backup.Manifest{Source: backup.BackupSource("other")})

	got, err := ListBackups(home, i18n.LangES)
	if err != nil {
		t.Fatalf("ListBackups() error = %v", err)
	}
	byID := make(map[string]string, len(got))
	for _, b := range got {
		byID[b.ID] = b.Source
	}
	if got := byID["install"]; got != "instalación" {
		t.Errorf("install source = %q, want localized %q", got, "instalación")
	}
	if got := byID["uninstall"]; got != backup.BackupSource("other").Label() {
		t.Errorf("uninstall source = %q, want raw fallback %q", got, backup.BackupSource("other").Label())
	}
}

func TestListBackups_FieldsAndManifestPath(t *testing.T) {
	home := t.TempDir()
	created := time.Date(2026, 3, 15, 10, 30, 0, 0, time.UTC)
	m := fabricateManifest(t, home, "install", backup.Manifest{
		CreatedAt:   created,
		Source:      backup.BackupSourceInstall,
		Description: "before upgrade",
		FileCount:   3,
		Pinned:      true,
	})

	got, err := ListBackups(home, i18n.LangEN)
	if err != nil {
		t.Fatalf("ListBackups() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("ListBackups() = %+v, want 1 entry", got)
	}
	b := got[0]
	if b.Description != "before upgrade" || b.FileCount != 3 || !b.Pinned {
		t.Errorf("entry = %+v, want description='before upgrade' file_count=3 pinned=true", b)
	}
	if b.DisplayLabel != m.DisplayLabel() {
		t.Errorf("DisplayLabel = %q, want %q", b.DisplayLabel, m.DisplayLabel())
	}
	wantPath := filepath.Join(m.RootDir, backup.ManifestFilename)
	if b.ManifestPath != wantPath {
		t.Errorf("ManifestPath = %q, want %q", b.ManifestPath, wantPath)
	}
}

// TestListBackups_ManifestPathRawSeparatorOnWindows is tasks.md 5.1-bis
// (deuda de la nota 1 del checkpoint 2.8 de Emiliano): the golden normalizer
// always rewrites manifest_path's separators to "/", so a regression that
// changes ManifestPath's separator convention during this move would pass
// unnoticed by the golden suite. This asserts the RAW, un-normalized value
// on Windows: it must contain the OS-native backslash, exactly as
// installer/windows/BackupListParser.cs reads it today. Skipped on other
// OSes, where filepath.Join never produces a backslash to assert on.
func TestListBackups_ManifestPathRawSeparatorOnWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("manifest_path's native separator is only meaningfully '\\' on windows")
	}
	home := t.TempDir()
	m := fabricateManifest(t, home, "install", backup.Manifest{Source: backup.BackupSourceInstall})

	got, err := ListBackups(home, i18n.LangEN)
	if err != nil {
		t.Fatalf("ListBackups() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("ListBackups() = %+v, want 1 entry", got)
	}
	if !strings.Contains(got[0].ManifestPath, "\\") {
		t.Fatalf("ManifestPath = %q, want it to contain a raw backslash on windows (installer/windows/BackupListParser.cs reads this un-normalized)", got[0].ManifestPath)
	}
	wantPath := filepath.Join(m.RootDir, backup.ManifestFilename)
	if got[0].ManifestPath != wantPath {
		t.Fatalf("ManifestPath = %q, want %q (filepath.Join, native separator, not normalized)", got[0].ManifestPath, wantPath)
	}
}

// --- BackupAction ---

func TestBackupAction_Restore(t *testing.T) {
	home := t.TempDir()
	snapshotDir := filepath.Join(home, ".active-stack", "backups", "install")
	snapshotFile := filepath.Join(snapshotDir, "snapshot-config.json")
	if err := os.MkdirAll(snapshotDir, 0o755); err != nil {
		t.Fatalf("mkdir snapshot dir: %v", err)
	}
	if err := os.WriteFile(snapshotFile, []byte("original content"), 0o644); err != nil {
		t.Fatalf("write snapshot file: %v", err)
	}
	targetFile := filepath.Join(home, "config.json")
	if err := os.WriteFile(targetFile, []byte("mutated content"), 0o644); err != nil {
		t.Fatalf("write target file: %v", err)
	}
	manifest := backup.Manifest{
		ID:      "install",
		RootDir: snapshotDir,
		Source:  backup.BackupSourceInstall,
		Entries: []backup.ManifestEntry{
			{OriginalPath: targetFile, SnapshotPath: snapshotFile, Existed: true, IsDir: false, Mode: 0o644},
		},
	}
	if err := backup.WriteManifest(filepath.Join(snapshotDir, backup.ManifestFilename), manifest); err != nil {
		t.Fatalf("write manifest: %v", err)
	}

	if err := BackupAction(home, "restore", "install", ""); err != nil {
		t.Fatalf("BackupAction(restore) error = %v", err)
	}
	restored, err := os.ReadFile(targetFile)
	if err != nil {
		t.Fatalf("read restored target file: %v", err)
	}
	if string(restored) != "original content" {
		t.Fatalf("restored target file = %q, want %q", restored, "original content")
	}
}

func TestBackupAction_Delete(t *testing.T) {
	home := t.TempDir()
	backupDir := filepath.Join(home, ".active-stack", "backups", "install")
	manifest := backup.Manifest{ID: "install", RootDir: backupDir, Source: backup.BackupSourceInstall}
	if err := backup.WriteManifest(filepath.Join(backupDir, backup.ManifestFilename), manifest); err != nil {
		t.Fatalf("write manifest: %v", err)
	}

	if err := BackupAction(home, "delete", "install", ""); err != nil {
		t.Fatalf("BackupAction(delete) error = %v", err)
	}
	if _, err := os.Stat(backupDir); !os.IsNotExist(err) {
		t.Fatalf("backup dir %q still exists after delete (err=%v)", backupDir, err)
	}
}

func TestBackupAction_Rename(t *testing.T) {
	home := t.TempDir()
	backupDir := filepath.Join(home, ".active-stack", "backups", "uninstall")
	manifest := backup.Manifest{ID: "uninstall", RootDir: backupDir, Source: backup.BackupSourceUpgrade, Description: "old description"}
	manifestPath := filepath.Join(backupDir, backup.ManifestFilename)
	if err := backup.WriteManifest(manifestPath, manifest); err != nil {
		t.Fatalf("write manifest: %v", err)
	}

	if err := BackupAction(home, "rename", "uninstall", "before upgrade"); err != nil {
		t.Fatalf("BackupAction(rename) error = %v", err)
	}
	updated, err := backup.ReadManifest(manifestPath)
	if err != nil {
		t.Fatalf("read updated manifest: %v", err)
	}
	if updated.Description != "before upgrade" {
		t.Fatalf("updated manifest description = %q, want %q", updated.Description, "before upgrade")
	}
}

func TestBackupAction_UnknownIDWinsOverEveryAction(t *testing.T) {
	home := t.TempDir()
	for _, action := range []string{"restore", "delete", "rename", "bogus-action"} {
		t.Run(action, func(t *testing.T) {
			err := BackupAction(home, action, "does-not-exist", "desc")
			if !errors.Is(err, ErrBackupNotFound) {
				t.Fatalf("BackupAction(%s, unknown id) error = %v, want ErrBackupNotFound", action, err)
			}
		})
	}
}

func TestBackupAction_UnknownActionWithKnownID(t *testing.T) {
	home := t.TempDir()
	backupDir := filepath.Join(home, ".active-stack", "backups", "install")
	manifest := backup.Manifest{ID: "install", RootDir: backupDir, Source: backup.BackupSourceInstall}
	if err := backup.WriteManifest(filepath.Join(backupDir, backup.ManifestFilename), manifest); err != nil {
		t.Fatalf("write manifest: %v", err)
	}

	err := BackupAction(home, "bogus-action", "install", "")
	if !errors.Is(err, ErrUnknownBackupAction) {
		t.Fatalf("BackupAction(bogus-action, known id) error = %v, want ErrUnknownBackupAction", err)
	}
}

func TestBackupAction_UnreadableManifest(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".active-stack", "backups", "install")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, backup.ManifestFilename), []byte("{"), 0o644); err != nil {
		t.Fatalf("write malformed manifest: %v", err)
	}

	err := BackupAction(home, "restore", "install", "")
	if err == nil {
		t.Fatal("BackupAction() error = nil, want a *BackupListError")
	}
	var le *BackupListError
	if !errors.As(err, &le) {
		t.Fatalf("BackupAction() error = %v (%T), want *BackupListError", err, err)
	}
	if !strings.Contains(err.Error(), "list backups: ") {
		t.Fatalf("BackupAction() error = %q, want it to start with 'list backups: '", err.Error())
	}
}
