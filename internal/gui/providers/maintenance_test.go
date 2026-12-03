package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func maintenanceRequest(m *machineMaintenance, method, path string, data any) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(data)
	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest(method, maintenanceRoute+path, bytes.NewReader(raw)))
	return rec
}

func TestMaintenanceReturnsReadOnlyVerificationJSON(t *testing.T) {
	actions, settings := actionFixture(t, t.TempDir())
	plan := prepareGUIPlan(t, actions, permissionsRequest())
	if result := applyGUIPlan(t, actions, plan); result.Status != "applied" {
		t.Fatalf("fixture installation failed: %+v", result)
	}
	before, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	m := &machineMaintenance{actions: actions}
	rec := maintenanceRequest(m, http.MethodGet, "/verify", nil)
	data := rec.Body.String()
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" ||
		!strings.Contains(data, `"schemaVersion":1`) || !strings.Contains(data, `"id":"catalog"`) ||
		!strings.Contains(data, `"id":"permissions:permissions:claude"`) ||
		strings.Contains(data, actions.home) || strings.Contains(data, "fixture") {
		t.Fatalf("unexpected verification report: %s", data)
	}
	after, err := os.ReadFile(settings)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("verification changed settings: %v", err)
	}
}

func TestMaintenanceRequiresReviewedVersionAndSchedulesOnce(t *testing.T) {
	actions, target := actionFixture(t, t.TempDir())
	var applied, restarted int
	m := &machineMaintenance{
		actions: actions, current: "v0.9.3",
		available:  func(context.Context, string, string, string) (string, error) { return "v0.10.0", nil },
		executable: func() (string, error) { return target, nil },
		apply: func(_ context.Context, home, exe, _, _, version string) (string, error) {
			applied++
			if home != actions.home || version != "v0.10.0" || exe == "" {
				t.Fatalf("applied unexpected selection: %s %s %s", home, exe, version)
			}
			return version, nil
		},
		restart: func(string) { restarted++ },
	}
	if rec := maintenanceRequest(m, http.MethodPost, "/apply", map[string]string{"id": "unreviewed"}); rec.Code != http.StatusConflict {
		t.Fatalf("unreviewed: %d", rec.Code)
	}
	rec := maintenanceRequest(m, http.MethodPost, "/check", nil)
	var preview releasePreview
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &preview) != nil || preview.ID == "" || applied != 0 {
		t.Fatalf("preview: %d %s, applied=%d", rec.Code, rec.Body, applied)
	}
	request := map[string]string{"id": preview.ID}
	actions.runningID = "running"
	if rec := maintenanceRequest(m, http.MethodPost, "/apply", request); rec.Code != http.StatusConflict || applied != 0 {
		t.Fatalf("maintenance overlapped an operation: %d, applied=%d", rec.Code, applied)
	}
	actions.runningID = ""
	if rec := maintenanceRequest(m, http.MethodPost, "/apply", request); rec.Code != http.StatusOK || restarted != 1 {
		t.Fatalf("confirmation: %d, restarts=%d", rec.Code, restarted)
	}
	if rec := maintenanceRequest(m, http.MethodPost, "/apply", request); rec.Code != http.StatusConflict || applied != 1 {
		t.Fatalf("second confirmation: %d, applied=%d", rec.Code, applied)
	}
}
