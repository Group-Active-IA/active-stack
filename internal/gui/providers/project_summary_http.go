package providers

import (
	"net/http"

	"github.com/Group-Active-IA/active-stack/internal/catalog"
)

// ServeProjectSummary accepts only registered identities, never raw paths.
func (r *ProjectRegistry) ServeProjectSummary(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	id := req.URL.Query().Get("id")
	if !validProjectID(id) {
		writeProjectReply(w, http.StatusOK, nil, ErrProjectInput)
		return
	}
	c, err := catalog.Load()
	if err != nil {
		writeProjectReply(w, http.StatusOK, nil, err)
		return
	}
	summary, err := r.Summary(id, c)
	writeProjectReply(w, http.StatusOK, summary, err)
}
