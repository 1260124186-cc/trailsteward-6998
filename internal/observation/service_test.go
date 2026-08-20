package observation

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/store"
	"testing"
	"time"
)

func TestCreateAndReviewObservation(t *testing.T) {
	data := store.New()
	if err := store.Seed(context.Background(), data, now()); err != nil {
		t.Fatal(err)
	}
	intake := NewIntake(data)
	reviewer := NewReviewer(data)
	item, err := intake.Create(context.Background(), domain.Observation{TrailID: "trail-pine", Reporter: "Kai", Note: "fallen branch near bridge", Severity: domain.SeverityHigh})
	if err != nil {
		t.Fatal(err)
	}
	reviewed, err := reviewer.Review(context.Background(), item.ID, "route ranger visit")
	if err != nil {
		t.Fatal(err)
	}
	if reviewed.Status != domain.ObservationReviewed {
		t.Fatalf("status=%s", reviewed.Status)
	}
}
func now() time.Time { return time.Now() }
