package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMachineEndpointOnlyReadsOnAuthenticatedGet(t *testing.T) {
	var loads int
	s, err := New(Options{
		Listener: fakeListener{ip: "127.0.0.1", port: 7420},
		MachineJSON: func() ([]byte, error) {
			loads++
			return []byte(`{"schemaVersion":1,"agents":[],"dependencies":[],"backups":[],"backupsAvailable":true}`), nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/machine"
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, request(s, http.MethodGet, path, ""))
	if rec.Code != http.StatusUnauthorized || loads != 0 {
		t.Fatalf("unauthenticated: code=%d loads=%d", rec.Code, loads)
	}
	auth := exchange(s, s.firstCode)
	if auth.Code != http.StatusNoContent || len(auth.Result().Cookies()) != 1 {
		t.Fatalf("exchange = %d", auth.Code)
	}
	for _, method := range []string{http.MethodPost, http.MethodGet} {
		req := request(s, method, path, "")
		req.AddCookie(auth.Result().Cookies()[0])
		req.Header.Set(SessionHeader, auth.Header().Get(SessionHeader))
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		if method == http.MethodGet {
			if rec.Code != http.StatusOK || loads != 1 || rec.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("authenticated read: code=%d loads=%d headers=%v", rec.Code, loads, rec.Header())
			}
		} else if rec.Code < 400 || loads != 0 {
			t.Fatalf("mutation: code=%d loads=%d", rec.Code, loads)
		}
	}
}
