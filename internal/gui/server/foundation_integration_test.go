package server

import (
	"net/http"
	"testing"
)

func TestFoundationRoutesRequireSessionFactors(t *testing.T) {
	s, _ := newTestServer(t)
	var calls int
	s.foundation = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") != "project" {
			t.Fatal("foundation route did not receive a project ID")
		}
		calls++
		w.WriteHeader(http.StatusNoContent)
	})
	session := signIn(t, s)
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		r := request(s, method, "/api/v1/projects/project/foundation", "{}")
		r.AddCookie(session.Cookie)
		if response := serve(s, r); response.Code != http.StatusUnauthorized {
			t.Fatalf("%s without both factors: %d", method, response.Code)
		}
		r = request(s, method, "/api/v1/projects/project/foundation", "{}")
		session.authorize(r)
		if response := serve(s, r); response.Code != http.StatusNoContent {
			t.Fatalf("%s with both factors: %d", method, response.Code)
		}
	}
	if calls != 2 {
		t.Fatalf("foundation called %d times", calls)
	}
}
