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

func TestMachineMutationsUseBothFactorsBeforeDispatch(t *testing.T) {
	var reached int
	s, err := New(Options{
		Listener: fakeListener{ip: "127.0.0.1", port: 7420},
		MachineActions: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			reached++
			w.WriteHeader(http.StatusNoContent)
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	session := signIn(t, s)
	for _, path := range []string{"preview", "apply", "cancel"} {
		endpoint := "/api/v1/machine/operations/" + path
		req := request(s, http.MethodPost, endpoint, "{}")
		req.AddCookie(session.Cookie)
		if response := serve(s, req); response.Code != http.StatusUnauthorized || reached != 0 {
			t.Fatalf("cookie-only %s dispatched: %d", path, response.Code)
		}
	}
	req := request(s, http.MethodPost, "/api/v1/machine/operations/preview", "{}")
	session.authorize(req)
	if response := serve(s, req); response.Code != http.StatusNoContent || reached != 1 {
		t.Fatalf("valid factors: %d, reached=%d", response.Code, reached)
	}
}
