package session

import (
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"strconv"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
	"github.com/Group-Active-IA/active-stack/internal/gui/preferences"
)

type input struct {
	ProjectID        string          `json:"projectId"`
	Agent            string          `json:"agent"`
	Mode             string          `json:"mode"`
	WorkItem         *WorkItem       `json:"workItem"`
	Model            string          `json:"model"`
	Effort           string          `json:"effort"`
	Profile          string          `json:"profile"`
	Conversation     string          `json:"conversation"`
	DirectoryChoice  DirectoryChoice `json:"directoryChoice"`
	AllowShared      bool            `json:"allowShared"`
	ShareClaudeQuota bool            `json:"shareClaudeQuota"`
	ID               string          `json:"id"`
	Data             []byte          `json:"data"`
	Size
	Enabled bool `json:"enabled"`
}

// ServeTerminals is called only by the authenticated local router.
func (m *Manager) ServeTerminals(w http.ResponseWriter, r *http.Request) {
	var request input
	if r.Method == http.MethodPost {
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&request) != nil || decoder.Decode(new(any)) != io.EOF {
			writeReply(w, nil, ErrInvalid)
			return
		}
		if request.ShareClaudeQuota && r.URL.Path != "/api/v1/sessions" {
			writeReply(w, nil, ErrInvalid)
			return
		}
	}

	switch r.Method + " " + r.URL.Path {
	case "GET /api/v1/sessions":
		id := r.URL.Query().Get("projectId")
		root, err := m.resolver.OpenProject(id)
		if err != nil {
			writeReply(w, nil, ErrUnavailable)
			return
		}
		if r.URL.Query().Get("only") == "chats" {
			// The alert watcher asks often: skip describing the folder, which runs git.
			root.Close()
			writeReply(w, struct {
				ChatSessions []chatSession `json:"chatSessions"`
			}{m.listChats(id)}, nil)
			return
		}
		workspace := m.describeWorkspace(root.Name())
		m.warmOpenCodeModels(root.Name())
		root.Close()
		programs := m.Programs()
		models := make(map[string][]string)
		modelNames := make(map[string]string)
		for _, program := range programs {
			maps.Copy(modelNames, preferences.ModelNames(program.ID))
			if options := preferences.Models(program.ID); len(options) != 0 {
				models[program.ID] = options
			}
		}
		efforts := make(map[string][]string)
		for _, program := range programs {
			if options := preferences.Efforts(program.ID); len(options) != 0 {
				efforts[program.ID] = options
			}
		}
		// Programs whose agents, models and conversations come from their CLI.
		var catalogs []string
		for _, program := range programs {
			if program.ID == openCodeAgentID && m.openCodeRun != nil {
				catalogs = append(catalogs, program.ID)
			}
		}
		defaults := m.launchDefaults()
		_, claudeQuotaCapture := m.claudeQuotaProgram()
		writeReply(w, struct {
			Programs           []Program                       `json:"programs"`
			Models             map[string][]string             `json:"models,omitempty"`
			ModelNames         map[string]string               `json:"modelNames,omitempty"`
			Efforts            map[string][]string             `json:"efforts,omitempty"`
			Catalogs           []string                        `json:"catalogs,omitempty"`
			DefaultAgent       string                          `json:"defaultAgent,omitempty"`
			DefaultModel       string                          `json:"defaultModel,omitempty"`
			Sessions           []Session                       `json:"sessions"`
			ChatSessions       []chatSession                   `json:"chatSessions"`
			Supported          bool                            `json:"supported"`
			CaptureEnabled     bool                            `json:"captureEnabled"`
			ClaudeQuotaCapture bool                            `json:"claudeQuotaCapture,omitempty"`
			Workspace          Workspace                       `json:"workspace"`
			ChatDrivers        map[string]drivers.Capabilities `json:"chatDrivers"`
			PermissionTiers    map[string]string               `json:"permissionTiers,omitempty"`
		}{
			Programs: programs, ModelNames: modelNames, Models: models, Efforts: efforts, Catalogs: catalogs, DefaultAgent: defaults.Agent, DefaultModel: defaults.Model,
			Sessions: m.List(id), ChatSessions: m.listChats(id), Supported: terminalSupported(),
			CaptureEnabled: m.store != nil && m.store.Enabled(id), Workspace: workspace, ChatDrivers: m.listChatDrivers(),
			ClaudeQuotaCapture: claudeQuotaCapture, PermissionTiers: m.installedTiers(),
		}, nil)
	case "GET /api/v1/sessions/catalog", "GET /api/v1/sessions/conversations":
		if r.URL.Query().Get("agent") != openCodeAgentID {
			writeReply(w, nil, ErrInvalid)
			return
		}
		root, err := m.resolver.OpenProject(r.URL.Query().Get("projectId"))
		if err != nil {
			writeReply(w, nil, ErrUnavailable)
			return
		}
		directory := root.Name()
		root.Close()
		if r.URL.Path == "/api/v1/sessions/catalog" {
			writeReply(w, m.openCodeCatalogFor(r.Context(), directory), nil)
			return
		}
		list, truncated, err := m.openCodeConversations(r.Context(), directory)
		writeReply(w, struct {
			Conversations []OpenCodeConversation `json:"conversations"`
			Truncated     bool                   `json:"truncated"`
		}{list, truncated}, err)
	case "POST /api/v1/sessions":
		choice := request.DirectoryChoice
		if choice == "" {
			choice = DirectoryCurrent
		}
		session, err := m.start(request.ProjectID, request.Agent, request.Mode, nil, choice, request.AllowShared, request.Size, request.WorkItem, request.Model, request.ShareClaudeQuota,
			func(o *startOptions) {
				o.effort, o.profile, o.conversation = request.Effort, request.Profile, request.Conversation
			})
		writeReply(w, session, err)
	case "GET /api/v1/sessions/output":
		offset, err := strconv.ParseUint(r.URL.Query().Get("offset"), 10, 64)
		if err != nil {
			writeReply(w, nil, ErrInvalid)
			return
		}
		out, err := m.outputForProject(r.URL.Query().Get("projectId"), r.URL.Query().Get("id"), offset)
		writeReply(w, out, err)
	case "POST /api/v1/sessions/input":
		writeReply(w, nil, m.Write(request.ID, request.Data))
	case "POST /api/v1/sessions/size":
		writeReply(w, nil, m.Resize(request.ID, request.Columns, request.Rows))
	case "POST /api/v1/sessions/content":
		writeReply(w, nil, m.writeContentPolicy(request.ProjectID, request.Enabled, false))
	case "POST /api/v1/sessions/erase":
		writeReply(w, nil, m.writeContentPolicy(request.ProjectID, false, true))
	case "GET /api/v1/sessions/delivery":
		out, err := m.delivery(r.URL.Query().Get("projectId"), r.URL.Query().Get("id"))
		writeReply(w, out, err)
	case "POST /api/v1/sessions/link":
		writeReply(w, nil, m.link(request.ProjectID, request.ID, request.WorkItem))
	case "POST /api/v1/sessions/resume":
		session, err := m.Resume(request.ProjectID, request.ID, request.Size, drivers.ModelSelection{Model: request.Model, Effort: request.Effort})
		writeReply(w, session, err)
	case "POST /api/v1/sessions/stop":
		writeReply(w, nil, m.StopIn(request.ProjectID, request.ID))
	case "POST /api/v1/sessions/forget", "POST /api/v1/sessions/close":
		writeReply(w, nil, m.forget(request.ProjectID, request.ID))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func writeReply(w http.ResponseWriter, payload any, err error) {
	if err != nil {
		status := http.StatusServiceUnavailable
		switch {
		case errors.Is(err, ErrInvalid):
			status = http.StatusBadRequest
		case errors.Is(err, ErrNotFound):
			status = http.StatusNotFound
		case errors.Is(err, ErrSharedDirectory):
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]string{"code": "shared_directory"})
			return
		case errors.Is(err, ErrBusy):
			status = http.StatusConflict
		}
		http.Error(w, http.StatusText(status), status)
		return
	}
	if payload == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(payload)
}
