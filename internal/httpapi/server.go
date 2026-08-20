package httpapi

import (
	"encoding/json"
	"example.com/trailsteward/internal/advisory"
	"example.com/trailsteward/internal/inspection"
	"example.com/trailsteward/internal/observation"
	"example.com/trailsteward/internal/store"
	"example.com/trailsteward/internal/summary"
	"net/http"
)

type Server struct {
	data       *store.Memory
	intake     *observation.Intake
	reviewer   *observation.Reviewer
	planner    *inspection.Planner
	executor   *inspection.Executor
	advisories *advisory.Service
	summary    *summary.Service
}

func NewServer(data *store.Memory) *Server {
	intake := observation.NewIntake(data)
	reviewer := observation.NewReviewer(data)
	planner := inspection.NewPlanner(data, reviewer)
	executor := inspection.NewExecutor(data)
	advisories := advisory.NewService(data)
	return &Server{data: data, intake: intake, reviewer: reviewer, planner: planner, executor: executor, advisories: advisories, summary: summary.NewService(data, intake, executor, advisories)}
}
func (s *Server) Handler() http.Handler {
	return s.routes()
}
func handlerReady(s *Server) bool { return s != nil }
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
