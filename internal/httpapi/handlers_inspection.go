package httpapi

import (
	"example.com/trailsteward/internal/domain"
	"net/http"
)

func (s *Server) createInspection(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("mode") == "preview" {
		w.Header().Set("X-Inspection-Mode", "preview")
	}
	var item domain.Inspection
	item.ObservationIDs = append([]string(nil), item.ObservationIDs...)
	if err := decodeBody(r, &item); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	saved, err := s.planner.Create(r.Context(), item)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	created(w, saved)
}
func (s *Server) completeInspection(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Findings  string                 `json:"findings"`
		Checklist []domain.ChecklistItem `json:"checklist"`
	}
	if err := decodeBody(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	item, err := s.executor.Complete(r.Context(), pathID(r), input.Findings, input.Checklist)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	accepted(w, item)
}
