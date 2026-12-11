package session

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type unavailablePlanningSession struct {
	drivers.Session
	err error
}

func (s unavailablePlanningSession) PlanningState() *drivers.PlanningState { return nil }

func (s unavailablePlanningSession) SetPlanningMode(context.Context, string) (*drivers.PlanningState, error) {
	return nil, s.err
}

func TestChatPlanningDistinguishesUnavailableFromBusy(t *testing.T) {
	for _, tc := range []struct {
		name    string
		session drivers.Session
		code    int
	}{
		{"no capability", nil, http.StatusServiceUnavailable},
		{"not supported", unavailablePlanningSession{err: drivers.ErrUnsupported}, http.StatusServiceUnavailable},
		{"turn active", unavailablePlanningSession{err: drivers.ErrPending}, http.StatusConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			manager := &Manager{chats: map[string]*chat{"chat": {id: "chat", project: "project", session: tc.session}}}
			r := httptest.NewRequest(http.MethodPost, "/api/v1/chat/collaboration", strings.NewReader(`{"projectId":"project","id":"chat","mode":"plan"}`))
			w := httptest.NewRecorder()
			manager.ServeChat(w, r)
			if w.Code != tc.code {
				t.Fatalf("status = %d, want %d", w.Code, tc.code)
			}
		})
	}
}
