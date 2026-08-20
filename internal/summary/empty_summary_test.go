package summary

import (
	"context"
	"example.com/trailsteward/internal/advisory"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/inspection"
	"example.com/trailsteward/internal/observation"
	"example.com/trailsteward/internal/store"
	"testing"
	"time"
)

func TestSummaryForTrailWithNoObservationsDoesNotPanic(t *testing.T) {
	ctx := context.Background()
	data := store.New()
	if err := store.Seed(ctx, data, time.Now()); err != nil {
		t.Fatal(err)
	}
	intake := observation.NewIntake(data)
	got, err := NewService(data, intake, inspection.NewExecutor(data), advisory.NewService(data)).Build(ctx, "trail-pine")
	if err != nil {
		t.Fatal(err)
	}
	if got.Risk != "normal" || len(got.OpenObservations) != 0 {
		t.Fatalf("summary=%+v", got)
	}
}
func TestSummaryWithObservationStillReportsRisk(t *testing.T) {
	ctx := context.Background()
	data := store.New()
	if err := store.Seed(ctx, data, time.Now()); err != nil {
		t.Fatal(err)
	}
	intake := observation.NewIntake(data)
	if _, err := intake.Create(ctx, domain.Observation{TrailID: "trail-pine", Reporter: "Ari", Note: "rockfall blocks path", Severity: domain.SeverityHigh}); err != nil {
		t.Fatal(err)
	}
	got, err := NewService(data, intake, inspection.NewExecutor(data), advisory.NewService(data)).Build(ctx, "trail-pine")
	if err != nil || got.Risk != "high" || len(got.OpenObservations) != 1 {
		t.Fatalf("summary=%+v err=%v", got, err)
	}
}
