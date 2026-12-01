package server

import (
	"net/http"
	"strings"
	"testing"
)

func TestProtectedAPIRequiresBothFactors(t *testing.T) {
	s, _ := newTestServer(t)
	session := signIn(t, s)
	for _, row := range []struct {
		name, token string
		hasCookie   bool
		want        int
	}{
		{"cookie only", "", true, http.StatusUnauthorized},
		{"header only", session.token, false, http.StatusUnauthorized},
		{"mismatched", session.Value, true, http.StatusUnauthorized},
		{"both factors", session.token, true, http.StatusOK},
	} {
		t.Run(row.name, func(t *testing.T) {
			req := request(s, http.MethodGet, "/api/v1/meta", "")
			if row.hasCookie {
				req.AddCookie(session.Cookie)
			}
			if row.token != "" {
				req.Header.Set(SessionHeader, row.token)
			}
			rec := serve(s, req)
			if rec.Code != row.want || rec.Header().Get(SessionHeader) != "" || strings.Contains(rec.Body.String(), session.token) {
				t.Fatalf("unexpected response status or exposed factor: %d", rec.Code)
			}
		})
	}
	req := request(s, http.MethodGet, "/api/v1/meta", "")
	session.authorize(req)
	req.Header.Add(SessionHeader, session.token)
	if result := serve(s, req); result.Code != http.StatusUnauthorized {
		t.Fatalf("duplicate factor accepted: %d", result.Code)
	}
	for _, path := range []string{"/", "/access.js"} {
		rec := serve(s, request(s, http.MethodGet, path, ""))
		if strings.Contains(rec.Body.String(), session.token) || rec.Header().Get(SessionHeader) != "" {
			t.Fatalf("static response %q disclosed the session token", path)
		}
	}
}
