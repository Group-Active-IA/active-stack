package backup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotManagedFileUsesObservedBytesAndGuardsRestore(t *testing.T) {
	home := t.TempDir()
	target := filepath.Join(home, "ui.md")
	snapshots := filepath.Join(home, ".active-stack", "backups", "gui", "snapshots")
	if err := os.WriteFile(target, []byte("changed concurrently"), 0600); err != nil {
		t.Fatal(err)
	}
	file := ManagedFileSnapshot{
		Harness: "ui-command",
		Path:    target,
		Before:  []byte("old managed contents"),
		After:   []byte("new managed contents"),
		Mode:    0600,
	}
	if err := SnapshotManagedFile(home, snapshots, file); err != nil {
		t.Fatal(err)
	}
	manifests, err := NewOperations(home).List()
	if err != nil || len(manifests) != 1 {
		t.Fatalf("list snapshots: %v, %v", manifests, err)
	}
	manifest := manifests[0]
	previous, err := os.ReadFile(manifest.Entries[0].SnapshotPath)
	if err != nil || string(previous) != string(file.Before) {
		t.Fatalf("snapshot contents = %q, %v", previous, err)
	}
	service := RestoreService{}
	if err := service.Restore(manifest); err == nil {
		t.Fatal("restore accepted a file changed after installation")
	}
	if err := os.WriteFile(target, file.After, 0600); err != nil {
		t.Fatal(err)
	}
	if err := service.Restore(manifest); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != string(file.Before) {
		t.Fatalf("restored contents = %q, %v", got, err)
	}
}
