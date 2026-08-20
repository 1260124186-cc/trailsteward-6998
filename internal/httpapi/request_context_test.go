package httpapi

import (
	"context"
	"example.com/trailsteward/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCanceledSummaryRequestStopsBeforeResponse(t *testing.T) {
	data := store.New()
	if err := store.Seed(context.Background(), data, time.Now()); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/v1/trails/trail-pine/summary", nil)
	ctx, cancel := context.WithCancel(req.Context())
	cancel()
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()
	NewServer(data).Handler().ServeHTTP(rec, req)
	if rec.Code == http.StatusOK {
		t.Fatalf("canceled request unexpectedly returned 200: %s", rec.Body.String())
	}
}
