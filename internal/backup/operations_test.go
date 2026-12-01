package backup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOperationsManualAndPreRestoreBackups(t *testing.T) {
	home := t.TempDir()
	file := filepath.Join(home, "config.json")
	writeOperationFile(t, file, "original")
	ops := NewOperations(home)
	manual, err := ops.Create([]string{file}, "before edit")
	if err != nil {
		t.Fatal(err)
	}
	writeOperationFile(t, file, "current")
	before, err := ops.Restore(manual.ID)
	if err != nil {
		t.Fatal(err)
	}
	checkOperationFile(t, file, "original")
	if _, err := ops.Restore(before.ID); err != nil {
		t.Fatal(err)
	}
	checkOperationFile(t, file, "current")
	backups, err := ops.List()
	if err != nil || len(backups) != 3 {
		t.Fatalf("list = %v, %v", backups, err)
	}
	history, err := ops.History()
	if err != nil || len(history) != 3 {
		t.Fatalf("history = %v, %v", history, err)
	}
	if history[1].RecoveryID != before.ID || history[1].Status != "succeeded" {
		t.Fatalf("restore record = %+v", history[1])
	}
}

func TestOperationsRollBackAfterPartialRestore(t *testing.T) {
	home := t.TempDir()
	first := filepath.Join(home, "first")
	second := filepath.Join(home, "second")
	slot := filepath.Join(home, ".active-stack", "backups", "install")
	if err := os.MkdirAll(slot, 0o700); err != nil {
		t.Fatal(err)
	}
	original := filepath.Join(slot, "original")
	writeOperationFile(t, first, "current")
	writeOperationFile(t, original, "historic")
	target := Manifest{ID: "install", RootDir: slot, Entries: []ManifestEntry{
		{OriginalPath: first, SnapshotPath: original, Existed: true, Mode: 0600},
		{OriginalPath: second, SnapshotPath: filepath.Join(slot, "missing"), Existed: true, Mode: 0600},
	}}
	if err := WriteManifest(filepath.Join(slot, ManifestFilename), target); err != nil {
		t.Fatal(err)
	}
	ops := NewOperations(home)
	before, err := ops.Restore("install")
	if err == nil || before.ID == "" {
		t.Fatalf("restore = %+v, %v", before, err)
	}
	checkOperationFile(t, first, "current")
	if _, err := os.Stat(second); !os.IsNotExist(err) {
		t.Fatalf("second = %v", err)
	}
	history, err := ops.History()
	if err != nil || len(history) != 1 || history[0].Status != "failed" {
		t.Fatalf("history = %v, %v", history, err)
	}
}

func TestOperationsRejectExternalDestination(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "config")
	writeOperationFile(t, outside, "untouched")
	ops := NewOperations(t.TempDir())
	if _, err := ops.Create([]string{outside}, "outside"); err == nil {
		t.Fatal("expected error")
	}
	if _, err := ops.Restore("missing"); err == nil {
		t.Fatal("expected error")
	}
	history, err := ops.History()
	if err != nil || len(history) != 2 {
		t.Fatalf("history = %v, %v", history, err)
	}
	for _, record := range history {
		if record.Status != "failed" {
			t.Fatalf("record = %+v", record)
		}
	}
	checkOperationFile(t, outside, "untouched")
}

func writeOperationFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
}

func checkOperationFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Fatalf("%q = %q, %v, want %q", path, got, err, want)
	}
}

func TestOperationsPreserveUntrackedFilesInCreatedDirectory(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "configuration")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	userFile := filepath.Join(dir, "user")
	managedFile := filepath.Join(dir, "managed")
	writeOperationFile(t, userFile, "user content")
	writeOperationFile(t, managedFile, "current managed content")
	slot := filepath.Join(home, ".active-stack", "backups", "install")
	target := Manifest{ID: "install", RootDir: slot, Entries: []ManifestEntry{
		{OriginalPath: dir, IsDir: true},
		{OriginalPath: managedFile},
	}}
	if err := WriteManifest(filepath.Join(slot, ManifestFilename), target); err != nil {
		t.Fatal(err)
	}
	ops := NewOperations(home)
	recovery, err := ops.Restore("install")
	if err == nil || recovery.ID == "" {
		t.Fatalf("restore = %+v, %v", recovery, err)
	}
	checkOperationFile(t, userFile, "user content")
	checkOperationFile(t, managedFile, "current managed content")
}
