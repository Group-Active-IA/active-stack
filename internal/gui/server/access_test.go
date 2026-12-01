package server

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func accessCode(t *testing.T, s *Server) string {
	t.Helper()
	u, err := url.Parse(s.URL())
	if err != nil {
		t.Fatalf("URL: %v", err)
	}
	code := strings.TrimPrefix(u.Fragment, "code=")
	if code == "" || code == u.Fragment {
		t.Fatalf("no code in fragment of %s", s.URL())
	}
	return code
}

func exchange(s *Server, code string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]string{"code": code})
	return serve(s, request(s, http.MethodPost, "/api/v1/auth/exchange", string(body)))
}

type testSession struct {
	*http.Cookie
	token string
}

func (s testSession) authorize(r *http.Request) {
	r.AddCookie(s.Cookie)
	r.Header.Set(SessionHeader, s.token)
}

// signIn exchanges the code and returns both session factors.
func signIn(t *testing.T, s *Server) testSession {
	t.Helper()
	w := exchange(s, accessCode(t, s))
	if w.Code != http.StatusNoContent {
		t.Fatalf("exchange: got %d", w.Code)
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %v", cookies)
	}
	return testSession{Cookie: cookies[0], token: w.Header().Get(SessionHeader)}
}

func meta(s *Server, session testSession) *httptest.ResponseRecorder {
	r := request(s, http.MethodGet, "/api/v1/meta", "")
	session.authorize(r)
	return serve(s, r)
}

func TestAccessAddress(t *testing.T) {
	s, _ := newTestServer(t)
	code := accessCode(t, s)
	if want := ownOrigin(s) + "/#code=" + code; s.URL() != want {
		t.Fatalf("URL = %s, want %s", s.URL(), want)
	}
	// 32 random bytes in unpadded base64url.
	if len(code) != 43 {
		t.Fatalf("code length = %d", len(code))
	}
	other, _ := newTestServer(t)
	if accessCode(t, other) == code {
		t.Fatal("two runs share a code")
	}
}

func TestSecretsAreRandomThroughout(t *testing.T) {
	const samples = 64
	var seen [32]map[byte]bool
	for i := range seen {
		seen[i] = map[byte]bool{}
	}
	for range samples {
		secret, err := newSecret()
		if err != nil {
			t.Fatal(err)
		}
		raw, err := base64.RawURLEncoding.DecodeString(secret)
		if err != nil || len(raw) != len(seen) {
			t.Fatalf("secret %q: %d bytes, %v", secret, len(raw), err)
		}
		for i, b := range raw {
			seen[i][b] = true
		}
	}
	// 64 random samples of one byte give about 57 different values.
	for i, values := range seen {
		if len(values) < samples/2 {
			t.Errorf("byte %d took only %d values in %d secrets", i, len(values), samples)
		}
	}
}

func TestExchangeDeliversTheSessionCookie(t *testing.T) {
	s, _ := newTestServer(t)
	code := accessCode(t, s)
	cookie := signIn(t, s)
	if cookie.Name != "active_stack_gui_"+strconv.Itoa(s.port) {
		t.Errorf("name = %s", cookie.Name)
	}
	if !cookie.HttpOnly {
		t.Error("cookie is readable from scripts")
	}
	if cookie.SameSite != http.SameSiteStrictMode {
		t.Errorf("SameSite = %v", cookie.SameSite)
	}
	if cookie.Path != "/" || cookie.Domain != "" || cookie.Secure || cookie.MaxAge != 0 || !cookie.Expires.IsZero() {
		t.Errorf("unexpected attributes: %+v", cookie)
	}
	if len(cookie.Value) != 43 || cookie.Value == code {
		t.Errorf("weak or reused session value")
	}
	raw, err := base64.RawURLEncoding.DecodeString(cookie.token)
	if err != nil || len(raw) != secretBytes || cookie.token == cookie.Value || cookie.token == code {
		t.Fatal("API token must be a separate random factor")
	}
}

