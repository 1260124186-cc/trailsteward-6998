package httpapi

import (
	"net/http"
	"strings"
)

func parseTrailID(r *http.Request) string       { return strings.TrimSpace(r.URL.Query().Get("trail_id")) }
func accepted(w http.ResponseWriter, value any) { writeJSON(w, http.StatusAccepted, value) }
func created(w http.ResponseWriter, value any)  { writeJSON(w, http.StatusCreated, value) }
