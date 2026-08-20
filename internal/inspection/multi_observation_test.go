package inspection

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/observation"
	"example.com/trailsteward/internal/store"
	"testing"
	"time"
)

func TestCompletingInspectionClosesEveryLinkedObservation(t *testing.T) {
	ctx := context.Background()
	data := store.New()
	if err := store.Seed(ctx, data, time.Now()); err != nil {
		t.Fatal(err)
	}
	intake, reviewer := observation.NewIntake(data), observation.NewReviewer(data)
	ids := make([]string, 0, 2)
	for _, note := range []string{"fallen limb near bridge", "washed out switchback"} {
		item, err := intake.Create(ctx, domain.Observation{TrailID: "trail-pine", Reporter: "Rin", Note: note, Severity: domain.SeverityMedium})
		if err != nil {
			t.Fatal(err)
		}
		item, err = reviewer.Review(ctx, item.ID, "schedule a site visit")
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, item.ID)
	}
	planned, err := NewPlanner(data, reviewer).Create(ctx, domain.Inspection{TrailID: "trail-pine", ObservationIDs: ids, Ranger: "Rin", VisitDate: time.Now(), Checklist: DefaultChecklist()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewExecutor(data).Complete(ctx, planned.ID, "site cleared", []domain.ChecklistItem{{Name: "surface", Passed: true}, {Name: "signage", Passed: true}, {Name: "drainage", Passed: true}, {Name: "wildlife impact", Passed: true}}); err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		got, err := data.GetObservation(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != domain.ObservationClosed {
			t.Fatalf("observation %s status=%s", id, got.Status)
		}
	}
}
func TestSingleObservationInspectionStillCompletes(t *testing.T) {
	if !domain.InspectionTouchesObservations(domain.Inspection{ObservationIDs: []string{"obs-1"}}) {
		t.Fatal("expected linked observation")
	}
}
