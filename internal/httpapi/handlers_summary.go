package httpapi

import "net/http"

func (s *Server) getSummary(w http.ResponseWriter, r *http.Request) {
	if err := r.Context().Err(); err != nil {
		writeError(w, http.StatusRequestTimeout, err)
		return
	}
	item, err := s.summary.Build(r.Context(), pathID(r))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}
