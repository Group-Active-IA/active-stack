package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"html"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/server"
	"github.com/Group-Active-IA/active-stack/internal/i18n"
)

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type guiRun struct {
	t             *testing.T
	stdout        syncBuffer
	stderr        syncBuffer
	opened        chan string
	cancel        context.CancelFunc
	exit          chan int
	mu            sync.Mutex
	waitingSignal bool
}

// startGUI runs the command with a fake browser and a cancellable interrupt.
func startGUI(t *testing.T, stdin string, openErr error, args ...string) *guiRun {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	run := &guiRun{t: t, opened: make(chan string, 4), cancel: cancel, exit: make(chan int, 1)}
	env := guiEnv{
		assets:  testGUIAssets,
		stdin:   strings.NewReader(stdin),
		stdout:  &run.stdout,
		stderr:  &run.stderr,
		lang:    i18n.LangEN,
		version: "v9.9.9-test",
		open: func(url string) error {
			run.opened <- url
			return openErr
		},
		interrupt: func() (context.Context, context.CancelFunc) {
			run.mu.Lock()
			run.waitingSignal = true
			run.mu.Unlock()
			return ctx, func() {}
		},
	}
	go func() { run.exit <- runGUI(args, env) }()
	t.Cleanup(cancel)
	return run
}

func testGUIAssets() (fs.FS, bool) {
	return fstest.MapFS{"index.html": {Data: []byte("<title>Panel de prueba</title>")}}, true
}

func (r *guiRun) wait() int {
	r.t.Helper()
	select {
	case code := <-r.exit:
		return code
	case <-time.After(10 * time.Second):
		r.t.Fatalf("command did not finish\nstdout: %s\nstderr: %s", r.stdout.String(), r.stderr.String())
		return -1
	}
}

func (r *guiRun) stop() int {
	r.cancel()
	return r.wait()
}

var accessAddress = regexp.MustCompile(`http://127\.0\.0\.1:(\d+)/#code=([A-Za-z0-9_-]+)`)

// address waits for the access address to be printed.
func (r *guiRun) address() (url, base, port, code string) {
	r.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if m := accessAddress.FindStringSubmatch(r.stdout.String()); m != nil {
			return m[0], "http://127.0.0.1:" + m[1], m[1], m[2]
		}
		select {
		case exit := <-r.exit:
			r.t.Fatalf("command ended with %d\nstdout: %s\nstderr: %s", exit, r.stdout.String(), r.stderr.String())
		case <-time.After(10 * time.Millisecond):
		}
	}
	r.t.Fatalf("no address printed: %s", r.stdout.String())
	return
}

