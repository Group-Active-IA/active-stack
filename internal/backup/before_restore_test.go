package backup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func snapshotForTest(t *testing.T, dir string, paths ...string) Manifest {
	t.Helper()
	m, err := NewSnapshotter().Create(dir, paths)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func saveAndRestore(t *testing.T, m Manifest, backups string) {
	t.Helper()
	if err := SaveCurrent(m, backups); err != nil {
		t.Fatal(err)
	}
	if err := (RestoreService{}).Restore(m); err != nil {
		t.Fatal(err)
	}
}

func manifestForTest(t *testing.T, dir string) Manifest {
	t.Helper()
	m, err := ReadManifest(filepath.Join(dir, ManifestFilename))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func datedSlots(t *testing.T, backups string) []string {
	t.Helper()
	entries, err := os.ReadDir(backups)
	if err != nil {
		t.Fatal(err)
	}
	var dated []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), BeforeRestoreSlot+"-") {
			dated = append(dated, filepath.Join(backups, entry.Name()))
		}
	}
	return dated
}

func TestEveryRestoreKeepsWhatItReplaced(t *testing.T) {
	root := t.TempDir()
	backups, file := filepath.Join(root, "backups"), filepath.Join(root, "CLAUDE.md")
	writeTestFile(t, file, "backed up")
	m := snapshotForTest(t, filepath.Join(backups, "install"), file)

	writeTestFile(t, file, "first work")
	saveAndRestore(t, m, backups)
	writeTestFile(t, file, "second work")
	saveAndRestore(t, m, backups)

	dated := datedSlots(t, backups)
	if len(dated) != 1 {
		t.Fatalf("dated copies = %v", dated)
	}
	first := manifestForTest(t, dated[0])
	if first.ID != filepath.Base(dated[0]) || first.RootDir != dated[0] {
		t.Errorf("the copy does not name its own folder: %s, %s", first.ID, first.RootDir)
	}
	if err := (RestoreService{}).Restore(first); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, file); got != "first work" {
		t.Errorf("first copy = %q", got)
	}

	// Undoing the last restore keeps what it replaces too.
	writeTestFile(t, file, "third work")
	saveAndRestore(t, manifestForTest(t, filepath.Join(backups, BeforeRestoreSlot)), backups)
	if got := readTestFile(t, file); got != "second work" {
		t.Errorf("undo = %q", got)
	}
	dated = datedSlots(t, backups)
	if err := (RestoreService{}).Restore(manifestForTest(t, dated[len(dated)-1])); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, file); got != "third work" {
		t.Errorf("copy made by the undo = %q", got)
	}
}

func TestOnlyTheLastCopiesBeforeARestoreAreKept(t *testing.T) {
	root := t.TempDir()
	backups, file := filepath.Join(root, "backups"), filepath.Join(root, "CLAUDE.md")
	writeTestFile(t, file, "backed up")
	m := snapshotForTest(t, filepath.Join(backups, "install"), file)
	for i := 0; i < maxSetAside+4; i++ {
		saveAndRestore(t, m, backups)
	}
	if got := datedSlots(t, backups); len(got) != maxSetAside {
		t.Errorf("dated copies = %v", got)
	}
}

func TestARestoreThatBringsBackADirectoryCanBeUndone(t *testing.T) {
	root := t.TempDir()
	backups, dir := filepath.Join(root, "backups"), filepath.Join(root, "skills")
	file := filepath.Join(dir, "SKILL.md")
	writeTestFile(t, file, "skill")
	m := snapshotForTest(t, filepath.Join(backups, "install"), dir, file)
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	saveAndRestore(t, m, backups)
	if got := readTestFile(t, file); got != "skill" {
		t.Fatalf("restored = %q", got)
	}
	saveAndRestore(t, manifestForTest(t, filepath.Join(backups, BeforeRestoreSlot)), backups)
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("the undo left the file: %v", err)
	}
}
