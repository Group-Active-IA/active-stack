package external

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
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

func TestReinstallKeepsTheClaudeMemoryProxy(t *testing.T) {
	const direct = `{"theme":"dark","mcpServers":{"engram":{"command":"old","args":["mcp"]},"mine":{"command":"mine"}}}`
	proxied, _, err := proxyreg.RegisterClaude([]byte(direct), "engram")
	if err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct {
		content string
		want    bool
	}{
		"proxied":          {string(proxied), true},
		"proxied with BOM": {"\xef\xbb\xbf" + string(proxied), true},
		"direct":           {direct, false},
		"new":              {"", false},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			adapter := &claudeFixAdapter{}
			path := adapter.MCPConfigPath(home, "engram")
			if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := registerStdioMCP(engramServer, []AgentAdapter{adapter}, home, "engram"); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			original, wasProxied, err := proxyreg.UnregisterClaude(raw, "engram")
			if err != nil || wasProxied != tt.want {
				t.Fatalf("proxied = %v, %v; want %v:\n%s", wasProxied, err, tt.want, raw)
			}
			if !strings.Contains(string(original), `"command": "engram"`) || !strings.Contains(string(original), "--tools=agent") {
				t.Errorf("the entry was not updated:\n%s", original)
			}
			if strings.Contains(tt.content, "mine") && !strings.Contains(string(raw), `"mine"`) {
				t.Errorf("another server changed:\n%s", raw)
			}
			if again, err := registerStdioMCP(engramServer, []AgentAdapter{adapter}, home, "engram"); err != nil || !again.AlreadyInstalled {
				t.Errorf("second install = %+v, %v", again, err)
			}
		})
	}
}

// A reinstall keeps how the user starts the server, and repairs an entry that
// does not start it.
func TestReinstallKeepsTheUserServerEntry(t *testing.T) {
	server := model.MCP{Name: "engram", Command: "engram", Args: []string{"mcp"}}
	const program = `"C:/tools/engram.exe"`
	mcpServers := func(entry string) string { return `{"mcpServers":{"engram":` + entry + `}}` }
	for name, tt := range map[string]struct {
		adapter AgentAdapter
		content string
		want    []string
		not     []string
	}{
		"claude": {&claudeFixAdapter{}, mcpServers(`{"command":` + program + `,"args":["mcp","--tools=agent"],"env":{"ENGRAM_DATA_DIR":"D:/mem"},"timeout":9}`),
			[]string{program, "--tools=agent", "D:/mem", `"timeout": 9`, `"stdio"`}, nil},
		"claude with a launcher": {&claudeFixAdapter{}, mcpServers(`{"command":"run","args":["--","engram","mcp"]}`), []string{`"run"`, `"--"`}, nil},
		"claude broken entry":    {&claudeFixAdapter{}, mcpServers(`{"command":"old","args":["x"],"env":{"A":"1"}}`), []string{`"command": "engram"`, `"A": "1"`}, []string{`"old"`}},
		"claude remote entry":    {&claudeFixAdapter{}, mcpServers(`{"type":"http","url":"https://x"}`), []string{`"command": "engram"`}, []string{"https://x"}},
		"opencode": {&fakeAdapter{agent: model.AgentOpenCode, strategy: StrategyMergeIntoSettings}, `{"mcp":{"engram":{"type":"local","command":[` + program + `,"mcp"],"enabled":false,"environment":{"A":"1"}}}}`,
			[]string{program, `"enabled": false`, `"A": "1"`}, nil},
		"codex": {&fakeAdapter{agent: model.AgentCodex, strategy: StrategyMergeIntoTOML}, "[mcp_servers.engram]\ncommand = 'C:/tools/engram.exe'\nargs = ['mcp', '--tools=agent']\nstartup_timeout_sec = 30\n\n[mcp_servers.engram.env]\nA = '1'\n",
			[]string{"C:/tools/engram.exe", "--tools=agent", "startup_timeout_sec = 30", "[mcp_servers.engram.env]", "A = '1'"}, nil},
		"codex broken entry": {&fakeAdapter{agent: model.AgentCodex, strategy: StrategyMergeIntoTOML}, "[mcp_servers.engram]\ncommand = 'old'\n\n[mcp_servers.engram.env]\nA = '1'\n",
			[]string{`engram`, `A = `}, []string{"'old'"}},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			path := tt.adapter.MCPConfigPath(home, "engram")
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := registerStdioMCP(server, []AgentAdapter{tt.adapter}, home, "engram"); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range tt.want {
				if !strings.Contains(string(raw), want) {
					t.Errorf("missing %s:\n%s", want, raw)
				}
			}
			for _, not := range tt.not {
				if strings.Contains(string(raw), not) {
					t.Errorf("unexpected %s:\n%s", not, raw)
				}
			}
			if again, err := registerStdioMCP(server, []AgentAdapter{tt.adapter}, home, "engram"); err != nil || !again.AlreadyInstalled {
				t.Errorf("second install = %+v, %v", again, err)
			}
		})
	}
}

