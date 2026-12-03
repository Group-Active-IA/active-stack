package providers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func nativeRequest(handler http.HandlerFunc, body, session string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set("X-Active-Stack-Session", session)
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, req)
	return result
}

func nativePick(t *testing.T, registry *ProjectRegistry, action, session string) nativeDirectoryReply {
	t.Helper()
	result := nativeRequest(registry.ServeNativeDirectory, `{"action":"`+action+`"}`, session)
	var reply nativeDirectoryReply
	if result.Code != http.StatusOK || json.Unmarshal(result.Body.Bytes(), &reply) != nil || reply.Selection == "" {
		t.Fatalf("native selection = %d %s", result.Code, result.Body)
	}
	t.Cleanup(func() {
		nativeRequest(registry.ServeNativeDirectoryRevoke, `{"selection":"`+reply.Selection+`"}`, session)
	})
	return reply
}

func TestNativeDirectoryScopesInspectionAndConsumesOnlyOnRegistration(t *testing.T) {
	registry := NewProjectRegistry(t.TempDir())
	outside := t.TempDir()
	canonical, err := filepath.EvalSymlinks(outside)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "AGENTS.md"), []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	registry.pickNative = func(context.Context) (string, error) { return outside, nil }
	registry.runGit = func(context.Context, string, ...string) error {
		t.Fatal("inspection or opening an existing directory started Git")
		return nil
	}
	selected := nativePick(t, registry, "open", "first")
	if selected.Path != canonical {
		t.Fatalf("selected path = %q, want canonical path %q", selected.Path, canonical)
	}
	preview := `{"selection":"` + selected.Selection + `"}`
	create := `{"action":"open","selection":"` + selected.Selection + `"}`
	commit := `{"action":"open","confirmed":true,"selection":"` + selected.Selection + `"}`
	assertStatus := func(fn http.HandlerFunc, body, session string, want int) {
		t.Helper()
		if result := nativeRequest(fn, body, session); result.Code != want {
			t.Fatalf("got %d %s, want %d", result.Code, result.Body, want)
		}
	}
	assertStatus(registry.ServeProjectInspection, preview, "other", http.StatusGone)
	assertStatus(registry.ServeProjectInspection, preview, "first", http.StatusOK)
	assertStatus(registry.ServeProjects, `{"action":"create","confirmed":true,"name":"bad","selection":"`+selected.Selection+`"}`, "first", http.StatusBadRequest)
	assertStatus(registry.ServeProjects, create, "first", http.StatusBadRequest)
	assertStatus(registry.ServeProjects, `{"action":"open","path":"`+filepath.ToSlash(outside)+`"}`, "first", http.StatusBadRequest)
	if projects, err := registry.List(); err != nil || len(projects) != 0 {
		t.Fatalf("previews must not register: %+v %v", projects, err)
	}
	assertStatus(registry.ServeProjects, commit, "first", http.StatusCreated)
	if projects, err := registry.List(); err != nil || len(projects) != 1 || projects[0].Path != canonical {
		t.Fatalf("registration must preserve the canonical path: %+v %v", projects, err)
	}
	assertStatus(registry.ServeProjectInspection, preview, "first", http.StatusGone)
	assertStatus(registry.ServeProjects, commit, "first", http.StatusGone)
}

func TestNativeDirectoryRejectsReplacementEvenAtOriginalPath(t *testing.T) {
	registry := NewProjectRegistry(t.TempDir())
	parent := t.TempDir()
	folder := filepath.Join(parent, "project")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	registry.pickNative = func(context.Context) (string, error) { return folder, nil }
	selected := nativePick(t, registry, "open", "first")
	if err := os.Rename(folder, filepath.Join(parent, "original")); err != nil {
		if runtime.GOOS == "windows" {
			// Windows os.Root prevents removing or renaming its held directory.
			if result := nativeRequest(registry.ServeProjects, `{"action":"open","confirmed":true,"selection":"`+selected.Selection+`"}`, "first"); result.Code != http.StatusCreated {
				t.Fatalf("original folder not available: %d %s (rename error %v)", result.Code, result.Body, err)
			}
			return
		}
		t.Fatal(err)
	}
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	result := nativeRequest(registry.ServeProjects, `{"action":"open","confirmed":true,"selection":"`+selected.Selection+`"}`, "first")
	if result.Code != http.StatusNotFound {
		t.Fatalf("replacement accepted: %d %s", result.Code, result.Body)
	}
}

