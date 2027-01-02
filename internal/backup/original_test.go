package backup

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestKeepOriginalNeverReplacesTheFirstCopy(t *testing.T) {
	root := t.TempDir()
	slot, original := filepath.Join(root, "install"), filepath.Join(root, OriginalSlot)
	first, second := filepath.Join(root, "a", "settings.json"), filepath.Join(root, "b", "config.toml")
	writeTestFile(t, first, "first original")
	writeTestFile(t, second, "second original")

	snap := func(paths ...string) {
		t.Helper()
		m, err := NewSnapshotter().Create(slot, paths)
		if err != nil {
			t.Fatal(err)
		}
		if err := KeepOriginal(m, original); err != nil {
			t.Fatal(err)
		}
	}
	snap(first)
	writeTestFile(t, first, "changed by the installer")
	snap(first, second) // second is new: its first copy joins the original
	writeTestFile(t, second, "changed by the installer")
	snap(first, second)

	m, err := ReadManifest(filepath.Join(original, ManifestFilename))
	if err != nil {
		t.Fatal(err)
	}
	if !m.Pinned || m.ID != OriginalSlot || m.RootDir != original || m.FileCount != 2 || len(m.Entries) != 2 {
		t.Fatalf("unexpected manifest: %+v", m)
	}
	if err := (RestoreService{}).Restore(m); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, first); got != "first original" {
		t.Errorf("first = %q", got)
	}
	if got := readTestFile(t, second); got != "second original" {
		t.Errorf("second = %q", got)
	}
}

func TestKeepOriginalReportsADamagedCopyWithoutReplacingIt(t *testing.T) {
	root := t.TempDir()
	original := filepath.Join(root, OriginalSlot)
	file := filepath.Join(root, "settings.json")
	writeTestFile(t, file, "x")
	writeTestFile(t, filepath.Join(original, ManifestFilename), "{broken")
	m, err := NewSnapshotter().Create(filepath.Join(root, "install"), []string{file})
	if err != nil {
		t.Fatal(err)
	}
	if err := KeepOriginal(m, original); err == nil {
		t.Fatal("a damaged original must be reported")
	}
	if got := readTestFile(t, filepath.Join(original, ManifestFilename)); got != "{broken" {
		t.Errorf("manifest replaced: %q", got)
	}
}

func TestRestoreKeepsWhatTheUserAddedToASharedDirectory(t *testing.T) {
	root := t.TempDir()
	skills := filepath.Join(root, "skills")
	owned := filepath.Join(skills, "ours")
	m, err := NewSnapshotter().CreateWithDirHints(filepath.Join(root, "backup"),
		[]string{skills, owned}, map[string]bool{skills: false, owned: true})
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(owned, "SKILL.md"), "installed")
	mine := filepath.Join(skills, "mine", "SKILL.md")
	writeTestFile(t, mine, "written later by the user")

	if err := (RestoreService{}).Restore(m); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, mine); got != "written later by the user" {
		t.Errorf("mine = %q", got)
	}
	if _, err := os.Stat(owned); !os.IsNotExist(err) {
		t.Errorf("the installed skill must go: %v", err)
	}
}

func TestRestoreRemovesASharedDirectoryThatEndsUpEmpty(t *testing.T) {
	root := t.TempDir()
	skills := filepath.Join(root, "skills")
	owned := filepath.Join(skills, "ours")
	m, err := NewSnapshotter().CreateWithDirHints(filepath.Join(root, "backup"),
		[]string{skills, owned}, map[string]bool{skills: false, owned: true})
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(owned, "SKILL.md"), "installed")
	if err := (RestoreService{}).Restore(m); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(skills); !os.IsNotExist(err) {
		t.Errorf("empty shared directory must go: %v", err)
	}
}

// Manifests written before Owned existed list the whole skills directory. They
// cannot tell the installer's files from the user's, so nothing inside is lost.
func TestRestoreOfAnOldManifestKeepsANonEmptyDirectory(t *testing.T) {
	root := t.TempDir()
	mine := filepath.Join(root, "skills", "mine", "SKILL.md")
	writeTestFile(t, mine, "x")
	m := Manifest{RootDir: root, Entries: []ManifestEntry{{OriginalPath: filepath.Join(root, "skills"), IsDir: true}}}
	if err := (RestoreService{}).Restore(m); err != nil {
		t.Fatal(err)
	}
	readTestFile(t, mine)
}

func TestKeepOriginalRecoversFromAnInterruptedSwap(t *testing.T) {
	root := t.TempDir()
	file, dir := filepath.Join(root, "settings.json"), filepath.Join(root, "backups", OriginalSlot)
	keep := func(slot string, paths ...string) {
		t.Helper()
		m, err := NewSnapshotter().Create(filepath.Join(root, "backups", slot), paths)
		if err != nil {
			t.Fatal(err)
		}
		if err := KeepOriginal(m, dir); err != nil {
			t.Fatal(err)
		}
	}
	writeTestFile(t, file, "original")
	keep("first", file)
	if err := os.Rename(dir, dir+".old"); err != nil { // cut between the two renames
		t.Fatal(err)
	}
	writeTestFile(t, file, "installed")
	keep("second", file, filepath.Join(root, "new.json"))

	m, err := ReadManifest(filepath.Join(dir, ManifestFilename))
	if err != nil {
		t.Fatal(err)
	}
	if err := (RestoreService{}).Restore(m); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, file); got != "original" {
		t.Errorf("restored %q", got)
	}
}
