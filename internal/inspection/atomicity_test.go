package inspection

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/observation"
	"example.com/trailsteward/internal/store"
	"testing"
	"time"
)

func TestFailedCompletionDoesNotCloseObservation(t *testing.T) {
	ctx := context.Background()
	data := store.New()
	if err := store.Seed(ctx, data, time.Now()); err != nil {
		t.Fatal(err)
	}
	intake := observation.NewIntake(data)
	reviewer := observation.NewReviewer(data)
	obs, err := intake.Create(ctx, domain.Observation{TrailID: "trail-pine", Reporter: "Pia", Note: "loose rocks near bridge", Severity: domain.SeverityMedium})
	if err != nil {
		t.Fatal(err)
	}
	obs, err = reviewer.Review(ctx, obs.ID, "needs inspection")
	if err != nil {
		t.Fatal(err)
	}
	planned, err := NewPlanner(data, reviewer).Create(ctx, domain.Inspection{TrailID: "trail-pine", ObservationIDs: []string{obs.ID}, Ranger: "Pia", VisitDate: time.Now(), Checklist: DefaultChecklist()})
	if err != nil {
		t.Fatal(err)
	}
	planned.ObservationIDs = append(planned.ObservationIDs, "observation-missing")
	if _, err := data.SaveInspection(ctx, planned); err != nil {
		t.Fatal(err)
	}
	_, err = NewExecutor(data).Complete(ctx, planned.ID, "one item failed", []domain.ChecklistItem{{Name: "surface", Passed: true}, {Name: "signage", Passed: true}, {Name: "drainage", Passed: true}, {Name: "wildlife impact", Passed: true}})
	if err == nil {
		t.Fatal("completion should report the invalid related observation")
	}
	current, getErr := data.GetObservation(ctx, obs.ID)
	if getErr != nil {
		t.Fatal(getErr)
	}
	if current.Status == domain.ObservationClosed {
		t.Fatalf("failed completion closed observation %s", obs.ID)
	}
}
