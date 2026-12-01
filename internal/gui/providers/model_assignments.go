package providers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"

	cfg "github.com/Group-Active-IA/active-stack/internal/harness/config"
)

type modelAssignmentsHandler struct {
	home func() (string, error)
}

// ModelAssignments handles the only supported Claude phase preferences. Home
// is resolved on the command side and cannot be selected by a browser request.
func ModelAssignments() http.Handler {
	return modelAssignmentsHandler{home: os.UserHomeDir}
}

func (h modelAssignmentsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	home, err := h.home()
	if err != nil {
		writeModelAssignments(w, http.StatusInternalServerError, map[string]string{"error": "unavailable"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		view, err := cfg.ReadModelAssignmentsView(home)
		if err != nil {
			writeModelAssignments(w, http.StatusInternalServerError, map[string]string{"error": "unavailable"})
			return
		}
		writeModelAssignments(w, http.StatusOK, view)
	case http.MethodPost:
		var form struct {
			Confirmed bool              `json:"confirmed"`
			Overrides map[string]string `json:"overrides"`
			Reviewed  map[string]string `json:"reviewed"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&form); err != nil || decoder.Decode(new(any)) != io.EOF || !form.Confirmed || form.Overrides == nil {
			writeModelAssignments(w, http.StatusBadRequest, map[string]string{"error": "invalid"})
			return
		}
		saved, err := cfg.SaveModelAssignmentsIfCurrent(home, form.Overrides, form.Reviewed)
		if err != nil {
			if errors.Is(err, cfg.ErrModelAssignmentChanged) {
				writeModelAssignments(w, http.StatusConflict, map[string]string{"error": "changed"})
				return
			}
			if errors.Is(err, cfg.ErrModelAssignment) {
				writeModelAssignments(w, http.StatusBadRequest, map[string]string{"error": "invalid"})
				return
			}
			writeModelAssignments(w, http.StatusInternalServerError, map[string]string{"error": "unavailable"})
			return
		}
		writeModelAssignments(w, http.StatusOK, saved)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func writeModelAssignments(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
