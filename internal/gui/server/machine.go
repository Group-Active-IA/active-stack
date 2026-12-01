package server

import "net/http"

func (s *Server) serveMachine(w http.ResponseWriter, _ *http.Request) {
	data, err := s.machineJSON()
	if err != nil {
		http.Error(w, "machine data unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(data)
}
