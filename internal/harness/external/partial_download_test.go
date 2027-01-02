package external

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/model"
	"github.com/Group-Active-IA/active-stack/internal/system"
)

// A cut download used to leave half a program in place, and the next install
// took it for an installed Engram.
func TestACutDownloadIsNotAnInstalledEngram(t *testing.T) {
	program := make([]byte, 200_000)
	if _, err := rand.Read(program); err != nil {
		t.Fatal(err)
	}
	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "engram", Mode: 0o755, Size: int64(len(program))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(program); err != nil {
		t.Fatal(err)
	}
	if tw.Close() != nil || gz.Close() != nil {
		t.Fatal("close archive")
	}

	cut := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/releases"):
			fmt.Fprint(w, `[{"tag_name":"v1.2.3"}]`)
		case cut:
			_, _ = w.Write(archive.Bytes()[:archive.Len()/2])
		default:
			_, _ = w.Write(archive.Bytes())
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	oldURL, oldDir, oldPath := githubBaseURL, binaryInstallDirFn, addToUserPath
	defer func() { githubBaseURL, binaryInstallDirFn, addToUserPath = oldURL, oldDir, oldPath }()
	githubBaseURL = srv.URL
	binaryInstallDirFn = func(string) string { return dir }
	addToUserPath = func(string) error { return nil }

	h := model.Harness{ID: "engram", External: &model.External{Method: "homebrew", Pkg: "engram", Repo: "team/engram"}}
	linux := system.PlatformProfile{OS: "linux"}
	if _, _, err := downloadBinary(context.Background(), h, linux, nil); err == nil {
		t.Fatal("the cut download was accepted")
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("files left behind: %v", left)
	}

	cut = false
	_, already, err := downloadBinary(context.Background(), h, linux, nil)
	if err != nil || already {
		t.Fatalf("second install: already=%v err=%v", already, err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "engram")); !bytes.Equal(got, program) {
		t.Errorf("installed %d bytes, want %d", len(got), len(program))
	}
}
