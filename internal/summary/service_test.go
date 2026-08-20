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

func TestBuildSummaryAggregatesState(t *testing.T) {
	ctx := context.Background()
	data := store.New()
	if err := store.Seed(ctx, data, time.Now()); err != nil {
		t.Fatal(err)
	}
	intake := observation.NewIntake(data)
	executor := inspection.NewExecutor(data)
	adv := advisory.NewService(data)
	svc := NewService(data, intake, executor, adv)
	if _, err := intake.Create(ctx, domain.Observation{TrailID: "trail-pine", Reporter: "Jo", Note: "rockfall blocks path", Severity: domain.SeverityHigh}); err != nil {
		t.Fatal(err)
	}
	summary, err := svc.Build(ctx, "trail-pine")
	if err != nil {
		t.Fatal(err)
	}
	if summary.Risk != "high" || len(summary.OpenObservations) != 1 {
		t.Fatalf("summary=%+v", summary)
	}
}
