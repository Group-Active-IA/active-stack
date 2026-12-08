package providers

import (
	"context"
	"os"
	"path/filepath"
	"strings"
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

func TestProjectVisualReadsPolicyAndMockupDecisions(t *testing.T) {
	root := deliveryRoot(t, map[string]string{
		"design-system/README.md":                  "# Sistema\nMode: system-and-mockups\nRevision: 4\nApproval: approved (2026-12-04, por el usuario)\nMode: off\n",
		"openspec/changes/ui-turnos/design.md":     "## UI Mockups\n- Decision: yes (2026-12-07)\n- Approval: pending\n- Visual verify: passed\n",
		"openspec/changes/solo-backend/design.md":  "texto sin decision\n",
		"openspec/changes/archive/viejo/design.md": "Decision: yes\n",
		"openspec/changes/--opcion/design.md":      "Decision: yes\n",
	})
	got := projectVisual(root)
	if !got.Present || got.Mode != "system-and-mockups" || got.Revision != "4" || !strings.HasPrefix(got.Approval, "approved") {
		t.Fatalf("policy (the first mention wins): %+v", got)
	}
	if len(got.Mockups) != 1 || got.Mockups[0].Change != "ui-turnos" || got.Mockups[0].Approval != "pending" || got.Mockups[0].Verify != "passed" {
		t.Fatalf("only changes that recorded a decision, never the archive or odd names: %+v", got.Mockups)
	}
}

func TestProjectVisualWithoutDesignSystem(t *testing.T) {
	got := projectVisual(deliveryRoot(t, map[string]string{"README.md": "x"}))
	if got.Present || len(got.Mockups) != 0 {
		t.Fatalf("%+v", got)
	}
}
