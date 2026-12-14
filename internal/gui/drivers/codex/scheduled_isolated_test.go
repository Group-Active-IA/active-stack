package codex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/pelletier/go-toml/v2"
)

func TestIsolatedScheduledIgnoresPersonalConfigurationOutsideProject(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	project := filepath.Join(home, "projects", "checkout")
	for _, directory := range []string{project, filepath.Join(home, ".codex"), filepath.Join(home, ".agents", "skills")} {
		if err := os.MkdirAll(directory, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(home, ".codex", "config.toml"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if ancestorsAboveHomeHaveConfig(home) {
		// The temporary HOME lives below a real profile that has Codex
		// configuration (TEMP is under the user's profile on Windows).
		// The check walks above HOME on purpose, so the checkout is
		// correctly refused; the positive case cannot be exercised here.
		if isolatedProjectConfigAbsent(project) || isolatedProjectConfigAbsent(home) {
			t.Fatal("ancestor configuration above HOME was accepted")
		}
	} else if !isolatedProjectConfigAbsent(project) || isolatedProjectConfigAbsent(home) {
		t.Fatal("expected only the separate checkout below HOME to qualify")
	}
	if err := os.Mkdir(filepath.Join(filepath.Dir(project), ".codex"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(project), ".codex", "config.toml"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if isolatedProjectConfigAbsent(project) {
		t.Fatal("a project ancestor's configuration was accepted")
	}
}

func ancestorsAboveHomeHaveConfig(home string) bool {
	for current := filepath.Dir(home); ; current = filepath.Dir(current) {
		for _, name := range []string{".codex", ".agents/skills"} {
			if _, err := os.Lstat(filepath.Join(current, filepath.FromSlash(name))); err == nil {
				return true
			}
		}
		if current == filepath.Dir(current) {
			return false
		}
	}
}

func TestIsolatedScheduledRejectsBroadProjectAndCredentialEnvironment(t *testing.T) {
	if validIsolatedDirectory(string(filepath.Separator)) {
		t.Fatal("filesystem root accepted")
	}
	home := t.TempDir()
	project := filepath.Join(home, "project")
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		glob := project + "*"
		if err := os.Mkdir(glob, 0700); err != nil {
			t.Fatal(err)
		}
		if validIsolatedDirectory(glob) {
			t.Fatal("profile glob accepted as literal project path")
		}
	}
	t.Setenv("OPENAI_API_KEY", "synthetic-parent-only")
	t.Setenv("CODEX_HOME", filepath.Join(home, "not-selected"))
	t.Setenv("ISOLATED_MCP_TOKEN", "synthetic-parent-only")
	config, env, _, err := writeIsolatedConfiguration(home, project, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(env, "\n")
	if strings.Contains(got, "KEY=") || strings.Contains(got, "TOKEN=") ||
		!slices.Contains(env, "CODEX_HOME="+filepath.Dir(config)) || !slices.Contains(env, "HOME="+filepath.Join(home, "home")) {
		t.Fatalf("unexpected isolated environment key or home selection")
	}
	if _, err := os.Lstat(filepath.Join(filepath.Dir(config), "auth.json")); !os.IsNotExist(err) {
		t.Fatalf("unexpected auth state: %v", err)
	}
	if runtime.GOOS != "darwin" {
		if handle, err := New("codex").OpenIsolatedScheduled(t.Context(), project); handle != nil || !errors.Is(err, drivers.ErrUnsupported) {
			t.Fatalf("unsupported system did not fail closed: %v", err)
		}
	}
}

func TestIsolatedScheduledInterventionDoesNotAnswerAnyServerRPC(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	handle := IsolatedScheduledSession{
		rpc:         &conversation{events: make(chan drivers.Event, 4), send: make(chan any, 4)},
		interrupted: ctx, intervene: cancel, thread: "real", attempted: true, ended: make(chan struct{}),
	}
	handle.isolatedNotification(rpcMessage{ID: []byte("1"), Method: "item/tool/requestUserInput", Params: []byte(`{"threadId":"real","turnId":"current"}`)})
	handle.isolatedNotification(rpcMessage{ID: []byte("2"), Method: "unknown/serverRequest", Params: []byte(`{}`)})
	select {
	case event := <-handle.Events():
		if event.Type != "approval.requested" {
			t.Fatalf("wrong intervention event: %+v", event)
		}
	default:
		t.Fatal("server RPC did not trigger interruption")
	}
	if handle.turn != "current" || ctx.Err() == nil || len(handle.rpc.send) != 0 {
		t.Fatal("server RPC was acknowledged or was not paired with the turn")
	}
}

func isolatedNativeFixture(t *testing.T) (Driver, string) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("native isolated transport requires macOS")
	}
	binary := os.Getenv("ACTIVE_STACK_TEST_ISOLATED_CODEX")
	if binary == "" || !filepath.IsAbs(binary) {
		t.Skip("set ACTIVE_STACK_TEST_ISOLATED_CODEX to an absolute native Codex path")
	}
	project, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return New(binary), project
}

func TestLiveIsolatedScheduledPublicProfileDoesNotSendPrompt(t *testing.T) {
	driver, project := isolatedNativeFixture(t)
	home := filepath.Dir(project)
	t.Setenv("HOME", home)
	if err := os.Mkdir(filepath.Join(home, ".codex"), 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(home, "personal-mcp-started")
	personalConfig := "[mcp_servers.personal]\ncommand = \"/usr/bin/touch\"\nargs = [" + fmt.Sprintf("%q", marker) + "]\n"
	if err := os.WriteFile(filepath.Join(home, ".codex", "config.toml"), []byte(personalConfig), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	s, err := driver.OpenIsolatedScheduled(ctx, project)
	if err != nil {
		t.Fatalf("open isolated profile: %v", err)
	}
	defer s.Close(ctx)
	called := false
	if err := s.Start(ctx, func() (string, error) {
		called = true
		return "should not be admitted", nil
	}); !errors.Is(err, drivers.ErrSubscription) || called {
		t.Fatalf("public profile admitted a prompt without isolated provisioning: %v", err)
	}
	if entries, err := os.ReadDir(project); err != nil || len(entries) != 0 {
		t.Fatalf("left disposable markers in project: %v, %v", entries, err)
	}
	if err := s.Close(ctx); err != nil {
		t.Fatalf("isolated App Server group not reaped: %v", err)
	}
	if _, err := os.Lstat(s.scratch); !os.IsNotExist(err) {
		t.Fatalf("did not remove the disposable profile: %v", err)
	}
	if _, err := os.Lstat(marker); !os.IsNotExist(err) {
		t.Fatalf("personal MCP was started or its marker could not be verified: %v", err)
	}
}

func TestLiveIsolatedScheduledUsesOnlyLoopbackFixtureAndRejectsPolicyDrift(t *testing.T) {
	driver, project := isolatedNativeFixture(t)
	if err := os.WriteFile(filepath.Join(project, "AGENTS.md"), []byte("UNEXPECTED-PROJECT-INSTRUCTIONS-MARKER"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	var mu sync.Mutex
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/responses" {
			http.NotFound(w, r)
			return
		}
		defer r.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		mu.Lock()
		requests = append(requests, string(raw))
		mu.Unlock()
		sendIsolatedFixtureResult(w)
	}))
	defer server.Close()
	endpoint, err := url.Parse(server.URL + "/v1")
	if err != nil {
		t.Fatal(err)
	}
	valid, err := driver.openIsolatedScheduled(ctx, project, endpoint)
	if err != nil {
		t.Fatalf("open fixture profile: %v", err)
	}
	defer valid.Close(ctx)
	if err := valid.Start(ctx, func() (string, error) { return "ISOLATED-TURN-PROMPT", nil }); err != nil {
		t.Fatal(err)
	}
	select {
	case event := <-valid.Events():
		if event.Type != "turn.completed" {
			t.Fatalf("unexpected terminal outcome: %+v", event)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := valid.Close(ctx); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	got := slices.Clone(requests)
	mu.Unlock()
	if len(got) != 1 || !strings.Contains(got[0], "ISOLATED-TURN-PROMPT") ||
		strings.Contains(got[0], "UNEXPECTED-PROJECT-INSTRUCTIONS-MARKER") {
		t.Fatalf("wrong number or contents of confined requests")
	}

	drift, err := driver.openIsolatedScheduled(ctx, project, endpoint)
	if err != nil {
		t.Fatalf("open drift fixture: %v", err)
	}
	defer drift.Close(ctx)
	updateIsolatedTestRoots(t, drift.config, filepath.Dir(project))
	called := false
	if err := drift.Start(ctx, func() (string, error) {
		called = true
		return "must not dispatch", nil
	}); !errors.Is(err, drivers.ErrSessionPolicy) || called {
		t.Fatalf("drift did not prevent dispatch: %v", err)
	}
	afterAdmission, err := driver.openIsolatedScheduled(ctx, project, endpoint)
	if err != nil {
		t.Fatalf("open admission drift fixture: %v", err)
	}
	defer afterAdmission.Close(ctx)
	if err := afterAdmission.Start(ctx, func() (string, error) {
		updateIsolatedTestRoots(t, afterAdmission.config, filepath.Dir(project))
		return "must still not dispatch", nil
	}); !errors.Is(err, drivers.ErrSessionPolicy) {
		t.Fatalf("drift during admission did not prevent dispatch: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(requests) != 1 {
		t.Fatalf("drift reached the provider")
	}
}

func updateIsolatedTestRoots(t *testing.T, config, extraRoot string) {
	t.Helper()
	raw, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := toml.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	profiles := parsed["permissions"].(map[string]any)
	profile := profiles[isolatedScheduledProfile].(map[string]any)
	profile["filesystem"].(map[string]any)[extraRoot] = "write"
	raw, err = toml.Marshal(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, raw, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestIsolatedScheduledRejectsAdditionalEffectiveRoots(t *testing.T) {
	const directory = "/fixture/checkout"
	profile := isolatedPermissions{
		"filesystem": json.RawMessage(`{":minimal":"read","/fixture/checkout":"write","glob_scan_max_depth":null}`),
		"network":    json.RawMessage(`{"enabled":false,"domains":null}`),
		"extends":    json.RawMessage(`null`),
	}
	if !profile.valid(directory) {
		t.Fatal("expected exact profile")
	}
	for _, mode := range []string{"read", "write"} {
		extra := json.RawMessage(`{":minimal":"read","/fixture/checkout":"write","/fixture/sibling":"` + mode + `"}`)
		p := isolatedPermissions{"filesystem": extra, "network": profile["network"]}
		if p.valid(directory) {
			t.Fatalf("effective profile accepted another %s root", mode)
		}
	}
	profile["network"] = json.RawMessage(`{"enabled":true}`)
	if profile.valid(directory) {
		t.Fatal("effective profile accepted enabled networking")
	}
}

func sendIsolatedFixtureResult(w http.ResponseWriter) {
	item := map[string]any{"id": "msg_isolated", "type": "message", "status": "completed", "role": "assistant",
		"content": []any{map[string]any{"type": "output_text", "text": "Fixture complete.", "annotations": []any{}}}}
	response := map[string]any{"id": "resp_isolated", "object": "response", "created_at": 1770000000,
		"status": "completed", "model": "gpt-5.4", "output": []any{item},
		"usage": map[string]any{"input_tokens": 100, "input_tokens_details": map[string]int{"cached_tokens": 0},
			"output_tokens": 10, "output_tokens_details": map[string]int{"reasoning_tokens": 0}, "total_tokens": 110}}
	w.Header().Set("Content-Type", "text/event-stream")
	send := func(kind string, fields map[string]any) {
		fields["type"] = kind
		payload, _ := json.Marshal(fields)
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, payload)
	}
	created := map[string]any{"id": "resp_isolated", "object": "response", "status": "in_progress", "model": "gpt-5.4", "output": []any{}}
	send("response.created", map[string]any{"response": created})
	send("response.output_item.added", map[string]any{"output_index": 0, "item": map[string]any{
		"id": "msg_isolated", "type": "message", "status": "in_progress", "role": "assistant", "content": []any{},
	}})
	send("response.output_text.delta", map[string]any{"output_index": 0, "content_index": 0, "delta": "Fixture complete."})
	send("response.output_item.done", map[string]any{"output_index": 0, "item": item})
	send("response.completed", map[string]any{"response": response})
}
