package session

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeliveryModeIsDerivedFromHandoffThenFichaThenSession(t *testing.T) {
	dir := t.TempDir()
	project := strings.Repeat("a", 32)
	bin, _ := os.Executable()
	m := NewManager(registeredHistory{dir, project}, []Program{{ID: "fixture", Bin: bin}})
	t.Cleanup(m.Close)
	m.startProcess = func(string, []string, string, uint16, uint16) (process, error) {
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	item := &WorkItem{ID: "R-07", Title: "Algo"}
	s, err := m.start(project, "fixture", "", nil, DirectoryCurrent, true, Size{}, item, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if d, err := m.delivery(project, s.ID); err != nil || d.Mode != "" {
		t.Fatalf("no handoff, no ficha mode: %+v %v", d, err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "knowledge-base", "entrega"), 0o755); err != nil {
		t.Fatal(err)
	}
	handoff := filepath.Join(dir, "knowledge-base", "entrega", "R-07.md")
	if err := os.WriteFile(handoff, []byte("# R-07\n\n- **Modo:** sdd\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d, err := m.delivery(project, s.ID)
	if err != nil || d.Mode != "SDD" || d.Source != "handoff" || d.HandoffPath != "knowledge-base/entrega/R-07.md" {
		t.Fatalf("handoff mode: %+v %v", d, err)
	}
	if err := os.WriteFile(handoff, []byte("# R-07\n\n- **Modo:** nada raro\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if d, _ := m.delivery(project, s.ID); d.Mode != "" {
		t.Fatalf("an unknown value must not be reported: %+v", d)
	}
}

func TestLinkAttachesFichaToLiveSession(t *testing.T) {
	m, project := terminalLifecycleFixture(t, nil)
	m.startProcess = func(string, []string, string, uint16, uint16) (process, error) {
		return &workspaceProcess{closed: make(chan struct{})}, nil
	}
	s, err := m.Start(project, "fixture", "")
	if err != nil {
		t.Fatal(err)
	}
	sessionPost(t, m, "/api/v1/sessions/link", map[string]any{"projectId": project, "id": s.ID,
		"workItem": map[string]any{"id": "R-09", "title": "Probar"}}, http.StatusNoContent)
	if list := m.List(project); list[0].WorkItem.ID != "R-09" {
		t.Fatalf("ficha not linked: %+v", list)
	}
	sessionPost(t, m, "/api/v1/sessions/link", map[string]any{"projectId": project, "id": s.ID,
		"workItem": map[string]any{"id": "", "title": ""}}, http.StatusBadRequest)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/sessions/delivery?projectId="+project+"&id="+strings.Repeat("f", 32), nil)
	w := httptest.NewRecorder()
	m.ServeTerminals(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("unknown session: %d", w.Code)
	}
}

func TestInstalledTiersComeFromTheInstallationReceipt(t *testing.T) {
	home := t.TempDir()
	m, _ := terminalLifecycleFixture(t, nil)
	if m.installedTiers() != nil {
		t.Fatal("without a configured home there is nothing to read")
	}
	if err := os.MkdirAll(filepath.Join(home, ".active-stack"), 0o755); err != nil {
		t.Fatal(err)
	}
	receipt := `{"version":1,"agents":{"claude":{"mode":"full","tier":"bypass"},"codex":{"mode":"lite","tier":"inventado"},"opencode":{"mode":"lite"}}}`
	if err := os.WriteFile(filepath.Join(home, ".active-stack", "installation.json"), []byte(receipt), 0o600); err != nil {
		t.Fatal(err)
	}
	m.claudeQuotaHome = home
	tiers := m.installedTiers()
	if len(tiers) != 1 || tiers["claude"] != "bypass" {
		t.Fatalf("only known tiers are reported: %v", tiers)
	}
}
