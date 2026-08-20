package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"example.com/trailsteward/internal/advisory"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/inspection"
	"example.com/trailsteward/internal/observation"
	"example.com/trailsteward/internal/store"
	"example.com/trailsteward/internal/summary"
)

type request struct {
	Action  string `json:"action"`
	TrailID string `json:"trail_id"`
}

func main() {
	var input request
	if err := json.NewDecoder(bufio.NewReader(os.Stdin)).Decode(&input); err != nil {
		fmt.Printf("cli error: %v\n", err)
		os.Exit(1)
	}
	ctx := context.Background()
	data := store.New()
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	if err := store.Seed(ctx, data, now); err != nil {
		fmt.Printf("seed error: %v\n", err)
		os.Exit(1)
	}
	intake := observation.NewIntake(data)
	reviewer := observation.NewReviewer(data)
	planner := inspection.NewPlanner(data, reviewer)
	executor := inspection.NewExecutor(data)
	advisories := advisory.NewService(data)
	summaries := summary.NewService(data, intake, executor, advisories)
	trailID := input.TrailID
	if strings.TrimSpace(trailID) == "" {
		trailID = "trail-pine"
	}
	switch strings.TrimSpace(input.Action) {
	case "observation":
		item, err := intake.Create(ctx, domain.Observation{TrailID: trailID, Reporter: "cli-ranger", Note: "fallen limb beside bridge", Severity: domain.SeverityMedium, Latitude: 40, Longitude: -73})
		if err == nil {
			_, err = reviewer.Review(ctx, item.ID, "route visit requested")
		}
		if err != nil {
			fail(err)
		}
		fmt.Printf("observation reviewed: %s\n", item.ID)
	case "inspection":
		item, err := seedReviewedObservation(ctx, intake, reviewer, trailID)
		if err != nil {
			fail(err)
		}
		planned, err := planner.Create(ctx, domain.Inspection{TrailID: trailID, ObservationIDs: []string{item.ID}, Ranger: "cli-ranger", VisitDate: now, Checklist: inspection.DefaultChecklist()})
		if err != nil {
			fail(err)
		}
		_, err = executor.Complete(ctx, planned.ID, "surface is safe after clearing", []domain.ChecklistItem{{Name: "surface", Passed: true}, {Name: "signage", Passed: true}, {Name: "drainage", Passed: true}, {Name: "wildlife impact", Passed: true}})
		if err != nil {
			fail(err)
		}
		fmt.Printf("inspection completed: %s\n", planned.ID)
	case "advisory":
		item, err := advisories.Publish(ctx, domain.Advisory{TrailID: trailID, Headline: "Trail note", Body: "Carry water near the overlook.", Level: domain.AdvisoryCaution, ExpiresAt: now.Add(24 * time.Hour)})
		if err != nil {
			fail(err)
		}
		fmt.Printf("advisory published: %s\n", item.ID)
	case "summary":
		result, err := summaries.Build(ctx, trailID)
		if err != nil {
			fail(err)
		}
		encoded, _ := json.Marshal(map[string]any{"trail": result.Trail.Name, "risk": result.Risk, "open": len(result.OpenObservations), "active_advisories": len(result.ActiveAdvisories)})
		fmt.Printf("trail summary: %s\n", encoded)
	default:
		fail(fmt.Errorf("unknown action %q", input.Action))
	}
}

func seedReviewedObservation(ctx context.Context, intake *observation.Intake, reviewer *observation.Reviewer, trailID string) (domain.Observation, error) {
	item, err := intake.Create(ctx, domain.Observation{TrailID: trailID, Reporter: "cli-ranger", Note: "washed out switchback", Severity: domain.SeverityHigh, Latitude: 40, Longitude: -73})
	if err != nil {
		return domain.Observation{}, err
	}
	return reviewer.Review(ctx, item.ID, "inspection needed")
}

func fail(err error) {
	fmt.Printf("cli error: %v\n", err)
	os.Exit(1)
}
