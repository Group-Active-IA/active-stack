package session

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallReceiptIsReadOnlyAndPerAgent(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, ".active-stack")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	receipt := `{"version":1,"agents":{"claude":{"mode":"full","tier":"estricto"}}}`
	path := filepath.Join(dir, "installation.json")
	if err := os.WriteFile(path, []byte(receipt), 0o600); err != nil {
		t.Fatal(err)
	}

	if got := (&chat{agent: "claude"}).installReceipt(); !got.Installed || got.Tier != "estricto" {
		t.Fatalf("claude = %+v", got)
	}
	if got := (&chat{agent: "codex"}).installReceipt(); got.Installed {
		t.Fatalf("codex is not in the receipt: %+v", got)
	}
	after, _ := os.ReadFile(path)
	if string(after) != receipt {
		t.Fatal("the receipt must not change")
	}
}
