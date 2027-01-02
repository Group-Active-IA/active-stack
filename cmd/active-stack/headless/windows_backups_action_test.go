// Package headless — tests for "windows backups restore|delete|rename"
// (windows-contract-hub-operations, Tasks 5.1/5.2/5.3 RED). Manifests are
// fabricated via the public backup API only; internal/backup is NOT modified
// (governance ALTO — callers only).
//
// Fabrication mirrors the REAL shape the snapshotter produces: manifest.json
// lives directly inside <home>/.active-stack/backups/<sub>, with
// Manifest.ID == sub ("install" or "uninstall") — see the doc comment on
// fabricateManifest in windows_backups_test.go for the full rationale.
package headless_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/cmd/active-stack/headless"
	"github.com/Group-Active-IA/active-stack/internal/backup"
)

type backupActionResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	ID      string `json:"id"`
}

// TestRunWindowsBackupsAction_Restore asserts that "restore --id <known>"
// invokes RestoreService{}.Restore on the matching manifest (verified via the
// restored file content) and returns success:true with the id.
func TestRunWindowsBackupsAction_Restore(t *testing.T) {
	home := t.TempDir()

	// Fabricate a snapshot file and target: the target existed with old
	// content, RestoreService.Restore should overwrite it back from the
	// uncompressed snapshot.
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

	var out bytes.Buffer
	exitCode := headless.RunWindowsBackupsAction(home, "restore", "install", "", &out)
	if exitCode != 0 {
		t.Fatalf("RunWindowsBackupsAction(restore) exit = %d; output:\n%s", exitCode, out.String())
	}

	var resp backupActionResponse
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal restore response: %v\nbody=%s", err, out.String())
	}
	if !resp.Success || resp.ID != "install" {
		t.Fatalf("restore response = %+v, want success=true id=install", resp)
	}

	restored, err := os.ReadFile(targetFile)
	if err != nil {
		t.Fatalf("read restored target file: %v", err)
	}
	if string(restored) != "original content" {
		t.Fatalf("restored target file = %q, want %q (RestoreService.Restore side effect)", restored, "original content")
	}
}

// TestRunWindowsBackupsAction_Delete asserts "delete --id <known>" removes
// the backup via DeleteBackup and returns success:true.
func TestRunWindowsBackupsAction_Delete(t *testing.T) {
	home := t.TempDir()
	backupDir := filepath.Join(home, ".active-stack", "backups", "install")
	manifest := backup.Manifest{ID: "install", RootDir: backupDir, Source: backup.BackupSourceInstall}
	if err := backup.WriteManifest(filepath.Join(backupDir, backup.ManifestFilename), manifest); err != nil {
		t.Fatalf("write manifest: %v", err)
	}

	var out bytes.Buffer
	exitCode := headless.RunWindowsBackupsAction(home, "delete", "install", "", &out)
	if exitCode != 0 {
		t.Fatalf("RunWindowsBackupsAction(delete) exit = %d; output:\n%s", exitCode, out.String())
	}

	var resp backupActionResponse
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal delete response: %v\nbody=%s", err, out.String())
	}
	if !resp.Success || resp.ID != "install" {
		t.Fatalf("delete response = %+v, want success=true id=install", resp)
	}

	if _, err := os.Stat(backupDir); !os.IsNotExist(err) {
		t.Fatalf("backup dir %q still exists after delete (err=%v)", backupDir, err)
	}
}

// TestRunWindowsBackupsAction_Rename asserts "rename --id <known> --description"
// updates the manifest description via RenameBackup and returns success:true.
func TestRunWindowsBackupsAction_Rename(t *testing.T) {
	home := t.TempDir()
	backupDir := filepath.Join(home, ".active-stack", "backups", "uninstall")
	manifest := backup.Manifest{ID: "uninstall", RootDir: backupDir, Source: backup.BackupSourceUpgrade, Description: "old description"}
	manifestPath := filepath.Join(backupDir, backup.ManifestFilename)
	if err := backup.WriteManifest(manifestPath, manifest); err != nil {
		t.Fatalf("write manifest: %v", err)
	}

	var out bytes.Buffer
	exitCode := headless.RunWindowsBackupsAction(home, "rename", "uninstall", "before upgrade", &out)
	if exitCode != 0 {
		t.Fatalf("RunWindowsBackupsAction(rename) exit = %d; output:\n%s", exitCode, out.String())
	}

	var resp backupActionResponse
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal rename response: %v\nbody=%s", err, out.String())
	}
	if !resp.Success || resp.ID != "uninstall" {
		t.Fatalf("rename response = %+v, want success=true id=uninstall", resp)
	}

	updated, err := backup.ReadManifest(manifestPath)
	if err != nil {
		t.Fatalf("read updated manifest: %v", err)
	}
	if updated.Description != "before upgrade" {
		t.Fatalf("updated manifest description = %q, want %q", updated.Description, "before upgrade")
	}
}

// TestRunWindowsBackupsAction_UnknownID asserts any action with an unknown
// --id returns success:false with a descriptive message and non-zero exit.
func TestRunWindowsBackupsAction_UnknownID(t *testing.T) {
	home := t.TempDir()

	for _, action := range []string{"restore", "delete", "rename"} {
		t.Run(action, func(t *testing.T) {
			var out bytes.Buffer
			exitCode := headless.RunWindowsBackupsAction(home, action, "does-not-exist", "desc", &out)
			if exitCode == 0 {
				t.Fatalf("%s with unknown id: expected non-zero exit; output:\n%s", action, out.String())
			}

			var resp backupActionResponse
			if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
				t.Fatalf("unmarshal %s response: %v\nbody=%s", action, err, out.String())
			}
			if resp.Success || resp.ID != "does-not-exist" || resp.Message == "" {
				t.Fatalf("%s response = %+v, want success=false id=does-not-exist with a message", action, resp)
			}
		})
	}
}

func TestRunWindowsBackupsAction_RestoreCanBeUndone(t *testing.T) {
	home := t.TempDir()
	file := filepath.Join(home, "settings.json")
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("old")
	if _, err := backup.NewSnapshotter().Create(filepath.Join(home, ".active-stack", "backups", "install"), []string{file}); err != nil {
		t.Fatal(err)
	}
	write("current")
	for _, step := range []struct{ id, want string }{{"install", "old"}, {backup.BeforeRestoreSlot, "current"}} {
		var out bytes.Buffer
		if code := headless.RunWindowsBackupsAction(home, "restore", step.id, "", &out); code != 0 {
			t.Fatalf("restore %s: %s", step.id, out.String())
		}
		if raw, err := os.ReadFile(file); err != nil || string(raw) != step.want {
			t.Errorf("after restoring %s: %q, %v; want %q", step.id, raw, err, step.want)
		}
	}
}