func TestCodeWorksOnce(t *testing.T) {
	s, _ := newTestServer(t)
	code := accessCode(t, s)
	first := signIn(t, s)
	w := exchange(s, code)
	if w.Code != http.StatusUnauthorized || len(w.Result().Cookies()) != 0 || w.Header().Get(SessionHeader) != "" {
		t.Fatalf("second use: got %d, cookies %v", w.Code, w.Result().Cookies())
	}
	// Once exchanged there is no code left: nothing, empty included, matches.
	for _, body := range []string{`{"code":""}`, `{}`, `null`} {
		w := serve(s, request(s, http.MethodPost, "/api/v1/auth/exchange", body))
		if w.Code != http.StatusUnauthorized || len(w.Result().Cookies()) != 0 {
			t.Errorf("%s after the exchange: got %d", body, w.Code)
		}
	}
	if meta(s, first).Code != http.StatusUnauthorized {
		t.Fatal("a spent code must revoke the session")
	}
}

func TestCodeExpires(t *testing.T) {
	for after, want := range map[time.Duration]int{
		2*time.Minute - time.Second: http.StatusNoContent,
		2 * time.Minute:             http.StatusUnauthorized,
		time.Hour:                   http.StatusUnauthorized,
	} {
		s, clock := newTestServer(t)
		clock.now = clock.now.Add(after)
		w := exchange(s, accessCode(t, s))
		if w.Code != want {
			t.Errorf("after %s: got %d, want %d", after, w.Code, want)
		}
		if want != http.StatusNoContent && len(w.Result().Cookies()) != 0 {
			t.Errorf("after %s: cookie delivered", after)
		}
	}
}

func TestWrongCodeDoesNotBurnTheCode(t *testing.T) {
	s, _ := newTestServer(t)
	code := accessCode(t, s)
	for _, wrong := range []string{"", "x", code[:len(code)-1], code + "x", strings.ToUpper(code)} {
		w := exchange(s, wrong)
		if w.Code != http.StatusUnauthorized || len(w.Result().Cookies()) != 0 {
			t.Errorf("wrong code %q: got %d", wrong, w.Code)
		}
	}
	signIn(t, s)
}

func TestExchangeRejectsBadBodies(t *testing.T) {
	s, _ := newTestServer(t)
	for name, body := range map[string]string{
		"empty":     "",
		"not json":  "code=abc",
		"oversized": `{"code":"` + strings.Repeat("a", 10_000) + `"}`,
	} {
		w := serve(s, request(s, http.MethodPost, "/api/v1/auth/exchange", body))
		if w.Code != http.StatusBadRequest || len(w.Result().Cookies()) != 0 {
			t.Errorf("%s: got %d", name, w.Code)
		}
	}
	signIn(t, s)
}

func TestSimultaneousExchangesYieldOneSession(t *testing.T) {
	s, _ := newTestServer(t)
	code := accessCode(t, s)
	const attempts = 50
	results := make(chan int, attempts)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results <- exchange(s, code).Code
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	granted := 0
	for status := range results {
		if status == http.StatusNoContent {
			granted++
		}
	}
	if granted != 1 {
		t.Fatalf("granted %d sessions, want 1", granted)
	}
}

func TestMetaReportsTheVersion(t *testing.T) {
	s, _ := newTestServer(t)
	w := meta(s, signIn(t, s))
	if w.Code != http.StatusOK {
		t.Fatalf("got %d", w.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("body %q: %v", w.Body.String(), err)
	}
	if body["version"] != "v9.9.9-test" || len(body) != 1 {
		t.Fatalf("body = %v", body)
	}
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %s", got)
	}
}

func TestOwnCookieWinsOverOneSetByAnotherLocalServer(t *testing.T) {
	s, _ := newTestServer(t)
	cookie := signIn(t, s)
	r := request(s, http.MethodGet, "/api/v1/meta", "")
	r.AddCookie(&http.Cookie{Name: cookie.Name, Value: "ajena"})
	cookie.authorize(r)
	if w := serve(s, r); w.Code != http.StatusOK {
		t.Fatalf("got %d", w.Code)
	}
}

