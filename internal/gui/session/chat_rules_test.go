package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepareChatRulesReadsCappedCopyAndReportsAbsence(t *testing.T) {
	dir := t.TempDir()
	if file, tmp, info := prepareChatRules(dir); file != "" || tmp != "" || info.Present || info.File != "CLAUDE.md" {
		t.Fatalf("absent CLAUDE.md: %q %q %+v", file, tmp, info)
	}
	if err := os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("regla ñ\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	file, tmp, info := prepareChatRules(dir)
	defer os.RemoveAll(tmp)
	data, err := os.ReadFile(file)
	if err != nil || string(data) != "regla ñ\n" || !info.Present || info.Truncated || info.Bytes != len(data) {
		t.Fatalf("copy: %q %v %+v", data, err, info)
	}
	if filepath.Dir(file) == dir {
		t.Fatal("the copy must not live in the project folder")
	}
	big := strings.Repeat("ñ", maxRulesBytes)
	if err := os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte(big), 0o600); err != nil {
		t.Fatal(err)
	}
	file2, tmp2, info2 := prepareChatRules(dir)
	defer os.RemoveAll(tmp2)
	data2, _ := os.ReadFile(file2)
	if !info2.Truncated || len(data2) > maxRulesBytes || len(data2)%2 != 0 {
		t.Fatalf("cap must truncate on a rune boundary: %d %+v", len(data2), info2)
	}
}

func TestPrepareChatRulesIgnoresSymlinkedFile(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	secret := filepath.Join(outside, "secret.md")
	if err := os.WriteFile(secret, []byte("secreto"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(dir, "CLAUDE.md")); err != nil {
		t.Skip("symlinks not available")
	}
	if file, tmp, info := prepareChatRules(dir); file != "" || info.Present {
		os.RemoveAll(tmp)
		t.Fatalf("a symlinked CLAUDE.md must not be read: %+v", info)
	}
}
