package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestCatalogAndEmbeddedFrontendRequireSession(t *testing.T) {
	s, err := New(Options{
		Listener: fakeListener{ip: "127.0.0.1", port: 7420},
		Frontend: fstest.MapFS{
			"index.html":    {Data: []byte(`<script type="module" src="./assets/app.js"></script>`)},
			"assets/app.js": {Data: []byte("console.log('embedded')")},
		},
		CatalogJSON: []byte(`{"schemaVersion":1,"harnesses":[],"starters":[]}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/app/", "/app/assets/app.js", "/api/v1/catalog"} {
		r := httptest.NewRecorder()
		s.Handler().ServeHTTP(r, request(s, http.MethodGet, path, ""))
		if r.Code != http.StatusUnauthorized {
			t.Fatalf("unauthenticated %s: %d", path, r.Code)
		}
	}
	auth := exchange(s, s.firstCode)
	if auth.Code != http.StatusNoContent || len(auth.Result().Cookies()) != 1 {
		t.Fatalf("exchange status %d", auth.Code)
	}
	cookie := auth.Result().Cookies()[0]
	for _, testcase := range []struct {
		path, mime, content string
		status              int
	}{
		{"/app/", "text/html", "./assets/app.js", 200},
		{"/app/assets/app.js", "javascript", "embedded", 200},
		{"/api/v1/catalog", "application/json", "schemaVersion", 200},
		{"/app/assets/missing.js", "", "", 404},
		{"/app/.gitkeep", "", "", 404},
	} {
		req := request(s, http.MethodGet, testcase.path, "")
		req.AddCookie(cookie)
		req.Header.Set(SessionHeader, auth.Header().Get(SessionHeader))
		r := httptest.NewRecorder()
		s.Handler().ServeHTTP(r, req)
		if r.Code != testcase.status ||
			!strings.Contains(r.Header().Get("Content-Type"), testcase.mime) ||
			!strings.Contains(r.Body.String(), testcase.content) {
			t.Fatalf("%s: %d %s %s", testcase.path, r.Code, r.Header().Get("Content-Type"), r.Body.String())
		}
	}
}
