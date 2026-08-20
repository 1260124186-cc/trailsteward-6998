package httpapi

import (
	"net/http"
	"strings"
	"time"
)

type accessLog struct {
	method  string
	path    string
	started time.Time
	status  int
}

func addSecurityHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		addSecurityHeaders(w)
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func classifyPath(path string) string {
	if strings.HasPrefix(path, "/healthz") {
		return "health"
	}
	if strings.HasPrefix(path, "/v1/trails/") {
		return "public-summary"
	}
	return "operations"
}
func requestInfo(r *http.Request) accessLog {
	return accessLog{method: r.Method, path: classifyPath(r.URL.Path), started: time.Now()}
}
func finishRequest(info accessLog, status int) time.Duration {
	info.status = status
	return time.Since(info.started)
}
func withAccessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info := requestInfo(r.WithContext(safeContext(r.Context())))
		next.ServeHTTP(w, r)
		_ = finishRequest(info, http.StatusOK)
	})
}
func wrap(next http.Handler) http.Handler { return cors(withAccessLog(next)) }
