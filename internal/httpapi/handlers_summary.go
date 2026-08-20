package httpapi

import "net/http"

func (s *Server) getSummary(w http.ResponseWriter, r *http.Request) {
	item, err := s.summary.Build(r.Context(), pathID(r))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}
