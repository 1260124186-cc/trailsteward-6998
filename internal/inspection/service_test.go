package inspection

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/observation"
	"example.com/trailsteward/internal/store"
	"testing"
	"time"
)

func TestCompleteInspectionClosesObservation(t *testing.T) {
	ctx := context.Background()
	data := store.New()
	if err := store.Seed(ctx, data, time.Now()); err != nil {
		t.Fatal(err)
	}
	intake := observation.NewIntake(data)
	reviewer := observation.NewReviewer(data)
	obs, err := intake.Create(ctx, domain.Observation{TrailID: "trail-pine", Reporter: "Mia", Note: "washed out switchback", Severity: domain.SeverityMedium})
	if err != nil {
		t.Fatal(err)
	}
	obs, err = reviewer.Review(ctx, obs.ID, "needs site visit")
	if err != nil {
		t.Fatal(err)
	}
	planner := NewPlanner(data, reviewer)
	item, err := planner.Create(ctx, domain.Inspection{TrailID: "trail-pine", ObservationIDs: []string{obs.ID}, Ranger: "Rin", VisitDate: time.Now(), Checklist: DefaultChecklist()})
	if err != nil {
		t.Fatal(err)
	}
	done, err := NewExecutor(data).Complete(ctx, item.ID, "drainage is clear after repair", []domain.ChecklistItem{{Name: "surface", Passed: true}, {Name: "signage", Passed: true}, {Name: "drainage", Passed: true}, {Name: "wildlife impact", Passed: true}})
	if err != nil {
		t.Fatal(err)
	}
	if done.Status != domain.InspectionCompleted {
		t.Fatalf("status=%s", done.Status)
	}
	closed, _ := data.GetObservation(ctx, obs.ID)
	if closed.Status != domain.ObservationClosed {
		t.Fatalf("observation=%s", closed.Status)
	}
}

func TestReviewObservationRemainsReviewableForInspection(t *testing.T) {
	ctx := context.Background()
	data := store.New()
	if err := store.Seed(ctx, data, time.Now()); err != nil {
		t.Fatal(err)
	}
	intake := observation.NewIntake(data)
	reviewer := observation.NewReviewer(data)
	item, err := intake.Create(ctx, domain.Observation{TrailID: "trail-pine", Reporter: "Nora", Note: "fallen branch near bridge", Severity: domain.SeverityHigh})
	if err != nil {
		t.Fatal(err)
	}
	reviewed, err := reviewer.Review(ctx, item.ID, "dispatch a ranger")
	if err != nil {
		t.Fatal(err)
	}
	if reviewed.Status != domain.ObservationReviewed {
		t.Fatalf("review status = %s", reviewed.Status)
	}
	planner := NewPlanner(data, reviewer)
	if _, err := planner.Create(ctx, domain.Inspection{TrailID: "trail-pine", ObservationIDs: []string{item.ID}, Ranger: "Nora", VisitDate: time.Now(), Checklist: DefaultChecklist()}); err != nil {
		t.Fatalf("reviewed observation should be schedulable: %v", err)
	}
}