func TestNativeDirectoryCancelBusyRevokeAndExpire(t *testing.T) {
	registry := NewProjectRegistry(t.TempDir())
	entered := make(chan struct{})
	release := make(chan struct{})
	registry.pickNative = func(context.Context) (string, error) {
		close(entered)
		<-release
		return "", nil
	}
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- nativeRequest(registry.ServeNativeDirectory, `{"action":"open"}`, "first") }()
	<-entered
	if result := nativeRequest(registry.ServeNativeDirectory, `{"action":"open"}`, "first"); result.Code != http.StatusConflict {
		close(release)
		t.Fatalf("second native picker: %d %s", result.Code, result.Body)
	}
	close(release)
	if result := <-done; result.Code != http.StatusOK || !strings.Contains(result.Body.String(), `"cancelled":true`) {
		t.Fatalf("cancel: %d %s", result.Code, result.Body)
	}
	folder := t.TempDir()
	registry.pickNative = func(context.Context) (string, error) { return folder, nil }
	selected := nativePick(t, registry, "open", "first")
	body := `{"selection":"` + selected.Selection + `"}`
	if result := nativeRequest(registry.ServeNativeDirectoryRevoke, body, "first"); result.Code != http.StatusNoContent {
		t.Fatalf("revoke: %d %s", result.Code, result.Body)
	}
	if result := nativeRequest(registry.ServeProjectInspection, body, "first"); result.Code != http.StatusGone {
		t.Fatalf("revoked preview: %d %s", result.Code, result.Body)
	}
	selected = nativePick(t, registry, "open", "first")
	registry.nativeMu.Lock()
	registry.nativeGrants[selected.Selection].expires = time.Now().Add(-time.Second)
	registry.nativeMu.Unlock()
	body = `{"selection":"` + selected.Selection + `"}`
	if result := nativeRequest(registry.ServeProjectInspection, body, "first"); result.Code != http.StatusGone {
		t.Fatalf("expired preview: %d %s", result.Code, result.Body)
	}
}

func TestNativeDirectoryRejectsProtectedAndInjectedPath(t *testing.T) {
	registry := NewProjectRegistry(t.TempDir())
	store, err := registry.store()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(store, 0700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{store, registry.home, filepath.VolumeName(store) + string(filepath.Separator)} {
		registry.pickNative = func(context.Context) (string, error) { return path, nil }
		result := nativeRequest(registry.ServeNativeDirectory, `{"action":"open"}`, "first")
		if result.Code != http.StatusBadRequest {
			t.Errorf("%q accepted: %d %s", path, result.Code, result.Body)
		}
	}
	registry.pickNative = func(context.Context) (string, error) {
		t.Fatal("invalid picker request launched a process")
		return "", nil
	}
	if result := nativeRequest(registry.ServeNativeDirectory, `{"action":"open","path":"somewhere"}`, "first"); result.Code != http.StatusBadRequest {
		t.Fatalf("unexpected picker reply: %d %s", result.Code, result.Body)
	}
}

func TestNativeDirectoryOutsideHomeUsesAnchoredGitOrDeclinesWithoutWriting(t *testing.T) {
	registry := NewProjectRegistry(t.TempDir())
	outside := t.TempDir()
	registry.pickNative = func(context.Context) (string, error) { return outside, nil }
	if !canAnchorNativeGit(outside) {
		result := nativeRequest(registry.ServeNativeDirectory, `{"action":"create"}`, "first")
		if result.Code != http.StatusUnprocessableEntity || !strings.Contains(result.Body.String(), "native_write_unavailable") {
			t.Fatalf("unsupported write = %d %s", result.Code, result.Body)
		}
		if entries, err := os.ReadDir(outside); err != nil || len(entries) != 0 {
			t.Fatalf("unsupported write changed folder: %v %v", entries, err)
		}
		return
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not available")
	}
	selected := nativePick(t, registry, "create", "first")
	req := ProjectRequest{Action: "create", Name: "anchored", Confirmed: true, Selection: selected.Selection}
	folder, root, err := registry.useNativeDirectory(selected.Selection, "first", "create", true)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if _, err := registry.addInFolder(t.Context(), req, folder, root); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Join(outside, "anchored", ".git")); err != nil || !info.IsDir() {
		t.Fatalf("expected Git repository in selected folder: %v %v", info, err)
	}
}

func TestNativeDirectoryClearsLeasesAndCancelsActivePicker(t *testing.T) {
	registry := NewProjectRegistry(t.TempDir())
	folder := t.TempDir()
	registry.pickNative = func(context.Context) (string, error) { return folder, nil }
	selected := nativePick(t, registry, "open", "first")
	started := make(chan struct{})
	registry.pickNative = func(ctx context.Context) (string, error) {
		close(started)
		<-ctx.Done()
		return "", ctx.Err()
	}
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- nativeRequest(registry.ServeNativeDirectory, `{"action":"open"}`, "first") }()
	<-started
	registry.ClearNativeDirectoryGrants()
	select {
	case result := <-done:
		if result.Code != http.StatusServiceUnavailable {
			t.Fatalf("cancelled picker = %d %s", result.Code, result.Body)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("active native picker was not cancelled")
	}
	if result := nativeRequest(registry.ServeProjectInspection, `{"selection":"`+selected.Selection+`"}`, "first"); result.Code != http.StatusGone {
		t.Fatalf("revoked lease remained: %d %s", result.Code, result.Body)
	}
}

func TestNativePickerStdoutLimitCannotBeBypassedByCopy(t *testing.T) {
	var dst nativePickerBuffer
	// LimitReader removes WriterTo from the source, allowing a destination's
	// ReaderFrom to take over if it were accidentally embedded again.
	source := io.LimitReader(strings.NewReader(strings.Repeat("x", maxNativePath+1)), maxNativePath+1)
	if _, err := io.Copy(&dst, source); !errors.Is(err, errNativePickerUnavailable) || dst.buffer.Len() > maxNativePath {
		t.Fatalf("oversized native output accepted: %d bytes, %v", dst.buffer.Len(), err)
	}
}
