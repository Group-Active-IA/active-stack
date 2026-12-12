package session

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func TestClaudeDefaultsAnswerFromTheSettingsFiles(t *testing.T) {
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, ".claude"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, ".claude", "settings.json"), []byte(`{"model":"opus"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	t.Setenv("ANTHROPIC_MODEL", "")
	m := NewManager(chatStartProjects{"project": project}, nil)
	t.Cleanup(m.Close)
	get := func(url string) *httptest.ResponseRecorder {
		reply := httptest.NewRecorder()
		m.ServeChat(reply, httptest.NewRequest(http.MethodGet, url, nil))
		return reply
	}
	// No models discovered yet: no error, nothing to say.
	if reply := get("/api/v1/chat/drivers?defaults=claude&projectId=project"); reply.Code != http.StatusOK || reply.Body.String() != "{\"model\":\"\",\"effort\":\"\",\"source\":\"project\"}\n" {
		t.Fatalf("before discovery = %d %s", reply.Code, reply.Body)
	}
	m.mu.Lock()
	m.claudeModels = []drivers.ModelOption{{ID: "opus", Resolved: "claude-opus-5-5", Label: "Opus 5.5"}}
	m.mu.Unlock()
	if reply := get("/api/v1/chat/drivers?defaults=claude&projectId=project&hooks=false"); reply.Code != http.StatusOK || reply.Body.String() != "{\"model\":\"Opus 5.5\",\"effort\":\"medium\",\"source\":\"project\",\"models\":{\"opus\":{\"default\":\"medium\",\"levels\":[\"low\",\"medium\",\"high\",\"xhigh\",\"max\"]}},\"modelId\":\"opus\"}\n" {
		t.Fatalf("after discovery = %d %s", reply.Code, reply.Body)
	}
	if reply := get("/api/v1/chat/drivers?defaults=claude&projectId=missing"); reply.Code == http.StatusOK {
		t.Fatalf("unknown project = %d %s", reply.Code, reply.Body)
	}
	if reply := get("/api/v1/chat/drivers?defaults=claude"); reply.Code != http.StatusBadRequest {
		t.Fatalf("no project = %d", reply.Code)
	}
}