func freePort(t *testing.T) string {
	t.Helper()
	l, err := server.Listen(0)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

func busyPort(t *testing.T) string {
	t.Helper()
	l, err := server.Listen(0)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

func assertFree(t *testing.T, port string) {
	t.Helper()
	n, _ := strconv.Atoi(port)
	l, err := server.Listen(n)
	if err != nil {
		t.Fatalf("port %s still taken: %v", port, err)
	}
	_ = l.Close()
}

var testClient = &http.Client{Timeout: 5 * time.Second}

func get(t *testing.T, url string) (int, string) {
	t.Helper()
	response, err := testClient.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	return response.StatusCode, string(body)
}

func TestGUIFlagDefaults(t *testing.T) {
	o, err := parseGUIFlags(nil, i18n.LangES)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if o.port != 7420 || o.noOpen || o.help || o.lang != i18n.LangES {
		t.Fatalf("defaults = %+v", o)
	}
}

func TestGUIRejectsInvalidArguments(t *testing.T) {
	for _, args := range [][]string{
		{"--port", "0"},
		{"--port", "65536"},
		{"--port", "-1"},
		{"--port", "abc"},
		{"--port"},
		{"--lang", "fr"},
		{"--lang", ""},
		{"--host", "0.0.0.0"},
		{"sobra"},
	} {
		run := startGUI(t, "", nil, args...)
		if code := run.wait(); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
		if accessAddress.MatchString(run.stdout.String()) || len(run.opened) != 0 || run.waitingSignal {
			t.Errorf("%v: the server started", args)
		}
		if !strings.Contains(run.stderr.String(), "active-stack gui") {
			t.Errorf("%v: no usage in %q", args, run.stderr.String())
		}
	}
}

func TestGUIHelp(t *testing.T) {
	for lang, want := range map[string]string{"es": "Uso: active-stack gui", "en": "Usage: active-stack gui"} {
		for _, flag := range []string{"--help", "-h"} {
			run := startGUI(t, "", nil, "--lang", lang, flag)
			if code := run.wait(); code != 0 {
				t.Errorf("%s: exit %d", flag, code)
			}
			out := run.stdout.String()
			for _, part := range []string{want, "--port", "--no-open", "--lang", "7420"} {
				if !strings.Contains(out, part) {
					t.Errorf("%s %s: help lacks %q:\n%s", lang, flag, part, out)
				}
			}
		}
	}
}

func TestGUILanguage(t *testing.T) {
	for _, tc := range []struct {
		args []string
		lang i18n.Lang
	}{
		{[]string{"--lang", "es"}, i18n.LangES},
		{[]string{"--lang", "en"}, i18n.LangEN},
		{nil, i18n.LangEN}, // the saved preference of the test environment
	} {
		port := freePort(t)
		run := startGUI(t, "", nil, append(tc.args, "--port", port, "--no-open")...)
		_, base, _, _ := run.address()
		_, page := get(t, base+"/")
		for _, key := range []string{"gui.page.title", "gui.page.connecting", "gui.page.connected", "gui.page.failed"} {
			text := i18n.T(tc.lang, key)
			if text == key || !strings.Contains(page, htmlText(text)) {
				t.Errorf("%v: page lacks %s (%q):\n%s", tc.args, key, text, page)
			}
		}
		if !strings.Contains(page, `<html lang="`+string(tc.lang)+`">`) {
			t.Errorf("%v: wrong page language", tc.args)
		}
		if want := i18n.T(tc.lang, "gui.stop"); !strings.Contains(run.stdout.String(), want) {
			t.Errorf("%v: output lacks %q: %s", tc.args, want, run.stdout.String())
		}
		run.stop()
	}
}

func TestGUIListensAndStopsOnInterrupt(t *testing.T) {
	port := freePort(t)
	run := startGUI(t, "", nil, "--port", port, "--no-open")
	_, base, printed, _ := run.address()
	if printed != port {
		t.Fatalf("listening on %s, want %s", printed, port)
	}
	if status, _ := get(t, base+"/"); status != http.StatusOK {
		t.Fatalf("got %d", status)
	}
	if code := run.stop(); code != 0 {
		t.Fatalf("exit %d, stderr %s", code, run.stderr.String())
	}
	if !strings.Contains(run.stdout.String(), i18n.T(i18n.LangEN, "gui.stopped")) {
		t.Errorf("no goodbye: %s", run.stdout.String())
	}
	assertFree(t, port)
}

func TestGUIBusyPortAccepted(t *testing.T) {
	for _, answer := range []string{"y\n", "YES\n", "s\n", "si\n", "Sí\n", "y"} {
		busy := busyPort(t)
		run := startGUI(t, answer, nil, "--port", busy, "--no-open")
		_, base, offered, _ := run.address()
		if offered == busy {
			t.Fatalf("offered the busy port")
		}
		if warning := run.stderr.String(); !strings.Contains(warning, busy) {
			t.Errorf("%q: no warning about port %s: %s", answer, busy, warning)
		}
		if out := run.stdout.String(); !strings.Contains(out, i18n.Tf(i18n.LangEN, "gui.port.offer", mustAtoi(t, offered))) {
			t.Errorf("%q: offer missing:\n%s", answer, out)
		}
		if status, _ := get(t, base+"/"); status != http.StatusOK {
			t.Errorf("%q: got %d", answer, status)
		}
		run.stop()
	}
}

func TestGUIBusyPortNotAccepted(t *testing.T) {
	offer := regexp.MustCompile(`active-stack gui --port (\d+)`)
	for _, answer := range []string{"n\n", "\n", "", "maybe\n"} {
		busy := busyPort(t)
		run := startGUI(t, answer, nil, "--port", busy)
		if code := run.wait(); code != 1 {
			t.Errorf("%q: exit %d, want 1", answer, code)
		}
		if accessAddress.MatchString(run.stdout.String()) || len(run.opened) != 0 {
			t.Errorf("%q: the server started", answer)
		}
		m := offer.FindStringSubmatch(run.stderr.String())
		if m == nil {
			t.Fatalf("%q: no command to start on the offered port: %s", answer, run.stderr.String())
		}
		assertFree(t, m[1])
	}
}

func TestGUIOpensTheBrowser(t *testing.T) {
	run := startGUI(t, "", nil, "--port", freePort(t))
	url, _, _, _ := run.address()
	select {
	case opened := <-run.opened:
		if opened != url {
			t.Fatalf("opened %s, printed %s", opened, url)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the browser was not opened")
	}
	run.stop()
	if len(run.opened) != 0 {
		t.Error("opened twice")
	}
}

func TestGUINoOpen(t *testing.T) {
	run := startGUI(t, "", nil, "--port", freePort(t), "--no-open")
	run.address()
	run.stop()
	if len(run.opened) != 0 {
		t.Fatal("the browser was opened")
	}
}

func TestGUIKeepsServingWhenTheBrowserFails(t *testing.T) {
	run := startGUI(t, "", errors.New("no hay navegador"), "--port", freePort(t))
	url, base, _, _ := run.address()
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(run.stderr.String(), "no hay navegador") {
		if time.Now().After(deadline) {
			t.Fatalf("no warning: %s", run.stderr.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
	if status, _ := get(t, base+"/"); status != http.StatusOK {
		t.Fatalf("got %d", status)
	}
	if !strings.Contains(run.stdout.String(), url) {
		t.Fatal("address no longer visible")
	}
	if code := run.stop(); code != 0 {
		t.Fatalf("exit %d", code)
	}
}

func TestGUIOutputHoldsNoSecrets(t *testing.T) {
	run := startGUI(t, "", nil, "--port", freePort(t))
	_, base, _, code := run.address()
	post := func(origin, body string) *http.Response {
		r, _ := http.NewRequest(http.MethodPost, base+"/api/v1/auth/exchange", strings.NewReader(body))
		r.Header.Set("Origin", origin)
		response, err := testClient.Do(r)
		if err != nil {
			t.Fatalf("POST: %v", err)
		}
		_ = response.Body.Close()
		return response
	}
	body, _ := json.Marshal(map[string]string{"code": code})
	post("http://evil.example", string(body))
	post(base, "roto")
	granted := post(base, string(body))
	if granted.StatusCode != http.StatusNoContent || len(granted.Cookies()) != 1 {
		t.Fatalf("exchange: %d", granted.StatusCode)
	}
	session := granted.Cookies()[0]
	r, _ := http.NewRequest(http.MethodGet, base+"/api/v1/meta", nil)
	r.AddCookie(session)
	r.Header.Set("X-Active-Stack-Session", granted.Header.Get("X-Active-Stack-Session"))
	response, err := testClient.Do(r)
	if err != nil {
		t.Fatalf("meta: %v", err)
	}
	meta, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if !strings.Contains(string(meta), "v9.9.9-test") {
		t.Fatalf("meta = %s", meta)
	}
	if replay := post(base, string(body)); replay.StatusCode != http.StatusUnauthorized {
		t.Fatalf("replay: %d", replay.StatusCode)
	}
	get(t, base+"/api/v1/meta")
	run.stop()

	output := run.stdout.String() + run.stderr.String()
	if !strings.Contains(output, i18n.T(i18n.Lang("es"), "gui.session.redeemed")) && !strings.Contains(output, i18n.T(i18n.Lang("en"), "gui.session.redeemed")) {
		t.Error("missing terminal redemption notice")
	}
	if !strings.Contains(output, i18n.T(i18n.Lang("es"), "gui.session.revoked")) && !strings.Contains(output, i18n.T(i18n.Lang("en"), "gui.session.revoked")) {
		t.Error("missing terminal revocation notice")
	}
	if strings.Contains(output, session.Value) || strings.Contains(output, granted.Header.Get("X-Active-Stack-Session")) {
		t.Error("the session was written to the output")
	}
	if n := strings.Count(output, code); n != 1 {
		t.Errorf("the code appears %d times, want 1", n)
	}
}

// Runs the command with its real wiring, on a home folder holding decoy agent
// credentials: none of them may show up in what it serves or prints.
func TestGUIServesNoAgentCredentials(t *testing.T) {
	const canary = "CANARIO-credencial-de-agente"
	home := t.TempDir()
	for _, name := range []string{
		".claude/.credentials.json",
		".claude.json",
		".codex/auth.json",
		".local/share/opencode/auth.json",
		".gemini/oauth_creds.json",
		".gemini/antigravity/auth.json",
		"AppData/Roaming/opencode/auth.json",
		"AppData/Local/opencode/auth.json",
	} {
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

	// Only the terminal, the browser and the interrupt are replaced.
	env := guiCommandEnv()
	env.assets = testGUIAssets
	var stdout, stderr syncBuffer
	opened := make(chan string, 1)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	env.stdin, env.stdout, env.stderr = strings.NewReader(""), &stdout, &stderr
	env.open = func(url string) error {
		opened <- url
		return nil
	}
	env.interrupt = func() (context.Context, context.CancelFunc) { return ctx, func() {} }

	exit := make(chan int, 1)
	port := freePort(t)
	go func() { exit <- runGUI([]string{"--port", port}, env) }()
	var address []string
	select {
	case url := <-opened:
		address = accessAddress.FindStringSubmatch(url)
	case <-time.After(10 * time.Second):
		t.Fatalf("the command did not start: %s", stderr.String())
	}
	if address == nil {
		t.Fatal("no access address")
	}
	base, code := "http://127.0.0.1:"+address[1], address[2]

	var seen strings.Builder
	var session []*http.Cookie
	var token string
	fetch := func(method, path, body string) int {
		r, err := http.NewRequest(method, base+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("Origin", base)
		if token != "" {
			r.Header.Set("X-Active-Stack-Session", token)
		}
		for _, cookie := range session {
			r.AddCookie(cookie)
		}
		response, err := testClient.Do(r)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer response.Body.Close()
		content, _ := io.ReadAll(response.Body)
		seen.Write(content)
		_ = response.Header.Write(&seen)
		session = append(session, response.Cookies()...)
		if value := response.Header.Get("X-Active-Stack-Session"); value != "" {
			token = value
		}
		return response.StatusCode
	}
	body, _ := json.Marshal(map[string]string{"code": code})
	for _, step := range []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/", "", http.StatusOK},
		{http.MethodGet, "/access.js", "", http.StatusOK},
		{http.MethodPost, "/api/v1/auth/exchange", string(body), http.StatusNoContent},
		{http.MethodGet, "/api/v1/meta", "", http.StatusOK},
	} {
		if got := fetch(step.method, step.path, step.body); got != step.want {
			t.Fatalf("%s %s: got %d, want %d", step.method, step.path, got, step.want)
		}
	}
	cancel()
	select {
	case <-exit:
	case <-time.After(10 * time.Second):
		t.Fatal("the command did not stop")
	}

	if all := seen.String() + stdout.String() + stderr.String(); strings.Contains(all, canary) {
		t.Error("an agent credential came out of the command")
	}
}

func TestBrowserCommand(t *testing.T) {
	const url = "http://127.0.0.1:7420/#code=abc"
	for goos, want := range map[string]string{
		"windows": "rundll32 url.dll,FileProtocolHandler " + url,
		"darwin":  "open " + url,
		"linux":   "xdg-open " + url,
		"freebsd": "xdg-open " + url,
	} {
		name, args := browserCommand(goos, url)
		if got := name + " " + strings.Join(args, " "); got != want {
			t.Errorf("%s: %q, want %q", goos, got, want)
		}
	}
}

func mustAtoi(t *testing.T, s string) int {
	t.Helper()
	n, err := strconv.Atoi(s)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// htmlText escapes the same characters the page does.
func htmlText(s string) string { return html.EscapeString(s) }
