package server

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

type testClock struct{ now time.Time }

func (c *testClock) Now() time.Time { return c.now }

// newTestServer builds a server on a free loopback port. The listener is real so
// the Host and Origin checks run against the port actually in use.
func newTestServer(t *testing.T) (*Server, *testClock) {
	t.Helper()
	listener, err := Listen(0)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	clock := &testClock{now: time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)}
	s, err := New(Options{
		Listener: listener,
		Version:  "v9.9.9-test",
		Page: PageText{
			Lang:       "es",
			Title:      "Título <de prueba>",
			Connecting: "Conectando",
			Connected:  "Conectado",
			Failed:     "Sin acceso",
		},
		Now: clock.Now,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s, clock
}

func ownOrigin(s *Server) string { return "http://127.0.0.1:" + strconv.Itoa(s.port) }

// request builds a request addressed to the server as its own page would send it.
func request(s *Server, method, path, body string) *http.Request {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Host = "127.0.0.1:" + strconv.Itoa(s.port)
	if method != http.MethodGet && method != http.MethodHead {
		r.Header.Set("Origin", ownOrigin(s))
	}
	return r
}

func serve(s *Server, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

func TestListenBindsOnlyLoopback(t *testing.T) {
	s, _ := newTestServer(t)
	if !strings.HasPrefix(s.listener.Addr().String(), "127.0.0.1:") {
		t.Fatalf("listening on %s", s.listener.Addr())
	}
}

func TestNewRejectsNonLoopbackListener(t *testing.T) {
	// Only the exact address: not the network, nor other loopback addresses.
	for _, ip := range []string{"0.0.0.0", "192.168.1.10", "127.0.0.2", "::1", "::"} {
		if _, err := New(Options{Listener: fakeListener{ip: ip, port: 7420}}); err == nil {
			t.Errorf("a listener on %s must be rejected", ip)
		}
	}
}

func TestHostCheck(t *testing.T) {
	s, _ := newTestServer(t)
	port := strconv.Itoa(s.port)
	for _, host := range []string{
		"evil.example:" + port,
		"localhost:" + port,
		"localhost",
		"127.0.0.1",
		"127.0.0.1:1",
		"127.0.0.1.evil.example:" + port,
		"[::1]:" + port,
		"",
	} {
		r := request(s, http.MethodGet, "/", "")
		r.Host = host
		if w := serve(s, r); w.Code != http.StatusForbidden {
			t.Errorf("Host %q: got %d, want 403", host, w.Code)
		}
	}
	if w := serve(s, request(s, http.MethodGet, "/", "")); w.Code != http.StatusOK {
		t.Errorf("own Host: got %d, want 200", w.Code)
	}
}

func TestHostCheckOnDefaultHTTPPort(t *testing.T) {
	// Browsers leave port 80 out of Host and Origin.
	s, err := New(Options{Listener: fakeListener{ip: "127.0.0.1", port: 80}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/exchange", strings.NewReader(`{"code":"x"}`))
	r.Host = "127.0.0.1"
	r.Header.Set("Origin", "http://127.0.0.1")
	if w := serve(s, r); w.Code == http.StatusForbidden {
		t.Fatalf("browser request on port 80 rejected")
	}
}

func TestOriginCheck(t *testing.T) {
	s, _ := newTestServer(t)
	for _, origin := range []string{
		"http://evil.example",
		"http://127.0.0.1:1",
		"http://localhost:" + strconv.Itoa(s.port),
		"https://127.0.0.1:" + strconv.Itoa(s.port),
		ownOrigin(s) + ".evil.example",
		"null",
		"",
	} {
		for _, method := range []string{
			http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
			http.MethodPatch, http.MethodDelete, http.MethodOptions,
		} {
			r := request(s, method, "/", "")
			r.Header["Origin"] = []string{origin}
			w := serve(s, r)
			if w.Code != http.StatusForbidden {
				t.Errorf("%s with Origin %q: got %d, want 403", method, origin, w.Code)
			}
			for name := range w.Header() {
				if strings.HasPrefix(name, "Access-Control-") {
					t.Errorf("CORS header %s in response", name)
				}
			}
		}
	}

	twice := request(s, http.MethodGet, "/", "")
	twice.Header["Origin"] = []string{ownOrigin(s), "http://evil.example"}
	if w := serve(s, twice); w.Code != http.StatusForbidden {
		t.Errorf("repeated Origin: got %d, want 403", w.Code)
	}
}

func TestWritesRequireOrigin(t *testing.T) {
	s, _ := newTestServer(t)
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions} {
		r := request(s, method, "/api/v1/auth/exchange", "")
		r.Header.Del("Origin")
		if w := serve(s, r); w.Code != http.StatusForbidden {
			t.Errorf("%s without Origin: got %d, want 403", method, w.Code)
		}
	}
}

func TestFetchSiteCheck(t *testing.T) {
	s, _ := newTestServer(t)
	for site, want := range map[string]int{
		"same-origin": http.StatusOK,
		"none":        http.StatusOK,
		"same-site":   http.StatusForbidden,
		"cross-site":  http.StatusForbidden,
		"":            http.StatusForbidden,
		"anything":    http.StatusForbidden,
	} {
		r := request(s, http.MethodGet, "/", "")
		r.Header["Sec-Fetch-Site"] = []string{site}
		if w := serve(s, r); w.Code != want {
			t.Errorf("Sec-Fetch-Site %q: got %d, want %d", site, w.Code, want)
		}
	}
}

// Every value counts, not only the first one.
func TestRepeatedFetchSite(t *testing.T) {
	s, _ := newTestServer(t)
	for _, values := range [][]string{{"same-origin", "cross-site"}, {"cross-site", "same-origin"}} {
		r := request(s, http.MethodGet, "/", "")
		r.Header["Sec-Fetch-Site"] = values
		if w := serve(s, r); w.Code != http.StatusForbidden {
			t.Errorf("Sec-Fetch-Site %q: got %d, want 403", values, w.Code)
		}
	}
}

func TestSecurityHeadersOnEveryResponse(t *testing.T) {
	s, _ := newTestServer(t)
	foreign := request(s, http.MethodGet, "/", "")
	foreign.Host = "evil.example"
	for name, r := range map[string]*http.Request{
		"accepted":      request(s, http.MethodGet, "/", ""),
		"forbidden":     foreign,
		"unauthorized":  request(s, http.MethodGet, "/api/v1/meta", ""),
		"unknown route": request(s, http.MethodGet, "/nada", ""),
	} {
		h := serve(s, r).Header()
		for header, want := range map[string]string{
			"X-Frame-Options":              "DENY",
			"X-Content-Type-Options":       "nosniff",
			"Referrer-Policy":              "no-referrer",
			"Cache-Control":                "no-store",
			"Cross-Origin-Resource-Policy": "same-origin",
			"Cross-Origin-Opener-Policy":   "same-origin",
		} {
			if got := h.Get(header); got != want {
				t.Errorf("%s: %s = %q, want %q", name, header, got, want)
			}
		}
		// The whole policy: an added directive can loosen it as much as a missing one.
		const policy = "default-src 'self'; img-src 'self' data: blob:; script-src 'self'; style-src 'self' 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'; object-src 'none'"
		if got := h.Values("Content-Security-Policy"); len(got) != 1 || got[0] != policy {
			t.Errorf("%s: Content-Security-Policy = %q, want %q", name, got, policy)
		}
	}
}

func TestEverythingElseNeedsASession(t *testing.T) {
	s, _ := newTestServer(t)
	forged := request(s, http.MethodGet, "/api/v1/meta", "")
	forged.AddCookie(&http.Cookie{Name: s.cookieName(), Value: "inventada"})
	empty := request(s, http.MethodGet, "/api/v1/meta", "")
	empty.AddCookie(&http.Cookie{Name: s.cookieName(), Value: ""})

	for name, r := range map[string]*http.Request{
		"no cookie":                request(s, http.MethodGet, "/api/v1/meta", ""),
		"forged cookie":            forged,
		"empty cookie":             empty,
		"unknown route":            request(s, http.MethodGet, "/api/v1/nada", ""),
		"public path, other verb":  request(s, http.MethodPost, "/", ""),
		"exchange read":            request(s, http.MethodGet, "/api/v1/auth/exchange", ""),
		"unclean path":             request(s, http.MethodGet, "//access.js", ""),
		"dot segments":             request(s, http.MethodGet, "/x/../access.js", ""),
		"trailing slash on script": request(s, http.MethodGet, "/access.js/", ""),
	} {
		w := serve(s, r)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s: got %d, want 401", name, w.Code)
		}
		if strings.Contains(w.Body.String(), "v9.9.9-test") {
			t.Errorf("%s: data leaked: %s", name, w.Body.String())
		}
	}
}

// The router matches the escaped path segment by segment: an escaped slash must
// not turn a protected wildcard route into a public one.
func TestWildcardRouteStaysProtected(t *testing.T) {
	s, _ := newTestServer(t)
	reached := 0
	h := s.handler(append(s.routes(), route{http.MethodPost, "/api/v1/{name}", false,
		func(http.ResponseWriter, *http.Request) { reached++ }}))
	for _, path := range []string{"/api/v1/anything", "/api/v1/auth%2Fexchange", "/api%2Fv1%2Fauth%2Fexchange"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, request(s, http.MethodPost, path, ""))
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s: got %d, want 401", path, w.Code)
		}
	}
	if reached != 0 {
		t.Errorf("the protected handler ran %d times without a session", reached)
	}
}

