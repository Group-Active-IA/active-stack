package server

import (
	"net/http"
	"testing"
)

func TestTerminalRoutesRequireBothSessionFactors(t *testing.T) {
	s, _ := newTestServer(t)
	s.terminals = func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }
	session := signIn(t, s)
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/sessions"}, {http.MethodPost, "/api/v1/sessions"},
		{http.MethodGet, "/api/v1/sessions/output"}, {http.MethodPost, "/api/v1/sessions/input"},
		{http.MethodPost, "/api/v1/sessions/size"}, {http.MethodPost, "/api/v1/sessions/close"},
		{http.MethodPost, "/api/v1/sessions/content"}, {http.MethodPost, "/api/v1/sessions/erase"},
	} {
		r := request(s, route.method, route.path, "")
		r.AddCookie(session.Cookie)
		if reply := serve(s, r); reply.Code != http.StatusUnauthorized {
			t.Fatalf("%s without second factor: %d", route.path, reply.Code)
		}
		r = request(s, route.method, route.path, "")
		session.authorize(r)
		if reply := serve(s, r); reply.Code != http.StatusNoContent {
			t.Fatalf("%s with authorized session: %d", route.path, reply.Code)
		}
	}
}
