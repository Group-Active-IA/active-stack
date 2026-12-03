package session

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type quotaTestDriver struct {
	chatStartDriver
	quota drivers.Quota
	err   error
}

func (quotaTestDriver) Capabilities() drivers.Capabilities {
	return drivers.Capabilities{Quota: true}
}

func (d quotaTestDriver) ReadQuota(context.Context) (drivers.Quota, error) {
	return d.quota, d.err
}

func TestQuotaResponseExplainsAvailability(t *testing.T) {
	for _, tc := range []struct {
		name      string
		driver    *quotaTestDriver
		reason    string
		available bool
	}{
		{name: "unsupported", reason: "quota_unsupported"},
		{name: "failed", driver: &quotaTestDriver{err: errors.New("private provider output")}, reason: "quota_failed"},
		{name: "not signed in", driver: &quotaTestDriver{err: drivers.ErrSubscription}, reason: "quota_subscription"},
		{name: "no windows", driver: &quotaTestDriver{}, reason: "quota_unavailable"},
		{name: "available", driver: &quotaTestDriver{quota: drivers.Quota{Primary: &drivers.QuotaWindow{RemainingPercent: 34}}}, available: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := NewManager(nil, nil)
			t.Cleanup(m.Close)
			if tc.driver != nil {
				m.AddDriver(tc.driver)
			}
			w := httptest.NewRecorder()
			m.ServeUsage(w, httptest.NewRequest(http.MethodGet, "/api/v1/usage/quota?agent=opencode", nil))
			var reply struct {
				drivers.Quota
				Available bool   `json:"available"`
				Reason    string `json:"reason"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil || w.Code != http.StatusOK || reply.Available != tc.available || reply.Reason != tc.reason {
				t.Fatalf("quota response: %d %s, decode: %v", w.Code, w.Body, err)
			}
			if tc.available && (reply.Primary == nil || reply.Primary.RemainingPercent != 34) {
				t.Fatalf("quota window changed: %v", reply.Primary)
			}
		})
	}
}
