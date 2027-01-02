package proxyreg

import (
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/filemerge"
)

// codexRound is what every install does to ~/.codex/config.toml.
func codexRound(t *testing.T, content string) string {
	t.Helper()
	steps := []func(string) (string, error){
		func(c string) (string, error) {
			return EditCodex(c, "engram", func(s string) (string, error) { return s, nil })
		},
		func(c string) (string, error) {
			return filemerge.UpsertTOMLTopLevel(c, map[string]string{"approval_policy": `"on-request"`, "sandbox_mode": `"workspace-write"`})
		},
		func(c string) (string, error) {
			return filemerge.UpsertTOMLTableValues(c, "sandbox_workspace_write", map[string]string{"network_access": "false"})
		},
		func(c string) (string, error) {
			out, _, err := RegisterCodex(c, "engram")
			return out, err
		},
	}
	for i, step := range steps {
		next, err := step(content)
		if err != nil {
			t.Fatalf("step %d: %v\n%s", i, err, content)
		}
		content = next
	}
	return content
}

// The permissions are written right above a table that can be the proxied one:
// they must not end up inside its block, which the next install rewrites.
func TestInstallingAgainKeepsThePermissionsOutOfTheProxyBlock(t *testing.T) {
	for name, src := range map[string]string{
		"engram is the first table":  "model = \"gpt-5\"\n\n[mcp_servers.engram]\ncommand = \"engram\"\nargs = [\"mcp\"]\n",
		"engram follows the sandbox": "model = \"gpt-5\"\n\n[sandbox_workspace_write]\nwritable_roots = []\n\n[mcp_servers.engram]\ncommand = \"engram\"\nargs = [\"mcp\"]\n",
	} {
		t.Run(name, func(t *testing.T) {
			first := codexRound(t, src)
			out := first
			for round := 2; round <= 4; round++ {
				if out = codexRound(t, out); out != first {
					t.Fatalf("round %d changed the file:\n%s\nwas:\n%s", round, out, first)
				}
			}
			if got := strings.Count(out, "'proxy'"); got != 1 {
				t.Errorf("proxy layers = %d:\n%s", got, out)
			}
			back, _, err := UnregisterCodex(out, "engram")
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"approval_policy = ", "sandbox_mode = ", "network_access = false", "command = \"engram\""} {
				if strings.Count(back, want) != 1 {
					t.Errorf("want one %q after removing the proxy:\n%s", want, back)
				}
			}
		})
	}
}

// A file that an earlier version left with settings inside the block.
func TestSettingsInsideTheProxyBlockAreNotLost(t *testing.T) {
	src := "model = \"gpt-5\"\n\n" + MarkerBegin + "\n" + managedLine + "\n#orig [mcp_servers.engram]\n#orig command = \"engram\"\n#orig args = [\"mcp\"]\n" +
		"sandbox_mode = \"read-only\"\n[mcp_servers.engram]\ncommand = 'active-stack'\nargs = ['memory', 'proxy', '--', 'engram', 'mcp']\n" + MarkerEnd + "\n"
	want := "model = \"gpt-5\"\n\nsandbox_mode = \"read-only\"\n[mcp_servers.engram]\ncommand = \"engram\"\nargs = [\"mcp\"]\n"
	back, _, err := UnregisterCodex(src, "engram")
	if err != nil || back != want {
		t.Errorf("unregister: %v\n%s", err, back)
	}
	edited, err := EditCodex(src, "engram", func(s string) (string, error) { return s, nil })
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(edited, "'proxy'") != 1 || strings.Count(edited, "sandbox_mode") != 1 {
		t.Errorf("edit:\n%s", edited)
	}
	if back, _, err = UnregisterCodex(edited, "engram"); err != nil || back != want {
		t.Errorf("after the edit: %v\n%s", err, back)
	}
}
