package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestValidateApprovalOccurrencesAndOverwrite(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("a.txt", "x y x y x")
	edit := func(before string, all bool) drivers.Approval {
		return drivers.Approval{Operation: drivers.EditFile, Path: "a.txt", Before: before, After: "z", ReplaceAll: all}
	}
	if validateApproval(dir, edit("x", false)) {
		t.Fatal("a repeated text without replace_all must be refused")
	}
	if !validateApproval(dir, edit("x", true)) || !validateApproval(dir, edit("y", true)) {
		t.Fatal("replace_all with several occurrences must be valid")
	}
	if validateApproval(dir, edit("q", true)) {
		t.Fatal("replace_all with no occurrence must be refused")
	}
	write("many.txt", strings.Repeat("x", maxReplacements+1))
	if validateApproval(dir, drivers.Approval{Operation: drivers.EditFile, Path: "many.txt", Before: "x", After: "y", ReplaceAll: true}) {
		t.Fatal("too many replacements must be refused")
	}
	// A Write over the whole file is an edit whose Before is the file itself.
	if !validateApproval(dir, drivers.Approval{Operation: drivers.EditFile, Path: "a.txt", Before: "x y x y x", After: "nuevo"}) {
		t.Fatal("overwrite as whole-file edit must be valid")
	}
	// A Write filling an empty existing file is a creation.
	write("empty.txt", "")
	if !validateApproval(dir, drivers.Approval{Operation: drivers.CreateFile, Path: "empty.txt", After: "hola"}) {
		t.Fatal("filling an empty file must be valid")
	}
	if validateApproval(dir, drivers.Approval{Operation: drivers.CreateFile, Path: "a.txt", After: "hola"}) {
		t.Fatal("creating over a file with content must be refused")
	}
}
