package external

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/harness/proxyreg"
	"github.com/Group-Active-IA/active-stack/internal/model"
)

var engramServer = model.MCP{Name: "engram", Command: "engram", Args: []string{"mcp", "--tools=agent"}}

func TestMalformedClaudeConfigStopsTheInstallUntouched(t *testing.T) {
	home := t.TempDir()
	adapter := &claudeFixAdapter{}
	path := adapter.MCPConfigPath(home, "context7")
	const broken = `{"projects": {"mine": 1}`
	if err := os.WriteFile(path, []byte(broken), 0o600); err != nil {
		t.Fatal(err)
	}
	h := model.Harness{ID: "context7", Type: model.HarnessExternal, External: &model.External{Method: "mcp", URL: "https://example.test"}}
	_, err := installMCP(context.Background(), h, []AgentAdapter{adapter}, home)
	if err == nil || !strings.Contains(err.Error(), filepath.Base(path)) {
		t.Errorf("err = %v, want one naming %s", err, path)
	}
	if raw, _ := os.ReadFile(path); string(raw) != broken {
		t.Errorf("the file changed:\n%s", raw)
	}
}

func TestReinstallKeepsTheCodexMemoryProxy(t *testing.T) {
	const before = "model = \"x\"\n\n[mcp_servers.engram]\ncommand = \"old\"\nargs = [\"mcp\"]\n"
	registered, _, err := proxyreg.RegisterCodex(before, "engram")
	if err != nil {
		t.Fatal(err)
	}
	// What a second install by an earlier version left: markers without a table.
	lost := registered[:strings.Index(registered, "[mcp_servers.engram]\ncommand = 'active-stack'")]
	const direct = "\n[mcp_servers.engram]\ncommand = \"engram\"\nargs = [\"mcp\", \"--tools=agent\"]\n"
	const other = "\n[mcp_servers.mine]\ncommand = \"mine\"\n"

	for name, content := range map[string]string{
		"proxied":                      registered + other,
		"markers left, no end":         lost + direct,
		"markers left, table in front": lost + proxyreg.MarkerEnd + "\n" + other + direct,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.toml")
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := writeCodexMCP(engramServer, path); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			got := string(raw)
			if !strings.Contains(got, "args = ['memory', 'proxy', '--', 'engram', 'mcp', '--tools=agent']") {
				t.Errorf("the proxy is gone:\n%s", got)
			}
			if strings.Count(got, proxyreg.MarkerBegin) != 1 || strings.Count(got, proxyreg.MarkerEnd) != 1 {
				t.Errorf("markers:\n%s", got)
			}
			if strings.Contains(content, "mine") != strings.Contains(got, "[mcp_servers.mine]") {
				t.Errorf("another server changed:\n%s", got)
			}
			original, _, err := proxyreg.UnregisterCodex(got, "engram")
			if err != nil || !strings.Contains(original, `command = "engram"`) || strings.Contains(original, "active-stack") {
				t.Errorf("unregister: %v\n%s", err, original)
			}
			if changed, err := writeCodexMCP(engramServer, path); err != nil || changed {
				t.Errorf("third install changed=%v err=%v", changed, err)
			}
		})
	}
}

func TestNewMCPConfigIsPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no Unix permissions")
	}
	path := filepath.Join(t.TempDir(), "config.toml")
	if _, err := writeCodexMCP(engramServer, path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("mode = %o, want 600", got)
	}
}
