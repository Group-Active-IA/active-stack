package session

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

type chatInput struct {
	Project     string          `json:"projectId"`
	Agent       string          `json:"agent"`
	Directory   DirectoryChoice `json:"directoryChoice"`
	AllowShared bool            `json:"allowShared"`
	WorkItem    *WorkItem       `json:"workItem"`
	Model       string          `json:"model"`
	Effort      string          `json:"effort"`
	// Persist keeps the conversation in the agent's own store so it can be resumed;
	// ResumeID continues a saved one. Hooks switches the project's hooks and local
	// settings; ConfirmHooks is the person's explicit yes the first time.
	Persist           bool              `json:"persist"`
	ResumeID          string            `json:"resumeId"`
	Hooks             *bool             `json:"hooks"`
	ConfirmHooks      bool              `json:"confirmHooks"`
	ID                string            `json:"id"`
	Text              string            `json:"text"`
	ExpectedTurnID    string            `json:"expectedTurnId"`
	RequestID         string            `json:"requestId"`
	Decision          drivers.Decision  `json:"decision"`
	Level             string            `json:"level"`
	Confirm           bool              `json:"confirm"`
	Answers           map[string]string `json:"answers"`
	CollaborationMode string            `json:"mode"`
	// Attachments are accepted only by /chat/send. The bytes arrive in base64 and
	// are images; a PDF goes by upload. PDFText flags the UTF-8 text the browser extracted from a PDF.
	Attachments []struct {
		Name    string `json:"name"`
		Data    []byte `json:"data"`
		PDFText bool   `json:"pdfText"`
	} `json:"attachments"`
	// Uploads name files sent before with /chat/upload, by the id the server gave.
	// Accepted only by /chat/send; a path never comes from the browser.
	Uploads []uploadRef `json:"uploads"`
}

