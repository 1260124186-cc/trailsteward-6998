package httpapi

import (
	"example.com/trailsteward/internal/domain"
	"net/http"
)

func (s *Server) publishAdvisory(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Content-Type") == "" {
		r.Header.Set("Content-Type", "application/json")
	}
	var item domain.Advisory
	if err := decodeBody(r, &item); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	saved, err := s.advisories.Publish(r.Context(), item)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	created(w, saved)
}