// A request line holding a whole address names its host there, and net/http
// prefers it over the Host header. Browsers only write that to proxies.
func TestRejectsAbsoluteForm(t *testing.T) {
	s, _ := newTestServer(t)
	r := request(s, http.MethodGet, "/", "")
	r.URL.Scheme, r.URL.Host = "http", r.Host
	if w := serve(s, r); w.Code != http.StatusForbidden {
		t.Fatalf("got %d, want 403", w.Code)
	}
}

func TestPublicRoutesAreAClosedList(t *testing.T) {
	s, _ := newTestServer(t)
	var public []string
	for _, route := range s.routes() {
		if route.public {
			public = append(public, route.method+" "+route.path)
		}
	}
	want := "GET /|GET /access.js|GET /favicon.ico|POST /api/v1/auth/exchange"
	if got := strings.Join(public, "|"); got != want {
		t.Fatalf("public routes = %s, want %s", got, want)
	}
}

func TestFaviconIsPublicOnlyOnTheLocalOrigin(t *testing.T) {
	s, _ := newTestServer(t)
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		w := serve(s, request(s, method, "/favicon.ico", ""))
		if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/svg+xml" {
			t.Fatalf("%s favicon: status %d, content type %q", method, w.Code, w.Header().Get("Content-Type"))
		}
		if method == http.MethodGet && !strings.Contains(w.Body.String(), "<svg") {
			t.Fatalf("favicon is not an SVG: %q", w.Body.String())
		}
	}
	foreign := request(s, http.MethodGet, "/favicon.ico", "")
	foreign.Header.Set("Origin", "http://127.0.0.1:1")
	if w := serve(s, foreign); w.Code != http.StatusForbidden {
		t.Fatalf("external origin: got %d, want 403", w.Code)
	}
	if w := serve(s, request(s, http.MethodGet, "/favicon.ico/extra", "")); w.Code != http.StatusUnauthorized {
		t.Fatalf("unexpected public route: got %d, want 401", w.Code)
	}
}
