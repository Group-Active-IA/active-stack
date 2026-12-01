package providers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	cfg "github.com/Group-Active-IA/active-stack/internal/harness/config"
)

func TestModelAssignmentProviderRequiresConfirmation(t *testing.T) {
	home := t.TempDir()
	handler := modelAssignmentsHandler{home: func() (string, error) { return home, nil }}
	request := func(method, body string) *httptest.ResponseRecorder {
		t.Helper()
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, httptest.NewRequest(method, "/api/v1/machine/model-assignments", strings.NewReader(body)))
		return resp
	}

	unconfirmed := request(http.MethodPost, `{"confirmed":false,"overrides":{"explore":"opus"}}`)
	if unconfirmed.Code != http.StatusBadRequest {
		t.Fatalf("unexpected unconfirmed status %d", unconfirmed.Code)
	}
	old, err := cfg.LoadModelAssignments(home)
	if err != nil || len(old) != 0 {
		t.Fatalf("unconfirmed choices persisted: %v %v", old, err)
	}
	if confirmed := request(http.MethodPost, `{"confirmed":true,"overrides":{"explore":"opus"}}`); confirmed.Code != http.StatusOK {
		t.Fatalf("unexpected confirmed status %d", confirmed.Code)
	}
	result := request(http.MethodGet, "")
	var view cfg.ModelAssignmentsView
	if result.Code != http.StatusOK || json.Unmarshal(result.Body.Bytes(), &view) != nil || view.Overrides["explore"] != "opus" || len(view.Phases) < 3 {
		t.Fatalf("missing persisted choices: %d %s", result.Code, result.Body.String())
	}
}
