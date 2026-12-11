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
	resultPath := "/api/v1/machine/operations/result?id=fixture"
	req = request(s, http.MethodGet, resultPath, "")
	req.AddCookie(session.Cookie)
	if response := serve(s, req); response.Code != http.StatusUnauthorized || reached != 1 {
		t.Fatalf("cookie-only result dispatched: %d, reached=%d", response.Code, reached)
	}
	req = request(s, http.MethodGet, resultPath, "")
	session.authorize(req)
	if response := serve(s, req); response.Code != http.StatusNoContent || reached != 2 {
		t.Fatalf("authorized result not dispatched: %d, reached=%d", response.Code, reached)
	}
}

func TestChatRoutesRequireBothFactorsBeforeDispatch(t *testing.T) {
	reached := 0
	s, err := New(Options{
		Listener: fakeListener{ip: "127.0.0.1", port: 7420},
		Chat: func(w http.ResponseWriter, _ *http.Request) {
			reached++
			w.WriteHeader(http.StatusNoContent)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	session := signIn(t, s)
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "drivers"}, {http.MethodGet, "events"},
		{http.MethodPost, "start"}, {http.MethodPost, "send"}, {http.MethodPost, "decision"},
		{http.MethodPost, "interrupt"}, {http.MethodPost, "close"},
		{http.MethodGet, "scheduled-tasks"}, {http.MethodPost, "scheduled-tasks"},
	} {
		t.Run(route.method+"/"+route.path, func(t *testing.T) {
			check := func(cookie, header bool, status int) {
				req := request(s, route.method, "/api/v1/chat/"+route.path, "{}")
				if cookie {
					req.AddCookie(session.Cookie)
				}
				if header {
					req.Header.Set(SessionHeader, session.token)
				}
				before := reached
				if response := serve(s, req); response.Code != status || (reached != before) != (status == http.StatusNoContent) {
					t.Fatalf("unexpected status %d or dispatch count %d", response.Code, reached-before)
				}
			}
			check(true, false, http.StatusUnauthorized)
			check(false, true, http.StatusUnauthorized)
			check(true, true, http.StatusNoContent)
		})
	}
}

func TestUsageRoutesRequireBothFactorsBeforeDispatch(t *testing.T) {
	s, err := New(Options{
		Listener: fakeListener{ip: "127.0.0.1", port: 7420},
		Usage: func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	session := signIn(t, s)
	for _, item := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/usage"},
		{http.MethodGet, "/api/v1/usage/quota"},
		{http.MethodPost, "/api/v1/usage/evidence"},
	} {
		for _, row := range []struct {
			cookie, header bool
			want           int
		}{
			{true, false, http.StatusUnauthorized}, {false, true, http.StatusUnauthorized},
			{true, true, http.StatusNoContent},
		} {
			req := request(s, item.method, item.path, "{}")
			if row.cookie {
				req.AddCookie(session.Cookie)
			}
			if row.header {
				req.Header.Set(SessionHeader, session.token)
			}
			if response := serve(s, req); response.Code != row.want {
				t.Fatalf("%s responded %d instead of %d", item.path, response.Code, row.want)
			}
		}
	}
}
