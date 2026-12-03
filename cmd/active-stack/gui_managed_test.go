package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/launchcontrol"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
)

func TestGUIManagedFlags(t *testing.T) {
	for _, args := range [][]string{{"--detach", "--json"}, {"--status"}, {"--stop", "--json"}} {
		if _, err := parseGUIFlags(args, i18n.LangEN); err != nil {
			t.Errorf("%v: %v", args, err)
		}
	}
	for _, args := range [][]string{{"--json"}, {"--status", "--stop"}, {"--detach", "--no-open"}, {"--stop", "--port", "7420"}} {
		if _, err := parseGUIFlags(args, i18n.LangEN); err == nil {
			t.Errorf("accepted incompatible flags %v", args)
		}
	}
}

func TestGUIWithoutFrontendStopsBeforeListening(t *testing.T) {
	var out, diagnostic bytes.Buffer
	env := guiEnv{stdout: &out, stderr: &diagnostic, lang: i18n.LangEN, assets: func() (fs.FS, bool) { return nil, false }}
	for _, args := range [][]string{nil, {"--detach", "--json"}} {
		out.Reset()
		diagnostic.Reset()
		if code := runGUI(args, env); code != 1 {
			t.Fatalf("runGUI %v: exit %d", args, code)
		}
		if len(args) == 0 && !strings.Contains(diagnostic.String(), "without the interface") {
			t.Fatalf("missing diagnostic: %q", diagnostic.String())
		}
		if len(args) > 0 {
			var got map[string]any
			if err := json.Unmarshal(out.Bytes(), &got); err != nil || got["status"] != "error" || got["error"] != "frontend_missing" {
				t.Fatalf("invalid JSON result: %s (%v)", &out, err)
			}
		}
	}
}

func TestManagedGUIRepeatingStartKeepsTheExistingPanel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	home := t.TempDir()
	var startup, diagnostics syncBuffer
	opened := make(chan string, 2)
	finished := make(chan int, 1)
	env := guiEnv{
		home: home, lang: i18n.LangEN, assets: testGUIAssets, stdout: &startup, stderr: &diagnostics,
		open:      func(address string) error { opened <- address; return nil },
		interrupt: func() (context.Context, context.CancelFunc) { return ctx, cancel },
	}
	port := freePort(t)
	go func() { finished <- runGUIWorker([]string{"--port", port}, env) }()
	var address string
	select {
	case address = <-opened:
	case exit := <-finished:
		t.Fatalf("worker exited with %d: %s", exit, startup.String())
	case <-time.After(6 * time.Second):
		t.Fatal("worker did not open browser")
	}
	base, _, _ := strings.Cut(address, "/#")
	if status, _ := get(t, base+"/"); status != 200 {
		t.Fatalf("managed panel returned %d", status)
	}

	var out bytes.Buffer
	client := env
	client.stdout = &out
	if code := runGUIWorker(nil, client); code != 0 {
		t.Fatalf("second start %d: %s", code, &out)
	}
	var repeat guiResult
	if err := json.Unmarshal(out.Bytes(), &repeat); err != nil || repeat.Status != "already_running" || repeat.Port == 0 || len(opened) != 0 {
		t.Fatalf("second start %s, err %v, repeat browser calls %d", &out, err, len(opened))
	}
	out.Reset()
	if code := runGUIWorker([]string{"--port", freePort(t)}, client); code != 1 {
		t.Fatalf("second start on different explicit port %d: %s", code, &out)
	}
	var mismatch guiResult
	if err := json.Unmarshal(out.Bytes(), &mismatch); err != nil || mismatch.Error != "port_mismatch" || mismatch.Port != repeat.Port || len(opened) != 0 {
		t.Fatalf("different explicit port: %s (%v)", &out, err)
	}
	if accessAddress.MatchString(startup.String()) || accessAddress.MatchString(out.String()) || accessAddress.MatchString(diagnostics.String()) {
		t.Fatal("managed output exposes the browser bootstrap address")
	}

	for _, step := range []struct{ mode, want string }{{"status", "running"}, {"stop", "stopped"}, {"status", "not_running"}} {
		out.Reset()
		if code := runManagedGUI(guiOptions{mode: step.mode, json: true, lang: i18n.LangEN}, client); code != 0 {
			t.Fatalf("%s exited %d: %s", step.mode, code, &out)
		}
		var result guiResult
		if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Status != step.want {
			t.Fatalf("%s: %s (%v)", step.mode, &out, err)
		}
	}
	select {
	case exit := <-finished:
		if exit != 0 {
			t.Errorf("worker exited with %d", exit)
		}
	case <-time.After(6 * time.Second):
		t.Fatal("worker did not exit after shutdown")
	}
}

func TestManagedGUIBusyPortNeverReadsStdin(t *testing.T) {
	port, err := strconv.Atoi(busyPort(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, explicit := range []bool{false, true} {
		var startup guiManagedStartup
		listener, code := guiListen(guiOptions{port: port, portExplicit: explicit}, guiEnv{managed: &startup})
		if explicit {
			if listener != nil || code != 1 || startup.failure != "port_unavailable" {
				t.Fatalf("explicit port result: %v, %d, %+v", listener, code, startup)
			}
			continue
		}
		if listener == nil || code != 0 {
			t.Fatalf("default port fallback: %v, %d", listener, code)
		}
		_ = listener.Close()
	}
}

func TestManagedReplacementRestoresAndPublishesItsOwnState(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", home)
	t.Setenv("LOCALAPPDATA", home)
	t.Setenv("ACTIVE_STACK_GUI_WORKER_FIXTURE", "1")
	port, err := strconv.Atoi(freePort(t))
	if err != nil {
		t.Fatal(err)
	}
	options := guiOptions{port: port, portExplicit: true, lang: i18n.LangEN}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	t.Cleanup(func() { _, _ = launchcontrol.Stop(context.Background(), home) })
	first := launchGUIWorker(exe, options)
	if first.Status != "started" || first.Port != port {
		t.Fatalf("old worker did not start: %+v", first)
	}
	if _, err := launchcontrol.Stop(context.Background(), home); err != nil {
		t.Fatal(err)
	}
	// The update has installed an unusable executable and saved the previous one.
	previous, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	replacement := filepath.Join(root, "active-stack.exe")
	for path, data := range map[string][]byte{replacement: []byte("invalid fixture"), replacement + ".old": previous} {
		if err := os.WriteFile(path, data, 0700); err != nil {
			t.Fatal(err)
		}
	}
	var diagnostic bytes.Buffer
	if code := restartManagedGUI(replacement, port, options, guiEnv{stderr: &diagnostic}); code != 0 {
		t.Fatalf("restart after rollback exited %d: %s", code, &diagnostic)
	}
	info, err := launchcontrol.Inspect(context.Background(), home)
	if err != nil || info.Port != port || info.PID == first.PID {
		t.Fatalf("replacement state: %+v, err %v, original %+v", info, err, first)
	}
	if status, _ := get(t, "http://127.0.0.1:"+strconv.Itoa(port)+"/"); status != 200 {
		t.Fatalf("replacement HTTP status %d", status)
	}
}
