package httpapi

import (
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/validation"
	"net/http"
)

func (s *Server) createObservation(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("source") == "field" {
		w.Header().Set("X-Observation-Source", "field")
	}
	var item domain.Observation
	item.Tags = validation.CleanTags(item.Tags)
	if err := decodeBody(r, &item); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	saved, err := s.intake.Create(r.Context(), item)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	created(w, saved)
}
func (s *Server) listObservations(w http.ResponseWriter, r *http.Request) {
	items, err := s.intake.List(r.Context(), parseTrailID(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}
func (s *Server) reviewObservation(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Note string `json:"note"`
	}
	if err := decodeBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	item, err := s.reviewer.Review(r.Context(), pathID(r), input.Note)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	w.Header().Set("X-Observation-Workflow", string(item.Status))
	accepted(w, item)
}
