package session

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type goalSession struct {
	*approvalFixture
	changes []drivers.ThreadGoalChange
}

func (s *goalSession) GoalState() drivers.ThreadGoalState {
	state := drivers.ThreadGoalState{Availability: "available", Revision: uint64(len(s.changes))}
	if len(s.changes) > 0 {
		state.Goal = &drivers.ThreadGoal{Objective: s.changes[0].Objective, Status: "active", TokenBudget: s.changes[0].TokenBudget}
	}
	return state
}

func (s *goalSession) ChangeGoal(_ context.Context, change drivers.ThreadGoalChange) (drivers.ThreadGoalState, error) {
	s.changes = append(s.changes, change)
	return s.GoalState(), nil
}

func TestChatGoalRequiresMatchingProjectAndSavedThread(t *testing.T) {
	saved, ephemeral := &goalSession{}, &goalSession{}
	m := &Manager{chats: map[string]*chat{
		"saved":     {id: "saved", project: "project", persisted: true, running: true, session: saved},
		"ephemeral": {id: "ephemeral", project: "project", running: true, session: ephemeral},
	}}
	const route = "/api/v1/chat/goal"
	for _, test := range []struct {
		body string
		code int
	}{
		{`{"projectId":"other","id":"saved","action":"clear"}`, http.StatusNotFound},
		{`{"projectId":"project","id":"ephemeral","action":"save","objective":"Private draft"}`, http.StatusConflict},
		{`{"projectId":"project","id":"saved","action":"save","objective":"Fixture","origin":"automatic"}`, http.StatusBadRequest},
		{`{"projectId":"project","id":"saved","action":"save","objective":"Fixture","tokenBudget":100}`, http.StatusOK},
	} {
		response := httptest.NewRecorder()
		m.ServeChat(response, httptest.NewRequest(http.MethodPost, route, strings.NewReader(test.body)))
		if response.Code != test.code {
			t.Fatalf("%s: got %d want %d", test.body, response.Code, test.code)
		}
		if response.Code == http.StatusOK {
			var state drivers.ThreadGoalState
			if err := json.Unmarshal(response.Body.Bytes(), &state); err != nil || state.Goal == nil || state.Goal.Objective != "Fixture" || *state.Goal.TokenBudget != 100 {
				t.Fatalf("unexpected goal response: %s", response.Body.String())
			}
		}
	}
	state, err := m.chats["saved"].output(0)
	if err != nil || state.Goal == nil || state.Goal.Revision != 1 || len(saved.changes) != 1 || len(ephemeral.changes) != 0 {
		t.Fatalf("goal was not scoped to the saved thread: %+v, %v", state.Goal, err)
	}
}
