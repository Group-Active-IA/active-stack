package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// canary marks the content of the decoy credentials; it must never come out.
const canary = "CANARIO-credencial-de-agente"

// Places where the agents Active Stack knows keep their sign-in, relative to the
// home folder.
var credentialFiles = []string{
	".claude/.credentials.json",
	".claude.json",
	".codex/auth.json",
	".local/share/opencode/auth.json",
	".gemini/oauth_creds.json",
	".gemini/antigravity/auth.json",
	"AppData/Roaming/opencode/auth.json",
	"AppData/Local/opencode/auth.json",
}

func TestNoResponseContainsAgentCredentials(t *testing.T) {
	home := t.TempDir()
	for _, name := range credentialFiles {
		path := filepath.Join(home, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(`{"token":"`+canary+`"}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "AppData", "Local"))
	t.Chdir(home)

	s, _ := newTestServer(t)
	cookie := signIn(t, s)

	var paths []string
	for _, route := range s.routes() {
		paths = append(paths, route.path)
	}
	// Besides the registered routes, ask for the files themselves.
	for _, name := range credentialFiles {
		paths = append(paths, "/"+name, "/api/v1/"+name, "/..%2f"+strings.ReplaceAll(name, "/", "%2f"))
	}
	visited := 0
	for _, path := range paths {
		for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPost} {
			r := request(s, method, path, `{"code":"x"}`)
			cookie.authorize(r)
			w := serve(s, r)
			visited++
			body := w.Body.String()
			for name, values := range w.Header() {
				body += name + strings.Join(values, "")
			}
			if strings.Contains(body, canary) {
				t.Errorf("%s %s returned a credential", method, path)
			}
		}
	}
	if visited < 3*len(s.routes()) {
		t.Fatalf("visited only %d requests", visited)
	}
}
