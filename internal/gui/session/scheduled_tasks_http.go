package session

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
)

// ConfigureScheduledTasks selects the Active Stack profile before serving the
// panel. Persisting a definition does not configure an execution authority.
func (m *Manager) ConfigureScheduledTasks(home string) {
	if filepath.IsAbs(home) {
		m.scheduledTasks = newScheduledTaskStore(home)
	}
}

func (m *Manager) serveScheduledTasks(w http.ResponseWriter, r *http.Request) {
	if m.scheduledTasks == nil {
		writeReply(w, nil, ErrUnavailable)
		return
	}
	var (
		edit      scheduledTaskEdit
		projectID string
	)
	switch r.Method {
	case http.MethodGet:
		projectID = r.URL.Query().Get("projectId")
	case http.MethodPost:
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&edit) != nil || decoder.Decode(new(any)) != io.EOF {
			writeReply(w, nil, ErrInvalid)
			return
		}
		projectID = edit.ProjectID
	default:
		w.Header().Set("Allow", "GET, POST")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if projectID == "" {
		writeReply(w, nil, ErrInvalid)
		return
	}
	root, err := m.resolver.OpenProject(projectID)
	if err != nil {
		writeReply(w, nil, ErrNotFound)
		return
	}
	root.Close()
	if r.Method == http.MethodPost {
		task, err := m.scheduledTasks.edit(edit)
		if errors.Is(err, ErrBusy) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": "conflict"})
			return
		}
		writeReply(w, task, err)
		return
	}

	state, err := m.scheduledTasks.read(projectID)
	if err != nil {
		writeReply(w, nil, err)
		return
	}
	if q := r.URL.Query(); q.Has("taskId") {
		history, err := state.taskHistory(q.Get("taskId"))
		writeReply(w, struct {
			History []scheduledOccurrence `json:"history"`
		}{History: history}, err)
		return
	}
	writeReply(w, struct {
		Tasks             []scheduledTask `json:"tasks"`
		UnattendedEnabled bool            `json:"unattendedEnabled"`
	}{Tasks: state.taskList(), UnattendedEnabled: false}, nil)
}