// The package version is pinned by the catalog and changes with each release.
func TestReinstallKeepsTheOptionsAcrossPackageVersions(t *testing.T) {
	server := model.MCP{Name: "playwright", Command: "npx", Args: []string{"-y", "@playwright/mcp@0.0.83"}}
	claude, codex := &claudeFixAdapter{}, &fakeAdapter{agent: model.AgentCodex, strategy: StrategyMergeIntoTOML}
	for name, tt := range map[string]struct {
		adapter   AgentAdapter
		content   string
		want, not []string
	}{
		"older version": {codex, "[mcp_servers.playwright]\ncommand = 'npx'\nargs = ['-y', '@playwright/mcp@0.0.82', '--headless']\nstartup_timeout_sec = 90\n",
			[]string{"@playwright/mcp@0.0.83", "--headless", "startup_timeout_sec = 90"}, []string{"0.0.82"}},
		"chosen tag": {claude, `{"mcpServers":{"playwright":{"command":"C:\\n\\npx.cmd","args":["-y","@playwright/mcp@latest","--browser=firefox"],"enabled":false}}}`,
			[]string{"npx.cmd", "@latest", "--browser=firefox", `"enabled": false`}, []string{"0.0.83"}},
		"without -y": {codex, "[mcp_servers.playwright]\ncommand = 'npx'\nargs = ['@playwright/mcp', '--browser=firefox']\n",
			[]string{"'@playwright/mcp'", "--browser=firefox"}, []string{"0.0.83"}},
		"another program": {codex, "[mcp_servers.playwright]\ncommand = 'old'\nenabled = false\n",
			[]string{"npx", "@playwright/mcp@0.0.83", "enabled = false"}, []string{"'old'"}},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			path := tt.adapter.MCPConfigPath(home, "playwright")
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := registerStdioMCP(server, []AgentAdapter{tt.adapter}, home, "playwright"); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range tt.want {
				if !strings.Contains(string(raw), want) {
					t.Errorf("missing %s:\n%s", want, raw)
				}
			}
			for _, not := range tt.not {
				if strings.Contains(string(raw), not) {
					t.Errorf("unexpected %s:\n%s", not, raw)
				}
			}
		})
	}
}

// The catalog runs Context7 with --package=, and users write it in other ways.
func TestReinstallKeepsTheContext7Key(t *testing.T) {
	server := model.MCP{Name: "context7", Command: "npx", Args: []string{"-y", "--package=@upstash/context7-mcp@2.2.5", "--", "context7-mcp"}}
	for _, pkg := range []string{"@upstash/context7-mcp@2.1.0", "--package=@upstash/context7-mcp@2.1.0"} {
		existing := map[string]any{"command": "npx", "args": []any{"-y", pkg, "--api-key", "K"}}
		got := keepUserEntry(existing, map[string]any{"command": "npx", "args": server.Args}, server)
		want := []any{"-y", strings.Replace(pkg, "2.1.0", "2.2.5", 1), "--api-key", "K"}
		if !reflect.DeepEqual(got["args"], want) {
			t.Errorf("args = %v, want %v", got["args"], want)
		}
	}
}