func TestSessionDoesNotSurviveARestart(t *testing.T) {
	s, _ := newTestServer(t)
	old := signIn(t, s)
	restarted, err := New(Options{Listener: s.listener, Version: "v9.9.9-test"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if w := meta(restarted, old); w.Code != http.StatusUnauthorized {
		t.Fatalf("before signing in: got %d", w.Code)
	}
	signIn(t, restarted)
	if w := meta(restarted, old); w.Code != http.StatusUnauthorized {
		t.Fatalf("after signing in: got %d", w.Code)
	}
}

// checkScript holds the page script to what it must and must not do. Comment
// lines are dropped first, so a disabled line does not count.
func checkScript(t *testing.T, script string) {
	t.Helper()
	code := regexp.MustCompile(`(?m)^\s*//.*$`).ReplaceAllString(script, "")
	const clear = `history.replaceState(null, "", location.pathname)`
	if !strings.Contains(code, "location.hash") {
		t.Error("script does not read the code from the fragment")
	}
	cleared, sent := strings.Index(code, clear), strings.Index(code, "fetch(")
	if cleared < 0 || sent < 0 || cleared > sent {
		t.Error("script must clear the address before its first request")
	}
	// Every request goes to one of the two routes, written out in full.
	var targets []string
	for _, m := range regexp.MustCompile(`fetch\(\s*([^,)]*)`).FindAllStringSubmatch(code, -1) {
		targets = append(targets, m[1])
	}
	if want := `"/api/v1/auth/exchange" "/api/v1/meta"`; strings.Join(targets, " ") != want {
		t.Errorf("script requests %v, want %s", targets, want)
	}
	// After authenticating, the only navigation is to the fixed same-origin
	// frontend path. Keep rejecting a second redirect or computed destination.
	const allowedNavigation = `location.replace("/app/");`
	if strings.Count(code, allowedNavigation) != 1 {
		t.Error("script must use one literal redirect to the frontend")
	}
	code = strings.Replace(code, allowedNavigation, "", 1)
	for _, allowedStorage := range []string{
		"sessionStorage.setItem(sessionKey, token)",
		"sessionStorage.getItem(sessionKey)",
		"sessionStorage.removeItem(sessionKey)",
	} {
		if strings.Count(code, allowedStorage) != 1 {
			t.Errorf("script must use exactly one %s", allowedStorage)
		}
		code = strings.Replace(code, allowedStorage, "", 1)
	}
	for _, banned := range []string{
		"console.", "localStorage", "sessionStorage", "indexedDB", "document.cookie", "innerHTML",
		"XMLHttpRequest", "sendBeacon", "WebSocket", "EventSource", "Image(", "import(", "eval(",
		"window.open", "location.href", "location.assign", "location.replace", "location =", ".src",
		"http:", "https:",
	} {
		if strings.Contains(code, banned) {
			t.Errorf("script uses %q", banned)
		}
	}
}

func TestAccessPage(t *testing.T) {
	s, _ := newTestServer(t)
	w := serve(s, request(s, http.MethodGet, "/", ""))
	page := w.Body.String()
	if got := w.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %s", got)
	}
	for _, want := range []string{
		`<html lang="es">`,
		"Título &lt;de prueba&gt;",
		`data-connected="Conectado"`,
		`data-failed="Sin acceso"`,
		">Conectando</p>",
		`<script src="/access.js"></script>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	// default-src 'self' blocks inline code and styles: there must be none.
	for _, banned := range []string{"{{", "<style", "style=", "<script>", "onload=", "onclick=", "http://", "https://", accessCode(t, s)} {
		if strings.Contains(page, banned) {
			t.Errorf("page contains %q", banned)
		}
	}

	js := serve(s, request(s, http.MethodGet, "/access.js", ""))
	if js.Code != http.StatusOK || js.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
		t.Fatalf("script: %d %s", js.Code, js.Header().Get("Content-Type"))
	}
	checkScript(t, js.Body.String())

	head := serve(s, request(s, http.MethodHead, "/", ""))
	if head.Code != http.StatusOK {
		t.Errorf("HEAD /: got %d", head.Code)
	}
}

func TestServeStopsAndFreesThePort(t *testing.T) {
	s, _ := newTestServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx) }()

	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Get(ownOrigin(s) + "/")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("got %d", response.StatusCode)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Serve: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Serve did not stop")
	}
	again, err := Listen(s.port)
	if err != nil {
		t.Fatalf("port still taken: %v", err)
	}
	_ = again.Close()
}

// net/http answers some requests itself unless told otherwise: those would skip
// every check. This goes over the wire to see what a client really gets.
func TestNoRequestSkipsTheChecks(t *testing.T) {
	s, _ := newTestServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx) }()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	for _, line := range []string{
		"OPTIONS * HTTP/1.1",
		"OPTIONS / HTTP/1.1",
		"GET http://evil.example/ HTTP/1.1",
		"GET " + ownOrigin(s) + "/ HTTP/1.1",
		"CONNECT evil.example:443 HTTP/1.1",
		"TRACE / HTTP/1.1",
	} {
		conn, err := net.DialTimeout("tcp", s.listener.Addr().String(), 5*time.Second)
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		_, err = fmt.Fprintf(conn, "%s\r\nHost: evil.example\r\nConnection: close\r\n\r\n", line)
		if err != nil {
			t.Fatalf("write: %v", err)
		}
		response, err := http.ReadResponse(bufio.NewReader(conn), nil)
		if err != nil {
			t.Fatalf("%s: %v", line, err)
		}
		if response.StatusCode != http.StatusForbidden {
			t.Errorf("%s: got %d, want 403", line, response.StatusCode)
		}
		if response.Header.Get("X-Frame-Options") != "DENY" {
			t.Errorf("%s: answered without the security headers", line)
		}
		_ = response.Body.Close()
		_ = conn.Close()
	}
}

// Cookies ignore the port, so the browser sends the panel those of every other
// local server. They must not leave it answering 431.
func TestCookiesOfOtherLocalServersDoNotBlockThePanel(t *testing.T) {
	s, _ := newTestServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx) }()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	r, err := http.NewRequest(http.MethodGet, ownOrigin(s)+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	// 180 cookies of 4 KB: what Chrome keeps for one host at most.
	for i := range 180 {
		r.AddCookie(&http.Cookie{Name: "ajena" + strconv.Itoa(i), Value: strings.Repeat("x", 4000)})
	}
	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Do(r)
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("got %d, want 200", response.StatusCode)
	}
}

// Slow or silent clients are cut off, and the server writes nothing about them.
func TestServerLimits(t *testing.T) {
	s, _ := newTestServer(t)
	srv := s.httpServer()
	if srv.ReadHeaderTimeout != 5*time.Second || srv.ReadTimeout != 15*time.Second || srv.IdleTimeout != time.Minute {
		t.Errorf("timeouts: header %s, read %s, idle %s", srv.ReadHeaderTimeout, srv.ReadTimeout, srv.IdleTimeout)
	}
	if srv.MaxHeaderBytes != 1<<20 {
		t.Errorf("MaxHeaderBytes = %d", srv.MaxHeaderBytes)
	}
	if srv.ErrorLog == nil || srv.ErrorLog.Writer() != io.Discard {
		t.Error("server errors are written somewhere")
	}
	if !srv.DisableGeneralOptionsHandler {
		t.Error("net/http would answer OPTIONS * by itself")
	}
}

// A request left half sent must not keep its connection once the panel stops.
func TestServeClosesUnfinishedRequests(t *testing.T) {
	s, _ := newTestServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx) }()

	host := s.listener.Addr().String()
	conn, err := net.DialTimeout("tcp", host, 5*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	_, err = fmt.Fprintf(conn, "POST /api/v1/auth/exchange HTTP/1.1\r\nHost: %s\r\nOrigin: http://%s\r\n"+
		"Content-Length: 64\r\nExpect: 100-continue\r\n\r\n", host, host)
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	// "100 Continue" says the handler is waiting for the body.
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	reader := bufio.NewReader(conn)
	if line, err := reader.ReadString('\n'); err != nil || !strings.Contains(line, "100 Continue") {
		t.Fatalf("got %q, %v", line, err)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Serve: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Serve did not stop")
	}
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, err = io.Copy(io.Discard, reader)
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		t.Fatal("the connection is still open")
	}
}

func TestServeReportsAClosedListener(t *testing.T) {
	s, _ := newTestServer(t)
	_ = s.listener.Close()
	if err := s.Serve(context.Background()); err == nil {
		t.Fatal("serving on a closed listener must fail")
	}
}