// ServeChat is exposed by the authenticated loopback router only.
func (m *Manager) ServeChat(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api/v1/chat/handoff" {
		m.serveCodexHandoff(w, r)
		return
	}
	if r.URL.Path == "/api/v1/chat/git-diagnostic" {
		m.serveGitDiagnostic(w, r)
		return
	}
	if r.URL.Path == "/api/v1/chat/scheduled-tasks" {
		m.serveScheduledTasks(w, r)
		return
	}
	var input chatInput
	if r.URL.Path == "/api/v1/chat/goal" {
		m.serveThreadGoal(w, r)
		return
	}
	switch r.URL.Path {
	case "/api/v1/chat/upload":
		m.serveUpload(w, r)
		return
	case "/api/v1/chat/pdf-support":
		m.servePDFSupport(w, r)
		return
	}
	if r.Method == http.MethodPost {
		limit := int64(160 << 10)
		if r.URL.Path == "/api/v1/chat/send" {
			// Images and PDF text in base64; PDFs go by upload. Text up to the
			// driver's 64 KiB can grow 6x once JSON-escaped.
			limit += (drivers.MaxMessageFileBytes+2)/3*4 + 6*(64<<10)
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF ||
			((len(input.Attachments) != 0 || len(input.Uploads) != 0 || input.ExpectedTurnID != "") && r.URL.Path != "/api/v1/chat/send") {
			writeReply(w, nil, ErrInvalid)
			return
		}
	}
	switch r.URL.Path {
	case "/api/v1/chat/drivers":
		q := r.URL.Query()
		if q.Get("defaults") == "claude" {
			reply, err := m.claudeDefaults(q.Get("projectId"), q.Get("hooks") != "false")
			writeReply(w, reply, err)
			return
		}
		if !q.Has("catalog") {
			writeReply(w, m.listChatDrivers(), nil)
			return
		}
		models, err := m.readChatModelCatalog(r.Context(), q.Get("projectId"), q.Get("catalog"))
		writeReply(w, struct {
			Models []drivers.ModelOption `json:"models"`
		}{Models: models}, err)
	case "/api/v1/chat/start":
		selection := drivers.ModelSelection{Model: input.Model, Effort: input.Effort}
		c, err := m.startChatWith(r.Context(), input.Project, input.Agent, input.Directory, input.AllowShared, input.WorkItem, selection,
			chatOptions{persist: input.Persist, resumeID: input.ResumeID, hooks: input.Hooks, confirmHooks: input.ConfirmHooks})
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
			} else if errors.Is(err, errHooksConfirmation) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusConflict)
				_ = json.NewEncoder(w).Encode(map[string]string{"code": "confirm_hooks"})
			} else if errors.Is(err, errInvalidModel) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]string{"code": "invalid_model"})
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
	case "/api/v1/chat/catalog":
		m.serveChatCatalog(w, r)
	case "/api/v1/chat/media":
		m.serveMedia(w, r)
	case "/api/v1/chat/calendar-preview":
		m.serveCalendarPreview(w, r, time.Now())
	case "/api/v1/chat/project":
		m.serveProjectChat(w, r.URL.Query().Get("projectId"))
	case "/api/v1/chat/transcripts":
		m.ServeTranscripts(w, r)
	case "/api/v1/chat/install":
		c, err := m.getChat(r.URL.Query().Get("projectId"), r.URL.Query().Get("id"))
		if err != nil {
			writeReply(w, nil, err)
			return
		}
		writeReply(w, c.installReceipt(), nil)
	case "/api/v1/chat/review":
		q := r.URL.Query()
		c, err := m.getChat(q.Get("projectId"), q.Get("id"))
		if err != nil {
			writeReply(w, nil, err)
			return
		}
		writeReply(w, c.review(r.Context()), nil)
	case "/api/v1/chat/files":
		m.serveFiles(w, r)
	case "/api/v1/chat/changes":
		q := r.URL.Query()
		c, err := m.getChat(q.Get("projectId"), q.Get("id"))
		if err != nil {
			writeReply(w, nil, err)
			return
		}
		writeReply(w, c.changes(r.Context()), nil)
	default:
		c, err := m.getChat(input.Project, input.ID)
		var planning *drivers.PlanningState
		if err == nil {
			switch r.URL.Path {
			case "/api/v1/chat/send":
				received := make([]drivers.File, len(input.Attachments))
				for i, file := range input.Attachments {
					received[i] = drivers.File{Name: file.Name, Data: file.Data, PDFText: file.PDFText}
				}
				var files []drivers.Attachment
				if files, err = drivers.NewFiles(received); err == nil {
					var local []drivers.LocalFile
					if local, err = c.uploads.resolve(input.Uploads); err != nil {
						break
					}
					m.markPageImages(local)
					message := drivers.Message{Text: input.Text, Attachments: files, Files: local}
					if !c.acceptsFiles(files) || (len(local) != 0 && !c.acceptsUploads()) {
						err = drivers.ErrUnsupported
					} else if input.ExpectedTurnID == "" {
						err = c.session.Send(r.Context(), message)
					} else if steering, ok := c.session.(drivers.SteeringSession); ok {
						err = steering.Steer(r.Context(), input.ExpectedTurnID, message)
					} else {
						err = drivers.ErrUnsupported
					}
				}
			case "/api/v1/chat/decision":
				if len(input.Answers) > 0 {
					err = c.answer(r.Context(), input.RequestID, input.Answers)
				} else {
					err = c.decide(r.Context(), input.RequestID, input.Decision)
				}
			case "/api/v1/chat/config":
				err = m.configureChat(r.Context(), c, drivers.ModelSelection{Model: input.Model, Effort: input.Effort})
			case "/api/v1/chat/permissions":
				err = c.setPermissions(r.Context(), input.Level, input.Confirm)
			case "/api/v1/chat/collaboration":
				if session, ok := c.session.(drivers.PlanningSession); ok {
					planning, err = session.SetPlanningMode(r.Context(), input.CollaborationMode)
				} else {
					err = drivers.ErrUnsupported
				}
				if errors.Is(err, drivers.ErrUnsupported) {
					err = ErrUnavailable
				}
			case "/api/v1/chat/interrupt":
				err = c.session.Interrupt(r.Context())
			case "/api/v1/chat/stop":
				err = m.haltChat(c)
			case "/api/v1/chat/close", "/api/v1/chat/forget":
				err = m.stopChat(c)
			default:
				err = ErrNotFound
			}
		}
		switch {
		case errors.Is(err, drivers.ErrInvalid), errors.Is(err, errInvalidModel):
			err = ErrInvalid
		case errors.Is(err, drivers.ErrClosed):
			err = ErrNotFound
		case errors.Is(err, drivers.ErrTurnChanged):
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": "turn_changed"})
			return
		case errors.Is(err, drivers.ErrPending), errors.Is(err, drivers.ErrRequestGone), errors.Is(err, drivers.ErrUnsupported):
			err = ErrBusy
		}
		if planning != nil {
			writeReply(w, planning, err)
			return
		}
		writeReply(w, nil, err)
	}
}

// serveProjectChat reports the project's hooks switch so the screen shows it before a chat starts.
func (m *Manager) serveProjectChat(w http.ResponseWriter, project string) {
	root, err := m.resolver.OpenProject(project)
	if err != nil {
		writeReply(w, nil, ErrNotFound)
		return
	}
	root.Close()
	saved, err := m.preferences.ProjectChat(project)
	if err != nil {
		// Unreadable or no store: the chat starts with the private profile.
		writeReply(w, map[string]bool{"hooks": false, "hooksConfirmed": false, "available": false}, nil)
		return
	}
	writeReply(w, map[string]bool{"hooks": saved.HooksEnabled(), "hooksConfirmed": saved.HooksConfirmed, "available": true}, nil)
}

// acceptsFiles refuses the text extracted from a PDF, and a PDF itself, unless the
// agent declares the type: the whole message is refused, as with any other file.
func (c *chat) acceptsFiles(files []drivers.Attachment) bool {
	for _, file := range files {
		if (file.MediaType == drivers.MediaPDFText || file.MediaType == drivers.MediaPDF) && !slices.Contains(c.capabilities.Attachments, file.MediaType) {
			return false
		}
	}
	return true
}
