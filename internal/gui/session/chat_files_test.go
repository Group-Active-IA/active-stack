package session

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func writeTree(t *testing.T, dir string, files ...string) {
	t.Helper()
	for _, f := range files {
		p := filepath.Join(dir, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func paths(entries []fileEntry) []string {
	out := []string{}
	for _, e := range entries {
		if e.Dir {
			out = append(out, e.Path+"/")
		} else {
			out = append(out, e.Path)
		}
	}
	return out
}

func list(dir, query string) []string {
	return paths(listProjectFiles(context.Background(), dir, query).Files)
}

func TestListProjectFilesWalkFiltersAndBounds(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, "README.md", "src/app.go", "src/agents/util.go", "src/deep/util.go", ".env", ".env.local", "keys/server.pem",
		"node_modules/pkg/index.js", ".git/config", "secrets.json", "my file.md")
	for _, query := range []string{"", "src/", "go", "READ", "env", "pem", "node_modules", ".git", "keys/", "node_modules/pkg/", ".git/"} {
		for _, f := range list(dir, query) {
			if strings.HasPrefix(f, ".env") || strings.HasSuffix(f, ".pem") || strings.Contains(f, "node_modules") ||
				strings.HasPrefix(f, ".git") || f == "secrets.json" {
				t.Errorf("query %q listed %q", query, f)
			}
		}
	}
	// First level: folders first, then files; nothing deeper.
	want := []string{"src/", "README.md", "my file.md"}
	if got := list(dir, ""); !slices.Equal(got, want) {
		t.Errorf("root: got %v, want %v", got, want)
	}
	// Descending one folder.
	if got, want := list(dir, "src/"), []string{"src/agents/", "src/deep/", "src/app.go"}; !slices.Equal(got, want) {
		t.Errorf("src/: got %v, want %v", got, want)
	}
	// Filter inside the level, case-insensitive; deeper matches are not searched.
	if got, want := list(dir, "src/AG"), []string{"src/agents/"}; !slices.Equal(got, want) {
		t.Errorf("src/AG: got %v, want %v", got, want)
	}
	if got, want := list(dir, "src/agents/"), []string{"src/agents/util.go"}; !slices.Equal(got, want) {
		t.Errorf("src/agents/: got %v, want %v", got, want)
	}
	if got := list(dir, "util"); len(got) != 0 {
		t.Errorf("no deep search expected, got %v", got)
	}
	if got := list(dir, "read"); len(got) != 1 || got[0] != "README.md" {
		t.Errorf("case-insensitive: %v", got)
	}
	if got := list(dir, "nope/"); len(got) != 0 {
		t.Errorf("missing folder: %v", got)
	}
}

func TestListProjectFilesBoundedTo50(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 80; i++ {
		writeTree(t, dir, "f"+strings.Repeat("a", i%7)+string(rune('a'+i%26))+string(rune('a'+i/26))+".txt")
	}
	got := listProjectFiles(context.Background(), dir, "f")
	if len(got.Files) != maxFileMatches || !got.Truncated {
		t.Fatalf("len=%d truncated=%v", len(got.Files), got.Truncated)
	}
}

func TestListProjectFilesNeverEscapesTheFolder(t *testing.T) {
	outer := t.TempDir()
	dir := filepath.Join(outer, "project")
	writeTree(t, dir, "ok.txt")
	writeTree(t, outer, "outside.txt", "outdir/inside.txt")
	if os.Symlink(filepath.Join(outer, "outside.txt"), filepath.Join(dir, "link.txt")) != nil ||
		os.Symlink(filepath.Join(outer, "outdir"), filepath.Join(dir, "linkdir")) != nil {
		// Windows without the symlink privilege: a junction is the closest link to a folder.
		if runtime.GOOS != "windows" || exec.Command("cmd", "/c", "mklink", "/J", filepath.Join(dir, "linkdir"), filepath.Join(outer, "outdir")).Run() != nil {
			t.Skip("symlinks not available")
		}
	}
	for _, query := range []string{"", "../", "..", "../outside", "/", "/etc/passwd", "C:\\Windows", "link", "linkdir/", "src/../..", "./../", "a//b", "inside", "outside"} {
		for _, f := range list(dir, query) {
			if f != "ok.txt" {
				t.Errorf("query %q listed %q", query, f)
			}
		}
	}
}

func TestAcceptableFileName(t *testing.T) {
	for _, bad := range []string{"", "/abs", "../x", "a/../x", "a//b", "./a", "C:/x", "a\\b", "a\"b", ".env", "a/.env.production", "x/id_rsa", "cert.PEM", ".npmrc", "credentials.json", "secret.txt", ".git/HEAD", "a/node_modules/b"} {
		if acceptableFileName(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
	for _, good := range []string{"README.md", "src/a b.go", "docs/secretos.md", "keyboard.ts"} {
		if !acceptableFileName(good) {
			t.Errorf("%q refused", good)
		}
	}
}

func TestServeFilesEndpoint(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, "README.md", ".env")
	m := NewManager(nil, nil)
	c := &chat{id: "chat", project: "project", directory: dir, running: true, session: &mediaFixture{}, cancel: func() {}, done: make(chan struct{})}
	m.chats[c.id] = c
	get := func(query string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		m.ServeChat(w, httptest.NewRequest(http.MethodGet, "/api/v1/chat/files?"+query, nil))
		return w
	}
	w := get("projectId=project&id=chat&q=" + url.QueryEscape("read"))
	var body chatFiles
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &body) != nil || len(body.Files) != 1 || body.Files[0].Path != "README.md" {
		t.Fatalf("ok: %d %s", w.Code, w.Body)
	}
	for _, q := range []string{"projectId=other&id=chat", "projectId=project&id=nope", "projectId=project&id=chat&q=" + strings.Repeat("a", maxFileQueryLen+1), "projectId=project&id=chat&q=%00"} {
		if get(q).Code == 200 {
			t.Errorf("%s served", q)
		}
	}
}

func TestListProjectFilesRespectsGitignore(t *testing.T) {
	dir := t.TempDir()
	if err := exec.Command("git", "-C", dir, "init", "-q").Run(); err != nil {
		t.Skip("git not available")
	}
	writeTree(t, dir, ".gitignore", "kept.txt", "dist/out.js", "ignored.log", "src/a.go")
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("dist/\n*.log\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := list(dir, "")
	want := []string{"src/", ".gitignore", "kept.txt"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
