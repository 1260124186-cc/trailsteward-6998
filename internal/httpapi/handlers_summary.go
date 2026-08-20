package httpapi

import (
	"example.com/trailsteward/internal/domain"
	"net/http"
)

func (s *Server) getSummary(w http.ResponseWriter, r *http.Request) {
	item, err := s.summary.Build(r.Context(), pathID(r))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	w.Header().Set("X-Trail-Risk", domain.SummaryRiskLabel(item.Risk, len(item.OpenObservations)))
	writeJSON(w, http.StatusOK, item)
}
