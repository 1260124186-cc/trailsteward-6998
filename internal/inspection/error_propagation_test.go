package inspection

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/observation"
	"example.com/trailsteward/internal/store"
	"testing"
	"time"
)

func TestCompletionDoesNotPersistWhenLinkedObservationIsMissing(t *testing.T) {
	ctx := context.Background()
	data := store.New()
	if err := store.Seed(ctx, data, time.Now()); err != nil {
		t.Fatal(err)
	}
	item, err := data.SaveInspection(ctx, domain.Inspection{TrailID: "trail-pine", ObservationIDs: []string{"obs-missing"}, Ranger: "Rin", VisitDate: time.Now(), Checklist: DefaultChecklist(), Status: domain.InspectionPlanned})
	if err != nil {
		t.Fatal(err)
	}
	_, err = NewExecutor(data).Complete(ctx, item.ID, "site checked", []domain.ChecklistItem{{Name: "surface", Passed: true}, {Name: "signage", Passed: true}, {Name: "drainage", Passed: true}, {Name: "wildlife impact", Passed: true}})
	if err == nil {
		t.Fatal("completion should report missing linked observation")
	}
	stored, getErr := data.GetInspection(ctx, item.ID)
	if getErr != nil {
		t.Fatal(getErr)
	}
	if stored.Status == domain.InspectionCompleted {
		t.Fatalf("inspection persisted completed: %+v", stored)
	}
}
func TestNormalCompletionStillClosesObservation(t *testing.T) {
	ctx := context.Background()
	data := store.New()
	if err := store.Seed(ctx, data, time.Now()); err != nil {
		t.Fatal(err)
	}
	intake, reviewer := observation.NewIntake(data), observation.NewReviewer(data)
	obs, err := intake.Create(ctx, domain.Observation{TrailID: "trail-pine", Reporter: "Jo", Note: "rockfall blocks path", Severity: domain.SeverityHigh})
	if err != nil {
		t.Fatal(err)
	}
	obs, err = reviewer.Review(ctx, obs.ID, "send a ranger")
	if err != nil {
		t.Fatal(err)
	}
	planned, err := NewPlanner(data, reviewer).Create(ctx, domain.Inspection{TrailID: "trail-pine", ObservationIDs: []string{obs.ID}, Ranger: "Jo", VisitDate: time.Now(), Checklist: DefaultChecklist()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewExecutor(data).Complete(ctx, planned.ID, "cleared", []domain.ChecklistItem{{Name: "surface", Passed: true}, {Name: "signage", Passed: true}, {Name: "drainage", Passed: true}, {Name: "wildlife impact", Passed: true}}); err != nil {
		t.Fatal(err)
	}
}
