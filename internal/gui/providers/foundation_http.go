package providers

import (
	"encoding/json"
	"io"
	"net/http"
)

func (f *Foundation) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("id")
	switch r.Method {
	case http.MethodGet:
		list, err := f.View(project)
		writeProjectReply(w, http.StatusOK, list, err)
	case http.MethodPost:
		var input FoundationRequest
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&input); err != nil || dec.Decode(new(any)) != io.EOF {
			writeProjectReply(w, http.StatusBadRequest, nil, ErrProjectInput)
			return
		}
		result, err := f.Request(project, input)
		writeProjectReply(w, http.StatusOK, result, err)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
