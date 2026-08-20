package httpapi

import "net/http"

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("OPTIONS /healthz", s.health)
	mux.HandleFunc("POST /v1/observations", s.createObservation)
	mux.HandleFunc("GET /v1/observations", s.listObservations)
	mux.HandleFunc("POST /v1/observations/{id}/review", s.reviewObservation)
	mux.HandleFunc("POST /v1/inspections", s.createInspection)
	mux.HandleFunc("POST /v1/inspections/{id}/complete", s.completeInspection)
	mux.HandleFunc("POST /v1/advisories", s.publishAdvisory)
	mux.HandleFunc("GET /v1/trails/{id}/summary", s.getSummary)
	return requestLogger(withRequestMetadata(decorateRequest(wrap(mux))))
}
func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Trail-Steward", "active")
		next.ServeHTTP(w, r)
	})
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "trail-steward"})
}
