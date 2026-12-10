package session

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func (m *Manager) serveThreadGoal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeReply(w, nil, ErrNotFound)
		return
	}
	var input struct {
		Project string `json:"projectId"`
		ID      string `json:"id"`
		drivers.ThreadGoalChange
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 52<<10))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
		writeReply(w, nil, ErrInvalid)
		return
	}
	c, err := m.getChat(input.Project, input.ID)
	if err != nil {
		writeReply(w, nil, err)
		return
	}
	var state drivers.ThreadGoalState
	if session, ok := c.session.(drivers.ThreadGoalSession); ok && c.persisted {
		state, err = session.ChangeGoal(r.Context(), input.ThreadGoalChange)
	} else {
		err = drivers.ErrUnsupported
	}
	var code string
	switch {
	case errors.Is(err, drivers.ErrUnsupported):
		code = "goal_unavailable"
	case errors.Is(err, drivers.ErrGoalPolicyPending):
		code = "goal_policy_pending"
	case errors.Is(err, drivers.ErrPending):
		code = "goal_busy"
	case errors.Is(err, drivers.ErrInvalid):
		err = ErrInvalid
	case errors.Is(err, drivers.ErrClosed):
		err = ErrNotFound
	}
	if code != "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]string{"code": code})
		return
	}
	writeReply(w, state, err)
}
