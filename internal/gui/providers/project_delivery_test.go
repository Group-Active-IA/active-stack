package providers

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func deliveryRoot(t *testing.T, files map[string]string) *os.Root {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return root
}

func TestProjectDeliveryReadsOnlyValidHandoffs(t *testing.T) {
	root := deliveryRoot(t, map[string]string{
		"knowledge-base/entrega/UI-13.md":  "x",
		"knowledge-base/entrega/notas.md":  "x",
		"knowledge-base/entrega/../x.md":   "x",
		"knowledge-base/entrega/GUI-02.md": "x",
	})
	got := projectDelivery(context.Background(), root)
	if got.OpenSpec != "missing" {
		t.Fatalf("no openspec folder: %+v", got)
	}
	ids := map[string]bool{}
	for _, h := range got.Handoffs {
		ids[h.ID] = true
	}
	if len(got.Handoffs) != 2 || !ids["UI-13"] || !ids["GUI-02"] {
		t.Fatalf("only <ID>-<n>.md files are hand-offs: %+v", got.Handoffs)
	}
}

func TestProjectDeliveryWithoutOpenSpecFolderSkipsTheCLI(t *testing.T) {
	got := projectDelivery(context.Background(), deliveryRoot(t, map[string]string{"README.md": "x"}))
	if got.OpenSpec != "missing" || len(got.Changes) != 0 || len(got.Handoffs) != 0 {
		t.Fatalf("%+v", got)
	}
}

func TestChangeNameRejectsOptionsAndPaths(t *testing.T) {
	for _, bad := range []string{"--help", "-x", "../x", "a b", "A", ""} {
		if changeName.MatchString(bad) {
			t.Fatalf("%q must not reach the CLI", bad)
		}
	}
	if !changeName.MatchString("gui-lanzador-local") {
		t.Fatal("valid change name rejected")
	}
}
