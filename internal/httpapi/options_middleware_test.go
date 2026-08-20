package httpapi

import (
	"context"
	"example.com/trailsteward/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCorsDoesNotRunNextForOptionsRequests(t *testing.T) {
	called := false
	h := cors(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true; w.WriteHeader(http.StatusTeapot) }))
	req := httptest.NewRequest(http.MethodOptions, "/v1/observations", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if called {
		t.Fatal("OPTIONS request executed business handler")
	}
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status=%d", rec.Code)
	}
}
func TestHealthEndpointStillReturnsOk(t *testing.T) {
	data := store.New()
	if err := store.Seed(context.Background(), data, time.Now()); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	NewServer(data).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
}
