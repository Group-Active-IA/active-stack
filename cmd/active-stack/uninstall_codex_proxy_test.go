package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/harness/proxyreg"
)

// The proxy block keeps a copy of the original entry, so taking the entry out
// first made the proxy removal fail or bring Engram back.
func TestUninstallCodexRemovesEngramBehindTheProxy(t *testing.T) {
	const entry = "model = \"x\"\n\n[mcp_servers.engram]\ncommand = \"engram\"\nargs = [\"mcp\"]\n"
	for _, mode := range []string{"full", "lite"} {
		for name, tail := range map[string]string{"last table": "", "before another table": "\n[other]\nx = 1\n"} {
			t.Run(mode+"/"+name, func(t *testing.T) {
				cat, reg := realCatalogAndRegistry(t)
				home, _ := installedHome(t)
				writeTarget(t, filepath.Join(home, ".codex", "AGENTS.md"), managedBlock)
				proxied, _, err := proxyreg.RegisterCodex(entry+tail, "engram")
				if err != nil {
					t.Fatal(err)
				}
				config := filepath.Join(home, ".codex", "config.toml")
				writeTarget(t, config, proxied)

				var out bytes.Buffer
				if code := runUninstallDispatch([]string{"--agent", "codex", "--mode", mode}, cat, uninstallRegistryAdapter{reg}, &out); code != 0 {
					t.Fatalf("exit %d: %s", code, out.String())
				}
				got := readTarget(t, config)
				if strings.Contains(got, "engram") || strings.Contains(got, "memory-proxy") {
					t.Errorf("Engram is still there:\n%s", got)
				}
				if !strings.Contains(got, `model = "x"`) || (tail != "" && !strings.Contains(got, "[other]")) {
					t.Errorf("the user's configuration changed:\n%s", got)
				}
			})
		}
	}
}
