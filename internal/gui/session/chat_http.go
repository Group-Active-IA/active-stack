package session

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type chatInput struct {
	Project     string           `json:"projectId"`
	Agent       string           `json:"agent"`
	Directory   DirectoryChoice  `json:"directoryChoice"`
	AllowShared bool             `json:"allowShared"`
	WorkItem    *WorkItem        `json:"workItem"`
	Model       string           `json:"model"`
	ID          string           `json:"id"`
	Text        string           `json:"text"`
	RequestID   string           `json:"requestId"`
	Decision    drivers.Decision `json:"decision"`
}

// ServeChat is exposed by the authenticated loopback router only.
func (m *Manager) ServeChat(w http.ResponseWriter, r *http.Request) {
	var input chatInput
	if r.Method == http.MethodPost {
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
			writeReply(w, nil, ErrInvalid)
			return
		}
	}
	switch r.URL.Path {
	case "/api/v1/chat/drivers":
		writeReply(w, m.listChatDrivers(), nil)
	case "/api/v1/chat/start":
		c, err := m.startChat(r.Context(), input.Project, input.Agent, input.Directory, input.AllowShared, input.WorkItem, input.Model)
		if err != nil {
			var failure chatStartFailure
			if errors.As(err, &failure) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusServiceUnavailable)
				_ = json.NewEncoder(w).Encode(map[string]string{"code": "unavailable", "reason": string(failure)})
			} else if errors.Is(err, ErrBusy) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusConflict)
				_ = json.NewEncoder(w).Encode(map[string]string{"code": "busy"})
			} else {
				writeReply(w, nil, err)
			}
			return
		}
		data, err := c.output(0)
		metadata := c.metadata(data.Running)
		data.Session = &metadata
		writeReply(w, data, err)
	case "/api/v1/chat/events":
		q := r.URL.Query()
		after, err := strconv.ParseUint(q.Get("after"), 10, 64)
		if err != nil {
			writeReply(w, nil, ErrInvalid)
			return
		}
		c, err := m.getChat(q.Get("projectId"), q.Get("id"))
		if err != nil {
			writeReply(w, nil, err)
			return
		}
		data, err := c.output(after)
		writeReply(w, data, err)
	default:
		c, err := m.getChat(input.Project, input.ID)
		if err == nil {
			switch r.URL.Path {
			case "/api/v1/chat/send":
				err = c.session.Send(r.Context(), drivers.Message{Text: input.Text})
			case "/api/v1/chat/decision":
				err = c.decide(r.Context(), input.RequestID, input.Decision)
			case "/api/v1/chat/interrupt":
				err = c.session.Interrupt(r.Context())
			case "/api/v1/chat/close":
				err = m.stopChat(c)
			default:
				err = ErrNotFound
			}
		}
		switch {
		case errors.Is(err, drivers.ErrInvalid):
			err = ErrInvalid
		case errors.Is(err, drivers.ErrClosed):
			err = ErrNotFound
		case errors.Is(err, drivers.ErrPending), errors.Is(err, drivers.ErrRequestGone), errors.Is(err, drivers.ErrUnsupported):
			err = ErrBusy
		}
		writeReply(w, nil, err)
	}
}
