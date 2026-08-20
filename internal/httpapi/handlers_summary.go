package httpapi

import (
	"net/http"
	"strconv"
)

func (s *Server) getSummary(w http.ResponseWriter, r *http.Request) {
	item, err := s.summary.Build(r.Context(), pathID(r))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	w.Header().Set("X-Active-Advisories", strconv.Itoa(len(item.ActiveAdvisories)))
	writeJSON(w, http.StatusOK, item)
}
