package providers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os/exec"
	"slices"

	"github.com/Group-Active-IA/active-stack/internal/gui/preferences"
	"github.com/Group-Active-IA/active-stack/internal/gui/session"
)

type guiPreferences struct {
	store    *preferences.Store
	programs []session.Program
}

type guiAgentOptions struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Available  bool              `json:"available"`
	Models     []string          `json:"models"`
	ModelNames map[string]string `json:"modelNames,omitempty"`
}

type guiPreferenceReply struct {
	Values preferences.Values `json:"values"`
	Agents []guiAgentOptions  `json:"agents"`
}

// GUIPreferences shares a profile-confined preference store between the
// settings handler and default session creation.
func GUIPreferences(home string, programs []session.Program) (*preferences.Store, http.Handler) {
	agents := make([]string, 0, len(programs))
	for _, program := range programs {
		agents = append(agents, program.ID)
	}
	store := preferences.New(home, agents)
	return store, guiPreferences{store: store, programs: programs}
}

func (p guiPreferences) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
	case http.MethodPost:
		var submitted struct {
			preferences.Values
			Confirmed bool `json:"confirmed"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		dec.DisallowUnknownFields()
		if dec.Decode(&submitted) != nil || dec.Decode(new(any)) != io.EOF || !submitted.Confirmed {
			writeModelAssignments(w, http.StatusBadRequest, map[string]string{"error": "invalid"})
			return
		}
		if err := p.store.Save(submitted.Values); err != nil {
			if errors.Is(err, preferences.ErrInvalid) {
				writeModelAssignments(w, http.StatusBadRequest, map[string]string{"error": "invalid"})
				return
			}
			writeModelAssignments(w, http.StatusServiceUnavailable, map[string]string{"error": "unavailable"})
			return
		}
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	values, err := p.store.Load()
	if err != nil {
		writeModelAssignments(w, http.StatusServiceUnavailable, map[string]string{"error": "unavailable"})
		return
	}
	out := guiPreferenceReply{Values: values, Agents: make([]guiAgentOptions, 0, len(p.programs))}
	for _, program := range p.programs {
		_, err := exec.LookPath(program.Bin)
		models := preferences.Models(program.ID)
		if values.Agent == program.ID && values.Model != "" && !slices.Contains(models, values.Model) {
			// Saved, and waiting for the agent's list: still offered so it is not lost.
			models = append(models, values.Model)
		}
		out.Agents = append(out.Agents, guiAgentOptions{ID: program.ID, Name: program.Name, Available: err == nil, Models: models, ModelNames: preferences.ModelNames(program.ID)})
	}
	writeModelAssignments(w, http.StatusOK, out)
}
